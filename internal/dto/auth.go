package dto

import "github.com/metro/platform/internal/models"

type RegisterRequest struct {
	Name     string          `json:"name"  binding:"required,min=2,max=100"`
	Email    string          `json:"email" binding:"required,email"`
	Phone    string          `json:"phone" binding:"required,min=10,max=15"`
	Password string          `json:"password" binding:"required,min=8"`
	Role     models.UserRole `json:"role"`
}

type LoginRequest struct {
	Email    string `json:"email"    binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=8"`
}

type UserResponse struct {
	ID            string          `json:"id"`
	Name          string          `json:"name"`
	Email         string          `json:"email"`
	Phone         string          `json:"phone"`
	Role          models.UserRole `json:"role"`
	IsActive      bool            `json:"is_active"`
	WalletBalance float64         `json:"wallet_balance"`
}

func ToUserResponse(u *models.User) *UserResponse {
	return &UserResponse{
		ID:            u.ID.String(),
		Name:          u.Name,
		Email:         u.Email,
		Phone:         u.Phone,
		Role:          u.Role,
		IsActive:      u.IsActive,
		WalletBalance: u.WalletBalance,
	}
}

type TopUpWalletRequest struct {
	Amount float64 `json:"amount" binding:"required,gt=0,lte=5000"`
}
