package api

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"parking/internal/models"
	"parking/internal/psp"
)

// PspCallbackHandler receives the final payment status from the PSP.
// The endpoint is public, so every callback must carry a valid PSP signature.
type PspCallbackHandler struct {
	DB             *gorm.DB
	CallbackSecret string
}

type pspCallback struct {
	PspTransactionID string `json:"pspTransactionId"`
	MerchantOrderID  string `json:"merchantOrderId"`
	Status           string `json:"status"`
	Amount           string `json:"amount"`
	Currency         string `json:"currency"`
	Timestamp        string `json:"timestamp"`
}

var errPaymentDataMismatch = errors.New("callback does not match the payment attempt")

// Receive applies the callback. Any 2xx answer stops PSP retries, so 2xx is returned only when the
// callback is applied or was already applied. Repeated callbacks change nothing.
func (h PspCallbackHandler) Receive(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	err = psp.VerifySignature(h.CallbackSecret, r.Header.Get("X-PSP-Timestamp"), body, r.Header.Get("X-PSP-Signature"), time.Now())
	if errors.Is(err, psp.ErrNotConfigured) {
		log.Printf("PSP callback rejected: PSP_CALLBACK_SECRET is not set")
		writeError(w, http.StatusServiceUnavailable, "callbacks are not configured")
		return
	}
	if err != nil {
		log.Printf("PSP callback rejected: invalid signature from %s", r.RemoteAddr)
		writeError(w, http.StatusUnauthorized, "invalid signature")
		return
	}

	var callback pspCallback
	if err := json.Unmarshal(body, &callback); err != nil || callback.MerchantOrderID == "" {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	err = h.DB.Transaction(func(tx *gorm.DB) error {
		return applyCallback(tx, callback)
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		log.Printf("PSP callback for unknown order %s", callback.MerchantOrderID)
		writeError(w, http.StatusNotFound, "payment not found")
		return
	}
	if errors.Is(err, errPaymentDataMismatch) {
		log.Printf("PSP callback for order %s does not match the payment attempt: %+v", callback.MerchantOrderID, callback)
		writeError(w, http.StatusBadRequest, "callback does not match the payment")
		return
	}
	if err != nil {
		log.Printf("apply PSP callback for order %s: %v", callback.MerchantOrderID, err)
		writeError(w, http.StatusInternalServerError, "could not apply callback")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func applyCallback(tx *gorm.DB, callback pspCallback) error {
	var attempt models.PaymentAttempt
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("merchant_order_id = ?", callback.MerchantOrderID).First(&attempt).Error
	if err != nil {
		return err
	}
	samePspTransaction := attempt.PSPTransactionID == "" || attempt.PSPTransactionID == callback.PspTransactionID
	if !samePspTransaction || callback.Amount != formatAmount(attempt.AmountMinor) || callback.Currency != attempt.Currency {
		return errPaymentDataMismatch
	}

	var order models.ParkingOrder
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&order, attempt.ParkingOrderID).Error; err != nil {
		return err
	}

	if err := writeCallbackAudit(tx, order, callback); err != nil {
		return err
	}

	switch callback.Status {
	case "SUCCESS":
		return applySuccess(tx, order, attempt)
	case "FAILED", "EXPIRED":
		return applyFailure(tx, order, attempt, callback.Status)
	case "REFUNDED":
		return applyRefund(tx, order, attempt)
	default:
		log.Printf("PSP callback for order %s has unknown status %s, ignored", callback.MerchantOrderID, callback.Status)
		return nil
	}
}

func applySuccess(tx *gorm.DB, order models.ParkingOrder, attempt models.PaymentAttempt) error {
	if order.Status == models.OrderStatusPaid {
		return nil
	}
	if order.Status != models.OrderStatusAwaitingPayment {
		// The money was taken but the order was already closed, so it must be refunded.
		log.Printf("order %d was paid in status %s, it needs reconciliation", order.ID, order.Status)
		return updateOrderAndAttempt(tx, order.ID, models.OrderStatusRequiresReconciliation, attempt.ID, models.PaymentStatusSucceeded)
	}

	if err := updateOrderAndAttempt(tx, order.ID, models.OrderStatusPaid, attempt.ID, models.PaymentStatusSucceeded); err != nil {
		return err
	}
	if order.OrderType == models.OrderTypeExtension {
		return extendSession(tx, order)
	}
	return startSession(tx, order)
}

func startSession(tx *gorm.DB, order models.ParkingOrder) error {
	var vehicle models.Vehicle
	if err := tx.First(&vehicle, order.VehicleID).Error; err != nil {
		return err
	}
	now := time.Now().UTC()
	session := models.ParkingSession{
		OwnerUserID:       order.OwnerUserID,
		VehicleID:         order.VehicleID,
		ParkingLocationID: order.ParkingLocationID,
		InitialOrderID:    order.ID,
		LicencePlate:      vehicle.LicencePlate,
		StartsAt:          now,
		ExpiresAt:         now.Add(time.Duration(order.DurationMinutes) * time.Minute),
		Status:            models.SessionStatusActive,
	}
	if err := tx.Create(&session).Error; err != nil {
		return err
	}
	log.Printf("session %d started for order %d", session.ID, order.ID)
	return nil
}

func extendSession(tx *gorm.DB, order models.ParkingOrder) error {
	if order.ParkingSessionID == nil {
		return errors.New("extension order has no parking session")
	}
	var session models.ParkingSession
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&session, *order.ParkingSessionID).Error; err != nil {
		return err
	}
	newExpiry := session.ExpiresAt.Add(time.Duration(order.DurationMinutes) * time.Minute)
	err := tx.Model(&models.ParkingSession{}).Where("id = ?", session.ID).Updates(map[string]any{
		"expires_at":      newExpiry,
		"extension_count": session.ExtensionCount + 1,
		"version":         session.Version + 1,
	}).Error
	if err != nil {
		return err
	}
	log.Printf("session %d extended to %s by order %d", session.ID, newExpiry.Format(time.RFC3339), order.ID)
	return nil
}

func applyFailure(tx *gorm.DB, order models.ParkingOrder, attempt models.PaymentAttempt, pspStatus string) error {
	if order.Status != models.OrderStatusAwaitingPayment {
		return nil
	}
	log.Printf("payment for order %d ended with %s", order.ID, pspStatus)
	return updateOrderAndAttempt(tx, order.ID, models.OrderStatusFailed, attempt.ID, models.PaymentStatusFailed)
}

func applyRefund(tx *gorm.DB, order models.ParkingOrder, attempt models.PaymentAttempt) error {
	if order.Status == models.OrderStatusRefunded {
		return nil
	}
	log.Printf("payment for order %d was refunded", order.ID)
	return updateOrderAndAttempt(tx, order.ID, models.OrderStatusRefunded, attempt.ID, models.PaymentStatusRefunded)
}

func updateOrderAndAttempt(tx *gorm.DB, orderID uint, orderStatus models.OrderStatus, attemptID uint, attemptStatus models.PaymentStatus) error {
	if err := tx.Model(&models.ParkingOrder{}).Where("id = ?", orderID).Update("status", orderStatus).Error; err != nil {
		return err
	}
	return tx.Model(&models.PaymentAttempt{}).Where("id = ?", attemptID).Update("status", attemptStatus).Error
}

func writeCallbackAudit(tx *gorm.DB, order models.ParkingOrder, callback pspCallback) error {
	metadata, err := json.Marshal(callback)
	if err != nil {
		return err
	}
	return tx.Create(&models.AuditEvent{
		EntityType:    "parking_order",
		EntityID:      strconv.FormatUint(uint64(order.ID), 10),
		EventType:     "PSP_CALLBACK_" + callback.Status,
		CorrelationID: callback.MerchantOrderID,
		ActorID:       "psp",
		Metadata:      string(metadata),
	}).Error
}
