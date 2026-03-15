package handlers

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/metro/platform/internal/dto"
	"github.com/metro/platform/internal/middleware"
	"github.com/metro/platform/internal/services"
	"github.com/metro/platform/internal/utils"
	"go.uber.org/zap"
)

type TicketHandler struct {
	ticketSvc services.TicketService
	logger    *zap.Logger
}

func NewTicketHandler(ticketSvc services.TicketService, logger *zap.Logger) *TicketHandler {
	return &TicketHandler{ticketSvc: ticketSvc, logger: logger}
}

func (h *TicketHandler) BookTicket(c *gin.Context) {
	var req dto.BookTicketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "VALIDATION_ERROR", "Invalid request body", err.Error())
		return
	}

	userID := middleware.GetUserID(c)
	ticket, err := h.ticketSvc.BookTicket(c.Request.Context(), userID, &req)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrScheduleNotFound):
			utils.NotFound(c, "Schedule not found")
		case errors.Is(err, services.ErrNoSeatsAvailable):
			utils.UnprocessableEntity(c, "NO_SEATS", "No seats available for the selected schedule")
		case errors.Is(err, services.ErrInsufficientFunds):
			utils.UnprocessableEntity(c, "INSUFFICIENT_FUNDS", "Insufficient wallet balance. Please top up your wallet.")
		case errors.Is(err, services.ErrPastDeparture):
			utils.BadRequest(c, "PAST_DEPARTURE", "Cannot book tickets for past schedules", nil)
		default:
			h.logger.Error("BookTicket failed", zap.Error(err))
			utils.InternalError(c, "Booking failed. Please try again.")
		}
		return
	}

	utils.Created(c, ticket, "Ticket booked successfully")
}

func (h *TicketHandler) GetMyTickets(c *gin.Context) {
	userID := middleware.GetUserID(c)
	pq := utils.GetPagination(c)

	tickets, total, err := h.ticketSvc.GetUserTickets(c.Request.Context(), userID, pq.Page, pq.PageSize)
	if err != nil {
		utils.InternalError(c, "Failed to fetch tickets")
		return
	}

	utils.OKWithPagination(c, tickets, utils.BuildPaginationMeta(pq, total), "Tickets retrieved")
}

func (h *TicketHandler) GetTicket(c *gin.Context) {
	ticketID := c.Param("id")
	userID := middleware.GetUserID(c)
	role := middleware.GetUserRole(c)

	ticket, err := h.ticketSvc.GetTicket(c.Request.Context(), ticketID, userID, role)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrTicketNotFound):
			utils.NotFound(c, "Ticket not found")
		case errors.Is(err, services.ErrUnauthorizedTicket):
			utils.Forbidden(c, "You are not authorized to view this ticket")
		default:
			utils.InternalError(c, "Failed to fetch ticket")
		}
		return
	}

	utils.OK(c, ticket, "Ticket retrieved")
}

func (h *TicketHandler) CancelTicket(c *gin.Context) {
	ticketID := c.Param("id")
	userID := middleware.GetUserID(c)

	var req dto.CancelTicketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "VALIDATION_ERROR", "Cancellation reason is required", err.Error())
		return
	}

	ticket, err := h.ticketSvc.CancelTicket(c.Request.Context(), ticketID, userID, &req)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrTicketNotFound):
			utils.NotFound(c, "Ticket not found")
		case errors.Is(err, services.ErrTicketAlreadyCancelled):
			utils.Conflict(c, "ALREADY_CANCELLED", "Ticket is already cancelled")
		case errors.Is(err, services.ErrTicketUsed):
			utils.UnprocessableEntity(c, "TICKET_USED", "Used tickets cannot be cancelled")
		case errors.Is(err, services.ErrTicketExpired):
			utils.UnprocessableEntity(c, "TICKET_EXPIRED", "Expired tickets cannot be cancelled")
		case errors.Is(err, services.ErrUnauthorizedTicket):
			utils.Forbidden(c, "You are not authorized to cancel this ticket")
		default:
			h.logger.Error("CancelTicket failed", zap.Error(err))
			utils.InternalError(c, "Cancellation failed")
		}
		return
	}

	utils.OK(c, ticket, "Ticket cancelled successfully")
}

func (h *TicketHandler) ValidateTicket(c *gin.Context) {
	var req struct {
		TicketNumber string `json:"ticket_number" binding:"required"`
		StationID    string `json:"station_id"    binding:"required,uuid"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "VALIDATION_ERROR", "ticket_number and station_id are required", err.Error())
		return
	}

	ticket, err := h.ticketSvc.ValidateTicket(c.Request.Context(), req.TicketNumber, req.StationID)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrTicketNotFound):
			utils.NotFound(c, "Ticket not found")
		case errors.Is(err, services.ErrTicketExpired):
			utils.UnprocessableEntity(c, "TICKET_EXPIRED", "Ticket has expired")
		default:
			utils.UnprocessableEntity(c, "INVALID_TICKET", err.Error())
		}
		return
	}

	utils.OK(c, ticket, "Ticket is valid")
}
