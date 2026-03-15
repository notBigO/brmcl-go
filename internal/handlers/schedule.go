package handlers

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/metro/platform/internal/dto"
	"github.com/metro/platform/internal/models"
	"github.com/metro/platform/internal/services"
	"github.com/metro/platform/internal/utils"
	"go.uber.org/zap"
)

type ScheduleHandler struct {
	scheduleSvc services.ScheduleService
	logger      *zap.Logger
}

func NewScheduleHandler(scheduleSvc services.ScheduleService, logger *zap.Logger) *ScheduleHandler {
	return &ScheduleHandler{scheduleSvc: scheduleSvc, logger: logger}
}

func (h *ScheduleHandler) GetStations(c *gin.Context) {
	line := c.Query("line")

	if line != "" {
		stations, err := h.scheduleSvc.GetStationsByLine(c.Request.Context(), models.MetroLine(line))
		if err != nil {
			utils.InternalError(c, "Failed to fetch stations")
			return
		}
		utils.OK(c, stations, "Stations retrieved")
		return
	}

	stations, err := h.scheduleSvc.GetStations(c.Request.Context())
	if err != nil {
		utils.InternalError(c, "Failed to fetch stations")
		return
	}
	utils.OK(c, stations, "Stations retrieved")
}

func (h *ScheduleHandler) SearchSchedules(c *gin.Context) {
	var req dto.SearchScheduleRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		utils.BadRequest(c, "VALIDATION_ERROR", "Missing required query parameters", err.Error())
		return
	}

	if req.PassengerCount < 1 {
		req.PassengerCount = 1
	}

	schedules, err := h.scheduleSvc.SearchSchedules(c.Request.Context(), &req)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrSameStations):
			utils.BadRequest(c, "SAME_STATION", "Source and destination cannot be the same", nil)
		case errors.Is(err, services.ErrStationNotFound):
			utils.NotFound(c, "One or more stations not found")
		default:
			utils.BadRequest(c, "SEARCH_ERROR", err.Error(), nil)
		}
		return
	}

	utils.OK(c, schedules, "Schedules retrieved")
}

func (h *ScheduleHandler) GetSchedule(c *gin.Context) {
	id := c.Param("id")
	schedule, err := h.scheduleSvc.GetSchedule(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, services.ErrScheduleNotFound) {
			utils.NotFound(c, "Schedule not found")
			return
		}
		utils.InternalError(c, "Failed to fetch schedule")
		return
	}
	utils.OK(c, schedule, "Schedule retrieved")
}

func (h *ScheduleHandler) CreateSchedule(c *gin.Context) {
	var req dto.CreateScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "VALIDATION_ERROR", "Invalid request body", err.Error())
		return
	}

	schedule, err := h.scheduleSvc.CreateSchedule(c.Request.Context(), &req)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrSameStations):
			utils.BadRequest(c, "SAME_STATION", "Source and destination cannot be the same", nil)
		case errors.Is(err, services.ErrTrainNotFound):
			utils.NotFound(c, "Train not found")
		case errors.Is(err, services.ErrInvalidScheduleTime):
			utils.BadRequest(c, "INVALID_TIME", "Arrival time must be after departure time", nil)
		default:
			h.logger.Error("CreateSchedule failed", zap.Error(err))
			utils.InternalError(c, "Failed to create schedule")
		}
		return
	}

	utils.Created(c, schedule, "Schedule created successfully")
}

func (h *ScheduleHandler) UpdateSchedule(c *gin.Context) {
	id := c.Param("id")
	var req dto.UpdateScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "VALIDATION_ERROR", "Invalid request body", err.Error())
		return
	}

	schedule, err := h.scheduleSvc.UpdateSchedule(c.Request.Context(), id, &req)
	if err != nil {
		if errors.Is(err, services.ErrScheduleNotFound) {
			utils.NotFound(c, "Schedule not found")
			return
		}
		utils.InternalError(c, "Failed to update schedule")
		return
	}

	utils.OK(c, schedule, "Schedule updated")
}

func (h *ScheduleHandler) CreateTrain(c *gin.Context) {
	var req dto.CreateTrainRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "VALIDATION_ERROR", "Invalid request body", err.Error())
		return
	}

	train, err := h.scheduleSvc.CreateTrain(c.Request.Context(), &req)
	if err != nil {
		utils.InternalError(c, "Failed to create train")
		return
	}

	utils.Created(c, train, "Train created")
}

func (h *ScheduleHandler) GetAllTrains(c *gin.Context) {
	trains, err := h.scheduleSvc.GetAllTrains(c.Request.Context())
	if err != nil {
		utils.InternalError(c, "Failed to fetch trains")
		return
	}
	utils.OK(c, trains, "Trains retrieved")
}
