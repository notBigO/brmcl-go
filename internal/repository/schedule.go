package repository

import (
	"context"
	"errors"
	"time"

	"github.com/metro/platform/internal/models"
	"gorm.io/gorm"
)

type ScheduleRepository interface {
	Create(ctx context.Context, schedule *models.TrainSchedule) error
	FindByID(ctx context.Context, id string) (*models.TrainSchedule, error)
	Search(ctx context.Context, sourceID, destID string, date time.Time) ([]models.TrainSchedule, error)
	Update(ctx context.Context, schedule *models.TrainSchedule) error
	DecrementSeats(ctx context.Context, scheduleID string, count int) error
	IncrementSeats(ctx context.Context, scheduleID string, count int) error
	FindByTrain(ctx context.Context, trainID string, from, to time.Time) ([]models.TrainSchedule, error)
	CreateTrain(ctx context.Context, train *models.Train) error
	FindTrainByID(ctx context.Context, id string) (*models.Train, error)
	FindAllTrains(ctx context.Context) ([]models.Train, error)
}

type scheduleRepository struct {
	db *gorm.DB
}

func NewScheduleRepository(db *gorm.DB) ScheduleRepository {
	return &scheduleRepository{db: db}
}

func (r *scheduleRepository) Create(ctx context.Context, schedule *models.TrainSchedule) error {
	return r.db.WithContext(ctx).Create(schedule).Error
}

func (r *scheduleRepository) FindByID(ctx context.Context, id string) (*models.TrainSchedule, error) {
	var schedule models.TrainSchedule
	err := r.db.WithContext(ctx).
		Preload("Train").
		Preload("SourceStation").
		Preload("DestStation").
		Where("id = ?", id).
		First(&schedule).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &schedule, err
}

func (r *scheduleRepository) Search(ctx context.Context, sourceID, destID string, date time.Time) ([]models.TrainSchedule, error) {
	// Search schedules for the given date window (IST day)
	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	endOfDay := startOfDay.Add(24 * time.Hour)

	var schedules []models.TrainSchedule
	err := r.db.WithContext(ctx).
		Preload("Train").
		Preload("SourceStation").
		Preload("DestStation").
		Where("source_station_id = ? AND dest_station_id = ? AND departure_time >= ? AND departure_time < ? AND status != ?",
			sourceID, destID, startOfDay, endOfDay, models.TrainCancelled).
		Order("departure_time ASC").
		Find(&schedules).Error
	return schedules, err
}

func (r *scheduleRepository) Update(ctx context.Context, schedule *models.TrainSchedule) error {
	return r.db.WithContext(ctx).Save(schedule).Error
}

func (r *scheduleRepository) DecrementSeats(ctx context.Context, scheduleID string, count int) error {
	result := r.db.WithContext(ctx).Model(&models.TrainSchedule{}).
		Where("id = ? AND available_seats >= ?", scheduleID, count).
		UpdateColumn("available_seats", gorm.Expr("available_seats - ?", count))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("insufficient seats available")
	}
	return nil
}

func (r *scheduleRepository) IncrementSeats(ctx context.Context, scheduleID string, count int) error {
	return r.db.WithContext(ctx).Model(&models.TrainSchedule{}).
		Where("id = ?", scheduleID).
		UpdateColumn("available_seats", gorm.Expr("available_seats + ?", count)).Error
}

func (r *scheduleRepository) FindByTrain(ctx context.Context, trainID string, from, to time.Time) ([]models.TrainSchedule, error) {
	var schedules []models.TrainSchedule
	err := r.db.WithContext(ctx).
		Preload("SourceStation").
		Preload("DestStation").
		Where("train_id = ? AND departure_time BETWEEN ? AND ?", trainID, from, to).
		Order("departure_time").
		Find(&schedules).Error
	return schedules, err
}

func (r *scheduleRepository) CreateTrain(ctx context.Context, train *models.Train) error {
	return r.db.WithContext(ctx).Create(train).Error
}

func (r *scheduleRepository) FindTrainByID(ctx context.Context, id string) (*models.Train, error) {
	var train models.Train
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&train).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &train, err
}

func (r *scheduleRepository) FindAllTrains(ctx context.Context) ([]models.Train, error) {
	var trains []models.Train
	err := r.db.WithContext(ctx).Where("is_active = true").Order("line, train_number").Find(&trains).Error
	return trains, err
}
