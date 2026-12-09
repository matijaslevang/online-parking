package api

import (
	"errors"
	"log"
	"net/http"

	"gorm.io/gorm"

	"parking/internal/domain"
	"parking/internal/models"
)

type VehicleHandler struct {
	DB *gorm.DB
}

type vehicleRequest struct {
	LicencePlate string `json:"licencePlate"`
	Label        string `json:"label"`
}

type vehicleResponse struct {
	ID           uint   `json:"id"`
	LicencePlate string `json:"licencePlate"`
	Label        string `json:"label"`
	CreatedAt    string `json:"createdAt"`
}

func (h VehicleHandler) List(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}

	var vehicles []models.Vehicle
	err := h.DB.Where("owner_user_id = ?", user.ID).Order("created_at DESC").Find(&vehicles).Error
	if err != nil {
		log.Printf("list vehicles for user %s: %v", user.ID, err)
		writeError(w, http.StatusInternalServerError, "could not load vehicles")
		return
	}

	response := make([]vehicleResponse, 0, len(vehicles))
	for _, vehicle := range vehicles {
		response = append(response, toVehicleResponse(vehicle))
	}
	writeJSON(w, http.StatusOK, response)
}

func (h VehicleHandler) Create(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}

	var request vehicleRequest
	if !decodeJSON(w, r, &request) {
		return
	}

	plate, label, ok := normalizeVehicle(w, request)
	if !ok {
		return
	}

	vehicle := models.Vehicle{
		OwnerUserID:  user.ID,
		LicencePlate: plate,
		Label:        label,
	}
	if err := h.DB.Create(&vehicle).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			writeError(w, http.StatusConflict, "you already saved a vehicle with this licence plate")
			return
		}
		log.Printf("create vehicle for user %s: %v", user.ID, err)
		writeError(w, http.StatusInternalServerError, "could not save vehicle")
		return
	}

	writeJSON(w, http.StatusCreated, toVehicleResponse(vehicle))
}

func (h VehicleHandler) Update(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}

	vehicle, ok := h.ownedVehicle(w, r, user.ID)
	if !ok {
		return
	}

	var request vehicleRequest
	if !decodeJSON(w, r, &request) {
		return
	}

	plate, label, ok := normalizeVehicle(w, request)
	if !ok {
		return
	}

	if plate != vehicle.LicencePlate {
		inUse, err := h.vehicleInUse(vehicle.ID)
		if err != nil {
			log.Printf("update vehicle %d: %v", vehicle.ID, err)
			writeError(w, http.StatusInternalServerError, "could not update vehicle")
			return
		}
		if inUse {
			writeError(w, http.StatusConflict, "licence plate cannot change while the vehicle has a parking purchase or session")
			return
		}
	}

	err := h.DB.Model(&vehicle).Updates(map[string]any{
		"licence_plate": plate,
		"label":         label,
	}).Error
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			writeError(w, http.StatusConflict, "you already saved a vehicle with this licence plate")
			return
		}
		log.Printf("update vehicle %d: %v", vehicle.ID, err)
		writeError(w, http.StatusInternalServerError, "could not update vehicle")
		return
	}

	vehicle.LicencePlate = plate
	vehicle.Label = label
	writeJSON(w, http.StatusOK, toVehicleResponse(vehicle))
}

func (h VehicleHandler) Delete(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}

	vehicle, ok := h.ownedVehicle(w, r, user.ID)
	if !ok {
		return
	}

	inUse, err := h.vehicleInUse(vehicle.ID)
	if err != nil {
		log.Printf("delete vehicle %d: %v", vehicle.ID, err)
		writeError(w, http.StatusInternalServerError, "could not remove vehicle")
		return
	}
	if inUse {
		writeError(w, http.StatusConflict, "vehicle cannot be removed while it has a parking purchase or session")
		return
	}

	if err := h.DB.Delete(&vehicle).Error; err != nil {
		log.Printf("delete vehicle %d: %v", vehicle.ID, err)
		writeError(w, http.StatusInternalServerError, "could not remove vehicle")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h VehicleHandler) ownedVehicle(w http.ResponseWriter, r *http.Request, ownerUserID string) (models.Vehicle, bool) {
	id, ok := parseID(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "vehicle not found")
		return models.Vehicle{}, false
	}

	var vehicle models.Vehicle
	err := h.DB.Where("id = ? AND owner_user_id = ?", id, ownerUserID).First(&vehicle).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		writeError(w, http.StatusNotFound, "vehicle not found")
		return models.Vehicle{}, false
	}
	if err != nil {
		log.Printf("load vehicle %d: %v", id, err)
		writeError(w, http.StatusInternalServerError, "could not load vehicle")
		return models.Vehicle{}, false
	}
	return vehicle, true
}

func (h VehicleHandler) vehicleInUse(vehicleID uint) (bool, error) {
	var sessionCount int64
	err := h.DB.Model(&models.ParkingSession{}).Where("vehicle_id = ?", vehicleID).Count(&sessionCount).Error
	if err != nil {
		return false, err
	}
	if sessionCount > 0 {
		return true, nil
	}

	var orderCount int64
	err = h.DB.Model(&models.ParkingOrder{}).Where("vehicle_id = ?", vehicleID).Count(&orderCount).Error
	if err != nil {
		return false, err
	}
	return orderCount > 0, nil
}

func normalizeVehicle(w http.ResponseWriter, request vehicleRequest) (string, string, bool) {
	plate, err := domain.NormalizeLicencePlate(request.LicencePlate)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid licence plate")
		return "", "", false
	}
	label, err := domain.NormalizeLabel(request.Label)
	if err != nil {
		writeError(w, http.StatusBadRequest, "vehicle label must be 40 characters or fewer")
		return "", "", false
	}
	return plate, label, true
}

func toVehicleResponse(vehicle models.Vehicle) vehicleResponse {
	return vehicleResponse{
		ID:           vehicle.ID,
		LicencePlate: vehicle.LicencePlate,
		Label:        vehicle.Label,
		CreatedAt:    vehicle.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
	}
}
