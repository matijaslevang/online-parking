package database

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"parking/internal/models"
)

// Built by cmd/import-zones from the JKP Parking servis Novi Sad street lists and OpenStreetMap.
//
//go:embed data/parking_sections.geojson
var parkingSectionsGeoJSON []byte

const illustrativeSourceDocument = "Illustrative development catalogue"

// zoneRule holds the rules shared by every street section of a zone.
// Prices are from parkingns.rs (December 2026), in minor units (100 = 1.00 RSD).
// The official charging hours are 7–21 on weekdays and 7–14 on Saturday; a location
// has one daily window, so 7–21 is used for every day.
type zoneRule struct {
	hourlyPriceMinor        int64
	minDurationMinutes      int
	maxDurationMinutes      int
	maxTotalDurationMinutes int
	maxExtensionCount       int
}

var zoneRules = map[string]zoneRule{
	// Ekstra zone: at most 60 minutes, then the car must leave.
	"EXTRA": {hourlyPriceMinor: 10000, minDurationMinutes: 15, maxDurationMinutes: 60, maxTotalDurationMinutes: 60, maxExtensionCount: 0},
	// Red zone: at most 120 minutes in total.
	"RED": {hourlyPriceMinor: 6000, minDurationMinutes: 15, maxDurationMinutes: 120, maxTotalDurationMinutes: 120, maxExtensionCount: 1},
	// Blue and white zones have no official time limit; these limits keep a single purchase reasonable.
	"BLUE":  {hourlyPriceMinor: 5000, minDurationMinutes: 15, maxDurationMinutes: 240, maxTotalDurationMinutes: 840, maxExtensionCount: 3},
	"WHITE": {hourlyPriceMinor: 3000, minDurationMinutes: 15, maxDurationMinutes: 480, maxTotalDurationMinutes: 840, maxExtensionCount: 2},
}

type sectionCollection struct {
	Imported string           `json:"imported"`
	Features []sectionFeature `json:"features"`
}

type sectionFeature struct {
	Properties struct {
		Name        string   `json:"name"`
		Zone        string   `json:"zone"`
		Street      string   `json:"street"`
		From        string   `json:"from"`
		To          string   `json:"to"`
		Detail      string   `json:"detail"`
		LotCodes    []string `json:"lotCodes"`
		Approximate bool     `json:"approximate"`
	} `json:"properties"`
	Geometry json.RawMessage `json:"geometry"`
}

// Seed loads the official parking sections. New sections are created with the rules of their zone.
// For existing sections only the imported data (zone, street, map geometry) is refreshed, so
// rules a developer changed locally are kept. The old illustrative locations are deactivated;
// they stay in the database because orders and sessions refer to them.
func Seed(db *gorm.DB) error {
	locations, err := officialLocations()
	if err != nil {
		return err
	}

	return db.Transaction(func(tx *gorm.DB) error {
		err := tx.Model(&models.ParkingLocation{}).
			Where("source_document = ?", illustrativeSourceDocument).
			Update("active", false).Error
		if err != nil {
			return err
		}
		for _, location := range locations {
			if err := seedLocation(tx, location); err != nil {
				return err
			}
		}
		return nil
	})
}

func seedLocation(db *gorm.DB, location models.ParkingLocation) error {
	var existing models.ParkingLocation
	result := db.Where("name = ?", location.Name).Limit(1).Find(&existing)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return db.Create(&location).Error
	}

	return db.Model(&existing).Updates(map[string]any{
		"street":               location.Street,
		"street_from":          location.StreetFrom,
		"street_to":            location.StreetTo,
		"zone_type":            location.ZoneType,
		"lot_codes":            location.LotCodes,
		"geometry":             location.Geometry,
		"geometry_approximate": location.GeometryApproximate,
		"source_document":      location.SourceDocument,
	}).Error
}

func officialLocations() ([]models.ParkingLocation, error) {
	var collection sectionCollection
	if err := json.Unmarshal(parkingSectionsGeoJSON, &collection); err != nil {
		return nil, fmt.Errorf("read parking sections: %w", err)
	}

	sourceDocument := "JKP Parking servis Novi Sad zone lists (parkingns.rs), imported " + collection.Imported
	locations := make([]models.ParkingLocation, 0, len(collection.Features))
	for _, feature := range collection.Features {
		properties := feature.Properties
		rule, found := zoneRules[properties.Zone]
		if !found {
			return nil, fmt.Errorf("parking section %q has unknown zone %q", properties.Name, properties.Zone)
		}

		geometry := ""
		if string(feature.Geometry) != "null" {
			geometry = string(feature.Geometry)
		}

		locations = append(locations, models.ParkingLocation{
			Name:                    properties.Name,
			Street:                  properties.Street,
			StreetFrom:              properties.From,
			StreetTo:                properties.To,
			ZoneType:                properties.Zone,
			LotCodes:                strings.Join(properties.LotCodes, ","),
			Geometry:                geometry,
			GeometryApproximate:     properties.Approximate,
			SourceDocument:          sourceDocument,
			Verified:                true,
			Description:             properties.Detail,
			TimeZone:                "Europe/Belgrade",
			Active:                  true,
			Currency:                "RSD",
			MinDurationMinutes:      rule.minDurationMinutes,
			MaxDurationMinutes:      rule.maxDurationMinutes,
			MaxTotalDurationMinutes: rule.maxTotalDurationMinutes,
			ExtensionAllowed:        rule.maxExtensionCount > 0,
			MaxExtensionCount:       rule.maxExtensionCount,
			ChargingStartMinute:     minutes(7, 0),
			ChargingEndMinute:       minutes(21, 0),
			RateBands: []models.RateBand{
				{StartMinute: minutes(7, 0), EndMinute: minutes(21, 0), UnitMinutes: 60, AmountMinor: rule.hourlyPriceMinor, Currency: "RSD"},
			},
		})
	}
	return locations, nil
}

func minutes(hour int, minute int) int {
	return hour*60 + minute
}
