package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Settings struct {
	Address   string `env:"ADDRESS" envDefault:"0.0.0.0"`
	Port      int    `env:"PORT" envDefault:"8080"`
	Directory string `env:"DATA_DIRECTORY" envDefault:"data"`
	Debug     bool   `env:"DEBUG"`
	APIKey    string `env:"TWELVE_DATA_API_KEY"`
	RESTURL   string `env:"TWELVE_DATA_REST_URL" envDefault:"https://api.twelvedata.com"`
	StreamURL string `env:"TWELVE_DATA_WS_URL" envDefault:"wss://ws.twelvedata.com/v1/quotes/price"`
}

func Load() (Settings, error) {
	if loadError := godotenv.Load(); loadError != nil && !errors.Is(loadError, os.ErrNotExist) {
		return Settings{}, fmt.Errorf("read environment: %w", loadError)
	}

	var settings Settings
	if parseError := env.Parse(&settings); parseError != nil {
		return Settings{}, fmt.Errorf("parse environment: %w", parseError)
	}

	return settings, nil
}

func (settings Settings) StatePath() string {
	return filepath.Join(settings.Directory, "alerts.db")
}
