package api

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"gorm.io/gorm"

	"parking/internal/models"
	"parking/internal/psp"
)

type PaymentHandler struct {
	DB  *gorm.DB
	PSP *psp.Client
}

type startPaymentResponse struct {
	PaymentURL string `json:"paymentUrl"`
}

// Start creates the PSP transaction for an order awaiting payment and returns the PSP page the user is sent to.
// Calling it again for the same order returns the same PSP transaction.
func (h PaymentHandler) Start(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	orderID, ok := parseID(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "order not found")
		return
	}

	var order models.ParkingOrder
	err := h.DB.Where("id = ? AND owner_user_id = ?", orderID, user.ID).First(&order).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		writeError(w, http.StatusNotFound, "order not found")
		return
	}
	if err != nil {
		log.Printf("load order %d: %v", orderID, err)
		writeError(w, http.StatusInternalServerError, "could not start payment")
		return
	}
	if order.Status != models.OrderStatusAwaitingPayment {
		writeError(w, http.StatusConflict, "order is not awaiting payment")
		return
	}

	var attempt models.PaymentAttempt
	if err := h.DB.Where("parking_order_id = ?", order.ID).Order("id DESC").First(&attempt).Error; err != nil {
		log.Printf("load payment attempt for order %d: %v", order.ID, err)
		writeError(w, http.StatusInternalServerError, "could not start payment")
		return
	}

	transaction, err := h.PSP.CreateTransaction(r.Context(), psp.CreateTransactionRequest{
		MerchantOrderID:   attempt.MerchantOrderID,
		Amount:            formatAmount(attempt.AmountMinor),
		Currency:          attempt.Currency,
		MerchantTimestamp: attempt.CreatedAt.UTC().Format(time.RFC3339),
	})
	if err != nil {
		log.Printf("create PSP transaction for order %d: %v", order.ID, err)
		writeError(w, http.StatusBadGateway, "payment service is not available, try again later")
		return
	}
	if transaction.Status != "CREATED" && transaction.Status != "PENDING" {
		writeError(w, http.StatusConflict, "this payment can no longer be completed")
		return
	}

	err = h.DB.Model(&models.PaymentAttempt{}).
		Where("id = ? AND status = ?", attempt.ID, models.PaymentStatusInitialized).
		Updates(map[string]any{"psp_transaction_id": transaction.PspTransactionID, "status": models.PaymentStatusPending}).Error
	if err != nil {
		log.Printf("save PSP transaction for attempt %d: %v", attempt.ID, err)
		writeError(w, http.StatusInternalServerError, "could not start payment")
		return
	}

	writeJSON(w, http.StatusOK, startPaymentResponse{PaymentURL: transaction.RedirectURL})
}

// formatAmount turns minor units into the PSP decimal format (1250 -> "12.50").
func formatAmount(amountMinor int64) string {
	return fmt.Sprintf("%d.%02d", amountMinor/100, amountMinor%100)
}
