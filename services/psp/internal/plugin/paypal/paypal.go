package paypal

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/shopspring/decimal"

	"psp/internal/plugin"
)

// PayPal does not support every currency (for example RSD). All of these use 2 decimal places.
var supportedCurrencies = map[string]bool{
	"EUR": true, "USD": true, "GBP": true, "CHF": true, "CAD": true, "AUD": true,
}

// For these 422 issues the payment is not finished yet, so the attempt must stay PENDING and be checked again later.
var notFinalIssues = map[string]bool{
	"ORDER_ALREADY_CAPTURED": true,
	"ORDER_NOT_APPROVED":     true,
}

type Plugin struct {
	clientID     string
	clientSecret string
	baseURL      string
	httpClient   *http.Client

	tokenMutex     sync.Mutex
	token          string
	tokenExpiresAt time.Time
}

type capture struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Amount struct {
		CurrencyCode string `json:"currency_code"`
		Value        string `json:"value"`
	} `json:"amount"`
}

type orderResponse struct {
	ID            string `json:"id"`
	Status        string `json:"status"`
	PurchaseUnits []struct {
		Payments struct {
			Captures []capture `json:"captures"`
		} `json:"payments"`
	} `json:"purchase_units"`
	Links []struct {
		Href string `json:"href"`
		Rel  string `json:"rel"`
	} `json:"links"`
}

func New(clientID string, clientSecret string, baseURL string) *Plugin {
	return &Plugin{
		clientID:     clientID,
		clientSecret: clientSecret,
		baseURL:      strings.TrimRight(baseURL, "/"),
		httpClient:   &http.Client{Timeout: 15 * time.Second},
	}
}

func (p *Plugin) MethodCode() string {
	return "PAYPAL"
}

func (p *Plugin) DisplayName() string {
	return "PayPal"
}

func (p *Plugin) RefundType() string {
	return plugin.RefundTypeReversal
}

// Init creates a PayPal order and returns the page where the customer approves the payment.
// The attempt id is sent as PayPal-Request-Id, so a repeated call does not create a second order.
func (p *Plugin) Init(ctx context.Context, request plugin.InitRequest) (plugin.InitResult, error) {
	if !supportedCurrencies[request.Currency] {
		return plugin.InitResult{}, plugin.ErrUnsupportedCurrency
	}

	token, err := p.accessToken(ctx)
	if err != nil {
		return plugin.InitResult{}, err
	}

	orderRequest := map[string]any{
		"intent": "CAPTURE",
		"purchase_units": []any{
			map[string]any{
				"reference_id": "default",
				"custom_id":    request.TransactionID,
				"amount": map[string]string{
					"currency_code": request.Currency,
					"value":         request.Amount,
				},
			},
		},
		"payment_source": map[string]any{
			"paypal": map[string]any{
				"experience_context": map[string]string{
					"return_url":          request.ReturnURL,
					"cancel_url":          request.CancelURL,
					"user_action":         "PAY_NOW",
					"shipping_preference": "NO_SHIPPING",
				},
			},
		},
	}
	requestBody, err := json.Marshal(orderRequest)
	if err != nil {
		return plugin.InitResult{}, err
	}

	statusCode, responseBody, err := p.send(ctx, http.MethodPost, token, "/v2/checkout/orders", request.AttemptID, requestBody)
	if err != nil {
		return plugin.InitResult{}, fmt.Errorf("paypal create order: %w", err)
	}
	if statusCode != http.StatusOK && statusCode != http.StatusCreated {
		return plugin.InitResult{}, fmt.Errorf("paypal create order: status %d: %s", statusCode, responseBody)
	}

	var order orderResponse
	if err := json.Unmarshal(responseBody, &order); err != nil {
		return plugin.InitResult{}, fmt.Errorf("paypal create order: invalid response: %w", err)
	}

	for _, link := range order.Links {
		if link.Rel == "payer-action" || link.Rel == "approve" {
			return plugin.InitResult{ExternalID: order.ID, RedirectURL: link.Href}, nil
		}
	}
	return plugin.InitResult{}, errors.New("paypal create order: response has no approval link")
}

