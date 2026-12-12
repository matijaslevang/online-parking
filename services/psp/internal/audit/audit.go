package audit

import (
	"log"
	"net"
	"net/http"
	"strings"
	"time"

	"gorm.io/gorm"

	"psp/internal/models"
)

const (
	ActorMerchant   = "MERCHANT"
	ActorSuperAdmin = "SUPER_ADMIN"
	ActorBank       = "BANK"
	ActorSystem     = "SYSTEM"
	ActorUnknown    = "UNKNOWN"
)

const (
	OutcomeSuccess = "SUCCESS"
	OutcomeFailure = "FAILURE"
)

const (
	EntityTransaction = "TRANSACTION"
	EntityAttempt     = "PAYMENT_ATTEMPT"
	EntityClient      = "CLIENT"
	EntityMerchant    = "MERCHANT"
	EntityAuditLog    = "AUDIT_LOG"
)

const (
	EventTransactionCreated        = "TRANSACTION_CREATED"
	EventTransactionStatusChanged  = "TRANSACTION_STATUS_CHANGED"
	EventRefundRequested           = "REFUND_REQUESTED"
	EventRefundCompleted           = "REFUND_COMPLETED"
	EventRefundFailed              = "REFUND_FAILED"
	EventUnbookedRefundCreated     = "UNBOOKED_REFUND_CREATED"
	EventAPIAuthFailed             = "API_AUTH_FAILED"
	EventClientCreated             = "CLIENT_CREATED"
	EventClientActiveChanged       = "CLIENT_ACTIVE_CHANGED"
	EventSettingsUpdated           = "SETTINGS_UPDATED"
	EventAPIKeyRegenerated         = "API_KEY_REGENERATED"
	EventCallbackSecretRegenerated = "CALLBACK_SECRET_REGENERATED"
	EventBankNotificationReceived  = "BANK_NOTIFICATION_RECEIVED"
	EventBankNotificationRejected  = "BANK_NOTIFICATION_REJECTED"
	EventAuditLogViewed            = "AUDIT_LOG_VIEWED"
)

const (
	originInternal = "internal"
	maxIDLength    = 100
	maxOriginLen   = 100
	maxDetailsLen  = 255
)

// Record writes an audit row. Pass the transaction handle to make the row part of a database transaction.
// Outcome defaults to SUCCESS and origin to "internal". Long values are cut, because some of them
// (for example a merchant id from a request header) come from outside.
func Record(db *gorm.DB, event models.AuditEvent) error {
	if event.Outcome == "" {
		event.Outcome = OutcomeSuccess
	}
	if event.Origin == "" {
		event.Origin = originInternal
	}
	event.ActorID = clamp(event.ActorID, maxIDLength)
	event.EntityID = clamp(event.EntityID, maxIDLength)
	event.Origin = clamp(event.Origin, maxOriginLen)
	event.Details = clamp(event.Details, maxDetailsLen)
	event.CreatedAt = time.Now().UTC()
	return db.Create(&event).Error
}

// Log writes an audit row outside a database transaction. A failure is only logged, so it does not break the request.
func Log(db *gorm.DB, event models.AuditEvent) {
	if err := Record(db, event); err != nil {
		log.Printf("audit: could not record %s: %v", event.EventType, err)
	}
}

// Origin returns the address the request came from. The PSP runs behind Traefik, which sets X-Forwarded-For.
func Origin(r *http.Request) string {
	forwarded, _, _ := strings.Cut(r.Header.Get("X-Forwarded-For"), ",")
	if forwarded = strings.TrimSpace(forwarded); forwarded != "" {
		return forwarded
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func clamp(value string, maxLength int) string {
	if len(value) <= maxLength {
		return value
	}
	return strings.ToValidUTF8(value[:maxLength], "")
}
