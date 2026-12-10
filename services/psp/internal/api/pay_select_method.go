package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"psp/internal/models"
	"psp/internal/plugin"
	"psp/internal/transition"
)

type SelectMethodHandler struct {
	DB        *gorm.DB
	Registry  *plugin.Registry
	PublicURL string
}

type selectMethodRequest struct {
	MethodCode string `json:"methodCode"`
}

type selectMethodResponse struct {
	RedirectURL string `json:"redirectUrl"`
}

// SelectMethod starts a payment attempt with the chosen method and returns where to send the customer.
// A repeated call (double click) returns the redirect of the attempt that is already running.
func (h SelectMethodHandler) SelectMethod(w http.ResponseWriter, r *http.Request) {
	transactionID := r.PathValue("id")
	if !transactionIDPattern.MatchString(transactionID) {
		writeError(w, http.StatusNotFound, "transaction not found")
		return
	}

	var request selectMethodRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil || request.MethodCode == "" {
		writeError(w, http.StatusBadRequest, "methodCode is required")
		return
	}

	var transaction models.PspTransaction
	err := h.DB.First(&transaction, "id = ?", transactionID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		writeError(w, http.StatusNotFound, "transaction not found")
		return
	}
	if err != nil {
		log.Printf("load transaction %s: %v", transactionID, err)
		writeError(w, http.StatusInternalServerError, "could not load transaction")
		return
	}

	isOpen := transaction.Status == models.TransactionCreated || transaction.Status == models.TransactionPending
	if !isOpen || time.Now().After(transaction.ExpiresAt) {
		writeError(w, http.StatusConflict, "this transaction can no longer be paid")
		return
	}

	var method models.PaymentMethod
	err = h.DB.Model(&models.PaymentMethod{}).
		Joins("JOIN client_payment_methods ON client_payment_methods.payment_method_id = payment_methods.id").
		Where("payment_methods.code = ? AND payment_methods.active = ? AND client_payment_methods.client_id = ? AND client_payment_methods.active = ?",
			request.MethodCode, true, transaction.ClientID, true).
		First(&method).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		writeError(w, http.StatusBadRequest, "payment method is not available")
		return
	}
	if err != nil {
		log.Printf("load payment method %s: %v", request.MethodCode, err)
		writeError(w, http.StatusInternalServerError, "could not load payment method")
		return
	}

	paymentPlugin, err := h.Registry.Get(method.Code)
	if err != nil {
		writeError(w, http.StatusNotImplemented, "payment method is not supported yet")
		return
	}

	running, found, err := h.findActiveAttempt(transaction.ID)
	if err != nil {
		log.Printf("find active attempt for %s: %v", transaction.ID, err)
		writeError(w, http.StatusInternalServerError, "could not start payment")
		return
	}
	if found {
		respondWithRunningAttempt(w, running, method)
		return
	}

	var attemptCount int64
	if err := h.DB.Model(&models.PaymentAttempt{}).Where("transaction_id = ?", transaction.ID).Count(&attemptCount).Error; err != nil {
		log.Printf("count attempts for %s: %v", transaction.ID, err)
		writeError(w, http.StatusInternalServerError, "could not start payment")
		return
	}

	stan, err := nextSTAN(h.DB)
	if err != nil {
		log.Printf("generate stan for %s: %v", transaction.ID, err)
		writeError(w, http.StatusInternalServerError, "could not start payment")
		return
	}

	attempt := models.PaymentAttempt{
		TransactionID:   transaction.ID,
		AttemptNo:       int(attemptCount) + 1,
		PaymentMethodID: method.ID,
		Status:          plugin.AttemptInitiated,
		STAN:            stan,
		ExpiresAt:       transaction.ExpiresAt,
	}
	result := h.DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&attempt)
	if result.Error != nil {
		log.Printf("create attempt for %s: %v", transaction.ID, result.Error)
		writeError(w, http.StatusInternalServerError, "could not start payment")
		return
	}
	if result.RowsAffected == 0 {
		// A parallel request created the attempt first.
		running, found, err := h.findActiveAttempt(transaction.ID)
		if err != nil || !found {
			log.Printf("find active attempt after conflict for %s: %v", transaction.ID, err)
			writeError(w, http.StatusInternalServerError, "could not start payment")
			return
		}
		respondWithRunningAttempt(w, running, method)
		return
	}

	var client models.Client
	if err := h.DB.First(&client, transaction.ClientID).Error; err != nil {
		h.markAttemptFailed(attempt.ID, "could not load client")
		log.Printf("load client %d: %v", transaction.ClientID, err)
		writeError(w, http.StatusInternalServerError, "could not start payment")
		return
	}

	initResult, err := paymentPlugin.Init(r.Context(), plugin.InitRequest{
		AttemptID:       attempt.ID,
		TransactionID:   transaction.ID,
		MerchantOrderID: transaction.MerchantOrderID,
		Amount:          transaction.Amount.StringFixed(2),
		Currency:        transaction.Currency,
		ReturnURL:       h.PublicURL + "/api/pay/attempts/" + attempt.ID + "/return",
		CancelURL:       h.PublicURL + "/api/pay/attempts/" + attempt.ID + "/cancel",
		BankMerchantID:  client.BankMerchantID,
		STAN:            attempt.STAN,
		PSPTimestamp:    attempt.CreatedAt,
	})
	if err != nil {
		h.markAttemptFailed(attempt.ID, err.Error())
		if errors.Is(err, plugin.ErrBankMerchantIDMissing) {
			log.Printf("client %d has no bank merchant id, %s is not available", client.ID, method.Code)
			writeError(w, http.StatusUnprocessableEntity, "this merchant is not set up for bank payments")
			return
		}
		if errors.Is(err, plugin.ErrUnsupportedCurrency) {
			writeError(w, http.StatusUnprocessableEntity, "this payment method does not support the currency "+transaction.Currency)
			return
		}
		log.Printf("init %s attempt %s: %v", method.Code, attempt.ID, err)
		writeError(w, http.StatusBadGateway, "payment provider is not available, try again later")
		return
	}

	err = h.DB.Model(&models.PaymentAttempt{}).Where("id = ?", attempt.ID).Updates(map[string]any{
		"status":       plugin.AttemptPending,
		"external_id":  initResult.ExternalID,
		"redirect_url": initResult.RedirectURL,
	}).Error
	if err != nil {
		log.Printf("save attempt %s: %v", attempt.ID, err)
		writeError(w, http.StatusInternalServerError, "could not start payment")
		return
	}

	if transaction.Status == models.TransactionCreated {
		err := transition.Apply(h.DB, transaction.ID, models.TransactionPending, "select-method")
		if err != nil && !errors.Is(err, transition.ErrConcurrentUpdate) {
			log.Printf("move transaction %s to pending: %v", transaction.ID, err)
			writeError(w, http.StatusInternalServerError, "could not start payment")
			return
		}
	}

	log.Printf("attempt %s (%s) started for transaction %s", attempt.ID, method.Code, transaction.ID)
	writeJSON(w, http.StatusOK, selectMethodResponse{RedirectURL: initResult.RedirectURL})
}

