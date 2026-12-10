package api

import (
	"encoding/json"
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

// The bank writes its payment id into RO with model 00, see PaymentPageHandler.
var bankReferencePattern = regexp.MustCompile(`^00(\d{20})$`)

// QRPaymentHandler serves the mobile app of a logged-in customer.
type QRPaymentHandler struct {
	DB *gorm.DB
}

type validateQRRequest struct {
	QRCode string `json:"qrCode"`
}

type validateQRResponse struct {
	PaymentID        string    `json:"paymentId"`
	RecipientName    string    `json:"recipientName"`
	RecipientAccount string    `json:"recipientAccount"`
	AmountRSD        string    `json:"amountRsd"`
	PaymentCode      string    `json:"paymentCode"`
	Purpose          string    `json:"purpose"`
	Reference        string    `json:"reference"`
	ExpiresAt        time.Time `json:"expiresAt"`
}

// Validate checks a scanned QR code: first the IPS NBS format, then that it matches an open payment of this bank
// exactly (account, amount), so a changed code cannot be paid. The answer fills the payment form in the app.
func (h QRPaymentHandler) Validate(w http.ResponseWriter, r *http.Request) {
	var request validateQRRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	code, err := ipsqr.Validate(request.QRCode)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "invalid IPS QR code: "+err.Error())
		return
	}

	payment, message := h.findOpenPayment(code)
	if message != "" {
		writeError(w, http.StatusUnprocessableEntity, message)
		return
	}

	writeJSON(w, http.StatusOK, validateQRResponse{
		PaymentID:        payment.PaymentID,
		RecipientName:    code.RecipientName,
		RecipientAccount: code.AccountNumber,
		AmountRSD:        formatAmount(code.AmountRSDMinor),
		PaymentCode:      code.PaymentCode,
		Purpose:          code.Purpose,
		Reference:        code.Reference,
		ExpiresAt:        payment.ExpiresAt,
	})
}

// findOpenPayment returns the payment the code belongs to. The second value is a message for the customer,
// empty if the payment can be paid.
func (h QRPaymentHandler) findOpenPayment(code ipsqr.Payment) (models.Payment, string) {
	match := bankReferencePattern.FindStringSubmatch(code.Reference)
	if match == nil {
		return models.Payment{}, "this QR code is not a payment of this bank"
	}

	if err := pspnotify.ExpireOverdue(h.DB); err != nil {
		log.Printf("expire overdue payments: %v", err)
		return models.Payment{}, "could not check the payment, try again"
	}

	var payment models.Payment
	err := h.DB.Preload("Merchant.Account").Where("payment_id = ?", match[1]).First(&payment).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.Payment{}, "payment not found"
	}
	if err != nil {
		log.Printf("load payment %s: %v", match[1], err)
		return models.Payment{}, "could not check the payment, try again"
	}

	if payment.Method != models.PaymentMethodQR {
		return models.Payment{}, "this payment cannot be paid with a QR code"
	}
	if payment.Status != models.PaymentCreated {
		return models.Payment{}, "this payment is already finished"
	}
	if code.AccountNumber != payment.Merchant.Account.Number || code.AmountRSDMinor != payment.AmountRSDMinor {
		log.Printf("QR code for payment %s does not match the payment data", payment.PaymentID)
		return models.Payment{}, "the QR code does not match the payment"
	}
	return payment, ""
}
