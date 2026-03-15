package models

// MetroLine represents a Bangalore Metro line
type MetroLine string

const (
	LinePurple MetroLine = "purple" // Purple Line: Challaghatta ↔ Whitefield
	LineGreen  MetroLine = "green"  // Green Line: Nagasandra ↔ Silk Institute
	LineYellow MetroLine = "yellow" // Yellow Line: RV Road ↔ Bommasandra (Phase 2)
	LinePink   MetroLine = "pink"   // Pink Line: Kalena Agrahara ↔ Nagawara (Phase 2)
	LineOrange MetroLine = "orange" // Orange Line: Airport Line (Phase 3 - planned)
	LineBlue   MetroLine = "blue"   // Blue Line: future expansion
)

type Station struct {
	Base
	Code          string    `gorm:"uniqueIndex;not null;size:10"  json:"code"`
	Name          string    `gorm:"not null;size:100"             json:"name"`
	NameKannada   string    `gorm:"size:100"                      json:"name_kannada"`
	Line          MetroLine `gorm:"type:varchar(20);not null"     json:"line"`
	SequenceOrder int       `gorm:"not null"                      json:"sequence_order"`
	IsTerminal    bool      `gorm:"default:false"                 json:"is_terminal"`
	IsInterchange bool      `gorm:"default:false"                 json:"is_interchange"` // e.g., MG Road, Majestic
	Zone          int       `gorm:"not null;default:1"            json:"zone"`           // fare zone
	Latitude      float64   `gorm:"type:decimal(10,8)"            json:"latitude"`
	Longitude     float64   `gorm:"type:decimal(11,8)"            json:"longitude"`
	Address       string    `gorm:"size:255"                      json:"address"`
	IsActive      bool      `gorm:"default:true"                  json:"is_active"`

	// Associations
	DepartureSchedules []TrainSchedule `gorm:"foreignKey:SourceStationID" json:"-"`
	ArrivalSchedules   []TrainSchedule `gorm:"foreignKey:DestStationID"   json:"-"`
	SOSAlerts          []SOSAlert      `gorm:"foreignKey:StationID"       json:"-"`
}

// StationConnection represents direct connections between adjacent stations with distance/time
type StationConnection struct {
	Base
	FromStationID  string    `gorm:"type:uuid;not null;index" json:"from_station_id"`
	ToStationID    string    `gorm:"type:uuid;not null;index" json:"to_station_id"`
	Line           MetroLine `gorm:"type:varchar(20);not null" json:"line"`
	DistanceKM     float64   `gorm:"type:decimal(5,2)"        json:"distance_km"`
	TravelTimeMins int       `gorm:"not null"                 json:"travel_time_mins"`

	FromStation Station `gorm:"foreignKey:FromStationID" json:"from_station,omitempty"`
	ToStation   Station `gorm:"foreignKey:ToStationID"   json:"to_station,omitempty"`
}
