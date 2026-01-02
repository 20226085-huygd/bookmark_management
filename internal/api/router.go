package api

import (
	"bookmark-management/internal/handler"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type Router struct {
	passwordHandler handler.PasswordHandler
	healthHandler   handler.HealthHandler
}

func NewRouter(passwordHandler handler.PasswordHandler, healthHandler handler.HealthHandler) *Router {
	return &Router{
		passwordHandler: passwordHandler,
		healthHandler:   healthHandler,
	}
}

func (rt *Router) RegisterRoutes(r *gin.Engine) {
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	
	apiV0 := r.Group("api/v0")
	{
		apiV0.GET("/health", rt.healthHandler.CheckHealth)
		apiV0.GET("/password", rt.passwordHandler.GenPass)
	}
}
