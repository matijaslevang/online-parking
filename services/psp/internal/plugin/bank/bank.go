package bank

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"psp/internal/plugin"
)

// Requests older than this are rejected, so a captured bank notification cannot be replayed later.
const maxMessageAge = 5 * time.Minute

var ErrInvalidSignature = errors.New("invalid bank signature")

// Bank payment statuses.
const (
	StatusCreated = "CREATED"
	StatusSuccess = "SUCCESS"
	StatusFailed  = "FAILED"
	StatusExpired = "EXPIRED"
)

// Plugin sends card and QR payments to the acquirer bank. One instance is registered per method (CARD, QR),
// because the bank shows a card form or a QR code depending on the method.
type Plugin struct {
	methodCode  string
	displayName string
	baseURL     string
	secret      string
	httpClient  *http.Client
}

type createPaymentRequest struct {
	MerchantID   string `json:"merchantId"`
	Amount       string `json:"amount"`
	Currency     string `json:"currency"`
	STAN         string `json:"stan"`
	PSPTimestamp string `json:"pspTimestamp"`
	Method       string `json:"method"`
	ReturnURL    string `json:"returnUrl"`
}

type createPaymentResponse struct {
	PaymentID  string `json:"paymentId"`
	PaymentURL string `json:"paymentUrl"`
}

type paymentStatusRequest struct {
	MerchantID   string `json:"merchantId"`
	STAN         string `json:"stan"`
	PSPTimestamp string `json:"pspTimestamp"`
}

// StatusMessage is the bank's payment status, sent as a notification or as the answer to a status request.
type StatusMessage struct {
	PaymentID           string `json:"paymentId"`
	MerchantID          string `json:"merchantId"`
	STAN                string `json:"stan"`
	PSPTimestamp        string `json:"pspTimestamp"`
	Status              string `json:"status"`
	Amount              string `json:"amount"`
	Currency            string `json:"currency"`
	GlobalTransactionID string `json:"globalTransactionId"`
	AcquirerTimestamp   string `json:"acquirerTimestamp"`
}

func New(methodCode string, displayName string, baseURL string, secret string) *Plugin {
	return &Plugin{
		methodCode:  methodCode,
		displayName: displayName,
		baseURL:     strings.TrimRight(baseURL, "/"),
		secret:      secret,
		httpClient:  &http.Client{Timeout: 10 * time.Second},
	}
}

func (p *Plugin) MethodCode() string {
	return p.methodCode
}

func (p *Plugin) DisplayName() string {
	return p.displayName
}

func (p *Plugin) RefundType() string {
	return plugin.RefundTypeReversal
}

// Init asks the bank for a payment URL. The bank returns the same payment for a repeated STAN, so a retry is safe.
func (p *Plugin) Init(ctx context.Context, request plugin.InitRequest) (plugin.InitResult, error) {
	if request.BankMerchantID == "" {
		return plugin.InitResult{}, plugin.ErrBankMerchantIDMissing
	}

	var created createPaymentResponse
	statusCode, err := p.post(ctx, "/api/payments", createPaymentRequest{
		MerchantID:   request.BankMerchantID,
		Amount:       request.Amount,
		Currency:     request.Currency,
		STAN:         request.STAN,
		PSPTimestamp: request.PSPTimestamp.UTC().Format(time.RFC3339),
		Method:       p.methodCode,
		ReturnURL:    request.ReturnURL,
	}, &created)
	if err != nil {
		return plugin.InitResult{}, err
	}
	if statusCode != http.StatusOK && statusCode != http.StatusCreated {
		return plugin.InitResult{}, fmt.Errorf("bank create payment: status %d", statusCode)
	}
	return plugin.InitResult{ExternalID: created.PaymentID, RedirectURL: created.PaymentURL}, nil
}

// CheckStatus asks the bank by merchantId + stan + pspTimestamp, used when the bank notification did not arrive.
func (p *Plugin) CheckStatus(ctx context.Context, request plugin.StatusRequest) (plugin.StatusResult, error) {
	var message StatusMessage
	statusCode, err := p.post(ctx, "/api/payments/status", paymentStatusRequest{
		MerchantID:   request.BankMerchantID,
		STAN:         request.STAN,
		PSPTimestamp: request.PSPTimestamp.UTC().Format(time.RFC3339),
	}, &message)
	if err != nil {
		return plugin.StatusResult{}, err
	}
	if statusCode != http.StatusOK {
		return plugin.StatusResult{}, fmt.Errorf("bank payment status: status %d", statusCode)
	}
	return ToStatusResult(message, request.Amount, request.Currency), nil
}

// ToStatusResult turns a bank status into an attempt result. A successful payment with a different amount
// or currency is reported as failed, so the PSP never confirms a payment it did not ask for.
func ToStatusResult(message StatusMessage, expectedAmount string, expectedCurrency string) plugin.StatusResult {
	switch message.Status {
	case StatusSuccess:
		if message.Amount != expectedAmount || message.Currency != expectedCurrency {
			return plugin.StatusResult{Status: plugin.AttemptFailed, FailureReason: "bank charged " + message.Amount + " " + message.Currency}
		}
		return plugin.StatusResult{Status: plugin.AttemptSuccess, ExternalReference: message.GlobalTransactionID}
	case StatusFailed:
		return plugin.StatusResult{Status: plugin.AttemptFailed, FailureReason: "declined by the bank"}
	case StatusExpired:
		return plugin.StatusResult{Status: plugin.AttemptExpired, FailureReason: "bank payment expired"}
	default:
		return plugin.StatusResult{Status: plugin.AttemptPending}
	}
}

func (p *Plugin) Refund(ctx context.Context, request plugin.RefundRequest) (plugin.RefundResult, error) {
	return plugin.RefundResult{}, errors.New("bank refunds are not implemented yet")
}

// post sends a signed JSON request and decodes a 2xx answer into result.
func (p *Plugin) post(ctx context.Context, path string, payload any, result any) (int, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return 0, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	timestamp := time.Now().UTC().Format(time.RFC3339)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-PSP-Timestamp", timestamp)
	request.Header.Set("X-PSP-Signature", sign(p.secret, timestamp, body))

	response, err := p.httpClient.Do(request)
	if err != nil {
		return 0, err
	}
	defer response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode > 299 {
		return response.StatusCode, nil
	}
	if err := json.NewDecoder(response.Body).Decode(result); err != nil {
		return response.StatusCode, err
	}
	return response.StatusCode, nil
}

// VerifySignature checks a bank notification: HMAC-SHA256 (hex) of timestamp + "." + body with the shared secret.
func VerifySignature(secret string, timestamp string, body []byte, signature string, now time.Time) error {
	signedAt, err := time.Parse(time.RFC3339, timestamp)
	if err != nil {
		return ErrInvalidSignature
	}
	age := now.Sub(signedAt)
	if age > maxMessageAge || age < -maxMessageAge {
		return ErrInvalidSignature
	}
	received, err := hex.DecodeString(signature)
	if err != nil {
		return ErrInvalidSignature
	}
	expected, _ := hex.DecodeString(sign(secret, timestamp, body))
	if !hmac.Equal(received, expected) {
		return ErrInvalidSignature
	}
	return nil
}

func sign(secret string, timestamp string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp + "."))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}
