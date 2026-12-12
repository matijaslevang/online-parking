package api

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/mail"
	"strconv"
	"strings"

	"gorm.io/gorm"

	"psp/internal/apikey"
	"psp/internal/audit"
	"psp/internal/auth"
	"psp/internal/callback"
	"psp/internal/keycloak"
	"psp/internal/models"
)

type ClientHandler struct {
	DB            *gorm.DB
	Keycloak      *keycloak.AdminClient
	EncryptionKey []byte
}

type createClientRequest struct {
	Name             string `json:"name"`
	Email            string `json:"email"`
	ContactFirstName string `json:"contactFirstName"`
	ContactLastName  string `json:"contactLastName"`
}

type createClientResponse struct {
	Client            models.Client `json:"client"`
	TemporaryPassword string        `json:"temporaryPassword"`
	ApiKey            string        `json:"apiKey"`
	CallbackSecret    string        `json:"callbackSecret"`
}

type clientListItem struct {
	models.Client
	ActiveMethodCount int64 `json:"activeMethodCount"`
}

type setClientActiveRequest struct {
	Active *bool `json:"active"`
}

const listClientsColumns = `clients.*,
	(SELECT COUNT(*) FROM client_payment_methods
	 JOIN payment_methods ON payment_methods.id = client_payment_methods.payment_method_id
	 WHERE client_payment_methods.client_id = clients.id AND client_payment_methods.active = true
	   AND payment_methods.active = true) AS active_method_count`

func (h ClientHandler) List(w http.ResponseWriter, r *http.Request) {
	clients := []clientListItem{}
	err := h.DB.Model(&models.Client{}).Select(listClientsColumns).Order("clients.created_at DESC").Scan(&clients).Error
	if err != nil {
		log.Printf("list clients: %v", err)
		writeError(w, http.StatusInternalServerError, "could not load clients")
		return
	}
	writeJSON(w, http.StatusOK, clients)
}

// Create registers a client, its login account, its first API key, its callback secret and all payment methods.
// The temporary password, the API key and the callback secret are returned only once and are never stored in plain text.
// The client must change the password on first login.
func (h ClientHandler) Create(w http.ResponseWriter, r *http.Request) {
	var request createClientRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	request.Name = strings.TrimSpace(request.Name)
	request.Email = strings.ToLower(strings.TrimSpace(request.Email))
	request.ContactFirstName = strings.TrimSpace(request.ContactFirstName)
	request.ContactLastName = strings.TrimSpace(request.ContactLastName)

	if request.Name == "" || request.ContactFirstName == "" || request.ContactLastName == "" {
		writeError(w, http.StatusBadRequest, "name, contact first name and contact last name are required")
		return
	}
	if _, err := mail.ParseAddress(request.Email); err != nil {
		writeError(w, http.StatusBadRequest, "invalid email")
		return
	}

	var existingCount int64
	err := h.DB.Model(&models.Client{}).Where("name = ? OR email = ?", request.Name, request.Email).Count(&existingCount).Error
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not check existing clients")
		return
	}
	if existingCount > 0 {
		writeError(w, http.StatusConflict, "client with this name or email already exists")
		return
	}

	callbackSecret := callback.GenerateSecret()
	encryptedSecret, err := callback.Encrypt(h.EncryptionKey, callbackSecret)
	if err != nil {
		log.Printf("create client: encrypt callback secret: %v", err)
		writeError(w, http.StatusInternalServerError, "could not create client")
		return
	}

	temporaryPassword := generateTemporaryPassword()
	keycloakUserID, err := h.Keycloak.CreateUser(r.Context(), keycloak.NewUser{
		Email:             request.Email,
		FirstName:         request.ContactFirstName,
		LastName:          request.ContactLastName,
		TemporaryPassword: temporaryPassword,
		Group:             "merchants",
	})
	if errors.Is(err, keycloak.ErrUserAlreadyExists) {
		writeError(w, http.StatusConflict, "login account with this email already exists")
		return
	}
	if err != nil {
		log.Printf("create client: %v", err)
		writeError(w, http.StatusInternalServerError, "could not create login account")
		return
	}

	superAdmin, _ := auth.UserFromContext(r.Context())
	client := models.Client{
		MerchantID:              generateMerchantID(),
		Name:                    request.Name,
		Email:                   request.Email,
		ContactFirstName:        request.ContactFirstName,
		ContactLastName:         request.ContactLastName,
		CallbackSecretEncrypted: encryptedSecret,
		Active:                  true,
		KeycloakUserID:          keycloakUserID,
		CreatedByUserID:         superAdmin.ID,
	}
	generatedKey := apikey.Generate()

	err = h.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&client).Error; err != nil {
			return err
		}

		key := models.ApiKey{
			ClientID:  client.ID,
			KeyPrefix: generatedKey.Prefix,
			KeyHash:   generatedKey.Hash,
			Status:    models.ApiKeyActive,
		}
		if err := tx.Create(&key).Error; err != nil {
			return err
		}

		var methods []models.PaymentMethod
		if err := tx.Where("active = ?", true).Find(&methods).Error; err != nil {
			return err
		}
		for _, method := range methods {
			link := models.ClientPaymentMethod{ClientID: client.ID, PaymentMethodID: method.ID, Active: true}
			if err := tx.Create(&link).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		log.Printf("create client: save: %v", err)
		h.deleteKeycloakUser(r, keycloakUserID)
		writeError(w, http.StatusInternalServerError, "could not save client")
		return
	}

	log.Printf("client %d (%s) registered by user %s", client.ID, client.Name, superAdmin.ID)
	audit.Log(h.DB, models.AuditEvent{
		EventType:  audit.EventClientCreated,
		ActorType:  audit.ActorSuperAdmin,
		ActorID:    superAdmin.ID,
		EntityType: audit.EntityClient,
		EntityID:   clientEntityID(client.ID),
		Origin:     audit.Origin(r),
		Details:    client.MerchantID,
	})
	writeJSON(w, http.StatusCreated, createClientResponse{
		Client:            client,
		TemporaryPassword: temporaryPassword,
		ApiKey:            generatedKey.FullKey,
		CallbackSecret:    callbackSecret,
	})
}

