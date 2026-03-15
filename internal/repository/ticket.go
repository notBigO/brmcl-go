package repository

import (
	"context"
	"errors"
	"time"

	"github.com/metro/platform/internal/models"
	"gorm.io/gorm"
)

type TicketRepository interface {
	Create(ctx context.Context, ticket *models.Ticket) error
	FindByID(ctx context.Context, id string) (*models.Ticket, error)
	FindByNumber(ctx context.Context, number string) (*models.Ticket, error)
	FindByUserID(ctx context.Context, userID string, page, pageSize int) ([]models.Ticket, int64, error)
	Update(ctx context.Context, ticket *models.Ticket) error
	FindActiveBySchedule(ctx context.Context, scheduleID string) ([]models.Ticket, error)
	ExpireOldTickets(ctx context.Context) error
}

type ticketRepository struct {
	db *gorm.DB
}

func NewTicketRepository(db *gorm.DB) TicketRepository {
	return &ticketRepository{db: db}
}

func (r *ticketRepository) Create(ctx context.Context, ticket *models.Ticket) error {
	return r.db.WithContext(ctx).Create(ticket).Error
}

func (r *ticketRepository) FindByID(ctx context.Context, id string) (*models.Ticket, error) {
	var ticket models.Ticket
	err := r.db.WithContext(ctx).
		Preload("User").
		Preload("Schedule").
		Preload("Schedule.Train").
		Preload("SourceStation").
		Preload("DestStation").
		Where("id = ?", id).
		First(&ticket).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &ticket, err
}

func (r *ticketRepository) FindByNumber(ctx context.Context, number string) (*models.Ticket, error) {
	var ticket models.Ticket
	err := r.db.WithContext(ctx).
		Preload("Schedule").
		Preload("Schedule.Train").
		Preload("SourceStation").
		Preload("DestStation").
		Where("ticket_number = ?", number).
		First(&ticket).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &ticket, err
}

func (r *ticketRepository) FindByUserID(ctx context.Context, userID string, page, pageSize int) ([]models.Ticket, int64, error) {
	var tickets []models.Ticket
	var total int64

	offset := (page - 1) * pageSize

	r.db.WithContext(ctx).Model(&models.Ticket{}).Where("user_id = ?", userID).Count(&total)

	err := r.db.WithContext(ctx).
		Preload("Schedule").
		Preload("Schedule.Train").
		Preload("SourceStation").
		Preload("DestStation").
		Where("user_id = ?", userID).
		Order("booked_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&tickets).Error

	return tickets, total, err
}

func (r *ticketRepository) Update(ctx context.Context, ticket *models.Ticket) error {
	return r.db.WithContext(ctx).Save(ticket).Error
}

func (r *ticketRepository) FindActiveBySchedule(ctx context.Context, scheduleID string) ([]models.Ticket, error) {
	var tickets []models.Ticket
	err := r.db.WithContext(ctx).
		Preload("User").
		Where("schedule_id = ? AND status = ?", scheduleID, models.TicketActive).
		Find(&tickets).Error
	return tickets, err
}

func (r *ticketRepository) ExpireOldTickets(ctx context.Context) error {
	return r.db.WithContext(ctx).Model(&models.Ticket{}).
		Where("status = ? AND valid_until < ?", models.TicketActive, time.Now().UTC()).
		Update("status", models.TicketExpired).Error
}
