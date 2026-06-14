package admin

import (
	"papers-agent/backend/internal/config"
	"papers-agent/backend/internal/handler"
	"papers-agent/backend/internal/middleware"

	"github.com/gin-gonic/gin"
)

func Register(rg *gin.RouterGroup, userH *handler.UserHandler, cfg *config.Config) {
	admin := rg.Group("/admin")
	admin.Use(middleware.AuthRequired(cfg.JWT.Secret))
	admin.Use(middleware.RequireRole("admin"))
	{
		admin.GET("/users", userH.ListUsers)
		admin.GET("/users/:id", userH.GetUser)
		admin.PUT("/users/:id", userH.UpdateUser)
		admin.DELETE("/users/:id", userH.DeleteUser)
	}
}
