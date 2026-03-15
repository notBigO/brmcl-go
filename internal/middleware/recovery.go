package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/metro/platform/internal/utils"
	"go.uber.org/zap"
)

func Recovery(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				logger.Error("Panic recovered",
					zap.Any("error", err),
					zap.String("path", c.Request.URL.Path),
					zap.String("method", c.Request.Method),
				)
				c.AbortWithStatusJSON(http.StatusInternalServerError, utils.APIResponse{
					Success: false,
					Error: &utils.APIError{
						Code:    "INTERNAL_ERROR",
						Message: "An unexpected error occurred",
					},
				})
			}
		}()
		c.Next()
	}
}
