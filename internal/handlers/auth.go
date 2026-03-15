package handlers

import (
	"errors"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/metro/platform/internal/dto"
	"github.com/metro/platform/internal/middleware"
	"github.com/metro/platform/internal/services"
	"github.com/metro/platform/internal/utils"
	"go.uber.org/zap"
)

type AuthHandler struct {
	authSvc services.AuthService
	logger  *zap.Logger
}

func NewAuthHandler(authSvc services.AuthService, logger *zap.Logger) *AuthHandler {
	return &AuthHandler{authSvc: authSvc, logger: logger}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "VALIDATION_ERROR", "Invalid request body", err.Error())
		return
	}

	user, tokens, err := h.authSvc.Register(c.Request.Context(), &req)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrEmailTaken):
			utils.Conflict(c, "EMAIL_TAKEN", "Email address is already registered")
		case errors.Is(err, services.ErrPhoneTaken):
			utils.Conflict(c, "PHONE_TAKEN", "Phone number is already registered")
		default:
			h.logger.Error("Register failed", zap.Error(err))
			utils.InternalError(c, "Registration failed")
		}
		return
	}

	utils.Created(c, gin.H{
		"user":   dto.ToUserResponse(user),
		"tokens": tokens,
	}, "Registration successful")
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "VALIDATION_ERROR", "Invalid request body", err.Error())
		return
	}

	user, tokens, err := h.authSvc.Login(c.Request.Context(), &req)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrInvalidCredentials):
			utils.Unauthorized(c, "Invalid email or password")
		case errors.Is(err, services.ErrUserInactive):
			utils.Forbidden(c, "Your account has been deactivated. Contact support.")
		default:
			h.logger.Error("Login failed", zap.Error(err))
			utils.InternalError(c, "Login failed")
		}
		return
	}

	utils.OK(c, gin.H{
		"user":   dto.ToUserResponse(user),
		"tokens": tokens,
	}, "Login successful")
}

func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req dto.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "VALIDATION_ERROR", "refresh_token is required", nil)
		return
	}

	tokens, err := h.authSvc.RefreshToken(c.Request.Context(), req.RefreshToken)
	if err != nil {
		utils.Unauthorized(c, "Invalid or expired refresh token")
		return
	}

	utils.OK(c, tokens, "Token refreshed")
}

func (h *AuthHandler) Logout(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	accessToken := ""
	if parts := strings.SplitN(authHeader, " ", 2); len(parts) == 2 {
		accessToken = parts[1]
	}

	var req dto.RefreshTokenRequest
	_ = c.ShouldBindJSON(&req)

	_ = h.authSvc.Logout(c.Request.Context(), accessToken, req.RefreshToken)
	utils.OK(c, nil, "Logged out successfully")
}

func (h *AuthHandler) GetProfile(c *gin.Context) {
	userID := middleware.GetUserID(c)
	user, err := h.authSvc.GetProfile(c.Request.Context(), userID)
	if err != nil {
		utils.NotFound(c, "User not found")
		return
	}
	utils.OK(c, dto.ToUserResponse(user), "Profile retrieved")
}

func (h *AuthHandler) TopUpWallet(c *gin.Context) {
	var req dto.TopUpWalletRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "VALIDATION_ERROR", "Invalid amount", err.Error())
		return
	}

	userID := middleware.GetUserID(c)
	user, err := h.authSvc.TopUpWallet(c.Request.Context(), userID, req.Amount)
	if err != nil {
		utils.InternalError(c, "Failed to top up wallet")
		return
	}

	utils.OK(c, dto.ToUserResponse(user), "Wallet topped up successfully")
}

func (h *AuthHandler) ChangePassword(c *gin.Context) {
	var req dto.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "VALIDATION_ERROR", "Invalid request", err.Error())
		return
	}

	userID := middleware.GetUserID(c)
	if err := h.authSvc.ChangePassword(c.Request.Context(), userID, req.OldPassword, req.NewPassword); err != nil {
		if errors.Is(err, services.ErrInvalidCredentials) {
			utils.BadRequest(c, "WRONG_PASSWORD", "Current password is incorrect", nil)
			return
		}
		utils.InternalError(c, "Failed to change password")
		return
	}

	utils.OK(c, nil, "Password changed successfully. Please log in again.")
}
