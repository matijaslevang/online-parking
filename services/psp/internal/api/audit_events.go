package api

import (
	"log"
	"net/http"
	"strconv"

	"gorm.io/gorm"

	"psp/internal/audit"
	"psp/internal/auth"
	"psp/internal/models"
)

const (
	defaultAuditLimit = 100
	maxAuditLimit     = 500
)

type AuditEventHandler struct {
	DB *gorm.DB
}

// List returns the newest audit events. Optional filters: entityId, eventType, limit (at most 500).
func (h AuditEventHandler) List(w http.ResponseWriter, r *http.Request) {
	limit := defaultAuditLimit
	if value := r.URL.Query().Get("limit"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 1 || parsed > maxAuditLimit {
			writeError(w, http.StatusBadRequest, "limit must be a number from 1 to 500")
			return
		}
		limit = parsed
	}

	query := h.DB.Model(&models.AuditEvent{}).Order("id DESC").Limit(limit)
	if entityID := r.URL.Query().Get("entityId"); entityID != "" {
		query = query.Where("entity_id = ?", entityID)
	}
	if eventType := r.URL.Query().Get("eventType"); eventType != "" {
		query = query.Where("event_type = ?", eventType)
	}

	events := []models.AuditEvent{}
	if err := query.Find(&events).Error; err != nil {
		log.Printf("list audit events: %v", err)
		writeError(w, http.StatusInternalServerError, "could not load audit events")
		return
	}

	superAdmin, _ := auth.UserFromContext(r.Context())
	audit.Log(h.DB, models.AuditEvent{
		EventType:  audit.EventAuditLogViewed,
		ActorType:  audit.ActorSuperAdmin,
		ActorID:    superAdmin.ID,
		EntityType: audit.EntityAuditLog,
		EntityID:   "-",
		Origin:     audit.Origin(r),
		Details:    r.URL.RawQuery,
	})
	writeJSON(w, http.StatusOK, events)
}

func clientEntityID(clientID uint) string {
	return strconv.FormatUint(uint64(clientID), 10)
}
