package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/metro/platform/internal/cache"
	"github.com/metro/platform/internal/dto"
	"github.com/metro/platform/internal/models"
	"github.com/metro/platform/internal/repository"
	"github.com/metro/platform/internal/utils"
	"go.uber.org/zap"
)

var (
	ErrScheduleNotFound    = errors.New("schedule not found")
	ErrStationNotFound     = errors.New("station not found")
	ErrTrainNotFound       = errors.New("train not found")
	ErrSameStations        = errors.New("source and destination cannot be the same")
	ErrInvalidScheduleTime = errors.New("arrival time must be after departure time")
)

type ScheduleService interface {
	SearchSchedules(ctx context.Context, req *dto.SearchScheduleRequest) ([]dto.ScheduleResponse, error)
	GetSchedule(ctx context.Context, id string) (*dto.ScheduleResponse, error)
	CreateSchedule(ctx context.Context, req *dto.CreateScheduleRequest) (*models.TrainSchedule, error)
	UpdateSchedule(ctx context.Context, id string, req *dto.UpdateScheduleRequest) (*models.TrainSchedule, error)
	GetStations(ctx context.Context) ([]dto.StationResponse, error)
	GetStationsByLine(ctx context.Context, line models.MetroLine) ([]dto.StationResponse, error)
	CreateTrain(ctx context.Context, req *dto.CreateTrainRequest) (*models.Train, error)
	GetAllTrains(ctx context.Context) ([]models.Train, error)
}

type scheduleService struct {
	scheduleRepo repository.ScheduleRepository
	stationRepo  repository.StationRepository
	cache        *cache.RedisClient
	logger       *zap.Logger
}

func NewScheduleService(
	scheduleRepo repository.ScheduleRepository,
	stationRepo repository.StationRepository,
	cache *cache.RedisClient,
	logger *zap.Logger,
) ScheduleService {
	return &scheduleService{
		scheduleRepo: scheduleRepo,
		stationRepo:  stationRepo,
		cache:        cache,
		logger:       logger,
	}
}

func (s *scheduleService) SearchSchedules(ctx context.Context, req *dto.SearchScheduleRequest) ([]dto.ScheduleResponse, error) {
	if req.SourceStationID == req.DestStationID {
		return nil, ErrSameStations
	}

	travelDate, err := time.ParseInLocation("2006-01-02", req.TravelDate, istLocation())
	if err != nil {
		return nil, fmt.Errorf("invalid date format; use YYYY-MM-DD")
	}

	schedules, err := s.scheduleRepo.Search(ctx, req.SourceStationID, req.DestStationID, travelDate)
	if err != nil {
		return nil, err
	}

	// Get station count for fare calculation
	source, err := s.stationRepo.FindByID(ctx, req.SourceStationID)
	if err != nil {
		return nil, ErrStationNotFound
	}
	dest, err := s.stationRepo.FindByID(ctx, req.DestStationID)
	if err != nil {
		return nil, ErrStationNotFound
	}

	stationCount, _ := s.stationRepo.CountStationsBetween(ctx, req.SourceStationID, req.DestStationID, source.Line)
	if stationCount == 0 && source.Line != dest.Line {
		// Cross-line journey – minimum 1
		stationCount = 1
	}

	fare := utils.CalculateFare(stationCount)

	responses := make([]dto.ScheduleResponse, 0, len(schedules))
	for _, sch := range schedules {
		responses = append(responses, *dto.ToScheduleResponse(&sch, fare))
	}

	return responses, nil
}

func (s *scheduleService) GetSchedule(ctx context.Context, id string) (*dto.ScheduleResponse, error) {
	var resp dto.ScheduleResponse

	cacheKey := cache.ScheduleKey(id)
	if err := s.cache.Get(ctx, cacheKey, &resp); err == nil {
		return &resp, nil
	}

	schedule, err := s.scheduleRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrScheduleNotFound
		}
		return nil, err
	}

	stationCount, _ := s.stationRepo.CountStationsBetween(
		ctx, schedule.SourceStationID, schedule.DestStationID, schedule.SourceStation.Line,
	)
	fare := utils.CalculateFare(stationCount)
	result := dto.ToScheduleResponse(schedule, fare)

	// Cache for 2 minutes
	_ = s.cache.Set(ctx, cacheKey, result, 2*time.Minute)
	return result, nil
}

