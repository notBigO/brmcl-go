package models

import "time"

type TrainStatus string

const (
	TrainOnTime    TrainStatus = "on_time"
	TrainDelayed   TrainStatus = "delayed"
	TrainCancelled TrainStatus = "cancelled"
	TrainArrived   TrainStatus = "arrived"
)

type Train struct {
	Base
	TrainNumber string    `gorm:"uniqueIndex;not null;size:20"  json:"train_number"`
	Line        MetroLine `gorm:"type:varchar(20);not null"     json:"line"`
	Capacity    int       `gorm:"not null;default:1000"         json:"capacity"`
	IsActive    bool      `gorm:"default:true"                  json:"is_active"`
	Coaches     int       `gorm:"not null;default:6"            json:"coaches"`

	// Associations
	Schedules []TrainSchedule `gorm:"foreignKey:TrainID" json:"-"`
}

type TrainSchedule struct {
	Base
	TrainID         string      `gorm:"type:uuid;not null;index"      json:"train_id"`
	SourceStationID string      `gorm:"type:uuid;not null;index"      json:"source_station_id"`
	DestStationID   string      `gorm:"type:uuid;not null;index"      json:"dest_station_id"`
	DepartureTime   time.Time   `gorm:"not null"                      json:"departure_time"`
	ArrivalTime     time.Time   `gorm:"not null"                      json:"arrival_time"`
	Status          TrainStatus `gorm:"type:varchar(20);default:'on_time'" json:"status"`
	DelayMinutes    int         `gorm:"default:0"                     json:"delay_minutes"`
	AvailableSeats  int         `gorm:"not null"                      json:"available_seats"`
	Platform        string      `gorm:"size:10"                       json:"platform"`

	// Associations
	Train         Train    `gorm:"foreignKey:TrainID"         json:"train,omitempty"`
	SourceStation Station  `gorm:"foreignKey:SourceStationID" json:"source_station,omitempty"`
	DestStation   Station  `gorm:"foreignKey:DestStationID"   json:"dest_station,omitempty"`
	Tickets       []Ticket `gorm:"foreignKey:ScheduleID"     json:"-"`
}
