package api

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/mail"
	"strings"

	"gorm.io/gorm"

	"psp/internal/apikey"
	"psp/internal/auth"
	"psp/internal/keycloak"
	"psp/internal/models"
)

type ClientHandler struct {
	DB       *gorm.DB
	Keycloak *keycloak.AdminClient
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
}

func (h ClientHandler) List(w http.ResponseWriter, r *http.Request) {
	var clients []models.Client
	if err := h.DB.Order("created_at DESC").Find(&clients).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not load clients")
		return
	}
	writeJSON(w, http.StatusOK, clients)
}

// Create registers a client, its login account and its first API key. The temporary password and
// the API key are returned only once and are never stored in plain text. The client must change
// the password on first login.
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
		MerchantID:       generateMerchantID(),
		Name:             request.Name,
		Email:            request.Email,
		ContactFirstName: request.ContactFirstName,
		ContactLastName:  request.ContactLastName,
		Active:           true,
		KeycloakUserID:   keycloakUserID,
		CreatedByUserID:  superAdmin.ID,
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
		return tx.Create(&key).Error
	})
	if err != nil {
		log.Printf("create client: save: %v", err)
		h.deleteKeycloakUser(r, keycloakUserID)
		writeError(w, http.StatusInternalServerError, "could not save client")
		return
	}

	log.Printf("client %d (%s) registered by user %s", client.ID, client.Name, superAdmin.ID)
	writeJSON(w, http.StatusCreated, createClientResponse{
		Client:            client,
		TemporaryPassword: temporaryPassword,
		ApiKey:            generatedKey.FullKey,
	})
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
