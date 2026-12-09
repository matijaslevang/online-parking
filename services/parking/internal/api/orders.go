package api

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"parking/internal/domain"
	"parking/internal/models"
)

type OrderHandler struct{ DB *gorm.DB }

type createOrderRequest struct {
	ParkingLocationID uint   `json:"parkingLocationId"`
	VehicleID         uint   `json:"vehicleId"`
	DurationMinutes   int    `json:"durationMinutes"`
	IdempotencyKey    string `json:"idempotencyKey"`
}

type orderResponse struct {
	ID              uint   `json:"id"`
	MerchantOrderID string `json:"merchantOrderId"`
	AmountMinor     int64  `json:"amountMinor"`
	Currency        string `json:"currency"`
	Status          string `json:"status"`
}

func (h OrderHandler) Create(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var request createOrderRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	if request.ParkingLocationID == 0 || request.VehicleID == 0 || len(request.IdempotencyKey) < 16 || len(request.IdempotencyKey) > 128 {
		writeError(w, http.StatusBadRequest, "invalid parking purchase")
		return
	}
	var existing models.ParkingOrder
	err := h.DB.Where("owner_user_id = ? AND idempotency_key = ?", user.ID, request.IdempotencyKey).First(&existing).Error
	if err == nil {
		writeJSON(w, http.StatusOK, toOrderResponse(existing))
		return
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		writeError(w, http.StatusInternalServerError, "could not create parking purchase")
		return
	}

	var vehicle models.Vehicle
	if err := h.DB.Where("id = ? AND owner_user_id = ?", request.VehicleID, user.ID).First(&vehicle).Error; err != nil {
		writeError(w, http.StatusBadRequest, "vehicle not found")
		return
	}
	var location models.ParkingLocation
	if err := h.DB.Preload("RateBands").Where("id = ? AND active = ?", request.ParkingLocationID, true).First(&location).Error; err != nil {
		writeError(w, http.StatusBadRequest, "parking location not found")
		return
	}
	now := time.Now().UTC()
	amount, err := domain.ValidateAndPrice(location, request.DurationMinutes, now)
	if err != nil {
		log.Printf("validate parking purchase for location %d at %s: %v", location.ID, now.Format(time.RFC3339), err)
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	merchantOrderID, err := randomID()
	if err != nil {
		log.Printf("generate merchant order id: %v", err)
		writeError(w, http.StatusInternalServerError, "could not create parking purchase")
		return
	}
	order := models.ParkingOrder{OwnerUserID: user.ID, VehicleID: vehicle.ID, ParkingLocationID: location.ID, OrderType: models.OrderTypeInitial, DurationMinutes: request.DurationMinutes, AmountMinor: amount, Currency: location.Currency, Status: models.OrderStatusAwaitingPayment, IdempotencyKey: request.IdempotencyKey}
	attempt := models.PaymentAttempt{MerchantOrderID: merchantOrderID, AmountMinor: amount, Currency: location.Currency, Status: models.PaymentStatusInitialized}
	if err := h.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&order).Error; err != nil {
			return err
		}
		attempt.ParkingOrderID = order.ID
		return tx.Create(&attempt).Error
	}); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			if retryErr := h.DB.Where("owner_user_id = ? AND idempotency_key = ?", user.ID, request.IdempotencyKey).First(&existing).Error; retryErr == nil {
				writeJSON(w, http.StatusOK, toOrderResponse(existing))
				return
			}
		}
		log.Printf("create parking order: %v", err)
		writeError(w, http.StatusInternalServerError, "could not create parking purchase")
		return
	}
	writeJSON(w, http.StatusCreated, toOrderResponse(order))
}

// ConfirmDevelopmentPayment is a temporary local-development payment adapter.
// It is deliberately separate from a PSP callback: production must replace it
// with verified PSP confirmation before allowing this transition.
func (h OrderHandler) ConfirmDevelopmentPayment(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	orderID, ok := parseID(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "parking order not found")
		return
	}

	var session models.ParkingSession
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		var order models.ParkingOrder
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND owner_user_id = ?", orderID, user.ID).First(&order).Error; err != nil {
			return err
		}
		if order.Status == models.OrderStatusPaid {
			if order.ParkingSessionID != nil {
				return tx.First(&session, *order.ParkingSessionID).Error
			}
			return tx.Where("initial_order_id = ?", order.ID).First(&session).Error
		}
		if order.Status != models.OrderStatusAwaitingPayment {
			return errOrderNotAwaitingPayment
		}

		var attempt models.PaymentAttempt
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("parking_order_id = ?", order.ID).First(&attempt).Error; err != nil {
			return err
		}
		if attempt.AmountMinor != order.AmountMinor || attempt.Currency != order.Currency {
			return errPaymentAmountMismatch
		}

		now := time.Now().UTC()
		if order.OrderType == models.OrderTypeInitial {
			return h.activateInitialOrder(tx, &order, &attempt, now, &session)
		}
		return h.applyExtensionOrder(tx, &order, &attempt, now, &session)
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		writeError(w, http.StatusNotFound, "parking order not found")
		return
	}
	if errors.Is(err, errOrderNotAwaitingPayment) {
		writeError(w, http.StatusConflict, "parking order is not awaiting payment")
		return
	}
	if errors.Is(err, errPaymentAmountMismatch) {
		writeError(w, http.StatusConflict, "payment amount or currency does not match the parking order")
		return
	}
	if errors.Is(err, errSessionNotExtendable) || errors.Is(err, domain.ErrInvalidDuration) || errors.Is(err, domain.ErrOutsideCharging) {
		writeError(w, http.StatusConflict, "payment cannot be applied to this parking session")
		return
	}
	if err != nil {
		log.Printf("confirm development payment for order %d: %v", orderID, err)
		writeError(w, http.StatusInternalServerError, "could not apply payment")
		return
	}
	if err := h.DB.Preload("Vehicle").Preload("ParkingLocation").First(&session, session.ID).Error; err != nil {
		log.Printf("load confirmed session %d: %v", session.ID, err)
		writeError(w, http.StatusInternalServerError, "could not load activated parking session")
		return
	}
	writeJSON(w, http.StatusOK, toSessionResponse(session, time.Now().UTC()))
}

