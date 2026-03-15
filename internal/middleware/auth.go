package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/metro/platform/internal/cache"
	"github.com/metro/platform/internal/config"
	"github.com/metro/platform/internal/models"
	"github.com/metro/platform/internal/utils"
	"go.uber.org/zap"
)

const (
	CtxUserID    = "user_id"
	CtxUserEmail = "user_email"
	CtxUserRole  = "user_role"
)

func Auth(cfg *config.Config, redis *cache.RedisClient, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			utils.Unauthorized(c, "Authorization header is required")
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			utils.Unauthorized(c, "Invalid authorization format. Use: Bearer <token>")
			c.Abort()
			return
		}

		tokenStr := parts[1]

		blacklisted, err := redis.Exists(c.Request.Context(), cache.TokenBlacklistKey(tokenStr))
		if err != nil {
			logger.Warn("Redis blacklist check failed", zap.Error(err))
		}
		if blacklisted {
			utils.Unauthorized(c, "Token has been revoked")
			c.Abort()
			return
		}

		claims, err := utils.ParseToken(tokenStr, cfg.JWT.Secret)
		if err != nil {
			switch err {
			case utils.ErrTokenExpired:
				utils.Unauthorized(c, "Token has expired")
			default:
				utils.Unauthorized(c, "Invalid token")
			}
			c.Abort()
			return
		}

		c.Set(CtxUserID, claims.UserID)
		c.Set(CtxUserEmail, claims.Email)
		c.Set(CtxUserRole, string(claims.Role))
		c.Next()
	}
}

func RequireRole(roles ...models.UserRole) gin.HandlerFunc {
	return func(c *gin.Context) {
		roleStr, exists := c.Get(CtxUserRole)
		if !exists {
			utils.Unauthorized(c, "Not authenticated")
			c.Abort()
			return
		}

		userRole := models.UserRole(roleStr.(string))
		for _, role := range roles {
			if userRole == role {
				c.Next()
				return
			}
		}

		utils.Forbidden(c, "You do not have permission to access this resource")
		c.Abort()
	}
}

func GetUserID(c *gin.Context) string {
	id, _ := c.Get(CtxUserID)
	if id == nil {
		return ""
	}
	return id.(string)
}

func GetUserRole(c *gin.Context) models.UserRole {
	role, _ := c.Get(CtxUserRole)
	if role == nil {
		return ""
	}
	return models.UserRole(role.(string))
}
