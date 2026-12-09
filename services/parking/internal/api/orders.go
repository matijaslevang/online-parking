package api

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"time"

	"gorm.io/gorm"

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
