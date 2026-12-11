package api

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"parking/internal/domain"
	"parking/internal/models"
)

type SessionHandler struct {
	DB *gorm.DB
}

type activeSessionResponse struct {
	ID                  uint   `json:"id"`
	ParkingLocationID   uint   `json:"parkingLocationId"`
	ParkingLocationName string `json:"parkingLocationName"`
	StreetRange         string `json:"streetRange"`
	TimeZone            string `json:"timeZone"`
	LicencePlate        string `json:"licencePlate"`
	VehicleLabel        string `json:"vehicleLabel"`
	StartsAt            string `json:"startsAt"`
	ExpiresAt           string `json:"expiresAt"`
	RemainingSeconds    int64  `json:"remainingSeconds"`
	ExtensionCount      int    `json:"extensionCount"`
	ExtensionAllowed    bool   `json:"extensionAllowed"`
	ExtensionsRemaining int    `json:"extensionsRemaining"`
	MinDurationMinutes  int    `json:"minDurationMinutes"`
	MaxDurationMinutes  int    `json:"maxDurationMinutes"`
}

type createExtensionRequest struct {
	DurationMinutes int    `json:"durationMinutes"`
	IdempotencyKey  string `json:"idempotencyKey"`
}

type historyEntryResponse struct {
	ID           uint   `json:"id"`
	StreetRange  string `json:"streetRange"`
	ZoneType     string `json:"zoneType"`
	TimeZone     string `json:"timeZone"`
	LicencePlate string `json:"licencePlate"`
	VehicleLabel string `json:"vehicleLabel"`
	StartsAt     string `json:"startsAt"`
	ExpiresAt    string `json:"expiresAt"`
	Status       string `json:"status"`
}

func (h SessionHandler) ListActive(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}

	now := time.Now().UTC()
	var sessions []models.ParkingSession
	err := h.DB.
		Preload("Vehicle").
		Preload("ParkingLocation").
		Where("owner_user_id = ? AND status = ? AND expires_at > ?", user.ID, models.SessionStatusActive, now).
		Order("expires_at").
		Find(&sessions).Error
	if err != nil {
		log.Printf("list active sessions for user %s: %v", user.ID, err)
		writeError(w, http.StatusInternalServerError, "could not load active sessions")
		return
	}

	response := make([]activeSessionResponse, 0, len(sessions))
	for _, session := range sessions {
		response = append(response, toSessionResponse(session, now))
	}
	writeJSON(w, http.StatusOK, response)
}

func toSessionResponse(session models.ParkingSession, now time.Time) activeSessionResponse {
	return activeSessionResponse{
		ID: session.ID, ParkingLocationID: session.ParkingLocationID, ParkingLocationName: session.ParkingLocation.Name,
		StreetRange: streetRange(session.ParkingLocation.Street, session.ParkingLocation.StreetFrom, session.ParkingLocation.StreetTo), TimeZone: session.ParkingLocation.TimeZone,
		LicencePlate: session.LicencePlate, VehicleLabel: session.Vehicle.Label, StartsAt: formatInstant(session.StartsAt), ExpiresAt: formatInstant(session.ExpiresAt),
		RemainingSeconds: domain.RemainingSeconds(now, session.ExpiresAt), ExtensionCount: session.ExtensionCount, ExtensionAllowed: session.ParkingLocation.ExtensionAllowed,
		ExtensionsRemaining: domain.ExtensionsRemaining(session.ParkingLocation.ExtensionAllowed, session.ParkingLocation.MaxExtensionCount, session.ExtensionCount),
		MinDurationMinutes:  session.ParkingLocation.MinDurationMinutes, MaxDurationMinutes: session.ParkingLocation.MaxDurationMinutes,
	}
}

