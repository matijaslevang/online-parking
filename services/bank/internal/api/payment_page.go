package api

import (
	"errors"
	"log"
	"net/http"
	"regexp"
	"time"

	"gorm.io/gorm"

	"bank/internal/ipsqr"
	"bank/internal/models"
	"bank/internal/pspnotify"
)

var paymentIDPattern = regexp.MustCompile(`^\d{20}$`)

// PaymentPageHandler serves the public bank payment page. The customer has no bank login on this page,
// so the random 20-digit payment id is the secret.
type PaymentPageHandler struct {
	DB *gorm.DB
}

type qrCodeData struct {
	Payload      string  `json:"payload"`
	AmountRSD    string  `json:"amountRsd"`
	ExchangeRate float64 `json:"exchangeRate"`
}

type paymentPageResponse struct {
	MerchantName string      `json:"merchantName"`
	Amount       string      `json:"amount"`
	Currency     string      `json:"currency"`
	Method       string      `json:"method"`
	Status       string      `json:"status"`
	ExpiresAt    time.Time   `json:"expiresAt"`
	ReturnURL    string      `json:"returnUrl"`
	QRCode       *qrCodeData `json:"qrCode,omitempty"`
}

// Get returns what the payment page needs. For a QR payment it includes the IPS QR text.
func (h PaymentPageHandler) Get(w http.ResponseWriter, r *http.Request) {
	paymentID := r.PathValue("paymentId")
	if !paymentIDPattern.MatchString(paymentID) {
		writeError(w, http.StatusNotFound, "payment not found")
		return
	}

	if err := pspnotify.ExpireOverdue(h.DB); err != nil {
		log.Printf("expire overdue payments: %v", err)
		writeError(w, http.StatusInternalServerError, "could not load payment")
		return
	}

	var payment models.Payment
	err := h.DB.Preload("Merchant.Account").Where("payment_id = ?", paymentID).First(&payment).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		writeError(w, http.StatusNotFound, "payment not found")
		return
	}
	if err != nil {
		log.Printf("load payment %s: %v", paymentID, err)
		writeError(w, http.StatusInternalServerError, "could not load payment")
		return
	}

	response := paymentPageResponse{
		MerchantName: payment.Merchant.Name,
		Amount:       formatAmount(payment.AmountMinor),
		Currency:     payment.Currency,
		Method:       payment.Method,
		Status:       payment.Status,
		ExpiresAt:    payment.ExpiresAt,
		ReturnURL:    payment.ReturnURL,
	}
	if payment.Method == models.PaymentMethodQR && payment.Status == models.PaymentCreated {
		response.QRCode = &qrCodeData{
			Payload: ipsqr.Generate(ipsqr.Payment{
				AccountNumber:  payment.Merchant.Account.Number,
				RecipientName:  payment.Merchant.Name,
				AmountRSDMinor: payment.AmountRSDMinor,
				PaymentCode:    ipsqr.PaymentCodePurchase,
				Purpose:        "Online placanje",
				Reference:      "00" + payment.PaymentID,
			}),
			AmountRSD:    formatAmount(payment.AmountRSDMinor),
			ExchangeRate: payment.ExchangeRate,
		}
	}
	writeJSON(w, http.StatusOK, response)
}
