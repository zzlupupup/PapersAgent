package router

import (
	"papers-agent/backend/internal/config"
	"papers-agent/backend/internal/handler"
	"papers-agent/backend/internal/middleware"
	"papers-agent/backend/internal/mq"
	"papers-agent/backend/internal/repository"
	"papers-agent/backend/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

func Setup(cfg *config.Config, log zerolog.Logger, db *gorm.DB, rdb *redis.Client) *gin.Engine {
	if cfg.Log.Level == "debug" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// middleware chain
	router.Use(gin.Recovery())
	router.Use(middleware.RequestLogger(log))
	router.Use(middleware.CORS(cfg.CORS))
	router.Use(middleware.RateLimiter(cfg.RateLimit))

	// mq
	publisher := mq.NewPublisher(rdb, log)

	// repositories
	userRepo := repository.NewUserRepository(db)
	paperRepo := repository.NewPaperRepository(db)

	// services
	userSvc := service.NewUserService(userRepo, cfg.JWT)
	paperSvc := service.NewPaperService(paperRepo, publisher)

	// handlers
	userH := handler.NewUserHandler(userSvc, log)
	paperH := handler.NewPaperHandler(paperSvc)

	// routes
	api := router.Group("/api")
	{
		api.GET("/health", userH.Health)
		api.GET("/ping", userH.Ping)

		// auth
		auth := api.Group("/auth")
		{
			auth.POST("/register", userH.Register)
			auth.POST("/login", userH.Login)

			protected := auth.Group("")
			protected.Use(middleware.AuthRequired(cfg.JWT.Secret))
			{
				protected.GET("/profile", userH.Profile)
				protected.PUT("/profile", userH.UpdateProfile)
			}
		}

		// admin
		admin := api.Group("/admin")
		admin.Use(middleware.AuthRequired(cfg.JWT.Secret))
		admin.Use(middleware.RequireRole("admin"))
		{
			admin.GET("/users", userH.ListUsers)
			admin.GET("/users/:id", userH.GetUser)
			admin.PUT("/users/:id", userH.UpdateUser)
			admin.DELETE("/users/:id", userH.DeleteUser)
		}

		// papers (authenticated)
		papers := api.Group("/papers")
		papers.Use(middleware.AuthRequired(cfg.JWT.Secret))
		{
			papers.POST("", paperH.Upload)
			papers.GET("", paperH.List)
			papers.GET("/search", paperH.Search)
			papers.GET("/:id", paperH.Get)
			papers.DELETE("/:id", paperH.Delete)
		}
	}

	return router
}
