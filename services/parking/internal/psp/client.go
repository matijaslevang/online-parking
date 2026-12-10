package psp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

var ErrNotConfigured = errors.New("PSP merchant id and api key are not configured")

// Client calls the PSP merchant API. MerchantID and APIKey are issued in the PSP client portal.
type Client struct {
	BaseURL    string
	MerchantID string
	APIKey     string
	HTTPClient *http.Client
}

func NewClient(baseURL string, merchantID string, apiKey string) *Client {
	return &Client{
		BaseURL:    baseURL,
		MerchantID: merchantID,
		APIKey:     apiKey,
		HTTPClient: &http.Client{Timeout: 10 * time.Second},
	}
}

type CreateTransactionRequest struct {
	MerchantOrderID   string `json:"merchantOrderId"`
	Amount            string `json:"amount"`
	Currency          string `json:"currency"`
	MerchantTimestamp string `json:"merchantTimestamp"`
}

type Transaction struct {
	PspTransactionID string `json:"pspTransactionId"`
	MerchantOrderID  string `json:"merchantOrderId"`
	Status           string `json:"status"`
	RedirectURL      string `json:"redirectUrl"`
}

// CreateTransaction is safe to repeat: the PSP returns the existing transaction for the same merchantOrderId.
func (c *Client) CreateTransaction(ctx context.Context, request CreateTransactionRequest) (Transaction, error) {
	if c.MerchantID == "" || c.APIKey == "" {
		return Transaction{}, ErrNotConfigured
	}

	body, err := json.Marshal(request)
	if err != nil {
		return Transaction{}, err
	}
	httpRequest, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/api/transactions", bytes.NewReader(body))
	if err != nil {
		return Transaction{}, err
	}
	httpRequest.Header.Set("Content-Type", "application/json")
	httpRequest.Header.Set("X-Merchant-Id", c.MerchantID)
	httpRequest.Header.Set("X-Api-Key", c.APIKey)

	response, err := c.HTTPClient.Do(httpRequest)
	if err != nil {
		return Transaction{}, err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK && response.StatusCode != http.StatusCreated {
		var errorBody struct {
			Error string `json:"error"`
		}
		json.NewDecoder(response.Body).Decode(&errorBody)
		return Transaction{}, fmt.Errorf("PSP returned %d: %s", response.StatusCode, errorBody.Error)
	}

	var transaction Transaction
	if err := json.NewDecoder(response.Body).Decode(&transaction); err != nil {
		return Transaction{}, err
	}
	return transaction, nil
}
