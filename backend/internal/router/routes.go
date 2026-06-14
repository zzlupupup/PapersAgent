package router

import (
	"papers-agent/backend/internal/config"
	"papers-agent/backend/internal/handler"

	"github.com/gin-gonic/gin"

	routeradmin "papers-agent/backend/internal/router/admin"
	routeruser "papers-agent/backend/internal/router/user"
)

func registerRoutes(router *gin.Engine, userH *handler.UserHandler, cfg *config.Config) {
	api := router.Group("/api")
	{
		api.GET("/health", userH.Health)
		api.GET("/ping", userH.Ping)

		routeruser.Register(api, userH, cfg)
		routeradmin.Register(api, userH, cfg)
	}
}
