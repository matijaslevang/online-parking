package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"gorm.io/gorm"

	"parking/internal/models"
)

type ParkingLocationHandler struct {
	DB *gorm.DB
}

type parkingLocationResponse struct {
	ID                      uint               `json:"id"`
	Name                    string             `json:"name"`
	Street                  string             `json:"street"`
	StreetFrom              string             `json:"streetFrom"`
	StreetTo                string             `json:"streetTo"`
	ZoneType                string             `json:"zoneType"`
	LotCodes                []string           `json:"lotCodes"`
	Geometry                json.RawMessage    `json:"geometry"`
	GeometryApproximate     bool               `json:"geometryApproximate"`
	SourceDocument          string             `json:"sourceDocument"`
	Verified                bool               `json:"verified"`
	Description             string             `json:"description"`
	TimeZone                string             `json:"timeZone"`
	Currency                string             `json:"currency"`
	MinDurationMinutes      int                `json:"minDurationMinutes"`
	MaxDurationMinutes      int                `json:"maxDurationMinutes"`
	MaxTotalDurationMinutes int                `json:"maxTotalDurationMinutes"`
	ExtensionAllowed        bool               `json:"extensionAllowed"`
	MaxExtensionCount       int                `json:"maxExtensionCount"`
	ChargingStartMinute     int                `json:"chargingStartMinute"`
	ChargingEndMinute       int                `json:"chargingEndMinute"`
	RateBands               []rateBandResponse `json:"rateBands"`
}

type rateBandResponse struct {
	StartMinute int    `json:"startMinute"`
	EndMinute   int    `json:"endMinute"`
	UnitMinutes int    `json:"unitMinutes"`
	AmountMinor int64  `json:"amountMinor"`
	Currency    string `json:"currency"`
}

func (h ParkingLocationHandler) List(w http.ResponseWriter, r *http.Request) {
	var locations []models.ParkingLocation
	err := h.DB.
		Preload("RateBands", func(db *gorm.DB) *gorm.DB { return db.Order("start_minute") }).
		Where("active = ?", true).
		Order("name").
		Find(&locations).Error
	if err != nil {
		log.Printf("list parking locations: %v", err)
		writeError(w, http.StatusInternalServerError, "could not load parking locations")
		return
	}

	response := make([]parkingLocationResponse, 0, len(locations))
	for _, location := range locations {
		response = append(response, toParkingLocationResponse(location))
	}
	writeJSON(w, http.StatusOK, response)
}

func (h ParkingLocationHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "parking location not found")
		return
	}

	var location models.ParkingLocation
	err := h.DB.
		Preload("RateBands", func(db *gorm.DB) *gorm.DB { return db.Order("start_minute") }).
		Where("id = ? AND active = ?", id, true).
		First(&location).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		writeError(w, http.StatusNotFound, "parking location not found")
		return
	}
	if err != nil {
		log.Printf("load parking location %d: %v", id, err)
		writeError(w, http.StatusInternalServerError, "could not load parking location")
		return
	}

	writeJSON(w, http.StatusOK, toParkingLocationResponse(location))
}

func toParkingLocationResponse(location models.ParkingLocation) parkingLocationResponse {
	bands := make([]rateBandResponse, 0, len(location.RateBands))
	for _, band := range location.RateBands {
		bands = append(bands, rateBandResponse{
			StartMinute: band.StartMinute,
			EndMinute:   band.EndMinute,
			UnitMinutes: band.UnitMinutes,
			AmountMinor: band.AmountMinor,
			Currency:    band.Currency,
		})
	}

	lotCodes := []string{}
	if location.LotCodes != "" {
		lotCodes = strings.Split(location.LotCodes, ",")
	}
	geometry := json.RawMessage("null")
	if location.Geometry != "" {
		geometry = json.RawMessage(location.Geometry)
	}

	return parkingLocationResponse{
		ID:                      location.ID,
		Name:                    location.Name,
		Street:                  location.Street,
		StreetFrom:              location.StreetFrom,
		StreetTo:                location.StreetTo,
		ZoneType:                location.ZoneType,
		LotCodes:                lotCodes,
		Geometry:                geometry,
		GeometryApproximate:     location.GeometryApproximate,
		SourceDocument:          location.SourceDocument,
		Verified:                location.Verified,
		Description:             location.Description,
		TimeZone:                location.TimeZone,
		Currency:                location.Currency,
		MinDurationMinutes:      location.MinDurationMinutes,
		MaxDurationMinutes:      location.MaxDurationMinutes,
		MaxTotalDurationMinutes: location.MaxTotalDurationMinutes,
		ExtensionAllowed:        location.ExtensionAllowed,
		MaxExtensionCount:       location.MaxExtensionCount,
		ChargingStartMinute:     location.ChargingStartMinute,
		ChargingEndMinute:       location.ChargingEndMinute,
		RateBands:               bands,
	}
}
