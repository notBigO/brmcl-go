package dto

import "github.com/metro/platform/internal/models"

type StationResponse struct {
	ID            string            `json:"id"`
	Code          string            `json:"code"`
	Name          string            `json:"name"`
	NameKannada   string            `json:"name_kannada"`
	Line          models.MetroLine  `json:"line"`
	SequenceOrder int               `json:"sequence_order"`
	IsTerminal    bool              `json:"is_terminal"`
	IsInterchange bool              `json:"is_interchange"`
	Zone          int               `json:"zone"`
	Latitude      float64           `json:"latitude"`
	Longitude     float64           `json:"longitude"`
	Address       string            `json:"address"`
}

func ToStationResponse(s *models.Station) *StationResponse {
	return &StationResponse{
		ID:            s.ID.String(),
		Code:          s.Code,
		Name:          s.Name,
		NameKannada:   s.NameKannada,
		Line:          s.Line,
		SequenceOrder: s.SequenceOrder,
		IsTerminal:    s.IsTerminal,
		IsInterchange: s.IsInterchange,
		Zone:          s.Zone,
		Latitude:      s.Latitude,
		Longitude:     s.Longitude,
		Address:       s.Address,
	}
}

type CreateTrainRequest struct {
	TrainNumber string            `json:"train_number" binding:"required"`
	Line        models.MetroLine  `json:"line"         binding:"required"`
	Capacity    int               `json:"capacity"     binding:"required,min=100"`
	Coaches     int               `json:"coaches"      binding:"required,min=4"`
}
