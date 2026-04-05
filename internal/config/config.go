package config

import (
	"os"
	"github.com/eduardopaino/monday-tui/internal/db"
)

const TokenKey = "monday_api_token"

type Config struct {
	APIToken string
	DBPath   string
}

func Load(database *db.DB) (*Config, error) {
	cfg := &Config{
		DBPath: "monday-tui.db",
	}

	// 1. Tenta carregar da variável de ambiente
	envToken := os.Getenv("MONDAY_API_TOKEN")
	if envToken != "" {
		cfg.APIToken = envToken
		// Salva no banco para persistência futura se desejar
		database.SaveConfig(TokenKey, envToken)
		return cfg, nil
	}

	// 2. Tenta carregar do banco de dados
	dbToken, err := database.GetConfig(TokenKey)
	if err != nil {
		return nil, err
	}
	cfg.APIToken = dbToken

	return cfg, nil
}
