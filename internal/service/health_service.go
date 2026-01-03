package service

import "bookmark-management/internal/dto"

type healthService struct {
	serviceName string
	instanceID  string
}

//go:generate mockery --name HealthService --filename health_service.go
type HealthService interface {
	CheckHealth() (dto.Info, error)
}

func NewHealthService(serviceName string, instanceId string) HealthService {
	return &healthService{serviceName: serviceName, instanceID: instanceId}
}

func (h *healthService) CheckHealth() (dto.Info, error) {
	return dto.Info{
		ServiceName: h.serviceName,
		InstanceID:  h.instanceID,
	}, nil
}
