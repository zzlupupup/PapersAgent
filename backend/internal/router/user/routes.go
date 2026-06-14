package user

import (
	"papers-agent/backend/internal/config"
	"papers-agent/backend/internal/handler"
	"papers-agent/backend/internal/middleware"

	"github.com/gin-gonic/gin"
)

func Register(rg *gin.RouterGroup, userH *handler.UserHandler, cfg *config.Config) {
	auth := rg.Group("/auth")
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
}
