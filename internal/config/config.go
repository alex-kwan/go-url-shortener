package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port         string
	BaseURL      string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

func Load() Config {
	port := getEnv("PORT", "8080")
	baseURL := getEnv("BASE_URL", "http://localhost:"+port)

	return Config{
		Port:         port,
		BaseURL:      baseURL,
		ReadTimeout:  getEnvDurationSeconds("READ_TIMEOUT_SECONDS", 10),
		WriteTimeout: getEnvDurationSeconds("WRITE_TIMEOUT_SECONDS", 10),
	}
}

func getEnv(key string, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}

func getEnvDurationSeconds(key string, fallback int) time.Duration {
	raw := getEnv(key, strconv.Itoa(fallback))
	seconds, err := strconv.Atoi(raw)
	if err != nil || seconds <= 0 {
		seconds = fallback
	}
	return time.Duration(seconds) * time.Second
}
