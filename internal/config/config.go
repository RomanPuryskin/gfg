package config

import (
	"log"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Postgres Postgres
	Server   Server
	JWT      JWT
	Logger   Logger
}

type Postgres struct {
	Host     string
	Port     int
	User     string
	Password string
	Name     string
	SSLMode  string
}

type Server struct {
	Port int
}

type JWT struct {
	Secret         string
	AccessDuration time.Duration
}

type Logger struct {
	LogLevel string
}

func MustLoad() (*Config, error) {

	return &Config{
		Postgres: Postgres{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnvInt("DB_PORT", 5432),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "postgres"),
			Name:     getEnv("DB_NAME", "booking_service"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		Server: Server{
			Port: getEnvInt("SERVER_PORT", 8080),
		},
		JWT: JWT{
			Secret:         getEnv("JWT_SECRET", "your-JWT-secret"),
			AccessDuration: getEnvDuration("JWT_ACCESS_DURATION", 15*time.Minute),
		},
		Logger: Logger{
			LogLevel: getEnv("LOGGER_LEVEL", "INFO"),
		},
	}, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	intVal, err := strconv.Atoi(value)
	if err != nil {
		log.Printf("Invalid value for %s: %s, using default: %v", key, value, defaultValue)
		return defaultValue
	}

	return intVal
}

func getEnvDuration(key string, defaultValue time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	duration, err := time.ParseDuration(value)
	if err != nil {
		log.Printf("Invalid duration for %s: %s, using default: %v", key, value, defaultValue)
		return defaultValue
	}

	return duration
}
