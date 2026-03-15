package services

import (
	"context"
	"errors"
	"time"

	"github.com/metro/platform/internal/cache"
	"github.com/metro/platform/internal/dto"
	"github.com/metro/platform/internal/models"
	"github.com/metro/platform/internal/repository"
	"github.com/metro/platform/internal/utils"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

var (
	ErrTicketNotFound        = errors.New("ticket not found")
	ErrTicketAlreadyCancelled = errors.New("ticket is already cancelled")
	ErrTicketExpired         = errors.New("ticket has expired")
	ErrTicketUsed            = errors.New("ticket has already been used")
	ErrNoSeatsAvailable      = errors.New("no seats available for the requested count")
	ErrUnauthorizedTicket    = errors.New("you are not authorized to access this ticket")
	ErrPastDeparture         = errors.New("cannot book ticket for past departure")
)

type TicketService interface {
	BookTicket(ctx context.Context, userID string, req *dto.BookTicketRequest) (*dto.TicketResponse, error)
	CancelTicket(ctx context.Context, ticketID, userID string, req *dto.CancelTicketRequest) (*dto.TicketResponse, error)
	GetTicket(ctx context.Context, ticketID, userID string, role models.UserRole) (*dto.TicketResponse, error)
	GetUserTickets(ctx context.Context, userID string, page, pageSize int) ([]dto.TicketResponse, int64, error)
	ValidateTicket(ctx context.Context, ticketNumber, stationID string) (*dto.TicketResponse, error)
}

type ticketService struct {
	ticketRepo   repository.TicketRepository
	scheduleRepo repository.ScheduleRepository
	userRepo     repository.UserRepository
	stationRepo  repository.StationRepository
	cache        *cache.RedisClient
	db           *gorm.DB
	logger       *zap.Logger
}

func NewTicketService(
	ticketRepo repository.TicketRepository,
	scheduleRepo repository.ScheduleRepository,
	userRepo repository.UserRepository,
	stationRepo repository.StationRepository,
	cache *cache.RedisClient,
	db *gorm.DB,
	logger *zap.Logger,
) TicketService {
	return &ticketService{
		ticketRepo:   ticketRepo,
		scheduleRepo: scheduleRepo,
		userRepo:     userRepo,
		stationRepo:  stationRepo,
		cache:        cache,
		db:           db,
		logger:       logger,
	}
}

func (s *ticketService) BookTicket(ctx context.Context, userID string, req *dto.BookTicketRequest) (*dto.TicketResponse, error) {
	// Fetch schedule with lock check
	schedule, err := s.scheduleRepo.FindByID(ctx, req.ScheduleID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrScheduleNotFound
		}
		return nil, err
	}

	if schedule.DepartureTime.Before(time.Now().UTC()) {
		return nil, ErrPastDeparture
	}

	if schedule.Status == models.TrainCancelled {
		return nil, errors.New("selected train has been cancelled")
	}

	if schedule.AvailableSeats < req.PassengerCount {
		return nil, ErrNoSeatsAvailable
	}

	// Fetch user for wallet check
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Calculate fare
	stationCount, _ := s.stationRepo.CountStationsBetween(
		ctx, schedule.SourceStationID, schedule.DestStationID, schedule.SourceStation.Line,
	)
	perPersonFare := utils.CalculateFare(stationCount)
	totalFare := perPersonFare * float64(req.PassengerCount)

	if user.WalletBalance < totalFare {
		return nil, ErrInsufficientFunds
	}

	// Atomic: decrement seats + deduct wallet + create ticket
	ticket := &models.Ticket{
		TicketNumber:    utils.GenerateTicketNumber(),
		UserID:          userID,
		ScheduleID:      req.ScheduleID,
		SourceStationID: schedule.SourceStationID,
		DestStationID:   schedule.DestStationID,
		PassengerCount:  req.PassengerCount,
		Fare:            totalFare,
		Status:          models.TicketActive,
		BookedAt:        time.Now().UTC(),
		ValidUntil:      schedule.DepartureTime.Add(30 * time.Minute), // valid until 30min after departure
	}

	txErr := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Decrement seats atomically
		result := tx.Model(&models.TrainSchedule{}).
			Where("id = ? AND available_seats >= ?", req.ScheduleID, req.PassengerCount).
			UpdateColumn("available_seats", gorm.Expr("available_seats - ?", req.PassengerCount))
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return ErrNoSeatsAvailable
		}

		// Deduct from wallet
		walletResult := tx.Model(&models.User{}).
			Where("id = ? AND wallet_balance >= ?", userID, totalFare).
			UpdateColumn("wallet_balance", gorm.Expr("wallet_balance - ?", totalFare))
		if walletResult.Error != nil {
			return walletResult.Error
		}
		if walletResult.RowsAffected == 0 {
			return ErrInsufficientFunds
		}

		return tx.Create(ticket).Error
	})

	if txErr != nil {
		return nil, txErr
	}

	// Reload with associations
	fullTicket, err := s.ticketRepo.FindByID(ctx, ticket.ID.String())
	if err != nil {
		return nil, err
	}

	s.logger.Info("Ticket booked",
		zap.String("ticket_id", ticket.ID.String()),
		zap.String("user_id", userID),
		zap.Float64("fare", totalFare),
	)

	resp := dto.ToTicketResponse(fullTicket)
	return resp, nil
}

