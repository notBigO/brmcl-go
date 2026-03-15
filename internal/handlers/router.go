package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/metro/platform/internal/cache"
	"github.com/metro/platform/internal/config"
	"github.com/metro/platform/internal/middleware"
	"github.com/metro/platform/internal/models"
	"go.uber.org/zap"
)

type Router struct {
	engine          *gin.Engine
	cfg             *config.Config
	redis           *cache.RedisClient
	logger          *zap.Logger
	authHandler     *AuthHandler
	scheduleHandler *ScheduleHandler
	ticketHandler   *TicketHandler
	sosHandler      *SOSHandler
	healthHandler   *HealthHandler
}

func NewRouter(
	cfg *config.Config,
	redis *cache.RedisClient,
	logger *zap.Logger,
	authHandler *AuthHandler,
	scheduleHandler *ScheduleHandler,
	ticketHandler *TicketHandler,
	sosHandler *SOSHandler,
) *Router {
	if cfg.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	engine := gin.New()

	return &Router{
		engine:          engine,
		cfg:             cfg,
		redis:           redis,
		logger:          logger,
		authHandler:     authHandler,
		scheduleHandler: scheduleHandler,
		ticketHandler:   ticketHandler,
		sosHandler:      sosHandler,
		healthHandler:   NewHealthHandler(),
	}
}

func (r *Router) Setup() *gin.Engine {
	r.engine.Use(middleware.Recovery(r.logger))
	r.engine.Use(middleware.CORS(r.cfg.App.Env))
	r.engine.Use(middleware.RequestLogger(r.logger))

	r.engine.GET("/health", r.healthHandler.Health)
	r.engine.GET("/ready", r.healthHandler.Ready)
	v1 := r.engine.Group("/api/v1")

	auth := v1.Group("/auth")
	{
		auth.POST("/register", r.authHandler.Register)
		auth.POST("/login", r.authHandler.Login)
		auth.POST("/refresh", r.authHandler.RefreshToken)
	}

	authMiddleware := middleware.Auth(r.cfg, r.redis, r.logger)

	protected := v1.Group("")
	protected.Use(authMiddleware)
	{
		protected.POST("/auth/logout", r.authHandler.Logout)
		protected.GET("/auth/me", r.authHandler.GetProfile)
		protected.POST("/auth/wallet/topup", r.authHandler.TopUpWallet)
		protected.POST("/auth/change-password", r.authHandler.ChangePassword)

		protected.GET("/stations", r.scheduleHandler.GetStations)

		protected.GET("/schedules/search", r.scheduleHandler.SearchSchedules)
		protected.GET("/schedules/:id", r.scheduleHandler.GetSchedule)

		tickets := protected.Group("/tickets")
		tickets.Use(middleware.RequireRole(models.RoleCustomer, models.RoleAdmin))
		{
			tickets.POST("", r.ticketHandler.BookTicket)
			tickets.GET("", r.ticketHandler.GetMyTickets)
			tickets.GET("/:id", r.ticketHandler.GetTicket)
			tickets.DELETE("/:id", r.ticketHandler.CancelTicket)
		}

		sos := protected.Group("/sos")
		{
			sos.POST("", r.sosHandler.RaiseAlert)
			sos.GET("/my", r.sosHandler.GetMyAlerts)
			sos.GET("/:id", r.sosHandler.GetAlert)
		}

		manager := protected.Group("/manager")
		manager.Use(middleware.RequireRole(models.RoleStationManager, models.RoleAdmin))
		{
			manager.POST("/trains", r.scheduleHandler.CreateTrain)
			manager.GET("/trains", r.scheduleHandler.GetAllTrains)
			manager.POST("/schedules", r.scheduleHandler.CreateSchedule)
			manager.PATCH("/schedules/:id", r.scheduleHandler.UpdateSchedule)
			manager.POST("/tickets/validate", r.ticketHandler.ValidateTicket)
			manager.GET("/sos/pending", r.sosHandler.GetPendingAlerts)
			manager.GET("/stations/:station_id/sos", r.sosHandler.GetStationAlerts)
			manager.PATCH("/sos/:id/acknowledge", r.sosHandler.AcknowledgeAlert)
			manager.PATCH("/sos/:id/resolve", r.sosHandler.ResolveAlert)
		}
	}

	return r.engine
}
