package api

import "github.com/kelseyhightower/envconfig"

type Config struct {
	Port        string `envconfig:"PORT" default:"8000"`
	ServiceName string `envconfig:"SERVICE_NAME" default:"bookmark-management"`
	InstanceID  string `envconfig:"INSTANCE_ID" default:"bookmark-management"`
}

func NewConfig() (*Config, error) {
	cfg := &Config{}
	err := envconfig.Process("", cfg)
	if err != nil {
		return nil, err
	}

	return cfg, nil
}