func (h SelectMethodHandler) findActiveAttempt(transactionID string) (models.PaymentAttempt, bool, error) {
	var attempt models.PaymentAttempt
	err := h.DB.Where("transaction_id = ? AND status IN ?", transactionID,
		[]string{plugin.AttemptInitiated, plugin.AttemptPending}).First(&attempt).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return attempt, false, nil
	}
	return attempt, err == nil, err
}

func (h SelectMethodHandler) markAttemptFailed(attemptID string, reason string) {
	err := h.DB.Model(&models.PaymentAttempt{}).Where("id = ?", attemptID).Updates(map[string]any{
		"status":         plugin.AttemptFailed,
		"failure_reason": reason,
		"finished_at":    time.Now().UTC(),
	}).Error
	if err != nil {
		log.Printf("mark attempt %s failed: %v", attemptID, err)
	}
}

func respondWithRunningAttempt(w http.ResponseWriter, attempt models.PaymentAttempt, method models.PaymentMethod) {
	if attempt.PaymentMethodID != method.ID {
		writeError(w, http.StatusConflict, "another payment method is already in progress for this transaction")
		return
	}
	if attempt.Status == plugin.AttemptInitiated {
		writeError(w, http.StatusConflict, "payment is being prepared, try again in a moment")
		return
	}
	writeJSON(w, http.StatusOK, selectMethodResponse{RedirectURL: attempt.RedirectURL})
}

// nextSTAN returns the next System Trace Audit Number as 6 digits (for example "000042").
func nextSTAN(db *gorm.DB) (string, error) {
	var value int64
	if err := db.Raw("SELECT nextval('stan_sequence')").Scan(&value).Error; err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", value), nil
}
