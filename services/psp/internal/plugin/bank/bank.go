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

// Plugin sends card and QR payments to the acquirer bank. One instance is registered per method (CARD, QR),
// because the bank shows a card form or a QR code depending on the method.
type Plugin struct {
	methodCode string
	baseURL    string
	secret     string
	httpClient *http.Client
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

func New(methodCode string, baseURL string, secret string) *Plugin {
	return &Plugin{
		methodCode: methodCode,
		baseURL:    strings.TrimRight(baseURL, "/"),
		secret:     secret,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

func (p *Plugin) MethodCode() string {
	return p.methodCode
}

func (p *Plugin) RefundType() string {
	return plugin.RefundTypeReversal
}

// Init asks the bank for a payment URL. The bank returns the same payment for a repeated STAN, so a retry is safe.
func (p *Plugin) Init(ctx context.Context, request plugin.InitRequest) (plugin.InitResult, error) {
	if request.BankMerchantID == "" {
		return plugin.InitResult{}, plugin.ErrBankMerchantIDMissing
	}

	body, err := json.Marshal(createPaymentRequest{
		MerchantID:   request.BankMerchantID,
		Amount:       request.Amount,
		Currency:     request.Currency,
		STAN:         request.STAN,
		PSPTimestamp: request.PSPTimestamp.UTC().Format(time.RFC3339),
		Method:       p.methodCode,
		ReturnURL:    request.ReturnURL,
	})
	if err != nil {
		return plugin.InitResult{}, err
	}

	httpRequest, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/api/payments", bytes.NewReader(body))
	if err != nil {
		return plugin.InitResult{}, err
	}
	timestamp := time.Now().UTC().Format(time.RFC3339)
	httpRequest.Header.Set("Content-Type", "application/json")
	httpRequest.Header.Set("X-PSP-Timestamp", timestamp)
	httpRequest.Header.Set("X-PSP-Signature", sign(p.secret, timestamp, body))

	response, err := p.httpClient.Do(httpRequest)
	if err != nil {
		return plugin.InitResult{}, err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK && response.StatusCode != http.StatusCreated {
		var errorBody struct {
			Error string `json:"error"`
		}
		json.NewDecoder(response.Body).Decode(&errorBody)
		return plugin.InitResult{}, fmt.Errorf("bank returned %d: %s", response.StatusCode, errorBody.Error)
	}

	var created createPaymentResponse
	if err := json.NewDecoder(response.Body).Decode(&created); err != nil {
		return plugin.InitResult{}, err
	}
	return plugin.InitResult{ExternalID: created.PaymentID, RedirectURL: created.PaymentURL}, nil
}

// CheckStatus is not connected to the bank yet, so the attempt stays pending until the poller expires it.
func (p *Plugin) CheckStatus(ctx context.Context, request plugin.StatusRequest) (plugin.StatusResult, error) {
	return plugin.StatusResult{Status: plugin.AttemptPending}, nil
}

func (p *Plugin) Refund(ctx context.Context, request plugin.RefundRequest) (plugin.RefundResult, error) {
	return plugin.RefundResult{}, errors.New("bank refunds are not implemented yet")
}

// sign returns the HMAC-SHA256 (hex) of timestamp + "." + body, the format the bank verifies.
func sign(secret string, timestamp string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp + "."))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}
