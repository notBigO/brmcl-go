package dto

import (
	"time"

	"github.com/metro/platform/internal/models"
)

type CreateSOSRequest struct {
	StationID   string             `json:"station_id"  binding:"required,uuid"`
	TrainID     string             `json:"train_id"`
	AlertType   models.SOSAlertType `json:"alert_type"  binding:"required"`
	Description string             `json:"description" binding:"required,min=10,max=500"`
	CoachNumber string             `json:"coach_number"`
	IsAnonymous bool               `json:"is_anonymous"`
}

type AcknowledgeSOSRequest struct {
	Note string `json:"note" binding:"required,min=5"`
}

type ResolveSOSRequest struct {
	ResolutionNote string `json:"resolution_note" binding:"required,min=10"`
}

type SOSResponse struct {
	ID             string             `json:"id"`
	UserID         string             `json:"user_id,omitempty"`
	StationID      string             `json:"station_id"`
	StationName    string             `json:"station_name"`
	AlertType      models.SOSAlertType `json:"alert_type"`
	Description    string             `json:"description"`
	Status         models.SOSStatus   `json:"status"`
	RaisedAt       time.Time          `json:"raised_at"`
	AcknowledgedAt *time.Time         `json:"acknowledged_at,omitempty"`
	ResolvedAt     *time.Time         `json:"resolved_at,omitempty"`
	CoachNumber    string             `json:"coach_number,omitempty"`
	ResolutionNote string             `json:"resolution_note,omitempty"`
}

func ToSOSResponse(s *models.SOSAlert) *SOSResponse {
	resp := &SOSResponse{
		StationID:      s.StationID,
		AlertType:      s.AlertType,
		Description:    s.Description,
		Status:         s.Status,
		RaisedAt:       s.RaisedAt,
		AcknowledgedAt: s.AcknowledgedAt,
		ResolvedAt:     s.ResolvedAt,
		CoachNumber:    s.CoachNumber,
		ResolutionNote: s.ResolutionNote,
		ID:             s.ID.String(),
	}

	if !s.IsAnonymous {
		resp.UserID = s.UserID
	}

	if s.Station.ID != [16]byte{} {
		resp.StationName = s.Station.Name
	}

	return resp
}
