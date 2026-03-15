package repository

import (
	"context"
	"errors"
	"time"

	"github.com/metro/platform/internal/models"
	"gorm.io/gorm"
)

type SOSRepository interface {
	Create(ctx context.Context, alert *models.SOSAlert) error
	FindByID(ctx context.Context, id string) (*models.SOSAlert, error)
	FindByStation(ctx context.Context, stationID string, status *models.SOSStatus, page, pageSize int) ([]models.SOSAlert, int64, error)
	FindByUser(ctx context.Context, userID string, page, pageSize int) ([]models.SOSAlert, int64, error)
	FindPending(ctx context.Context, page, pageSize int) ([]models.SOSAlert, int64, error)
	Acknowledge(ctx context.Context, id, managerID, note string) error
	Resolve(ctx context.Context, id, resolutionNote string) error
}

type sosRepository struct {
	db *gorm.DB
}

func NewSOSRepository(db *gorm.DB) SOSRepository {
	return &sosRepository{db: db}
}

func (r *sosRepository) Create(ctx context.Context, alert *models.SOSAlert) error {
	return r.db.WithContext(ctx).Create(alert).Error
}

func (r *sosRepository) FindByID(ctx context.Context, id string) (*models.SOSAlert, error) {
	var alert models.SOSAlert
	err := r.db.WithContext(ctx).
		Preload("User").
		Preload("Station").
		Where("id = ?", id).
		First(&alert).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &alert, err
}

func (r *sosRepository) FindByStation(ctx context.Context, stationID string, status *models.SOSStatus, page, pageSize int) ([]models.SOSAlert, int64, error) {
	var alerts []models.SOSAlert
	var total int64

	q := r.db.WithContext(ctx).Model(&models.SOSAlert{}).Where("station_id = ?", stationID)
	if status != nil {
		q = q.Where("status = ?", *status)
	}
	q.Count(&total)

	err := q.Preload("User").
		Order("raised_at DESC").
		Limit(pageSize).
		Offset((page - 1) * pageSize).
		Find(&alerts).Error

	return alerts, total, err
}

func (r *sosRepository) FindByUser(ctx context.Context, userID string, page, pageSize int) ([]models.SOSAlert, int64, error) {
	var alerts []models.SOSAlert
	var total int64

	r.db.WithContext(ctx).Model(&models.SOSAlert{}).Where("user_id = ?", userID).Count(&total)

	err := r.db.WithContext(ctx).
		Preload("Station").
		Where("user_id = ?", userID).
		Order("raised_at DESC").
		Limit(pageSize).
		Offset((page - 1) * pageSize).
		Find(&alerts).Error

	return alerts, total, err
}

func (r *sosRepository) FindPending(ctx context.Context, page, pageSize int) ([]models.SOSAlert, int64, error) {
	var alerts []models.SOSAlert
	var total int64

	r.db.WithContext(ctx).Model(&models.SOSAlert{}).Where("status = ?", models.SOSPending).Count(&total)

	err := r.db.WithContext(ctx).
		Preload("User").
		Preload("Station").
		Where("status = ?", models.SOSPending).
		Order("raised_at ASC").
		Limit(pageSize).
		Offset((page - 1) * pageSize).
		Find(&alerts).Error

	return alerts, total, err
}

func (r *sosRepository) Acknowledge(ctx context.Context, id, managerID, note string) error {
	now := time.Now().UTC()
	return r.db.WithContext(ctx).Model(&models.SOSAlert{}).
		Where("id = ? AND status = ?", id, models.SOSPending).
		Updates(map[string]any{
			"status":          models.SOSAcknowledged,
			"acknowledged_at": now,
			"acknowledged_by": managerID,
			"resolution_note": note,
		}).Error
}

func (r *sosRepository) Resolve(ctx context.Context, id, resolutionNote string) error {
	now := time.Now().UTC()
	return r.db.WithContext(ctx).Model(&models.SOSAlert{}).
		Where("id = ? AND status IN ?", id, []models.SOSStatus{models.SOSPending, models.SOSAcknowledged}).
		Updates(map[string]any{
			"status":          models.SOSResolved,
			"resolved_at":     now,
			"resolution_note": resolutionNote,
		}).Error
}
