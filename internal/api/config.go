package api

import (
	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Port        string `envconfig:"PORT" default:":8000"`
	ServiceName string `envconfig:"SERVICE_NAME" default:"bookmark-management"`
	InstanceID  string `envconfig:"INSTANCE_ID" default:"bookmark-management"`
	LogLevel    string `envconfig:"LOG_LEVEL" default:"info"`
	LogPretty   bool   `envconfig:"LOG_PRETTY" default:"true"`
}

func NewConfig() (*Config, error) {
	_ = godotenv.Load()
	
	cfg := &Config{}
	err := envconfig.Process("", cfg)
	if err != nil {
		return nil, err
	}

	if cfg.InstanceID == "" {
		cfg.InstanceID = uuid.NewString()
	}

	return cfg, nil
}
