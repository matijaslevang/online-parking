package api

import (
	"context"
	"crypto/subtle"
	"errors"
	"log"
	"net/http"
	"time"

	"gorm.io/gorm"

	"psp/internal/apikey"
	"psp/internal/audit"
	"psp/internal/models"
)

type merchantContextKey struct{}

const lastUsedUpdateInterval = time.Minute

// RequireMerchantApiKey authenticates server-to-server calls with X-Merchant-Id and X-Api-Key.
// Wrong credentials return 401. A valid key of a deactivated client returns 403.
// Every rejected call is written to the audit log (PCI DSS 10.2.1.4).
func RequireMerchantApiKey(db *gorm.DB, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		merchantID := r.Header.Get("X-Merchant-Id")
		fullKey := r.Header.Get("X-Api-Key")

		prefix, validFormat := apikey.Prefix(fullKey)
		if merchantID == "" || !validFormat {
			rejectMerchant(db, w, r, http.StatusUnauthorized, merchantID, "missing or malformed credentials")
			return
		}

		var key models.ApiKey
		err := db.Where("key_prefix = ?", prefix).First(&key).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			rejectMerchant(db, w, r, http.StatusUnauthorized, merchantID, "unknown api key")
			return
		}
		if err != nil {
			log.Printf("load api key: %v", err)
			writeError(w, http.StatusInternalServerError, "could not check credentials")
			return
		}

		hashMatches := subtle.ConstantTimeCompare([]byte(key.KeyHash), []byte(apikey.Hash(fullKey))) == 1
		keyExpired := key.ExpiresAt != nil && key.ExpiresAt.Before(time.Now())
		if !hashMatches || key.Status != models.ApiKeyActive || keyExpired {
			rejectMerchant(db, w, r, http.StatusUnauthorized, merchantID, "wrong, revoked or expired api key")
			return
		}

		var client models.Client
		if err := db.First(&client, key.ClientID).Error; err != nil {
			log.Printf("load client %d: %v", key.ClientID, err)
			writeError(w, http.StatusInternalServerError, "could not check credentials")
			return
		}
		if client.MerchantID != merchantID {
			rejectMerchant(db, w, r, http.StatusUnauthorized, merchantID, "merchant id does not match the api key")
			return
		}
		if !client.Active {
			rejectMerchant(db, w, r, http.StatusForbidden, merchantID, "client is deactivated")
			return
		}

		if key.LastUsedAt == nil || time.Since(*key.LastUsedAt) > lastUsedUpdateInterval {
			if err := db.Model(&key).Update("last_used_at", time.Now()).Error; err != nil {
				log.Printf("update last used for api key %d: %v", key.ID, err)
			}
		}

		ctx := context.WithValue(r.Context(), merchantContextKey{}, client)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func rejectMerchant(db *gorm.DB, w http.ResponseWriter, r *http.Request, statusCode int, merchantID string, reason string) {
	audit.Log(db, models.AuditEvent{
		EventType:  audit.EventAPIAuthFailed,
		ActorType:  audit.ActorUnknown,
		ActorID:    merchantID,
		EntityType: audit.EntityMerchant,
		EntityID:   merchantID,
		Outcome:    audit.OutcomeFailure,
		Origin:     audit.Origin(r),
		Details:    reason,
	})

	message := "invalid merchant credentials"
	if statusCode == http.StatusForbidden {
		message = "client is deactivated"
	}
	writeError(w, statusCode, message)
}

func merchantFromContext(ctx context.Context) models.Client {
	client, _ := ctx.Value(merchantContextKey{}).(models.Client)
	return client
}
