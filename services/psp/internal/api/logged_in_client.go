package api

import (
	"errors"
	"log"
	"net/http"

	"gorm.io/gorm"

	"psp/internal/auth"
	"psp/internal/models"
)

// Finds the client of the logged-in user. The token subject equals clients.keycloak_user_id.
// On failure it writes the error response and returns false.
func loggedInClient(db *gorm.DB, w http.ResponseWriter, r *http.Request) (models.Client, bool) {
	user, _ := auth.UserFromContext(r.Context())

	var client models.Client
	err := db.Where("keycloak_user_id = ?", user.ID).First(&client).Error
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