// Finalize captures the approved order and checks that the charged amount and currency are the expected ones.
// A returned error means the result is unknown, so the caller must keep the attempt pending.
func (p *Plugin) Finalize(ctx context.Context, request plugin.FinalizeRequest) (plugin.FinalizeResult, error) {
	token, err := p.accessToken(ctx)
	if err != nil {
		return plugin.FinalizeResult{}, err
	}

	path := "/v2/checkout/orders/" + url.PathEscape(request.ExternalID) + "/capture"
	statusCode, responseBody, err := p.send(ctx, http.MethodPost, token, path, "capture-"+request.AttemptID, nil)
	if err != nil {
		return plugin.FinalizeResult{}, fmt.Errorf("paypal capture: %w", err)
	}

	if statusCode == http.StatusUnprocessableEntity {
		return interpretCaptureRejection(responseBody)
	}
	if statusCode != http.StatusOK && statusCode != http.StatusCreated {
		return plugin.FinalizeResult{}, fmt.Errorf("paypal capture: status %d: %s", statusCode, responseBody)
	}

	firstCapture, err := parseFirstCapture(responseBody)
	if err != nil {
		return plugin.FinalizeResult{}, fmt.Errorf("paypal capture: %w", err)
	}
	return checkCapture(firstCapture, request.Amount, request.Currency), nil
}

// CheckStatus reads the PayPal order. It is used when the customer never came back to the PSP.
func (p *Plugin) CheckStatus(ctx context.Context, request plugin.StatusRequest) (plugin.StatusResult, error) {
	token, err := p.accessToken(ctx)
	if err != nil {
		return plugin.StatusResult{}, err
	}

	path := "/v2/checkout/orders/" + url.PathEscape(request.ExternalID)
	statusCode, responseBody, err := p.send(ctx, http.MethodGet, token, path, "", nil)
	if err != nil {
		return plugin.StatusResult{}, fmt.Errorf("paypal get order: %w", err)
	}
	if statusCode != http.StatusOK {
		return plugin.StatusResult{}, fmt.Errorf("paypal get order: status %d: %s", statusCode, responseBody)
	}

	var order orderResponse
	if err := json.Unmarshal(responseBody, &order); err != nil {
		return plugin.StatusResult{}, fmt.Errorf("paypal get order: invalid response: %w", err)
	}

	switch order.Status {
	case "COMPLETED":
		firstCapture, err := parseFirstCapture(responseBody)
		if err != nil {
			return plugin.StatusResult{}, fmt.Errorf("paypal get order: %w", err)
		}
		result := checkCapture(firstCapture, request.Amount, request.Currency)
		return plugin.StatusResult{
			Status:            result.Status,
			ExternalReference: result.ExternalReference,
			FailureReason:     result.FailureReason,
			ChargedAmount:     result.ChargedAmount,
			ChargedCurrency:   result.ChargedCurrency,
		}, nil
	case "APPROVED":
		return plugin.StatusResult{Status: plugin.AttemptPending, ReadyToFinalize: true}, nil
	case "VOIDED":
		return plugin.StatusResult{Status: plugin.AttemptFailed, FailureReason: "order voided"}, nil
	default:
		return plugin.StatusResult{Status: plugin.AttemptPending}, nil
	}
}

