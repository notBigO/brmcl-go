package dto

import (
	"time"

	"github.com/metro/platform/internal/models"
)

type SearchScheduleRequest struct {
	SourceStationID string `form:"source_station_id" binding:"required,uuid"`
	DestStationID   string `form:"dest_station_id"   binding:"required,uuid"`
	TravelDate      string `form:"travel_date"       binding:"required"` // YYYY-MM-DD
	PassengerCount  int    `form:"passenger_count"`
}

type CreateScheduleRequest struct {
	TrainID         string `json:"train_id"          binding:"required,uuid"`
	SourceStationID string `json:"source_station_id" binding:"required,uuid"`
	DestStationID   string `json:"dest_station_id"   binding:"required,uuid"`
	DepartureTime   string `json:"departure_time"    binding:"required"` // RFC3339
	ArrivalTime     string `json:"arrival_time"      binding:"required"` // RFC3339
	Platform        string `json:"platform"`
}

type UpdateScheduleRequest struct {
	Status       *models.TrainStatus `json:"status"`
	DelayMinutes *int                `json:"delay_minutes"`
	Platform     *string             `json:"platform"`
}

type ScheduleResponse struct {
	ID              string              `json:"id"`
	TrainNumber     string              `json:"train_number"`
	Line            string              `json:"line"`
	SourceStation   StationBriefResponse `json:"source_station"`
	DestStation     StationBriefResponse `json:"dest_station"`
	DepartureTime   time.Time           `json:"departure_time"`
	ArrivalTime     time.Time           `json:"arrival_time"`
	Status          models.TrainStatus  `json:"status"`
	DelayMinutes    int                 `json:"delay_minutes"`
	AvailableSeats  int                 `json:"available_seats"`
	Platform        string              `json:"platform"`
	EstimatedFare   float64             `json:"estimated_fare"`
	DurationMinutes int                 `json:"duration_minutes"`
}

func ToScheduleResponse(s *models.TrainSchedule, fare float64) *ScheduleResponse {
	resp := &ScheduleResponse{
		ID:             s.ID.String(),
		DepartureTime:  s.DepartureTime,
		ArrivalTime:    s.ArrivalTime,
		Status:         s.Status,
		DelayMinutes:   s.DelayMinutes,
		AvailableSeats: s.AvailableSeats,
		Platform:       s.Platform,
		EstimatedFare:  fare,
		DurationMinutes: int(s.ArrivalTime.Sub(s.DepartureTime).Minutes()),
	}

	if s.Train.ID != [16]byte{} {
		resp.TrainNumber = s.Train.TrainNumber
		resp.Line = string(s.Train.Line)
	}

	if s.SourceStation.ID != [16]byte{} {
		resp.SourceStation = StationBriefResponse{
			ID:   s.SourceStation.ID.String(),
			Code: s.SourceStation.Code,
			Name: s.SourceStation.Name,
			Line: string(s.SourceStation.Line),
		}
	}

	if s.DestStation.ID != [16]byte{} {
		resp.DestStation = StationBriefResponse{
			ID:   s.DestStation.ID.String(),
			Code: s.DestStation.Code,
			Name: s.DestStation.Name,
			Line: string(s.DestStation.Line),
		}
	}

	return resp
}
