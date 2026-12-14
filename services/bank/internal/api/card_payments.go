package api

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"gorm.io/gorm"

	"bank/internal/card"
	"bank/internal/exchange"
	"bank/internal/models"
	"bank/internal/pspnotify"
)

// CardPaymentHandler serves the card form on the public payment page. Like the page itself, it has no
// bank login: the random payment id is the secret, and the card data proves the customer may pay.
type CardPaymentHandler struct {
	DB          *gorm.DB
	CardDataKey string
	Rates       *exchange.Rates
}

// The amount is deliberately not in the request, so the customer cannot change it.
type cardPaymentRequest struct {
	PAN            string `json:"pan"`
	ExpiryDate     string `json:"expiryDate"`
	SecurityCode   string `json:"securityCode"`
	CardHolderName string `json:"cardHolderName"`
}

type cardPaymentResponse struct {
	Status    string `json:"status"`
	ReturnURL string `json:"returnUrl"`
}

type cardFieldErrorsResponse struct {
	Error  string            `json:"error"`
	Fields map[string]string `json:"fields"`
}

// Pay makes the only payment attempt of a card payment (spec: one attempt per form). Format errors do not
// use the attempt up. After the card check the payment is final either way: SUCCESS, or FAILED when the card
// data is wrong or the account has not enough money. The notifier then sends the status to the PSP.
func (h CardPaymentHandler) Pay(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

	paymentID := r.PathValue("paymentId")
	if !paymentIDPattern.MatchString(paymentID) {
		writeError(w, http.StatusNotFound, "payment not found")
		return
	}

	var request cardPaymentRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	details, fieldErrors := card.Validate(card.Form{
		PAN:            request.PAN,
		ExpiryDate:     request.ExpiryDate,
		SecurityCode:   request.SecurityCode,
		CardHolderName: request.CardHolderName,
	}, time.Now())
	if len(fieldErrors) > 0 {
		writeJSON(w, http.StatusBadRequest, cardFieldErrorsResponse{Error: "invalid card data", Fields: fieldErrors})
		return
	}

	if err := pspnotify.ExpireOverdue(h.DB); err != nil {
		log.Printf("expire overdue payments: %v", err)
		writeError(w, http.StatusInternalServerError, "could not process the payment, try again")
		return
	}

	var payment models.Payment
	err := h.DB.Preload("Merchant").Where("payment_id = ?", paymentID).First(&payment).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		writeError(w, http.StatusNotFound, "payment not found")
		return
	}
	if err != nil {
		log.Printf("load payment %s: %v", paymentID, err)
		writeError(w, http.StatusInternalServerError, "could not process the payment, try again")
		return
	}
	if payment.Method != models.PaymentMethodCard {
		writeError(w, http.StatusConflict, "this payment cannot be paid with a card")
		return
	}
	if payment.Status != models.PaymentCreated {
		writeError(w, http.StatusConflict, "this payment is already finished")
		return
	}

	// Customer accounts are in RSD, so a payment in another currency is charged in RSD at the bank's rate.
	amountRSDMinor, rate, err := h.Rates.ToRSD(r.Context(), payment.AmountMinor, payment.Currency)
	if err != nil {
		log.Printf("convert %d %s to RSD: %v", payment.AmountMinor, payment.Currency, err)
		writeError(w, http.StatusBadGateway, "exchange rate is not available, try again later")
		return
	}

	payerCard, declineReason, err := h.checkCard(details)
	if err != nil {
		log.Printf("check card for payment %s: %v", paymentID, err)
		writeError(w, http.StatusInternalServerError, "could not process the payment, try again")
		return
	}

	now := time.Now().UTC()
	err = h.DB.Transaction(func(tx *gorm.DB) error {
		// The conditions make the update the lock: a second submit of the same form waits here
		// and then finds the payment finished, so the card is charged at most once.
		result := tx.Model(&models.Payment{}).
			Where("id = ? AND status = ? AND expires_at > ?", payment.ID, models.PaymentCreated, now).
			Update("updated_at", now)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return errPaymentNotOpen
		}

		if declineReason == "" {
			result = tx.Model(&models.Account{}).
				Where("id = ? AND balance_minor >= ?", payerCard.AccountID, amountRSDMinor).
				Update("balance_minor", gorm.Expr("balance_minor - ?", amountRSDMinor))
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				declineReason = "insufficient funds"
			}
		}

		updates := map[string]any{"acquirer_timestamp": now}
		if payerCard.ID != 0 {
			updates["payer_account_id"] = payerCard.AccountID
		}
		if declineReason != "" {
			updates["status"] = models.PaymentFailed
			updates["failure_reason"] = declineReason
			return tx.Model(&models.Payment{}).Where("id = ?", payment.ID).Updates(updates).Error
		}

		err := tx.Model(&models.Account{}).
			Where("id = ?", payment.Merchant.AccountID).
			Update("balance_minor", gorm.Expr("balance_minor + ?", amountRSDMinor)).Error
		if err != nil {
			return err
		}
		updates["status"] = models.PaymentSuccess
		updates["global_transaction_id"] = rand.Text()
		updates["amount_rsd_minor"] = amountRSDMinor
		updates["exchange_rate"] = rate
		return tx.Model(&models.Payment{}).Where("id = ?", payment.ID).Updates(updates).Error
	})
	if errors.Is(err, errPaymentNotOpen) {
		writeError(w, http.StatusConflict, "this payment is already finished")
		return
	}
	if err != nil {
		log.Printf("pay card payment %s: %v", paymentID, err)
		writeError(w, http.StatusInternalServerError, "could not process the payment, try again")
		return
	}

	// Only the masked PAN is logged (PCI DSS 3.4.1). The customer sees only that the payment was declined.
	maskedPAN := card.Mask(card.BIN(details.PAN), card.LastFour(details.PAN))
	if declineReason != "" {
		log.Printf("card payment %s declined, card %s: %s", paymentID, maskedPAN, declineReason)
		writeJSON(w, http.StatusOK, cardPaymentResponse{Status: models.PaymentFailed, ReturnURL: payment.ReturnURL})
		return
	}
	log.Printf("card payment %s paid with card %s, %s RSD", paymentID, maskedPAN, formatAmount(amountRSDMinor))
	writeJSON(w, http.StatusOK, cardPaymentResponse{Status: models.PaymentSuccess, ReturnURL: payment.ReturnURL})
}

// checkCard finds the card and compares the entered data with it. The second value is the decline reason,
// empty if the card may be charged.
func (h CardPaymentHandler) checkCard(details card.Details) (models.Card, string, error) {
	var storedCard models.Card
	err := h.DB.Preload("Account").Where("pan_hash = ?", card.HashPAN(h.CardDataKey, details.PAN)).First(&storedCard).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.Card{}, "unknown card", nil
	}
	if err != nil {
		return models.Card{}, "", err
	}

	if storedCard.ExpiryMonth != details.ExpiryMonth || storedCard.ExpiryYear != details.ExpiryYear {
		return storedCard, "wrong expiry date", nil
	}
	if !card.SecurityCodeMatches(h.CardDataKey, details.PAN, details.ExpiryMonth, details.ExpiryYear, details.SecurityCode) {
		return storedCard, "wrong security code", nil
	}
	if storedCard.HolderName != details.CardHolderName {
		return storedCard, "wrong card holder name", nil
	}
	if storedCard.Account.Currency != "RSD" {
		return storedCard, "account currency is not supported", nil
	}
	return storedCard, "", nil
}
