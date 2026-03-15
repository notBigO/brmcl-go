package handlers

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/metro/platform/internal/dto"
	"github.com/metro/platform/internal/middleware"
	"github.com/metro/platform/internal/models"
	"github.com/metro/platform/internal/services"
	"github.com/metro/platform/internal/utils"
	"go.uber.org/zap"
)

type SOSHandler struct {
	sosSvc services.SOSService
	logger *zap.Logger
}

func NewSOSHandler(sosSvc services.SOSService, logger *zap.Logger) *SOSHandler {
	return &SOSHandler{sosSvc: sosSvc, logger: logger}
}

func (h *SOSHandler) RaiseAlert(c *gin.Context) {
	var req dto.CreateSOSRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "VALIDATION_ERROR", "Invalid request body", err.Error())
		return
	}

	userID := middleware.GetUserID(c)
	alert, err := h.sosSvc.RaiseAlert(c.Request.Context(), userID, &req)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrStationNotFound):
			utils.NotFound(c, "Station not found")
		default:
			h.logger.Error("RaiseAlert failed", zap.Error(err))
			utils.InternalError(c, "Failed to raise SOS alert")
		}
		return
	}

	utils.Created(c, alert, "SOS alert raised. Help is on the way.")
}

func (h *SOSHandler) GetMyAlerts(c *gin.Context) {
	userID := middleware.GetUserID(c)
	pq := utils.GetPagination(c)

	alerts, total, err := h.sosSvc.GetMyAlerts(c.Request.Context(), userID, pq.Page, pq.PageSize)
	if err != nil {
		utils.InternalError(c, "Failed to fetch alerts")
		return
	}

	utils.OKWithPagination(c, alerts, utils.BuildPaginationMeta(pq, total), "Alerts retrieved")
}

func (h *SOSHandler) GetAlert(c *gin.Context) {
	alertID := c.Param("id")
	alert, err := h.sosSvc.GetAlert(c.Request.Context(), alertID)
	if err != nil {
		if errors.Is(err, services.ErrSOSNotFound) {
			utils.NotFound(c, "Alert not found")
			return
		}
		utils.InternalError(c, "Failed to fetch alert")
		return
	}
	utils.OK(c, alert, "Alert retrieved")
}

func (h *SOSHandler) GetPendingAlerts(c *gin.Context) {
	pq := utils.GetPagination(c)
	alerts, total, err := h.sosSvc.GetPendingAlerts(c.Request.Context(), pq.Page, pq.PageSize)
	if err != nil {
		utils.InternalError(c, "Failed to fetch pending alerts")
		return
	}
	utils.OKWithPagination(c, alerts, utils.BuildPaginationMeta(pq, total), "Pending alerts retrieved")
}

func (h *SOSHandler) GetStationAlerts(c *gin.Context) {
	stationID := c.Param("station_id")
	pq := utils.GetPagination(c)

	var status *models.SOSStatus
	if s := c.Query("status"); s != "" {
		st := models.SOSStatus(s)
		status = &st
	}

	alerts, total, err := h.sosSvc.GetStationAlerts(c.Request.Context(), stationID, status, pq.Page, pq.PageSize)
	if err != nil {
		utils.InternalError(c, "Failed to fetch station alerts")
		return
	}

	utils.OKWithPagination(c, alerts, utils.BuildPaginationMeta(pq, total), "Station alerts retrieved")
}

func (h *SOSHandler) AcknowledgeAlert(c *gin.Context) {
	alertID := c.Param("id")
	managerID := middleware.GetUserID(c)

	var req dto.AcknowledgeSOSRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "VALIDATION_ERROR", "Acknowledgement note is required", err.Error())
		return
	}

	alert, err := h.sosSvc.AcknowledgeAlert(c.Request.Context(), alertID, managerID, &req)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrSOSNotFound):
			utils.NotFound(c, "Alert not found")
		case errors.Is(err, services.ErrSOSAlreadyResolved):
			utils.Conflict(c, "ALREADY_RESOLVED", "Alert is already resolved")
		default:
			utils.InternalError(c, "Failed to acknowledge alert")
		}
		return
	}

	utils.OK(c, alert, "Alert acknowledged")
}

func (h *SOSHandler) ResolveAlert(c *gin.Context) {
	alertID := c.Param("id")

	var req dto.ResolveSOSRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "VALIDATION_ERROR", "Resolution note is required", err.Error())
		return
	}

	alert, err := h.sosSvc.ResolveAlert(c.Request.Context(), alertID, &req)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrSOSNotFound):
			utils.NotFound(c, "Alert not found")
		case errors.Is(err, services.ErrSOSAlreadyResolved):
			utils.Conflict(c, "ALREADY_RESOLVED", "Alert is already resolved")
		default:
			utils.InternalError(c, "Failed to resolve alert")
		}
		return
	}

	utils.OK(c, alert, "Alert resolved")
}