var (
	errOrderNotAwaitingPayment = errors.New("order is not awaiting payment")
	errPaymentAmountMismatch   = errors.New("payment amount mismatch")
	errSessionNotExtendable    = errors.New("session is not extendable")
)

func (h OrderHandler) activateInitialOrder(tx *gorm.DB, order *models.ParkingOrder, attempt *models.PaymentAttempt, now time.Time, session *models.ParkingSession) error {
	var vehicle models.Vehicle
	if err := tx.Where("id = ? AND owner_user_id = ?", order.VehicleID, order.OwnerUserID).First(&vehicle).Error; err != nil {
		return err
	}
	*session = models.ParkingSession{OwnerUserID: order.OwnerUserID, VehicleID: order.VehicleID, ParkingLocationID: order.ParkingLocationID, InitialOrderID: order.ID, LicencePlate: vehicle.LicencePlate, StartsAt: now, ExpiresAt: now.Add(time.Duration(order.DurationMinutes) * time.Minute), Status: models.SessionStatusActive, Version: 1}
	if err := tx.Create(session).Error; err != nil {
		return err
	}
	if err := tx.Model(order).Updates(map[string]any{"status": models.OrderStatusPaid, "parking_session_id": session.ID}).Error; err != nil {
		return err
	}
	if err := tx.Model(attempt).Update("status", models.PaymentStatusSucceeded).Error; err != nil {
		return err
	}
	return h.scheduleReminder(tx, *session, now)
}

func (h OrderHandler) applyExtensionOrder(tx *gorm.DB, order *models.ParkingOrder, attempt *models.PaymentAttempt, now time.Time, session *models.ParkingSession) error {
	if order.ParkingSessionID == nil {
		return errSessionNotExtendable
	}
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Preload("ParkingLocation.RateBands").First(session, *order.ParkingSessionID).Error; err != nil {
		return err
	}
	if session.OwnerUserID != order.OwnerUserID || session.Status != models.SessionStatusActive || !session.ExpiresAt.After(now) {
		return errSessionNotExtendable
	}
	location := session.ParkingLocation
	if !location.Active || !location.ExtensionAllowed || session.ExtensionCount >= location.MaxExtensionCount || order.ParkingLocationID != session.ParkingLocationID {
		return errSessionNotExtendable
	}
	if session.ExpiresAt.Add(time.Duration(order.DurationMinutes)*time.Minute).Sub(session.StartsAt) > time.Duration(location.MaxTotalDurationMinutes)*time.Minute {
		return errSessionNotExtendable
	}
	if _, err := domain.ValidateAndPrice(location, order.DurationMinutes, session.ExpiresAt); err != nil {
		return err
	}

	session.ExpiresAt = session.ExpiresAt.Add(time.Duration(order.DurationMinutes) * time.Minute)
	session.ExtensionCount++
	session.Version++
	if err := tx.Save(session).Error; err != nil {
		return err
	}
	if err := tx.Model(order).Update("status", models.OrderStatusPaid).Error; err != nil {
		return err
	}
	if err := tx.Model(attempt).Update("status", models.PaymentStatusSucceeded).Error; err != nil {
		return err
	}
	return h.scheduleReminder(tx, *session, now)
}

func (h OrderHandler) scheduleReminder(tx *gorm.DB, session models.ParkingSession, now time.Time) error {
	if err := tx.Model(&models.ExpiryReminder{}).Where("parking_session_id = ? AND status = ?", session.ID, models.ReminderStatusPending).Update("status", models.ReminderStatusCancelled).Error; err != nil {
		return err
	}
	sendAt := session.ExpiresAt.Add(-5 * time.Minute)
	if sendAt.Before(now) {
		sendAt = now
	}
	return tx.Create(&models.ExpiryReminder{ParkingSessionID: session.ID, SendAt: sendAt, ExpiresAtSnapshot: session.ExpiresAt, SessionVersion: session.Version, Status: models.ReminderStatusPending}).Error
}

func randomID() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}
func toOrderResponse(order models.ParkingOrder) orderResponse {
	return orderResponse{ID: order.ID, AmountMinor: order.AmountMinor, Currency: order.Currency, Status: string(order.Status)}
}
