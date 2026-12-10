package api

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math/big"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"bank/internal/exchange"
	"bank/internal/models"
	"bank/internal/signature"
)

// A payment form is valid for a limited time (spec: the payment URL is time limited).
const paymentLifetime = 10 * time.Minute

var (
	amountPattern   = regexp.MustCompile(`^(\d{1,13})(?:\.(\d{1,2}))?$`)
	currencyPattern = regexp.MustCompile(`^[A-Z]{3}$`)
	stanPattern     = regexp.MustCompile(`^\d{6}$`)
)

// PaymentHandler serves the PSP. Every request must be signed with the secret shared with the PSP.
type PaymentHandler struct {
	DB        *gorm.DB
	PSPSecret string
	PublicURL string
	Rates     *exchange.Rates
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
	PaymentID  string    `json:"paymentId"`
	PaymentURL string    `json:"paymentUrl"`
	ExpiresAt  time.Time `json:"expiresAt"`
}

// Create returns the payment URL for a PSP request. A repeated request (same merchantId, stan and pspTimestamp)
// returns the existing payment, so the PSP can safely retry when it did not get the answer.
func (h PaymentHandler) Create(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	err = signature.Verify(h.PSPSecret, r.Header.Get("X-PSP-Timestamp"), body, r.Header.Get("X-PSP-Signature"), time.Now())
	if err != nil {
		log.Printf("payment request rejected: invalid PSP signature from %s", r.RemoteAddr)
		writeError(w, http.StatusUnauthorized, "invalid signature")
		return
	}

	var request createPaymentRequest
	if err := json.Unmarshal(body, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	payment, validationMessage := buildPayment(request)
	if validationMessage != "" {
		writeError(w, http.StatusBadRequest, validationMessage)
		return
	}

	var merchant models.Merchant
	err = h.DB.Where("merchant_id = ?", request.MerchantID).First(&merchant).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		writeError(w, http.StatusBadRequest, "unknown merchant")
		return
	}
	if err != nil {
		log.Printf("load merchant %s: %v", request.MerchantID, err)
		writeError(w, http.StatusInternalServerError, "could not create payment")
		return
	}

	// IPS QR supports only RSD, so the amount is converted once and the customer sees a fixed RSD amount.
	if payment.Method == models.PaymentMethodQR {
		amountRSDMinor, rate, err := h.Rates.ToRSD(r.Context(), payment.AmountMinor, payment.Currency)
		if err != nil {
			log.Printf("convert %d %s to RSD: %v", payment.AmountMinor, payment.Currency, err)
			writeError(w, http.StatusBadGateway, "exchange rate is not available, try again later")
			return
		}
		payment.AmountRSDMinor = amountRSDMinor
		payment.ExchangeRate = rate
	}

	paymentID, err := newPaymentID()
	if err != nil {
		log.Printf("generate payment id: %v", err)
		writeError(w, http.StatusInternalServerError, "could not create payment")
		return
	}
	payment.PaymentID = paymentID
	payment.MerchantID = merchant.ID
	payment.ExpiresAt = time.Now().UTC().Add(paymentLifetime)

	// The unique index on merchant + stan + pspTimestamp decides the winner when the same request arrives twice.
	result := h.DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&payment)
	if result.Error != nil {
		log.Printf("create payment for merchant %s, stan %s: %v", request.MerchantID, request.STAN, result.Error)
		writeError(w, http.StatusInternalServerError, "could not create payment")
		return
	}
	if result.RowsAffected == 1 {
		log.Printf("payment %s (%s) created for merchant %s, stan %s", payment.PaymentID, payment.Method, request.MerchantID, payment.STAN)
		writeJSON(w, http.StatusCreated, h.toResponse(payment))
		return
	}

	var existing models.Payment
	err = h.DB.Where("merchant_id = ? AND stan = ? AND psp_timestamp = ?", merchant.ID, payment.STAN, payment.PSPTimestamp).First(&existing).Error
	if err != nil {
		log.Printf("load existing payment for merchant %s, stan %s: %v", request.MerchantID, payment.STAN, err)
		writeError(w, http.StatusInternalServerError, "could not create payment")
		return
	}
	if existing.AmountMinor != payment.AmountMinor || existing.Currency != payment.Currency || existing.Method != payment.Method {
		writeError(w, http.StatusConflict, "stan already used with different payment data")
		return
	}
	writeJSON(w, http.StatusOK, h.toResponse(existing))
}

func (h PaymentHandler) toResponse(payment models.Payment) createPaymentResponse {
	return createPaymentResponse{
		PaymentID:  payment.PaymentID,
		PaymentURL: h.PublicURL + "/pay/" + payment.PaymentID,
		ExpiresAt:  payment.ExpiresAt,
	}
}

// buildPayment validates the request. The second value is a validation message, empty if the request is valid.
func buildPayment(request createPaymentRequest) (models.Payment, string) {
	amountMinor, validAmount := parseAmountMinor(request.Amount)
	if !validAmount {
		return models.Payment{}, "amount must be a positive decimal with at most 2 decimal places"
	}
	if !currencyPattern.MatchString(request.Currency) {
		return models.Payment{}, "currency must be a 3-letter ISO 4217 code"
	}
	if !stanPattern.MatchString(request.STAN) {
		return models.Payment{}, "stan must be 6 digits"
	}
	pspTimestamp, err := time.Parse(time.RFC3339, request.PSPTimestamp)
	if err != nil {
		return models.Payment{}, "pspTimestamp must be an RFC 3339 timestamp"
	}
	if request.Method != models.PaymentMethodCard && request.Method != models.PaymentMethodQR {
		return models.Payment{}, "method must be CARD or QR"
	}
	returnURL, err := url.ParseRequestURI(request.ReturnURL)
	if err != nil || (returnURL.Scheme != "http" && returnURL.Scheme != "https") || returnURL.Host == "" {
		return models.Payment{}, "returnUrl must be a valid http or https URL"
	}

	return models.Payment{
		STAN:         request.STAN,
		PSPTimestamp: pspTimestamp.UTC(),
		AmountMinor:  amountMinor,
		Currency:     request.Currency,
		Method:       request.Method,
		Status:       models.PaymentCreated,
		ReturnURL:    request.ReturnURL,
	}, ""
}

// parseAmountMinor turns "12.5" into 1250. Only positive amounts are valid.
func parseAmountMinor(amount string) (int64, bool) {
	match := amountPattern.FindStringSubmatch(amount)
	if match == nil {
		return 0, false
	}
	whole, _ := strconv.ParseInt(match[1], 10, 64)
	fraction := match[2]
	for len(fraction) < 2 {
		fraction += "0"
	}
	cents, _ := strconv.ParseInt(fraction, 10, 64)
	amountMinor := whole*100 + cents
	return amountMinor, amountMinor > 0
}

// newPaymentID returns 20 random digits. The id is in the payment URL, so it must not be guessable.
func newPaymentID() (string, error) {
	digits := make([]byte, 20)
	for index := range digits {
		digit, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return "", err
		}
		digits[index] = byte('0' + digit.Int64())
	}
	return string(digits), nil
}

// formatAmount turns minor units into a decimal string (1250 -> "12.50").
func formatAmount(amountMinor int64) string {
	return fmt.Sprintf("%d.%02d", amountMinor/100, amountMinor%100)
}