func (s *ticketService) CancelTicket(ctx context.Context, ticketID, userID string, req *dto.CancelTicketRequest) (*dto.TicketResponse, error) {
	ticket, err := s.ticketRepo.FindByID(ctx, ticketID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrTicketNotFound
		}
		return nil, err
	}

	// Authorization: only the ticket owner can cancel
	if ticket.UserID != userID {
		return nil, ErrUnauthorizedTicket
	}

	switch ticket.Status {
	case models.TicketCancelled:
		return nil, ErrTicketAlreadyCancelled
	case models.TicketUsed:
		return nil, ErrTicketUsed
	case models.TicketExpired:
		return nil, ErrTicketExpired
	}

	schedule, err := s.scheduleRepo.FindByID(ctx, ticket.ScheduleID)
	if err != nil {
		return nil, err
	}

	refund := utils.CalculateCancellationRefund(ticket.Fare, schedule.DepartureTime)
	now := time.Now().UTC()

	txErr := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Mark ticket as cancelled
		ticket.Status = models.TicketCancelled
		ticket.CancelledAt = &now
		ticket.RefundAmount = refund
		if err := tx.Save(ticket).Error; err != nil {
			return err
		}

		// Restore seats
		if err := tx.Model(&models.TrainSchedule{}).
			Where("id = ?", ticket.ScheduleID).
			UpdateColumn("available_seats", gorm.Expr("available_seats + ?", ticket.PassengerCount)).Error; err != nil {
			return err
		}

		// Refund to wallet
		if refund > 0 {
			if err := tx.Model(&models.User{}).
				Where("id = ?", ticket.UserID).
				UpdateColumn("wallet_balance", gorm.Expr("wallet_balance + ?", refund)).Error; err != nil {
				return err
			}
		}

		return nil
	})

	if txErr != nil {
		return nil, txErr
	}

	fullTicket, err := s.ticketRepo.FindByID(ctx, ticketID)
	if err != nil {
		return nil, err
	}

	s.logger.Info("Ticket cancelled",
		zap.String("ticket_id", ticketID),
		zap.Float64("refund", refund),
	)

	return dto.ToTicketResponse(fullTicket), nil
}

func (s *ticketService) GetTicket(ctx context.Context, ticketID, userID string, role models.UserRole) (*dto.TicketResponse, error) {
	ticket, err := s.ticketRepo.FindByID(ctx, ticketID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrTicketNotFound
		}
		return nil, err
	}

	// Customers can only see their own tickets
	if role == models.RoleCustomer && ticket.UserID != userID {
		return nil, ErrUnauthorizedTicket
	}

	return dto.ToTicketResponse(ticket), nil
}

func (s *ticketService) GetUserTickets(ctx context.Context, userID string, page, pageSize int) ([]dto.TicketResponse, int64, error) {
	tickets, total, err := s.ticketRepo.FindByUserID(ctx, userID, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]dto.TicketResponse, 0, len(tickets))
	for _, t := range tickets {
		responses = append(responses, *dto.ToTicketResponse(&t))
	}

	return responses, total, nil
}

func (s *ticketService) ValidateTicket(ctx context.Context, ticketNumber, stationID string) (*dto.TicketResponse, error) {
	ticket, err := s.ticketRepo.FindByNumber(ctx, ticketNumber)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrTicketNotFound
		}
		return nil, err
	}

	if ticket.Status != models.TicketActive {
		return nil, errors.New("ticket is not active")
	}

	if time.Now().UTC().After(ticket.ValidUntil) {
		ticket.Status = models.TicketExpired
		_ = s.ticketRepo.Update(ctx, ticket)
		return nil, ErrTicketExpired
	}

	// Mark as used if at destination station
	if ticket.DestStationID == stationID {
		now := time.Now().UTC()
		ticket.Status = models.TicketUsed
		ticket.ExitTime = &now
		ticket.ExitStationID = &stationID
		_ = s.ticketRepo.Update(ctx, ticket)
	} else if ticket.SourceStationID == stationID && ticket.EntryTime == nil {
		now := time.Now().UTC()
		ticket.EntryTime = &now
		ticket.EntryStationID = &stationID
		_ = s.ticketRepo.Update(ctx, ticket)
	}

	fullTicket, _ := s.ticketRepo.FindByID(ctx, ticket.ID.String())
	return dto.ToTicketResponse(fullTicket), nil
}