func (h SessionHandler) CreateExtension(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	sessionID, ok := parseID(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "parking session not found")
		return
	}
	var request createExtensionRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	if request.DurationMinutes <= 0 || len(request.IdempotencyKey) < 16 || len(request.IdempotencyKey) > 128 {
		writeError(w, http.StatusBadRequest, "invalid parking extension")
		return
	}

	var existing models.ParkingOrder
	if err := h.DB.Where("owner_user_id = ? AND idempotency_key = ?", user.ID, request.IdempotencyKey).First(&existing).Error; err == nil {
		writeJSON(w, http.StatusOK, toOrderResponse(existing))
		return
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		writeError(w, http.StatusInternalServerError, "could not create parking extension")
		return
	}

	var order models.ParkingOrder
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		var session models.ParkingSession
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Preload("ParkingLocation.RateBands").Where("id = ? AND owner_user_id = ?", sessionID, user.ID).First(&session).Error; err != nil {
			return err
		}
		now := time.Now().UTC()
		location := session.ParkingLocation
		if session.Status != models.SessionStatusActive || !session.ExpiresAt.After(now) || !location.Active || !location.ExtensionAllowed || session.ExtensionCount >= location.MaxExtensionCount {
			return errSessionNotExtendable
		}
		if session.ExpiresAt.Add(time.Duration(request.DurationMinutes)*time.Minute).Sub(session.StartsAt) > time.Duration(location.MaxTotalDurationMinutes)*time.Minute {
			return errSessionNotExtendable
		}
		amount, err := domain.ValidateAndPrice(location, request.DurationMinutes, session.ExpiresAt)
		if err != nil {
			return err
		}
		var pending int64
		if err := tx.Model(&models.ParkingOrder{}).Where("parking_session_id = ? AND status = ?", session.ID, models.OrderStatusAwaitingPayment).Count(&pending).Error; err != nil {
			return err
		}
		if pending > 0 {
			return errExtensionAlreadyPending
		}
		merchantOrderID, err := randomID()
		if err != nil {
			return err
		}
		order = models.ParkingOrder{OwnerUserID: user.ID, VehicleID: session.VehicleID, ParkingLocationID: session.ParkingLocationID, ParkingSessionID: &session.ID, OrderType: models.OrderTypeExtension, DurationMinutes: request.DurationMinutes, AmountMinor: amount, Currency: location.Currency, Status: models.OrderStatusAwaitingPayment, IdempotencyKey: request.IdempotencyKey}
		if err := tx.Create(&order).Error; err != nil {
			return err
		}
		return tx.Create(&models.PaymentAttempt{ParkingOrderID: order.ID, MerchantOrderID: merchantOrderID, AmountMinor: amount, Currency: location.Currency, Status: models.PaymentStatusInitialized}).Error
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		writeError(w, http.StatusNotFound, "parking session not found")
		return
	}
	if errors.Is(err, errSessionNotExtendable) || errors.Is(err, domain.ErrInvalidDuration) || errors.Is(err, domain.ErrOutsideCharging) {
		writeError(w, http.StatusConflict, "parking session cannot be extended with that duration")
		return
	}
	if errors.Is(err, errExtensionAlreadyPending) {
		writeError(w, http.StatusConflict, "a parking extension is already awaiting payment")
		return
	}
	if err != nil {
		log.Printf("create extension for session %d: %v", sessionID, err)
		writeError(w, http.StatusInternalServerError, "could not create parking extension")
		return
	}
	writeJSON(w, http.StatusCreated, toOrderResponse(order))
}

var (
	errSessionNotExtendable    = errors.New("session is not extendable")
	errExtensionAlreadyPending = errors.New("extension already pending")
)

func (h SessionHandler) ListHistory(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}

	var sessions []models.ParkingSession
	err := h.DB.
		Preload("Vehicle").
		Preload("ParkingLocation").
		Where("owner_user_id = ?", user.ID).
		Order("starts_at DESC").
		Find(&sessions).Error
	if err != nil {
		log.Printf("list session history for user %s: %v", user.ID, err)
		writeError(w, http.StatusInternalServerError, "could not load parking history")
		return
	}

	now := time.Now()
	response := make([]historyEntryResponse, 0, len(sessions))
	for _, session := range sessions {
		// Sessions are never updated when they run out, so an active session past its expiry is reported as expired.
		status := session.Status
		if status == models.SessionStatusActive && !session.ExpiresAt.After(now) {
			status = models.SessionStatusExpired
		}

		response = append(response, historyEntryResponse{
			ID:           session.ID,
			StreetRange:  streetRange(session.ParkingLocation.Street, session.ParkingLocation.StreetFrom, session.ParkingLocation.StreetTo),
			ZoneType:     session.ParkingLocation.ZoneType,
			TimeZone:     session.ParkingLocation.TimeZone,
			LicencePlate: session.LicencePlate,
			VehicleLabel: session.Vehicle.Label,
			StartsAt:     formatInstant(session.StartsAt),
			ExpiresAt:    formatInstant(session.ExpiresAt),
			Status:       string(status),
		})
	}
	writeJSON(w, http.StatusOK, response)
}

func formatInstant(value time.Time) string {
	return value.UTC().Format("2006-01-02T15:04:05Z")
}

// streetRange describes where a section is. Whole streets and plateaus have no cross streets.
func streetRange(street, from, to string) string {
	if from == "" || to == "" {
		return street
	}
	return fmt.Sprintf("%s, %s – %s", street, from, to)
}
