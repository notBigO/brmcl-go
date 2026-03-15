package services

import (
	"context"
	"errors"
	"time"

	"github.com/metro/platform/internal/cache"
	"github.com/metro/platform/internal/dto"
	"github.com/metro/platform/internal/models"
	"github.com/metro/platform/internal/repository"
	"go.uber.org/zap"
)

var (
	ErrSOSNotFound      = errors.New("SOS alert not found")
	ErrSOSAlreadyResolved = errors.New("SOS alert is already resolved")
)

type SOSService interface {
	RaiseAlert(ctx context.Context, userID string, req *dto.CreateSOSRequest) (*dto.SOSResponse, error)
	GetAlert(ctx context.Context, alertID string) (*dto.SOSResponse, error)
	AcknowledgeAlert(ctx context.Context, alertID, managerID string, req *dto.AcknowledgeSOSRequest) (*dto.SOSResponse, error)
	ResolveAlert(ctx context.Context, alertID string, req *dto.ResolveSOSRequest) (*dto.SOSResponse, error)
	GetPendingAlerts(ctx context.Context, page, pageSize int) ([]dto.SOSResponse, int64, error)
	GetStationAlerts(ctx context.Context, stationID string, status *models.SOSStatus, page, pageSize int) ([]dto.SOSResponse, int64, error)
	GetMyAlerts(ctx context.Context, userID string, page, pageSize int) ([]dto.SOSResponse, int64, error)
}

type sosService struct {
	sosRepo     repository.SOSRepository
	stationRepo repository.StationRepository
	cache       *cache.RedisClient
	logger      *zap.Logger
}

func NewSOSService(
	sosRepo repository.SOSRepository,
	stationRepo repository.StationRepository,
	cache *cache.RedisClient,
	logger *zap.Logger,
) SOSService {
	return &sosService{
		sosRepo:     sosRepo,
		stationRepo: stationRepo,
		cache:       cache,
		logger:      logger,
	}
}

func (s *sosService) RaiseAlert(ctx context.Context, userID string, req *dto.CreateSOSRequest) (*dto.SOSResponse, error) {
	// Validate station exists
	if _, err := s.stationRepo.FindByID(ctx, req.StationID); err != nil {
		return nil, ErrStationNotFound
	}

	alert := &models.SOSAlert{
		UserID:      userID,
		StationID:   req.StationID,
		AlertType:   req.AlertType,
		Description: req.Description,
		Status:      models.SOSPending,
		RaisedAt:    time.Now().UTC(),
		IsAnonymous: req.IsAnonymous,
		CoachNumber: req.CoachNumber,
	}

	if req.TrainID != "" {
		alert.TrainID = &req.TrainID
	}

	if err := s.sosRepo.Create(ctx, alert); err != nil {
		return nil, err
	}

	// Notify via cache (station managers can poll this key)
	sosKey := cache.SOSActiveKey(req.StationID)
	_, _ = s.cache.Incr(ctx, sosKey)
	_ = s.cache.Expire(ctx, sosKey, 24*time.Hour)

	s.logger.Warn("SOS alert raised",
		zap.String("alert_id", alert.ID.String()),
		zap.String("station_id", req.StationID),
		zap.String("type", string(req.AlertType)),
	)

	fullAlert, _ := s.sosRepo.FindByID(ctx, alert.ID.String())
	return dto.ToSOSResponse(fullAlert), nil
}

func (s *sosService) GetAlert(ctx context.Context, alertID string) (*dto.SOSResponse, error) {
	alert, err := s.sosRepo.FindByID(ctx, alertID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrSOSNotFound
		}
		return nil, err
	}
	return dto.ToSOSResponse(alert), nil
}

func (s *sosService) AcknowledgeAlert(ctx context.Context, alertID, managerID string, req *dto.AcknowledgeSOSRequest) (*dto.SOSResponse, error) {
	alert, err := s.sosRepo.FindByID(ctx, alertID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrSOSNotFound
		}
		return nil, err
	}

	if alert.Status == models.SOSResolved {
		return nil, ErrSOSAlreadyResolved
	}

	if err := s.sosRepo.Acknowledge(ctx, alertID, managerID, req.Note); err != nil {
		return nil, err
	}

	s.logger.Info("SOS alert acknowledged",
		zap.String("alert_id", alertID),
		zap.String("manager_id", managerID),
	)

	updated, _ := s.sosRepo.FindByID(ctx, alertID)
	return dto.ToSOSResponse(updated), nil
}

func (s *sosService) ResolveAlert(ctx context.Context, alertID string, req *dto.ResolveSOSRequest) (*dto.SOSResponse, error) {
	alert, err := s.sosRepo.FindByID(ctx, alertID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrSOSNotFound
		}
		return nil, err
	}

	if alert.Status == models.SOSResolved {
		return nil, ErrSOSAlreadyResolved
	}

	if err := s.sosRepo.Resolve(ctx, alertID, req.ResolutionNote); err != nil {
		return nil, err
	}

	// Decrement active SOS counter for station
	sosKey := cache.SOSActiveKey(alert.StationID)
	_ = s.cache.Delete(ctx, sosKey)

	s.logger.Info("SOS alert resolved", zap.String("alert_id", alertID))

	updated, _ := s.sosRepo.FindByID(ctx, alertID)
	return dto.ToSOSResponse(updated), nil
}

func (s *sosService) GetPendingAlerts(ctx context.Context, page, pageSize int) ([]dto.SOSResponse, int64, error) {
	alerts, total, err := s.sosRepo.FindPending(ctx, page, pageSize)
	if err != nil {
		return nil, 0, err
	}
	return toSOSResponses(alerts), total, nil
}

func (s *sosService) GetStationAlerts(ctx context.Context, stationID string, status *models.SOSStatus, page, pageSize int) ([]dto.SOSResponse, int64, error) {
	alerts, total, err := s.sosRepo.FindByStation(ctx, stationID, status, page, pageSize)
	if err != nil {
		return nil, 0, err
	}
	return toSOSResponses(alerts), total, nil
}

func (s *sosService) GetMyAlerts(ctx context.Context, userID string, page, pageSize int) ([]dto.SOSResponse, int64, error) {
	alerts, total, err := s.sosRepo.FindByUser(ctx, userID, page, pageSize)
	if err != nil {
		return nil, 0, err
	}
	return toSOSResponses(alerts), total, nil
}

func toSOSResponses(alerts []models.SOSAlert) []dto.SOSResponse {
	responses := make([]dto.SOSResponse, 0, len(alerts))
	for _, a := range alerts {
		responses = append(responses, *dto.ToSOSResponse(&a))
	}
	return responses
}
