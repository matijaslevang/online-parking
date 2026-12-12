package paypal

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"psp/internal/plugin"
)

func TestCheckCapture(t *testing.T) {
	completed := func(value string, currency string) capture {
		charged := capture{ID: "C1", Status: "COMPLETED"}
		charged.Amount.Value = value
		charged.Amount.CurrencyCode = currency
		return charged
	}

	cases := map[string]struct {
		charged  capture
		expected string
	}{
		"same amount":    {completed("10.00", "EUR"), plugin.AttemptSuccess},
		"same value":     {completed("10", "EUR"), plugin.AttemptSuccess},
		"other amount":   {completed("1.00", "EUR"), plugin.AttemptFailed},
		"other currency": {completed("10.00", "USD"), plugin.AttemptFailed},
		"declined":       {capture{ID: "C1", Status: "DECLINED"}, plugin.AttemptFailed},
		"not final":      {capture{ID: "C1", Status: "PENDING"}, plugin.AttemptPending},
	}
	for name, testCase := range cases {
		result := checkCapture(testCase.charged, "10.00", "EUR")
		if result.Status != testCase.expected {
			t.Errorf("%s: got %s, expected %s", name, result.Status, testCase.expected)
		}
	}
}

// newTestPlugin starts a fake PayPal. Every path except the token request goes to handler.
func newTestPlugin(t *testing.T, handler http.HandlerFunc) *Plugin {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/oauth2/token" {
			reply(w, http.StatusOK, `{"access_token":"T","expires_in":3600}`)
			return
		}
		handler(w, r)
	}))
	t.Cleanup(server.Close)
	return New("id", "secret", server.URL)
}

func reply(w http.ResponseWriter, statusCode int, body string) {
	w.WriteHeader(statusCode)
	_, _ = w.Write([]byte(body))
}

func TestFinalizeWrongAmountReturnsChargedMoney(t *testing.T) {
	paypal := newTestPlugin(t, func(w http.ResponseWriter, r *http.Request) {
		reply(w, http.StatusCreated, `{"id":"O1","status":"COMPLETED","purchase_units":[{"payments":{"captures":[
			{"id":"C1","status":"COMPLETED","amount":{"currency_code":"EUR","value":"1.00"}}]}}]}`)
	})

	result, err := paypal.Finalize(context.Background(), plugin.FinalizeRequest{
		AttemptID: "A1", ExternalID: "O1", Amount: "10.00", Currency: "EUR",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != plugin.AttemptFailed || result.ExternalReference != "C1" {
		t.Errorf("got %s %s, expected FAILED C1", result.Status, result.ExternalReference)
	}
	if result.ChargedAmount != "1.00" || result.ChargedCurrency != "EUR" {
		t.Errorf("charged %s %s, expected 1.00 EUR", result.ChargedAmount, result.ChargedCurrency)
	}
}

func TestRefund(t *testing.T) {
	cases := map[string]struct {
		statusCode int
		body       string
		expected   string
		expectErr  bool
	}{
		"completed":      {http.StatusCreated, `{"id":"R1","status":"COMPLETED"}`, plugin.RefundDone, false},
		"pending":        {http.StatusCreated, `{"id":"R1","status":"PENDING"}`, plugin.RefundPending, false},
		"failed":         {http.StatusCreated, `{"id":"R1","status":"FAILED"}`, plugin.RefundFailed, false},
		"fully refunded": {http.StatusUnprocessableEntity, `{"name":"UNPROCESSABLE_ENTITY","details":[{"issue":"CAPTURE_FULLY_REFUNDED"}]}`, plugin.RefundDone, false},
		"rejected":       {http.StatusUnprocessableEntity, `{"name":"UNPROCESSABLE_ENTITY","details":[{"issue":"REFUND_NOT_ALLOWED"}]}`, plugin.RefundFailed, false},
		"server error":   {http.StatusInternalServerError, `{}`, "", true},
	}
	for name, testCase := range cases {
		paypal := newTestPlugin(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("PayPal-Request-Id") != "RF1" {
				t.Errorf("%s: PayPal-Request-Id is %q, expected RF1", name, r.Header.Get("PayPal-Request-Id"))
			}
			reply(w, testCase.statusCode, testCase.body)
		})

		result, err := paypal.Refund(context.Background(), plugin.RefundRequest{
			RefundID: "RF1", ExternalReference: "C1", Amount: "10.00", Currency: "EUR",
		})
		if testCase.expectErr {
			if err == nil {
				t.Errorf("%s: expected an error", name)
			}
			continue
		}
		if err != nil || result.Status != testCase.expected {
			t.Errorf("%s: got %q, %v, expected %s", name, result.Status, err, testCase.expected)
		}
	}
}

func TestRefundReadsKnownProviderRefund(t *testing.T) {
	paypal := newTestPlugin(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v2/payments/refunds/R1" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		reply(w, http.StatusOK, `{"id":"R1","status":"COMPLETED"}`)
	})

	result, err := paypal.Refund(context.Background(), plugin.RefundRequest{RefundID: "RF1", ProviderRefundID: "R1"})
	if err != nil || result.Status != plugin.RefundDone {
		t.Errorf("got %q, %v, expected DONE", result.Status, err)
	}
}
