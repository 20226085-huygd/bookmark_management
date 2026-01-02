package handler

import (
	"bookmark-management/internal/dto"
	"bookmark-management/internal/service"
	"bookmark-management/pkg/logger"
	"net/http"

	"github.com/gin-gonic/gin"
)

type healthHandler struct {
	svc service.HealthService
}

type HealthHandler interface {
	CheckHealth(c *gin.Context)
}

func NewHealthHandler(healthService service.HealthService) HealthHandler {
	return &healthHandler{
		svc: healthService,
	}
}

// CheckHealth godoc
// @Summary Check service health
// @Description Get the health status of the service
// @Tags health
// @Accept json
// @Produce json
// @Success 200 {object} dto.HealthCheckResponse
// @Failure 500 {object} map[string]string
// @Router /health [get]
func (h *healthHandler) CheckHealth(c *gin.Context) {
	log := logger.Get()
	
	info, err := h.svc.CheckHealth()
	if err != nil {
		log.Error().Err(err).Msg("Health check failed")
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	resp := dto.HealthCheckResponse{
		Message: "healthy",
		Data: dto.Info{
			ServiceName: info.ServiceName,
			InstanceID:  info.InstanceID,
		},
	}
	
	log.Debug().
		Str("service_name", info.ServiceName).
		Str("instance_id", info.InstanceID).
		Msg("Health check successful")
	
	c.JSON(http.StatusOK, resp)
}
