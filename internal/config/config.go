package config

import (
	"fmt"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	DatabaseURL string `env:"DATABASE_URL" env-required:"true"`
	ServerPort  string `env:"SERVER_PORT" env-default:"8080"`
	LogLevel    string `env:"LOG_LEVEL" env-default:"info"`
	RunSeed     bool   `env:"RUN_SEED" env-default:"true"`
}

func Load() (*Config, error) {
	config := &Config{}

	if _, err := os.Stat(".env"); err == nil {
		if err := cleanenv.ReadConfig(".env", config); err != nil {
			return nil, fmt.Errorf("read .env config: %w", err)
		}
	} else {
		if err := cleanenv.ReadEnv(config); err != nil {
			return nil, fmt.Errorf("read env config: %w", err)
		}
	}

	return config, nil
}
