package api

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"regexp"
	"time"

	"gorm.io/gorm"

	"bank/internal/auth"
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

type qrCodeRequest struct {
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
	var request qrCodeRequest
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

type payQRResponse struct {
	PaymentID           string    `json:"paymentId"`
	AmountRSD           string    `json:"amountRsd"`
	GlobalTransactionID string    `json:"globalTransactionId"`
	PaidAt              time.Time `json:"paidAt"`
}

var errPaymentNotOpen = errors.New("payment is not open")
var errInsufficientFunds = errors.New("insufficient funds")

// Pay checks the scanned code again and pays it from the logged-in customer's account. The notifier
// then sends the SUCCESS status to the PSP. A failed attempt (for example not enough money) leaves the
// payment open, so it can be paid again before it expires.
func (h QRPaymentHandler) Pay(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())

	var request qrCodeRequest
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

	var payerAccount models.Account
	err = h.DB.Where("owner_username = ? AND currency = ?", user.Username, "RSD").First(&payerAccount).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		writeError(w, http.StatusUnprocessableEntity, "you have no RSD account in this bank")
		return
	}
	if err != nil {
		log.Printf("load account of %s: %v", user.Username, err)
		writeError(w, http.StatusInternalServerError, "could not pay, try again")
		return
	}

	paidAt := time.Now().UTC()
	globalTransactionID := rand.Text()
	err = h.DB.Transaction(func(tx *gorm.DB) error {
		// The conditions make the update the lock: only one request can move the payment out of CREATED.
		result := tx.Model(&models.Payment{}).
			Where("id = ? AND status = ? AND expires_at > ?", payment.ID, models.PaymentCreated, paidAt).
			Updates(map[string]any{
				"status":                models.PaymentSuccess,
				"payer_account_id":      payerAccount.ID,
				"global_transaction_id": globalTransactionID,
				"acquirer_timestamp":    paidAt,
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return errPaymentNotOpen
		}

		result = tx.Model(&models.Account{}).
			Where("id = ? AND balance_minor >= ?", payerAccount.ID, payment.AmountRSDMinor).
			Update("balance_minor", gorm.Expr("balance_minor - ?", payment.AmountRSDMinor))
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return errInsufficientFunds
		}

		return tx.Model(&models.Account{}).
			Where("id = ?", payment.Merchant.AccountID).
			Update("balance_minor", gorm.Expr("balance_minor + ?", payment.AmountRSDMinor)).Error
	})
	if errors.Is(err, errPaymentNotOpen) {
		writeError(w, http.StatusConflict, "this payment is already finished")
		return
	}
	if errors.Is(err, errInsufficientFunds) {
		log.Printf("QR payment %s: %s has insufficient funds", payment.PaymentID, user.Username)
		writeError(w, http.StatusUnprocessableEntity, "insufficient funds")
		return
	}
	if err != nil {
		log.Printf("pay QR payment %s: %v", payment.PaymentID, err)
		writeError(w, http.StatusInternalServerError, "could not pay, try again")
		return
	}

	log.Printf("QR payment %s paid by %s from account %s, global transaction %s",
		payment.PaymentID, user.Username, payerAccount.Number, globalTransactionID)
	writeJSON(w, http.StatusOK, payQRResponse{
		PaymentID:           payment.PaymentID,
		AmountRSD:           formatAmount(payment.AmountRSDMinor),
		GlobalTransactionID: globalTransactionID,
		PaidAt:              paidAt,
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