func (s *scheduleService) CreateSchedule(ctx context.Context, req *dto.CreateScheduleRequest) (*models.TrainSchedule, error) {
	if req.SourceStationID == req.DestStationID {
		return nil, ErrSameStations
	}

	departure, err := time.Parse(time.RFC3339, req.DepartureTime)
	if err != nil {
		return nil, fmt.Errorf("invalid departure_time format (use RFC3339)")
	}
	arrival, err := time.Parse(time.RFC3339, req.ArrivalTime)
	if err != nil {
		return nil, fmt.Errorf("invalid arrival_time format (use RFC3339)")
	}
	if !arrival.After(departure) {
		return nil, ErrInvalidScheduleTime
	}

	train, err := s.scheduleRepo.FindTrainByID(ctx, req.TrainID)
	if err != nil {
		return nil, ErrTrainNotFound
	}

	schedule := &models.TrainSchedule{
		TrainID:         req.TrainID,
		SourceStationID: req.SourceStationID,
		DestStationID:   req.DestStationID,
		DepartureTime:   departure.UTC(),
		ArrivalTime:     arrival.UTC(),
		Status:          models.TrainOnTime,
		AvailableSeats:  train.Capacity,
		Platform:        req.Platform,
	}

	if err := s.scheduleRepo.Create(ctx, schedule); err != nil {
		return nil, err
	}

	return schedule, nil
}

func (s *scheduleService) UpdateSchedule(ctx context.Context, id string, req *dto.UpdateScheduleRequest) (*models.TrainSchedule, error) {
	schedule, err := s.scheduleRepo.FindByID(ctx, id)
	if err != nil {
		return nil, ErrScheduleNotFound
	}

	if req.Status != nil {
		schedule.Status = *req.Status
	}
	if req.DelayMinutes != nil {
		schedule.DelayMinutes = *req.DelayMinutes
	}
	if req.Platform != nil {
		schedule.Platform = *req.Platform
	}

	if err := s.scheduleRepo.Update(ctx, schedule); err != nil {
		return nil, err
	}

	// Invalidate cache
	_ = s.cache.Delete(ctx, cache.ScheduleKey(id))

	return schedule, nil
}

func (s *scheduleService) GetStations(ctx context.Context) ([]dto.StationResponse, error) {
	var responses []dto.StationResponse
	if err := s.cache.Get(ctx, cache.KeyStations, &responses); err == nil {
		return responses, nil
	}

	stations, err := s.stationRepo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	responses = make([]dto.StationResponse, 0, len(stations))
	for _, st := range stations {
		responses = append(responses, *dto.ToStationResponse(&st))
	}

	_ = s.cache.Set(ctx, cache.KeyStations, responses, 10*time.Minute)
	return responses, nil
}

func (s *scheduleService) GetStationsByLine(ctx context.Context, line models.MetroLine) ([]dto.StationResponse, error) {
	cacheKey := fmt.Sprintf(cache.KeyStationLine, line)
	var responses []dto.StationResponse
	if err := s.cache.Get(ctx, cacheKey, &responses); err == nil {
		return responses, nil
	}

	stations, err := s.stationRepo.FindByLine(ctx, line)
	if err != nil {
		return nil, err
	}

	responses = make([]dto.StationResponse, 0, len(stations))
	for _, st := range stations {
		responses = append(responses, *dto.ToStationResponse(&st))
	}

	_ = s.cache.Set(ctx, cacheKey, responses, 10*time.Minute)
	return responses, nil
}

func (s *scheduleService) CreateTrain(ctx context.Context, req *dto.CreateTrainRequest) (*models.Train, error) {
	train := &models.Train{
		TrainNumber: req.TrainNumber,
		Line:        req.Line,
		Capacity:    req.Capacity,
		Coaches:     req.Coaches,
		IsActive:    true,
	}
	if err := s.scheduleRepo.CreateTrain(ctx, train); err != nil {
		return nil, err
	}
	return train, nil
}

func (s *scheduleService) GetAllTrains(ctx context.Context) ([]models.Train, error) {
	return s.scheduleRepo.FindAllTrains(ctx)
}

func istLocation() *time.Location {
	loc, _ := time.LoadLocation("Asia/Kolkata")
	if loc == nil {
		loc = time.FixedZone("IST", 5*3600+30*60)
	}
	return loc
}
