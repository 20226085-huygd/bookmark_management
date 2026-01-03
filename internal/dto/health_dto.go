package dto

type HealthCheckResponse struct {
	Message string `json:"message"`
	Data    Info   `json:"data"`
}

type Info struct {
	ServiceName string `json:"serviceName"`
	InstanceID  string `json:"instanceId"`
}
