package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
)

type Env string

const (
	EnvProd = "Prod"
	EnvDev  = "Dev"
)

type Config struct {
	Postgres PostgresConfig
	App      AppConfig
}

type PostgresConfig struct {
	DBUser     string `env:"DB_USER,required"`
	DBPassword string `env:"DB_PASSWORD,required"`
	DBHost     string `env:"DB_HOST,required"`
	DBPort     string `env:"DB_PORT,required"`
	DBName     string `env:"DB_NAME,required"`
}

type AppConfig struct {
	Port       string `env:"APP_PORT,required"`
	DebugLevel string `env:"DEBUG_LEVEL,required"`
	GroqApiKey string `env:"GROQ_API_KEY,required"`
}

func NewLoad() (*Config, error) {
	var cfg Config
	if err := env.Parse(&cfg.Postgres); err != nil {
		return nil, fmt.Errorf("Postgres: env.Parse: %w", err)
	}

	if err := env.Parse(&cfg.App); err != nil {
		return nil, fmt.Errorf("App: env.Parse: %w", err)
	}

	var env Env = Env(cfg.App.DebugLevel)
	if env != EnvProd && env != EnvDev {
		return nil, fmt.Errorf("incorrect debug level: %s", env)
	}

	return &cfg, nil
}
