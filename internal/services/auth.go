package services

import (
	"context"
	"errors"
	"time"

	"github.com/metro/platform/internal/cache"
	"github.com/metro/platform/internal/config"
	"github.com/metro/platform/internal/dto"
	"github.com/metro/platform/internal/models"
	"github.com/metro/platform/internal/repository"
	"github.com/metro/platform/internal/utils"
	"go.uber.org/zap"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrUserInactive       = errors.New("account is deactivated")
	ErrEmailTaken         = errors.New("email already registered")
	ErrPhoneTaken         = errors.New("phone number already registered")
	ErrInvalidToken       = errors.New("invalid or expired token")
	ErrInsufficientFunds  = errors.New("insufficient wallet balance")
)

type AuthService interface {
	Register(ctx context.Context, req *dto.RegisterRequest) (*models.User, *utils.TokenPair, error)
	Login(ctx context.Context, req *dto.LoginRequest) (*models.User, *utils.TokenPair, error)
	RefreshToken(ctx context.Context, refreshToken string) (*utils.TokenPair, error)
	Logout(ctx context.Context, accessToken, refreshToken string) error
	GetProfile(ctx context.Context, userID string) (*models.User, error)
	TopUpWallet(ctx context.Context, userID string, amount float64) (*models.User, error)
	ChangePassword(ctx context.Context, userID, oldPassword, newPassword string) error
}

type authService struct {
	userRepo repository.UserRepository
	cfg      *config.Config
	cache    *cache.RedisClient
	logger   *zap.Logger
}

func NewAuthService(
	userRepo repository.UserRepository,
	cfg *config.Config,
	cache *cache.RedisClient,
	logger *zap.Logger,
) AuthService {
	return &authService{
		userRepo: userRepo,
		cfg:      cfg,
		cache:    cache,
		logger:   logger,
	}
}

func (s *authService) Register(ctx context.Context, req *dto.RegisterRequest) (*models.User, *utils.TokenPair, error) {
	// Check for duplicate email
	_, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err == nil {
		return nil, nil, ErrEmailTaken
	}
	if !errors.Is(err, repository.ErrNotFound) {
		return nil, nil, err
	}

	// Check for duplicate phone
	_, err = s.userRepo.FindByPhone(ctx, req.Phone)
	if err == nil {
		return nil, nil, ErrPhoneTaken
	}
	if !errors.Is(err, repository.ErrNotFound) {
		return nil, nil, err
	}

	role := req.Role
	if role == "" || (role != models.RoleCustomer && role != models.RoleStationManager) {
		role = models.RoleCustomer
	}

	user := &models.User{
		Name:     req.Name,
		Email:    req.Email,
		Phone:    req.Phone,
		Role:     role,
		IsActive: true,
	}

	if err := user.SetPassword(req.Password); err != nil {
		return nil, nil, err
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, nil, err
	}

	tokens, err := s.issueTokens(ctx, user)
	if err != nil {
		return nil, nil, err
	}

	s.logger.Info("User registered", zap.String("user_id", user.ID.String()), zap.String("role", string(user.Role)))
	return user, tokens, nil
}

func (s *authService) Login(ctx context.Context, req *dto.LoginRequest) (*models.User, *utils.TokenPair, error) {
	user, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, nil, ErrInvalidCredentials
		}
		return nil, nil, err
	}

	if !user.IsActive {
		return nil, nil, ErrUserInactive
	}

	if !user.CheckPassword(req.Password) {
		return nil, nil, ErrInvalidCredentials
	}

	now := time.Now()
	user.LastLoginAt = &now
	_ = s.userRepo.Update(ctx, user)

	tokens, err := s.issueTokens(ctx, user)
	if err != nil {
		return nil, nil, err
	}

	s.logger.Info("User logged in", zap.String("user_id", user.ID.String()))
	return user, tokens, nil
}

func (s *authService) RefreshToken(ctx context.Context, refreshToken string) (*utils.TokenPair, error) {
	rt, err := s.userRepo.FindRefreshToken(ctx, refreshToken)
	if err != nil {
		return nil, ErrInvalidToken
	}

	if rt.Revoked || time.Now().After(rt.ExpiresAt) {
		return nil, ErrInvalidToken
	}

	// Rotate refresh token
	if err := s.userRepo.RevokeRefreshToken(ctx, refreshToken); err != nil {
		return nil, err
	}

	return s.issueTokens(ctx, &rt.User)
}

func (s *authService) Logout(ctx context.Context, accessToken, refreshToken string) error {
	// Blacklist the access token until it expires
	claims, _ := utils.ParseToken(accessToken, s.cfg.JWT.Secret)
	if claims != nil {
		ttl := time.Until(claims.ExpiresAt.Time)
		if ttl > 0 {
			_ = s.cache.Set(ctx, cache.TokenBlacklistKey(accessToken), true, ttl)
		}
	}

	if refreshToken != "" {
		_ = s.userRepo.RevokeRefreshToken(ctx, refreshToken)
	}

	return nil
}

func (s *authService) GetProfile(ctx context.Context, userID string) (*models.User, error) {
	return s.userRepo.FindByID(ctx, userID)
}

func (s *authService) TopUpWallet(ctx context.Context, userID string, amount float64) (*models.User, error) {
	if err := s.userRepo.UpdateWallet(ctx, userID, amount); err != nil {
		return nil, err
	}
	return s.userRepo.FindByID(ctx, userID)
}

func (s *authService) ChangePassword(ctx context.Context, userID, oldPassword, newPassword string) error {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return err
	}

	if !user.CheckPassword(oldPassword) {
		return ErrInvalidCredentials
	}

	if err := user.SetPassword(newPassword); err != nil {
		return err
	}

	// Revoke all existing sessions
	if err := s.userRepo.RevokeAllUserTokens(ctx, userID); err != nil {
		s.logger.Warn("Failed to revoke all tokens on password change", zap.Error(err))
	}

	return s.userRepo.Update(ctx, user)
}

func (s *authService) issueTokens(ctx context.Context, user *models.User) (*utils.TokenPair, error) {
	tokens, err := utils.GenerateTokenPair(user, s.cfg.JWT.Secret, s.cfg.JWT.AccessTTL, s.cfg.JWT.RefreshTTL)
	if err != nil {
		return nil, err
	}

	rt := &models.RefreshToken{
		UserID:    user.ID.String(),
		Token:     tokens.RefreshToken,
		ExpiresAt: time.Now().Add(s.cfg.JWT.RefreshTTL),
	}
	if err := s.userRepo.CreateRefreshToken(ctx, rt); err != nil {
		return nil, err
	}

	return tokens, nil
}
