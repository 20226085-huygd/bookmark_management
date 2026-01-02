package api

import (
	"bookmark-management/internal/handler"
	"bookmark-management/internal/service"
)

func InitializeAPI(cfg *Config) Engine {
	passwordService := service.NewPasswordService()
	passwordHandler := handler.NewPasswordHandler(passwordService)

	healthService := service.NewHealthService(cfg.ServiceName, cfg.InstanceID)
	healthHandler := handler.NewHealthHandler(healthService)

	router := NewRouter(passwordHandler, healthHandler)

	return New(cfg, router)
}
