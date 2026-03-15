package models

import "time"

type SOSStatus string

const (
	SOSPending      SOSStatus = "pending"
	SOSAcknowledged SOSStatus = "acknowledged"
	SOSResolved     SOSStatus = "resolved"
)

type SOSAlertType string

const (
	SOSMedical    SOSAlertType = "medical"
	SOSSecurity   SOSAlertType = "security"
	SOSFire       SOSAlertType = "fire"
	SOSAccident   SOSAlertType = "accident"
	SOSHarassment SOSAlertType = "harassment"
	SOSOther      SOSAlertType = "other"
)

type SOSAlert struct {
	Base
	UserID         string       `gorm:"type:uuid;not null;index"      json:"user_id"`
	StationID      string       `gorm:"type:uuid;not null;index"      json:"station_id"`
	TrainID        *string      `gorm:"type:uuid"                     json:"train_id,omitempty"`
	AlertType      SOSAlertType `gorm:"type:varchar(30);not null"     json:"alert_type"`
	Description    string       `gorm:"type:text;not null"            json:"description"`
	Status         SOSStatus    `gorm:"type:varchar(20);default:'pending'" json:"status"`
	RaisedAt       time.Time    `gorm:"not null"                      json:"raised_at"`
	AcknowledgedAt *time.Time   `                                     json:"acknowledged_at,omitempty"`
	ResolvedAt     *time.Time   `                                     json:"resolved_at,omitempty"`
	AcknowledgedBy *string      `gorm:"type:uuid"                     json:"acknowledged_by,omitempty"` // station manager user ID
	ResolutionNote string       `gorm:"type:text"                     json:"resolution_note,omitempty"`
	CoachNumber    string       `gorm:"size:10"                       json:"coach_number,omitempty"`
	IsAnonymous    bool         `gorm:"default:false"                 json:"is_anonymous"`

	User    User    `gorm:"foreignKey:UserID"    json:"user,omitempty"`
	Station Station `gorm:"foreignKey:StationID" json:"station,omitempty"`
}
