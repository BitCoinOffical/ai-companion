package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	App AppConfig
}

type AppConfig struct {
	Port       string `env:"APP_PORT,required"`
	GroqApiKey string `env:"GROQ_API_KEY,required"`
}

func NewLoad() (*Config, error) {
	var cfg Config
	if err := env.Parse(&cfg.App); err != nil {
		return nil, fmt.Errorf("App: env.Parse: %w", err)
	}

	return &cfg, nil
}
