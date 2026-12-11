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
// prices every minute using the matching local-time rate band. Each band charges its share of
// the unit price for the minutes spent in it, rounded up to a whole minor unit.
func ValidateAndPrice(location models.ParkingLocation, durationMinutes int, startsAt time.Time) (int64, error) {
	if durationMinutes < location.MinDurationMinutes || durationMinutes > location.MaxDurationMinutes || durationMinutes <= 0 {
		return 0, ErrInvalidDuration
	}
	localTimeZone, err := time.LoadLocation(location.TimeZone)
	if err != nil {
		return 0, ErrOutsideCharging
	}

	minutesPerBand := make([]int64, len(location.RateBands))
	for minute := 0; minute < durationMinutes; minute++ {
		local := startsAt.Add(time.Duration(minute) * time.Minute).In(localTimeZone)
		minuteOfDay := local.Hour()*60 + local.Minute()
		if minuteOfDay < location.ChargingStartMinute || minuteOfDay >= location.ChargingEndMinute {
			return 0, ErrOutsideCharging
		}
		bandIndex, found := rateBandAt(location.RateBands, minuteOfDay)
		if !found {
			return 0, ErrOutsideCharging
		}
		minutesPerBand[bandIndex]++
	}

	amount := int64(0)
	for bandIndex, minutes := range minutesPerBand {
		band := location.RateBands[bandIndex]
		if minutes == 0 {
			continue
		}
		if band.Currency != location.Currency || band.UnitMinutes <= 0 || band.AmountMinor <= 0 {
			return 0, ErrOutsideCharging
		}
		unitMinutes := int64(band.UnitMinutes)
		amount += (minutes*band.AmountMinor + unitMinutes - 1) / unitMinutes
	}
	return amount, nil
}

func rateBandAt(bands []models.RateBand, minuteOfDay int) (int, bool) {
	for index, band := range bands {
		if minuteOfDay >= band.StartMinute && minuteOfDay < band.EndMinute {
			return index, true
		}
	}
	return 0, false
}
