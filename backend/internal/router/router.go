package router

import (
	"papers-agent/backend/internal/config"
	"papers-agent/backend/internal/handler"
	"papers-agent/backend/internal/middleware"
	"papers-agent/backend/internal/repository"
	"papers-agent/backend/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

func Setup(cfg *config.Config, log zerolog.Logger, db *gorm.DB) *gin.Engine {
	if cfg.Log.Level == "debug" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// middleware chain
	router.Use(gin.Recovery())
	router.Use(middleware.RequestLogger(log))
	router.Use(middleware.RateLimiter(cfg.RateLimit))

	// dependencies
	userRepo := repository.NewUserRepository(db)
	userSvc := service.NewUserService(userRepo, cfg.JWT)
	userH := handler.NewUserHandler(userSvc, log)

	// routes
	registerRoutes(router, userH, cfg)

	return router
}
