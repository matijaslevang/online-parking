package api

import (
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"psp/internal/apikey"
	"psp/internal/audit"
	"psp/internal/callback"
	"psp/internal/models"
)

type ClientPortalHandler struct {
	DB            *gorm.DB
	EncryptionKey []byte
}

type portalResponse struct {
	Client            models.Client   `json:"client"`
	ApiKeys           []models.ApiKey `json:"apiKeys"`
	CallbackSecretSet bool            `json:"callbackSecretSet"`
}

type updateSettingsRequest struct {
	SuccessURL     string `json:"successUrl"`
	FailedURL      string `json:"failedUrl"`
	ErrorURL       string `json:"errorUrl"`
	CallbackURL    string `json:"callbackUrl"`
	BankMerchantID string `json:"bankMerchantId"`
}

type regenerateApiKeyResponse struct {
	ApiKey string        `json:"apiKey"`
	Key    models.ApiKey `json:"key"`
}

type regenerateCallbackSecretResponse struct {
	CallbackSecret string `json:"callbackSecret"`
}

// Get returns the profile and API keys of the logged-in client. Key hashes and the callback secret are never returned.
func (h ClientPortalHandler) Get(w http.ResponseWriter, r *http.Request) {
	client, found := loggedInClient(h.DB, w, r)
	if !found {
		return
	}

	keys := []models.ApiKey{}
	if err := h.DB.Where("client_id = ?", client.ID).Order("created_at DESC").Find(&keys).Error; err != nil {
		log.Printf("load api keys: %v", err)
		writeError(w, http.StatusInternalServerError, "could not load api keys")
		return
	}
	writeJSON(w, http.StatusOK, portalResponse{
		Client:            client,
		ApiKeys:           keys,
		CallbackSecretSet: client.CallbackSecretEncrypted != "",
	})
}

const maxBankMerchantIDLength = 50

// UpdateSettings saves the redirect and callback URLs and the bank merchant id. An empty value clears the field.
// The bank merchant id is the id the acquirer bank gave the client; card and QR payments need it.
func (h ClientPortalHandler) UpdateSettings(w http.ResponseWriter, r *http.Request) {
	client, found := loggedInClient(h.DB, w, r)
	if !found {
		return
	}

	var request updateSettingsRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	urls := map[string]string{
		"success URL":  request.SuccessURL,
		"failed URL":   request.FailedURL,
		"error URL":    request.ErrorURL,
		"callback URL": request.CallbackURL,
	}
	for name, value := range urls {
		if value != "" && !isHTTPURL(value) {
			writeError(w, http.StatusBadRequest, name+" must be a valid http or https URL")
			return
		}
	}

	bankMerchantID := strings.TrimSpace(request.BankMerchantID)
	if len(bankMerchantID) > maxBankMerchantIDLength {
		writeError(w, http.StatusBadRequest, "bank merchant id must be at most 50 characters")
		return
	}

	err := h.DB.Model(&client).Updates(map[string]any{
		"success_url":      request.SuccessURL,
		"failed_url":       request.FailedURL,
		"error_url":        request.ErrorURL,
		"callback_url":     request.CallbackURL,
		"bank_merchant_id": bankMerchantID,
	}).Error
	if err != nil {
		log.Printf("update settings for client %d: %v", client.ID, err)
		writeError(w, http.StatusInternalServerError, "could not save settings")
		return
	}

	log.Printf("client %d updated its settings", client.ID)
	h.record(r, client, audit.EventSettingsUpdated)
	w.WriteHeader(http.StatusNoContent)
}

// RegenerateApiKey revokes the active keys and creates a new one. The full key is returned only once.
// The client row is locked so parallel requests cannot leave two active keys.
func (h ClientPortalHandler) RegenerateApiKey(w http.ResponseWriter, r *http.Request) {
	client, found := loggedInClient(h.DB, w, r)
	if !found {
		return
	}

	generatedKey := apikey.Generate()
	newKey := models.ApiKey{
		ClientID:  client.ID,
		KeyPrefix: generatedKey.Prefix,
		KeyHash:   generatedKey.Hash,
		Status:    models.ApiKeyActive,
	}

	err := h.DB.Transaction(func(tx *gorm.DB) error {
		var lockedClient models.Client
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&lockedClient, client.ID).Error; err != nil {
			return err
		}

		err := tx.Model(&models.ApiKey{}).
			Where("client_id = ? AND status = ?", client.ID, models.ApiKeyActive).
			Update("status", models.ApiKeyRevoked).Error
		if err != nil {
			return err
		}
		return tx.Create(&newKey).Error
	})
	if err != nil {
		log.Printf("regenerate api key for client %d: %v", client.ID, err)
		writeError(w, http.StatusInternalServerError, "could not regenerate api key")
		return
	}

	log.Printf("client %d regenerated its api key (new prefix %s)", client.ID, newKey.KeyPrefix)
	h.record(r, client, audit.EventAPIKeyRegenerated)
	writeJSON(w, http.StatusCreated, regenerateApiKeyResponse{ApiKey: generatedKey.FullKey, Key: newKey})
}

// RegenerateCallbackSecret replaces the secret used to sign callbacks. The new secret is returned only once.
func (h ClientPortalHandler) RegenerateCallbackSecret(w http.ResponseWriter, r *http.Request) {
	client, found := loggedInClient(h.DB, w, r)
	if !found {
		return
	}

	newSecret := callback.GenerateSecret()
	encryptedSecret, err := callback.Encrypt(h.EncryptionKey, newSecret)
	if err != nil {
		log.Printf("encrypt callback secret for client %d: %v", client.ID, err)
		writeError(w, http.StatusInternalServerError, "could not regenerate callback secret")
		return
	}
	if err := h.DB.Model(&client).Update("callback_secret_encrypted", encryptedSecret).Error; err != nil {
		log.Printf("save callback secret for client %d: %v", client.ID, err)
		writeError(w, http.StatusInternalServerError, "could not regenerate callback secret")
		return
	}

	log.Printf("client %d regenerated its callback secret", client.ID)
	h.record(r, client, audit.EventCallbackSecretRegenerated)
	writeJSON(w, http.StatusCreated, regenerateCallbackSecretResponse{CallbackSecret: newSecret})
}

// record writes an audit row for a change the logged-in client made. The actor is its Keycloak user.
func (h ClientPortalHandler) record(r *http.Request, client models.Client, eventType string) {
	audit.Log(h.DB, models.AuditEvent{
		EventType:  eventType,
		ActorType:  audit.ActorMerchant,
		ActorID:    client.KeycloakUserID,
		EntityType: audit.EntityClient,
		EntityID:   clientEntityID(client.ID),
		Origin:     audit.Origin(r),
		Details:    client.MerchantID,
	})
}

func isHTTPURL(value string) bool {
	parsed, err := url.ParseRequestURI(value)
	if err != nil {
		return false
	}
	return (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}
