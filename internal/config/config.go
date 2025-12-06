// File: internal/config/config.go

package config

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

// Config holds application configuration
type Config struct {
	Port               string
	LogEnabled         bool
	MaxConcurrent      int
	DefaultPackSizes   []int
	CalculationTimeout int // seconds
}

// Load reads configuration from .env file
func Load() *Config {
	// Load .env file if it exists
	loadEnvFile(".env")

	return &Config{
		Port:               getEnv("PORT", "8080"),
		LogEnabled:         getEnvBool("LOG_ENABLED", true),
		MaxConcurrent:      getEnvInt("MAX_CONCURRENT", 5),
		DefaultPackSizes:   getEnvIntSlice("DEFAULT_PACK_SIZES", []int{250, 500, 1000, 2000, 5000}),
		CalculationTimeout: getEnvInt("CALCULATION_TIMEOUT", 3),
	}
}

// loadEnvFile loads environment variables from a .env file
func loadEnvFile(filename string) {
	file, err := os.Open(filename)
	if err != nil {
		// .env file is optional, ignore if not found
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Parse KEY=VALUE
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		// Only set if not already in environment
		if os.Getenv(key) == "" {
			os.Setenv(key, value)
		}
	}
}

// getEnv gets string environment variable with default
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvBool gets boolean environment variable with default
func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		boolVal, err := strconv.ParseBool(value)
		if err == nil {
			return boolVal
		}
	}
	return defaultValue
}

// getEnvInt gets integer environment variable with default
func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		intVal, err := strconv.Atoi(value)
		if err == nil && intVal > 0 {
			return intVal
		}
	}
	return defaultValue
}

// getEnvIntSlice gets comma-separated integer slice with default
func getEnvIntSlice(key string, defaultValue []int) []int {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	parts := strings.Split(value, ",")
	result := make([]int, 0, len(parts))

	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if num, err := strconv.Atoi(trimmed); err == nil && num > 0 {
			result = append(result, num)
		}
	}

	if len(result) == 0 {
		return defaultValue
	}

	return result
}
