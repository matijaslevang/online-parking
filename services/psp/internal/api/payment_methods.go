package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"psp/internal/auth"
	"psp/internal/models"
)

var (
	errMethodNotFound   = errors.New("payment method not found")
	errLastActiveMethod = errors.New("at least one payment method must stay active")
)

type PaymentMethodHandler struct {
	DB *gorm.DB
}

type clientPaymentMethodItem struct {
	PaymentMethodID uint   `json:"paymentMethodId"`
	Code            string `json:"code"`
	DisplayName     string `json:"displayName"`
	Active          bool   `json:"active"`
}

type setMethodActiveRequest struct {
	Active *bool `json:"active"`
}

const listMethodsColumns = `payment_methods.id AS payment_method_id,
	payment_methods.code,
	payment_methods.display_name,
	client_payment_methods.active`

// List returns the payment methods of the logged-in client.
func (h PaymentMethodHandler) List(w http.ResponseWriter, r *http.Request) {
	client, found := h.loggedInClient(w, r)
	if !found {
		return
	}

	items := []clientPaymentMethodItem{}
	err := h.DB.Table("client_payment_methods").
		Select(listMethodsColumns).
		Joins("JOIN payment_methods ON payment_methods.id = client_payment_methods.payment_method_id").
		Where("client_payment_methods.client_id = ?", client.ID).
		Order("payment_methods.id").
		Scan(&items).Error
	if err != nil {
		log.Printf("list payment methods: %v", err)
		writeError(w, http.StatusInternalServerError, "could not load payment methods")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

// SetActive turns one payment method of the logged-in client on or off.
// The client row is locked so two parallel requests cannot switch off the last two active methods.
func (h PaymentMethodHandler) SetActive(w http.ResponseWriter, r *http.Request) {
	client, found := h.loggedInClient(w, r)
	if !found {
		return
	}

	methodID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid payment method id")
		return
	}

	var request setMethodActiveRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil || request.Active == nil {
		writeError(w, http.StatusBadRequest, "active is required")
		return
	}

	err = h.DB.Transaction(func(tx *gorm.DB) error {
		var lockedClient models.Client
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&lockedClient, client.ID).Error; err != nil {
			return err
		}

		var link models.ClientPaymentMethod
		err := tx.Where("client_id = ? AND payment_method_id = ?", client.ID, methodID).First(&link).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errMethodNotFound
		}
		if err != nil {
			return err
		}

		if !*request.Active && link.Active {
			var otherActiveCount int64
			err := tx.Model(&models.ClientPaymentMethod{}).
				Where("client_id = ? AND active = ? AND id <> ?", client.ID, true, link.ID).
				Count(&otherActiveCount).Error
			if err != nil {
				return err
			}
			if otherActiveCount == 0 {
				return errLastActiveMethod
			}
		}

		return tx.Model(&link).Update("active", *request.Active).Error
	})
	if errors.Is(err, errMethodNotFound) {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	if errors.Is(err, errLastActiveMethod) {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	if err != nil {
		log.Printf("set payment method %d active for client %d: %v", methodID, client.ID, err)
		writeError(w, http.StatusInternalServerError, "could not update payment method")
		return
	}

	log.Printf("client %d set payment method %d active=%t", client.ID, methodID, *request.Active)
	w.WriteHeader(http.StatusNoContent)
}

func (h PaymentMethodHandler) loggedInClient(w http.ResponseWriter, r *http.Request) (models.Client, bool) {
	user, _ := auth.UserFromContext(r.Context())

	var client models.Client
	err := h.DB.Where("keycloak_user_id = ?", user.ID).First(&client).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		writeError(w, http.StatusNotFound, "client not found")
		return models.Client{}, false
	}
	if err != nil {
		log.Printf("load logged-in client: %v", err)
		writeError(w, http.StatusInternalServerError, "could not load client")
		return models.Client{}, false
	}
	return client, true
}
