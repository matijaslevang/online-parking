package database

import (
	"errors"

	"gorm.io/gorm"

	"parking/internal/models"
)

// Seed inserts development defaults only when their stable display name is absent.
// It never overwrites, deactivates, or deletes a location a developer has already
// created or edited in the local database.
// Prices are a local price list in minor units (100 = 1.00 RSD). The billing formula and currency policy are still open.
func Seed(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		for _, location := range defaultLocations() {
			if err := seedLocation(tx, location); err != nil {
				return err
			}
		}
		return nil
	})
}

func seedLocation(db *gorm.DB, location models.ParkingLocation) error {
	var existing models.ParkingLocation
	err := db.Where("name = ?", location.Name).First(&existing).Error
	if err == nil {
		return nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	return db.Create(&location).Error
}

func defaultLocations() []models.ParkingLocation {
	return append(legacyDefaultLocations(), newerDefaultLocations()...)
}

func legacyDefaultLocations() []models.ParkingLocation {
	return []models.ParkingLocation{
		{
			Name: "Zmaj Jovina, Dunavska – Modene", Street: "Zmaj Jovina", StreetFrom: "Dunavska", StreetTo: "Modene", ZoneType: "EXTRA",
			SourceDocument: "Illustrative development catalogue", Verified: false, Description: "Illustrative central street range for development; not an official parking boundary.", TimeZone: "Europe/Belgrade", Active: true, Currency: "RSD",
			MinDurationMinutes: 30, MaxDurationMinutes: 120, MaxTotalDurationMinutes: 180, ExtensionAllowed: true, MaxExtensionCount: 2, ChargingStartMinute: minutes(7, 0), ChargingEndMinute: minutes(21, 0),
			RateBands: []models.RateBand{{StartMinute: minutes(7, 0), EndMinute: minutes(19, 0), UnitMinutes: 60, AmountMinor: 12000, Currency: "RSD"}, {StartMinute: minutes(19, 0), EndMinute: minutes(21, 0), UnitMinutes: 60, AmountMinor: 6000, Currency: "RSD"}},
		},
		{
			Name: "Kralja Aleksandra, Futoška – Bulevar oslobođenja", Street: "Kralja Aleksandra", StreetFrom: "Futoška", StreetTo: "Bulevar oslobođenja", ZoneType: "RED",
			SourceDocument: "Illustrative development catalogue", Verified: false, Description: "Illustrative central street range for development; not an official parking boundary.", TimeZone: "Europe/Belgrade", Active: true, Currency: "RSD",
			MinDurationMinutes: 60, MaxDurationMinutes: 180, MaxTotalDurationMinutes: 180, ExtensionAllowed: false, MaxExtensionCount: 0, ChargingStartMinute: minutes(8, 0), ChargingEndMinute: minutes(20, 0),
			RateBands: []models.RateBand{{StartMinute: minutes(8, 0), EndMinute: minutes(20, 0), UnitMinutes: 60, AmountMinor: 6000, Currency: "RSD"}},
		},
		{
			Name: "Bulevar oslobođenja, Futoški put – Maksima Gorkog", Street: "Bulevar oslobođenja", StreetFrom: "Futoški put", StreetTo: "Maksima Gorkog", ZoneType: "BLUE",
			SourceDocument: "Illustrative development catalogue", Verified: false, Description: "Illustrative boulevard range for development; not an official parking boundary.", TimeZone: "Europe/Belgrade", Active: true, Currency: "RSD",
			MinDurationMinutes: 60, MaxDurationMinutes: 480, MaxTotalDurationMinutes: 1440, ExtensionAllowed: true, MaxExtensionCount: 3, ChargingStartMinute: minutes(0, 0), ChargingEndMinute: minutes(24, 0),
			RateBands: []models.RateBand{{StartMinute: minutes(0, 0), EndMinute: minutes(24, 0), UnitMinutes: 60, AmountMinor: 6000, Currency: "RSD"}},
		},
		{
			Name: "Miše Dimitrijevića, Braće Ribnikar – Cara Dušana", Street: "Miše Dimitrijevića", StreetFrom: "Braće Ribnikar", StreetTo: "Cara Dušana", ZoneType: "WHITE",
			SourceDocument: "Illustrative development catalogue", Verified: false, Description: "Illustrative residential street range for development; not an official parking boundary.", TimeZone: "Europe/Belgrade", Active: true, Currency: "RSD",
			MinDurationMinutes: 60, MaxDurationMinutes: 240, MaxTotalDurationMinutes: 480, ExtensionAllowed: true, MaxExtensionCount: 1, ChargingStartMinute: minutes(8, 0), ChargingEndMinute: minutes(20, 0),
			RateBands: []models.RateBand{{StartMinute: minutes(8, 0), EndMinute: minutes(20, 0), UnitMinutes: 60, AmountMinor: 6000, Currency: "RSD"}},
		},
		{
			Name: "Ilije Ognjanovića – Modene do Ise Bajića", Street: "Ilije Ognjanovića", StreetFrom: "Modene", StreetTo: "Ise Bajića", ZoneType: "EXTRA",
			SourceDocument: "Illustrative development catalogue", Verified: false, Description: "Illustrative central street range for development; not an official parking boundary.", TimeZone: "Europe/Belgrade", Active: true, Currency: "RSD",
			MinDurationMinutes: 30, MaxDurationMinutes: 120, MaxTotalDurationMinutes: 180, ExtensionAllowed: true, MaxExtensionCount: 2, ChargingStartMinute: minutes(7, 0), ChargingEndMinute: minutes(21, 0),
			RateBands: []models.RateBand{{StartMinute: minutes(7, 0), EndMinute: minutes(19, 0), UnitMinutes: 60, AmountMinor: 12000, Currency: "RSD"}, {StartMinute: minutes(19, 0), EndMinute: minutes(21, 0), UnitMinutes: 60, AmountMinor: 6000, Currency: "RSD"}},
		},
	}
}

func newerDefaultLocations() []models.ParkingLocation {
	return []models.ParkingLocation{
		{
			Name:                    "Bulevar cara Lazara – Bulevar oslobođenja do Šekspirove",
			Street:                  "Bulevar cara Lazara",
			StreetFrom:              "Bulevar oslobođenja",
			StreetTo:                "Šekspirova",
			ZoneType:                "EXTRA",
			SourceDocument:          "Illustrative development catalogue",
			Verified:                false,
			Description:             "Illustrative boulevard segment for development; not an official parking boundary.",
			TimeZone:                "Europe/Belgrade",
			Active:                  true,
			Currency:                "RSD",
			MinDurationMinutes:      30,
			MaxDurationMinutes:      180,
			MaxTotalDurationMinutes: 360,
			ExtensionAllowed:        true,
			MaxExtensionCount:       2,
			ChargingStartMinute:     minutes(0, 0),
			ChargingEndMinute:       minutes(24, 0),
			RateBands: []models.RateBand{
				{StartMinute: minutes(0, 0), EndMinute: minutes(24, 0), UnitMinutes: 60, AmountMinor: 12000, Currency: "RSD"},
			},
		},
		{
			Name:                    "Bulevar Evrope – Bulevar patrijarha Pavla do Futoškog puta",
			Street:                  "Bulevar Evrope",
			StreetFrom:              "Bulevar patrijarha Pavla",
			StreetTo:                "Futoški put",
			ZoneType:                "BLUE",
			SourceDocument:          "Illustrative development catalogue",
			Verified:                false,
			Description:             "Illustrative boulevard segment for development; not an official parking boundary.",
			TimeZone:                "Europe/Belgrade",
			Active:                  true,
			Currency:                "RSD",
			MinDurationMinutes:      60,
			MaxDurationMinutes:      240,
			MaxTotalDurationMinutes: 480,
			ExtensionAllowed:        true,
			MaxExtensionCount:       2,
			ChargingStartMinute:     minutes(0, 0),
			ChargingEndMinute:       minutes(24, 0),
			RateBands: []models.RateBand{
				{StartMinute: minutes(0, 0), EndMinute: minutes(24, 0), UnitMinutes: 60, AmountMinor: 6000, Currency: "RSD"},
			},
		},
		{
			Name:                    "Bulevar patrijarha Pavla – Bulevar cara Lazara do Futoškog puta",
			Street:                  "Bulevar patrijarha Pavla",
			StreetFrom:              "Bulevar cara Lazara",
			StreetTo:                "Futoški put",
			ZoneType:                "RED",
			SourceDocument:          "Illustrative development catalogue",
			Verified:                false,
			Description:             "Illustrative boulevard segment for development; not an official parking boundary.",
			TimeZone:                "Europe/Belgrade",
			Active:                  true,
			Currency:                "RSD",
			MinDurationMinutes:      60,
			MaxDurationMinutes:      480,
			MaxTotalDurationMinutes: 1440,
			ExtensionAllowed:        true,
			MaxExtensionCount:       3,
			ChargingStartMinute:     minutes(0, 0),
			ChargingEndMinute:       minutes(24, 0),
			RateBands: []models.RateBand{
				{StartMinute: minutes(0, 0), EndMinute: minutes(24, 0), UnitMinutes: 60, AmountMinor: 6000, Currency: "RSD"},
			},
		},
		{
			Name:                    "Narodnog fronta – Bulevar oslobođenja do Šekspirove",
			Street:                  "Narodnog fronta",
			StreetFrom:              "Bulevar oslobođenja",
			StreetTo:                "Šekspirova",
			ZoneType:                "RED",
			SourceDocument:          "Illustrative development catalogue",
			Verified:                false,
			Description:             "Illustrative boulevard segment for development; not an official parking boundary.",
			TimeZone:                "Europe/Belgrade",
			Active:                  true,
			Currency:                "RSD",
			MinDurationMinutes:      60,
			MaxDurationMinutes:      240,
			MaxTotalDurationMinutes: 480,
			ExtensionAllowed:        true,
			MaxExtensionCount:       1,
			ChargingStartMinute:     minutes(0, 0),
			ChargingEndMinute:       minutes(24, 0),
			RateBands: []models.RateBand{
				{StartMinute: minutes(0, 0), EndMinute: minutes(24, 0), UnitMinutes: 60, AmountMinor: 6000, Currency: "RSD"},
			},
		},
		{
			Name:                    "Beogradski kej – Marka Miljanova do Bulevara despota Stefana",
			Street:                  "Beogradski kej",
			StreetFrom:              "Marka Miljanova",
			StreetTo:                "Bulevar despota Stefana",
			ZoneType:                "WHITE",
			SourceDocument:          "Illustrative development catalogue",
			Verified:                false,
			Description:             "Illustrative quay segment for development; not an official parking boundary.",
			TimeZone:                "Europe/Belgrade",
			Active:                  true,
			Currency:                "RSD",
			MinDurationMinutes:      30,
			MaxDurationMinutes:      240,
			MaxTotalDurationMinutes: 480,
			ExtensionAllowed:        true,
			MaxExtensionCount:       2,
			ChargingStartMinute:     minutes(0, 0),
			ChargingEndMinute:       minutes(24, 0),
			RateBands: []models.RateBand{
				{StartMinute: minutes(0, 0), EndMinute: minutes(24, 0), UnitMinutes: 60, AmountMinor: 6000, Currency: "RSD"},
			},
		},
	}
}

func minutes(hour int, minute int) int {
	return hour*60 + minute
}
