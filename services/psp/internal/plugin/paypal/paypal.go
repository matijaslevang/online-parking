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

	"psp/internal/plugin"
)

// PayPal does not support every currency (for example RSD). All of these use 2 decimal places.
var supportedCurrencies = map[string]bool{
	"EUR": true, "USD": true, "GBP": true, "CHF": true, "CAD": true, "AUD": true,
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

	httpRequest, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/v2/checkout/orders", bytes.NewReader(requestBody))
	if err != nil {
		return plugin.InitResult{}, err
	}
	httpRequest.Header.Set("Authorization", "Bearer "+token)
	httpRequest.Header.Set("Content-Type", "application/json")
	httpRequest.Header.Set("PayPal-Request-Id", request.AttemptID)

	response, err := p.httpClient.Do(httpRequest)
	if err != nil {
		return plugin.InitResult{}, fmt.Errorf("paypal create order: %w", err)
	}
	defer response.Body.Close()
	responseBody, _ := io.ReadAll(io.LimitReader(response.Body, 1<<20))

	if response.StatusCode != http.StatusOK && response.StatusCode != http.StatusCreated {
		return plugin.InitResult{}, fmt.Errorf("paypal create order: status %d: %s", response.StatusCode, responseBody)
	}

	var order struct {
		ID    string `json:"id"`
		Links []struct {
			Href string `json:"href"`
			Rel  string `json:"rel"`
		} `json:"links"`
	}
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

func (p *Plugin) CheckStatus(ctx context.Context, request plugin.StatusRequest) (plugin.StatusResult, error) {
	return plugin.StatusResult{}, errors.New("paypal status check is not implemented yet")
}

func (p *Plugin) Refund(ctx context.Context, request plugin.RefundRequest) (plugin.RefundResult, error) {
	return plugin.RefundResult{}, errors.New("paypal refund is not implemented yet")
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
