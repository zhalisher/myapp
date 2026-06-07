package config

import (
	"os"
	"strconv"
)

type Config struct {
	// Postgres
	PostgresURI string
	// Redis
	RedisAddr string
	// JWT
	JWTSecret        string
	JWTAccessExpMin  int
	JWTRefreshExpDay int
	// GRPC
	GRPCPort    string
	MetricsPort string
}

func Load() *Config {
	return &Config{
		PostgresURI:      getEnv("POSTGRES_URI", ""),
		RedisAddr:        getEnv("REDIS_ADDR", ""),
		JWTSecret:        getEnv("JWT_SECRET", ""),
		JWTAccessExpMin:  getEnvInt("JWT_ACCESS_EXP_MIN", 15),
		JWTRefreshExpDay: getEnvInt("JWT_REFRESH_EXP_DAY", 7),
		GRPCPort:         getEnv("GRPC_PORT", ""),
		MetricsPort:      getEnv("METRICS_PORT", ""),
	}
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if val, ok := os.LookupEnv(key); ok {
		if i, err := strconv.Atoi(val); err == nil {
			return i
		}
	}
	return fallback
}
