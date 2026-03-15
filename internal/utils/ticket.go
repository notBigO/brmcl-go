package utils

import (
	"fmt"
	"math/rand"
	"time"
)

// GenerateTicketNumber creates a unique ticket number in Bangalore Metro format
// Format: BMTC-YYYYMMDD-XXXXXX
func GenerateTicketNumber() string {
	now := time.Now()
	random := rand.Intn(999999)
	return fmt.Sprintf("BMRC%s%06d", now.Format("20060102"), random)
}

// CalculateFare computes the fare based on Bangalore Metro's slab system
// Bangalore Metro fare structure (as of 2024):
// 0-2 stations: ₹10
// 3-5 stations: ₹20
// 6-8 stations: ₹30
// 9-12 stations: ₹40
// 13-18 stations: ₹50
// 19+ stations: ₹60
func CalculateFare(stationCount int) float64 {
	switch {
	case stationCount <= 2:
		return 10.0
	case stationCount <= 5:
		return 20.0
	case stationCount <= 8:
		return 30.0
	case stationCount <= 12:
		return 40.0
	case stationCount <= 18:
		return 50.0
	default:
		return 60.0
	}
}

// CalculateCancellationRefund computes refund based on Bangalore Metro cancellation policy
// >4 hours before departure: 75% refund
// 1-4 hours before departure: 50% refund
// <1 hour before departure: no refund
func CalculateCancellationRefund(fare float64, departureTime time.Time) float64 {
	now := time.Now()
	hoursUntilDeparture := departureTime.Sub(now).Hours()

	switch {
	case hoursUntilDeparture > 4:
		return fare * 0.75
	case hoursUntilDeparture >= 1:
		return fare * 0.50
	default:
		return 0
	}
}
