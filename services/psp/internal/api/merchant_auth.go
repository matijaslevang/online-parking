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
	"psp/internal/models"
)

type merchantContextKey struct{}

const lastUsedUpdateInterval = time.Minute

// RequireMerchantApiKey authenticates server-to-server calls with X-Merchant-Id and X-Api-Key.
// Wrong credentials return 401. A valid key of a deactivated client returns 403.
func RequireMerchantApiKey(db *gorm.DB, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		merchantID := r.Header.Get("X-Merchant-Id")
		fullKey := r.Header.Get("X-Api-Key")

		prefix, validFormat := apikey.Prefix(fullKey)
		if merchantID == "" || !validFormat {
			writeError(w, http.StatusUnauthorized, "invalid merchant credentials")
			return
		}

		var key models.ApiKey
		err := db.Where("key_prefix = ?", prefix).First(&key).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			writeError(w, http.StatusUnauthorized, "invalid merchant credentials")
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
			writeError(w, http.StatusUnauthorized, "invalid merchant credentials")
			return
		}

		var client models.Client
		if err := db.First(&client, key.ClientID).Error; err != nil {
			log.Printf("load client %d: %v", key.ClientID, err)
			writeError(w, http.StatusInternalServerError, "could not check credentials")
			return
		}
		if client.MerchantID != merchantID {
			writeError(w, http.StatusUnauthorized, "invalid merchant credentials")
			return
		}
		if !client.Active {
			writeError(w, http.StatusForbidden, "client is deactivated")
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

func merchantFromContext(ctx context.Context) models.Client {
	client, _ := ctx.Value(merchantContextKey{}).(models.Client)
	return client
}
