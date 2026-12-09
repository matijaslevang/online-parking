package domain

import (
	"errors"
	"time"

	"parking/internal/models"
)

var (
	ErrInvalidDuration = errors.New("duration is not allowed")
	ErrOutsideCharging = errors.New("parking is outside charging hours")
)

// ValidateAndPrice validates a purchase against the current parking-location policy and
// prices every minute using the matching local-time rate band.
func ValidateAndPrice(location models.ParkingLocation, durationMinutes int, startsAt time.Time) (int64, error) {
	if durationMinutes < location.MinDurationMinutes || durationMinutes > location.MaxDurationMinutes || durationMinutes <= 0 {
		return 0, ErrInvalidDuration
	}
	localTimeZone, err := time.LoadLocation(location.TimeZone)
	if err != nil {
		return 0, ErrOutsideCharging
	}

	amount := int64(0)
	for minute := 0; minute < durationMinutes; minute++ {
		local := startsAt.Add(time.Duration(minute) * time.Minute).In(localTimeZone)
		minuteOfDay := local.Hour()*60 + local.Minute()
		if minuteOfDay < location.ChargingStartMinute || minuteOfDay >= location.ChargingEndMinute {
			return 0, ErrOutsideCharging
		}
		band, found := rateBandAt(location.RateBands, minuteOfDay)
		if !found || band.Currency != location.Currency || band.UnitMinutes <= 0 || band.AmountMinor <= 0 || band.AmountMinor%int64(band.UnitMinutes) != 0 {
			return 0, ErrOutsideCharging
		}
		amount += band.AmountMinor / int64(band.UnitMinutes)
	}
	return amount, nil
}

func rateBandAt(bands []models.RateBand, minuteOfDay int) (models.RateBand, bool) {
	for _, band := range bands {
		if minuteOfDay >= band.StartMinute && minuteOfDay < band.EndMinute {
			return band, true
		}
	}
	return models.RateBand{}, false
}
