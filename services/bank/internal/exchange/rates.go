package exchange

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"
)

// Rates reads today's NBS exchange list through kurs.resenje.org. The spec allows any real-time rate API
// when the simulated bank has none of its own.
type Rates struct {
	BaseURL    string
	HTTPClient *http.Client
}

func NewRates(baseURL string) *Rates {
	return &Rates{BaseURL: strings.TrimRight(baseURL, "/"), HTTPClient: &http.Client{Timeout: 5 * time.Second}}
}

type rateResponse struct {
	Code         string  `json:"code"`
	Parity       float64 `json:"parity"`
	ExchangeSell float64 `json:"exchange_sell"`
}

// ToRSD converts an amount to RSD. The bank sells the foreign currency to the customer, so the selling rate is used.
// It returns the RSD amount in minor units and the rate for one unit of the currency.
func (r *Rates) ToRSD(ctx context.Context, amountMinor int64, currency string) (int64, float64, error) {
	if currency == "RSD" {
		return amountMinor, 1, nil
	}

	url := r.BaseURL + "/api/v1/currencies/" + strings.ToLower(currency) + "/rates/today"
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, 0, err
	}
	response, err := r.HTTPClient.Do(request)
	if err != nil {
		return 0, 0, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return 0, 0, fmt.Errorf("exchange rate for %s: status %d", currency, response.StatusCode)
	}

	var rate rateResponse
	if err := json.NewDecoder(response.Body).Decode(&rate); err != nil {
		return 0, 0, err
	}
	if rate.Parity <= 0 || rate.ExchangeSell <= 0 {
		return 0, 0, fmt.Errorf("exchange rate for %s is missing", currency)
	}

	// Parity is the number of units the rate is for (for example 100 JPY).
	ratePerUnit := rate.ExchangeSell / rate.Parity
	return int64(math.Round(float64(amountMinor) * ratePerUnit)), ratePerUnit, nil
}
