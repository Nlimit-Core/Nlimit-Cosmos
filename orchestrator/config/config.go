package config

import (
	"os"
)

type Config struct {
	Environment      string
	APIPort          string
	CosmosRPC        string
	SolanaRPC        string
	AvalancheRPC     string
	DatabaseURL      string
	RedisURL         string
	PrometheusURL    string
}

func LoadConfig() (*Config, error) {
	return &Config{
		Environment:   getEnv("ENVIRONMENT", "development"),
		APIPort:       getEnv("API_PORT", "8080"),
		CosmosRPC:     getEnv("COSMOS_RPC", "http://cosmos:26657"),
		SolanaRPC:     getEnv("SOLANA_RPC", "http://solana:8899"),
		AvalancheRPC:  getEnv("AVALANCHE_RPC", "http://avalanche:9650"),
		DatabaseURL:   getEnv("DATABASE_URL", "postgres://user:pass@localhost/db"),
		RedisURL:      getEnv("REDIS_URL", "redis://localhost:6379"),
		PrometheusURL: getEnv("PROMETHEUS_URL", "http://localhost:9090"),
	}, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
