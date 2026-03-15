package models

import "time"

type TicketStatus string

const (
	TicketActive    TicketStatus = "active"
	TicketUsed      TicketStatus = "used"
	TicketCancelled TicketStatus = "cancelled"
	TicketExpired   TicketStatus = "expired"
)

type Ticket struct {
	Base
	TicketNumber    string       `gorm:"uniqueIndex;not null;size:20"  json:"ticket_number"`
	UserID          string       `gorm:"type:uuid;not null;index"      json:"user_id"`
	ScheduleID      string       `gorm:"type:uuid;not null;index"      json:"schedule_id"`
	SourceStationID string       `gorm:"type:uuid;not null"            json:"source_station_id"`
	DestStationID   string       `gorm:"type:uuid;not null"            json:"dest_station_id"`
	PassengerCount  int          `gorm:"not null;default:1"            json:"passenger_count"`
	Fare            float64      `gorm:"type:decimal(10,2);not null"   json:"fare"`
	Status          TicketStatus `gorm:"type:varchar(20);default:'active'" json:"status"`
	BookedAt        time.Time    `gorm:"not null"                      json:"booked_at"`
	ValidUntil      time.Time    `gorm:"not null"                      json:"valid_until"`
	CancelledAt     *time.Time   `                                     json:"cancelled_at,omitempty"`
	RefundAmount    float64      `gorm:"type:decimal(10,2);default:0"  json:"refund_amount"`
	QRCode          string       `gorm:"size:500"                      json:"qr_code,omitempty"`
	EntryStationID  *string      `gorm:"type:uuid"                     json:"entry_station_id,omitempty"`
	ExitStationID   *string      `gorm:"type:uuid"                     json:"exit_station_id,omitempty"`
	EntryTime       *time.Time   `                                     json:"entry_time,omitempty"`
	ExitTime        *time.Time   `                                     json:"exit_time,omitempty"`

	User          User          `gorm:"foreignKey:UserID"          json:"user,omitempty"`
	Schedule      TrainSchedule `gorm:"foreignKey:ScheduleID"      json:"schedule,omitempty"`
	SourceStation Station       `gorm:"foreignKey:SourceStationID" json:"source_station,omitempty"`
	DestStation   Station       `gorm:"foreignKey:DestStationID"   json:"dest_station,omitempty"`
}

type FareRule struct {
	Base
	MinStations int     `gorm:"not null" json:"min_stations"`
	MaxStations int     `gorm:"not null" json:"max_stations"`
	Fare        float64 `gorm:"type:decimal(10,2);not null" json:"fare"`
	Description string  `gorm:"size:255" json:"description"`
}
