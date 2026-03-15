package repository

import (
	"context"
	"errors"

	"github.com/metro/platform/internal/models"
	"gorm.io/gorm"
)

type StationRepository interface {
	FindAll(ctx context.Context) ([]models.Station, error)
	FindByLine(ctx context.Context, line models.MetroLine) ([]models.Station, error)
	FindByID(ctx context.Context, id string) (*models.Station, error)
	FindByCode(ctx context.Context, code string) (*models.Station, error)
	CountStationsBetween(ctx context.Context, sourceID, destID string, line models.MetroLine) (int, error)
}

type stationRepository struct {
	db *gorm.DB
}

func NewStationRepository(db *gorm.DB) StationRepository {
	return &stationRepository{db: db}
}

func (r *stationRepository) FindAll(ctx context.Context) ([]models.Station, error) {
	var stations []models.Station
	err := r.db.WithContext(ctx).
		Where("is_active = true").
		Order("line, sequence_order").
		Find(&stations).Error
	return stations, err
}

func (r *stationRepository) FindByLine(ctx context.Context, line models.MetroLine) ([]models.Station, error) {
	var stations []models.Station
	err := r.db.WithContext(ctx).
		Where("line = ? AND is_active = true", line).
		Order("sequence_order").
		Find(&stations).Error
	return stations, err
}

func (r *stationRepository) FindByID(ctx context.Context, id string) (*models.Station, error) {
	var station models.Station
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&station).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &station, err
}

func (r *stationRepository) FindByCode(ctx context.Context, code string) (*models.Station, error) {
	var station models.Station
	err := r.db.WithContext(ctx).Where("code = ?", code).First(&station).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &station, err
}

// CountStationsBetween counts stops between two stations on the same line (inclusive)
func (r *stationRepository) CountStationsBetween(ctx context.Context, sourceID, destID string, line models.MetroLine) (int, error) {
	var sourceSeq, destSeq int

	if err := r.db.WithContext(ctx).Model(&models.Station{}).
		Where("id = ? AND line = ?", sourceID, line).
		Select("sequence_order").
		Scan(&sourceSeq).Error; err != nil {
		return 0, err
	}

	if err := r.db.WithContext(ctx).Model(&models.Station{}).
		Where("id = ? AND line = ?", destID, line).
		Select("sequence_order").
		Scan(&destSeq).Error; err != nil {
		return 0, err
	}

	diff := destSeq - sourceSeq
	if diff < 0 {
		diff = -diff
	}
	return diff, nil
}