// Refund returns the whole captured amount. The refund id is sent as PayPal-Request-Id, so a repeated call
// does not refund twice. When the PayPal refund id is known, only its status is read.
// A network error or an unexpected status returns an error, because then the result is unknown.
func (p *Plugin) Refund(ctx context.Context, request plugin.RefundRequest) (plugin.RefundResult, error) {
	token, err := p.accessToken(ctx)
	if err != nil {
		return plugin.RefundResult{}, err
	}

	if request.ProviderRefundID != "" {
		return p.readRefund(ctx, token, request.ProviderRefundID)
	}

	refundRequest := map[string]any{
		"amount": map[string]string{
			"currency_code": request.Currency,
			"value":         request.Amount,
		},
	}
	if request.Reason != "" {
		refundRequest["note_to_payer"] = request.Reason
	}
	requestBody, err := json.Marshal(refundRequest)
	if err != nil {
		return plugin.RefundResult{}, err
	}

	path := "/v2/payments/captures/" + url.PathEscape(request.ExternalReference) + "/refund"
	statusCode, responseBody, err := p.send(ctx, http.MethodPost, token, path, request.RefundID, requestBody)
	if err != nil {
		return plugin.RefundResult{}, fmt.Errorf("paypal refund: %w", err)
	}

	switch statusCode {
	case http.StatusOK, http.StatusCreated:
		return parseRefund(responseBody)
	case http.StatusBadRequest, http.StatusNotFound, http.StatusUnprocessableEntity:
		issue := rejectionIssue(responseBody)
		if issue == "CAPTURE_FULLY_REFUNDED" {
			return plugin.RefundResult{Status: plugin.RefundDone}, nil
		}
		if issue == "" {
			issue = "refund rejected"
		}
		return plugin.RefundResult{Status: plugin.RefundFailed, FailureReason: issue}, nil
	default:
		return plugin.RefundResult{}, fmt.Errorf("paypal refund: status %d: %s", statusCode, responseBody)
	}
}

func (p *Plugin) readRefund(ctx context.Context, token string, providerRefundID string) (plugin.RefundResult, error) {
	path := "/v2/payments/refunds/" + url.PathEscape(providerRefundID)
	statusCode, responseBody, err := p.send(ctx, http.MethodGet, token, path, "", nil)
	if err != nil {
		return plugin.RefundResult{}, fmt.Errorf("paypal get refund: %w", err)
	}
	if statusCode != http.StatusOK {
		return plugin.RefundResult{}, fmt.Errorf("paypal get refund: status %d: %s", statusCode, responseBody)
	}
	return parseRefund(responseBody)
}

func parseRefund(responseBody []byte) (plugin.RefundResult, error) {
	var refund struct {
		ID            string `json:"id"`
		Status        string `json:"status"`
		StatusDetails struct {
			Reason string `json:"reason"`
		} `json:"status_details"`
	}
	if err := json.Unmarshal(responseBody, &refund); err != nil {
		return plugin.RefundResult{}, fmt.Errorf("paypal refund: invalid response: %w", err)
	}

	result := plugin.RefundResult{ExternalReference: refund.ID}
	switch refund.Status {
	case "COMPLETED":
		result.Status = plugin.RefundDone
	case "FAILED", "CANCELLED":
		result.Status = plugin.RefundFailed
		result.FailureReason = "refund " + refund.Status
		if refund.StatusDetails.Reason != "" {
			result.FailureReason += ": " + refund.StatusDetails.Reason
		}
	default:
		result.Status = plugin.RefundPending
	}
	return result, nil
}

func rejectionIssue(responseBody []byte) string {
	var rejection struct {
		Name    string `json:"name"`
		Details []struct {
			Issue string `json:"issue"`
		} `json:"details"`
	}
	_ = json.Unmarshal(responseBody, &rejection)

	for _, detail := range rejection.Details {
		if detail.Issue != "" {
			return detail.Issue
		}
	}
	return rejection.Name
}

func parseFirstCapture(responseBody []byte) (capture, error) {
	var order orderResponse
	if err := json.Unmarshal(responseBody, &order); err != nil {
		return capture{}, fmt.Errorf("invalid response: %w", err)
	}
	if len(order.PurchaseUnits) == 0 || len(order.PurchaseUnits[0].Payments.Captures) == 0 {
		return capture{}, errors.New("response has no capture")
	}
	return order.PurchaseUnits[0].Payments.Captures[0], nil
}