// SetActive activates or deactivates a client and blocks or allows its login.
func (h ClientHandler) SetActive(w http.ResponseWriter, r *http.Request) {
	clientID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid client id")
		return
	}

	var request setClientActiveRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil || request.Active == nil {
		writeError(w, http.StatusBadRequest, "active is required")
		return
	}

	var client models.Client
	err = h.DB.First(&client, clientID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		writeError(w, http.StatusNotFound, "client not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load client")
		return
	}

	if err := h.Keycloak.SetUserEnabled(r.Context(), client.KeycloakUserID, *request.Active); err != nil {
		log.Printf("set client %d active: keycloak: %v", client.ID, err)
		writeError(w, http.StatusInternalServerError, "could not update login account")
		return
	}
	if err := h.DB.Model(&client).Update("active", *request.Active).Error; err != nil {
		log.Printf("set client %d active: save: %v", client.ID, err)
		if err := h.Keycloak.SetUserEnabled(r.Context(), client.KeycloakUserID, client.Active); err != nil {
			log.Printf("set client %d active: could not restore keycloak user: %v", client.ID, err)
		}
		writeError(w, http.StatusInternalServerError, "could not save client")
		return
	}

	superAdmin, _ := auth.UserFromContext(r.Context())
	log.Printf("client %d (%s) active=%t set by user %s", client.ID, client.Name, *request.Active, superAdmin.ID)
	audit.Log(h.DB, models.AuditEvent{
		EventType:  audit.EventClientActiveChanged,
		ActorType:  audit.ActorSuperAdmin,
		ActorID:    superAdmin.ID,
		EntityType: audit.EntityClient,
		EntityID:   clientEntityID(client.ID),
		Origin:     audit.Origin(r),
		Details:    "active=" + strconv.FormatBool(*request.Active),
	})
	w.WriteHeader(http.StatusNoContent)
}

// Keeps Keycloak and the PSP database consistent when registration fails halfway.
func (h ClientHandler) deleteKeycloakUser(r *http.Request, keycloakUserID string) {
	if err := h.Keycloak.DeleteUser(r.Context(), keycloakUserID); err != nil {
		log.Printf("create client: could not delete keycloak user %s: %v", keycloakUserID, err)
	}
}

func generateMerchantID() string {
	return "mch_" + strings.ToLower(rand.Text())
}

// rand.Text returns 26 random characters (A-Z, 2-7). Lowercased, it must still contain
// a digit and a letter to satisfy the realm password policy, so retry in the rare case it does not.
func generateTemporaryPassword() string {
	for {
		password := strings.ToLower(rand.Text())
		hasDigit := strings.ContainsAny(password, "234567")
		hasLetter := strings.ContainsAny(password, "abcdefghijklmnopqrstuvwxyz")
		if hasDigit && hasLetter {
			return password
		}
	}
}
