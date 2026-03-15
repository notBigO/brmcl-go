package dto

import (
	"time"

	"github.com/metro/platform/internal/models"
)

type BookTicketRequest struct {
	ScheduleID     string `json:"schedule_id"      binding:"required,uuid"`
	PassengerCount int    `json:"passenger_count"  binding:"required,min=1,max=6"`
}

type CancelTicketRequest struct {
	Reason string `json:"reason" binding:"required,min=5"`
}

type TicketResponse struct {
	ID             string               `json:"id"`
	TicketNumber   string               `json:"ticket_number"`
	UserID         string               `json:"user_id"`
	ScheduleID     string               `json:"schedule_id"`
	SourceStation  StationBriefResponse `json:"source_station"`
	DestStation    StationBriefResponse `json:"dest_station"`
	PassengerCount int                  `json:"passenger_count"`
	Fare           float64              `json:"fare"`
	Status         models.TicketStatus  `json:"status"`
	BookedAt       time.Time            `json:"booked_at"`
	ValidUntil     time.Time            `json:"valid_until"`
	CancelledAt    *time.Time           `json:"cancelled_at,omitempty"`
	RefundAmount   float64              `json:"refund_amount,omitempty"`
	DepartureTime  time.Time            `json:"departure_time"`
	ArrivalTime    time.Time            `json:"arrival_time"`
	TrainNumber    string               `json:"train_number"`
	Platform       string               `json:"platform"`
}

type StationBriefResponse struct {
	ID   string `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
	Line string `json:"line"`
}

func ToTicketResponse(t *models.Ticket) *TicketResponse {
	resp := &TicketResponse{
		ID:             t.ID.String(),
		TicketNumber:   t.TicketNumber,
		UserID:         t.UserID,
		ScheduleID:     t.ScheduleID,
		PassengerCount: t.PassengerCount,
		Fare:           t.Fare,
		Status:         t.Status,
		BookedAt:       t.BookedAt,
		ValidUntil:     t.ValidUntil,
		CancelledAt:    t.CancelledAt,
		RefundAmount:   t.RefundAmount,
	}

	if t.SourceStation.ID != [16]byte{} {
		resp.SourceStation = StationBriefResponse{
			ID:   t.SourceStation.ID.String(),
			Code: t.SourceStation.Code,
			Name: t.SourceStation.Name,
			Line: string(t.SourceStation.Line),
		}
	}

	if t.DestStation.ID != [16]byte{} {
		resp.DestStation = StationBriefResponse{
			ID:   t.DestStation.ID.String(),
			Code: t.DestStation.Code,
			Name: t.DestStation.Name,
			Line: string(t.DestStation.Line),
		}
	}

	if t.Schedule.ID != [16]byte{} {
		resp.DepartureTime = t.Schedule.DepartureTime
		resp.ArrivalTime = t.Schedule.ArrivalTime
		resp.Platform = t.Schedule.Platform
	}

	if t.Schedule.Train.ID != [16]byte{} {
		resp.TrainNumber = t.Schedule.Train.TrainNumber
	}

	return resp
}