// checkCapture turns a PayPal capture into a result and rejects a wrong amount or currency.
// For a wrong amount the money was already taken, so the charged amount is returned and the PSP refunds it.
func checkCapture(charged capture, expectedAmount string, expectedCurrency string) plugin.FinalizeResult {
	switch charged.Status {
	case "COMPLETED":
		if !sameAmount(charged.Amount.Value, expectedAmount) || charged.Amount.CurrencyCode != expectedCurrency {
			reason := fmt.Sprintf("captured %s %s, expected %s %s", charged.Amount.Value, charged.Amount.CurrencyCode, expectedAmount, expectedCurrency)
			return plugin.FinalizeResult{
				Status:            plugin.AttemptFailed,
				ExternalReference: charged.ID,
				FailureReason:     reason,
				ChargedAmount:     charged.Amount.Value,
				ChargedCurrency:   charged.Amount.CurrencyCode,
			}
		}
		return plugin.FinalizeResult{Status: plugin.AttemptSuccess, ExternalReference: charged.ID}
	case "DECLINED", "FAILED":
		return plugin.FinalizeResult{Status: plugin.AttemptFailed, ExternalReference: charged.ID, FailureReason: "capture " + charged.Status}
	default:
		return plugin.FinalizeResult{Status: plugin.AttemptPending, ExternalReference: charged.ID}
	}
}

func interpretCaptureRejection(responseBody []byte) (plugin.FinalizeResult, error) {
	var rejection struct {
		Name    string `json:"name"`
		Details []struct {
			Issue string `json:"issue"`
		} `json:"details"`
	}
	_ = json.Unmarshal(responseBody, &rejection)

	reason := rejection.Name
	for _, detail := range rejection.Details {
		if notFinalIssues[detail.Issue] {
			return plugin.FinalizeResult{}, fmt.Errorf("paypal capture: order is not ready: %s", detail.Issue)
		}
		reason = detail.Issue
	}
	if reason == "" {
		reason = "capture rejected"
	}
	return plugin.FinalizeResult{Status: plugin.AttemptFailed, FailureReason: reason}, nil
}

func sameAmount(first string, second string) bool {
	firstAmount, err := decimal.NewFromString(first)
	if err != nil {
		return false
	}
	secondAmount, err := decimal.NewFromString(second)
	if err != nil {
		return false
	}
	return firstAmount.Equal(secondAmount)
}

// send sends an authorized request. A request id makes a repeated POST return the first result instead of acting twice.
func (p *Plugin) send(ctx context.Context, method string, token string, path string, requestID string, body []byte) (int, []byte, error) {
	httpRequest, err := http.NewRequestWithContext(ctx, method, p.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	httpRequest.Header.Set("Authorization", "Bearer "+token)
	httpRequest.Header.Set("Content-Type", "application/json")
	if requestID != "" {
		httpRequest.Header.Set("PayPal-Request-Id", requestID)
	}

	response, err := p.httpClient.Do(httpRequest)
	if err != nil {
		return 0, nil, err
	}
	defer response.Body.Close()

	responseBody, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	return response.StatusCode, responseBody, err
}

// accessToken returns a cached OAuth token and requests a new one shortly before it expires.
func (p *Plugin) accessToken(ctx context.Context) (string, error) {
	p.tokenMutex.Lock()
	defer p.tokenMutex.Unlock()

	if p.token != "" && time.Now().Before(p.tokenExpiresAt) {
		return p.token, nil
	}

	form := url.Values{"grant_type": {"client_credentials"}}
	httpRequest, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/v1/oauth2/token", strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	httpRequest.SetBasicAuth(p.clientID, p.clientSecret)
	httpRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	response, err := p.httpClient.Do(httpRequest)
	if err != nil {
		return "", fmt.Errorf("paypal access token: %w", err)
	}
	defer response.Body.Close()
	responseBody, _ := io.ReadAll(io.LimitReader(response.Body, 1<<20))

	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("paypal access token: status %d: %s", response.StatusCode, responseBody)
	}

	var tokenResponse struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.Unmarshal(responseBody, &tokenResponse); err != nil || tokenResponse.AccessToken == "" {
		return "", errors.New("paypal access token: invalid response")
	}

	p.token = tokenResponse.AccessToken
	p.tokenExpiresAt = time.Now().Add(time.Duration(tokenResponse.ExpiresIn-60) * time.Second)
	return p.token, nil
}
