package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds all application configuration
type Config struct {
	// UniFi Controller settings
	UniFiHost     string
	UniFiPort     string
	UniFiUsername string
	UniFiPassword string
	UniFiSite     string
	UniFiSkipTLS  bool

	// Database settings
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	// Application settings
	PollInterval time.Duration
	ServerPort   string
}

// Load reads configuration from environment variables
func Load() *Config {
	pollInterval, _ := strconv.Atoi(getEnv("POLL_INTERVAL_SECONDS", "60"))
	skipTLS, _ := strconv.ParseBool(getEnv("UNIFI_SKIP_TLS", "true"))

	return &Config{
		// UniFi settings
		UniFiHost:     getEnv("UNIFI_HOST", ""),
		UniFiPort:     getEnv("UNIFI_PORT", "443"),
		UniFiUsername: getEnv("UNIFI_USERNAME", ""),
		UniFiPassword: getEnv("UNIFI_PASSWORD", ""),
		UniFiSite:     getEnv("UNIFI_SITE", "default"),
		UniFiSkipTLS:  skipTLS,

		// Database settings
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "netria"),
		DBPassword: getEnv("DB_PASSWORD", "netria"),
		DBName:     getEnv("DB_NAME", "netria"),
		DBSSLMode:  getEnv("DB_SSLMODE", "disable"),

		// Application settings
		PollInterval: time.Duration(pollInterval) * time.Second,
		ServerPort:   getEnv("SERVER_PORT", "8080"),
	}
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
