package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	External ExternalAPIConfig
	Logging  LoggingConfig
}

type ServerConfig struct {
	Port string
}

type DatabaseConfig struct {
	Host            string
	Port            string
	Name            string
	User            string
	Password        string
	SSLMode         string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
}

type ExternalAPIConfig struct {
	URL             string
	DelayAPIBaseURL string
	DelayAPISeconds int
}

type LoggingConfig struct {
	Level string
}

func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8080"),
		},
		Database: DatabaseConfig{
			Host:            getEnv("DB_HOST", "localhost"),
			Port:            getEnv("DB_PORT", "5433"),
			Name:            getEnv("DB_NAME", "demo_db"),
			User:            getEnv("DB_USER", "yugabyte"),
			Password:        getEnv("DB_PASSWORD", "yugabyte"),
			SSLMode:         getEnv("DB_SSLMODE", "disable"),
			MaxOpenConns:    getEnvAsInt("DB_MAX_OPEN_CONNS", 10),
			MaxIdleConns:    getEnvAsInt("DB_MAX_IDLE_CONNS", 5),
			ConnMaxLifetime: getEnvAsDuration("DB_CONN_MAX_LIFETIME", 30*time.Minute),
			ConnMaxIdleTime: getEnvAsDuration("DB_CONN_MAX_IDLE_TIME", 10*time.Minute),
		},
		External: ExternalAPIConfig{
			URL:             getEnv("EXTERNAL_API_URL", "https://jsonplaceholder.typicode.com/posts/1"),
			DelayAPIBaseURL: getEnv("EXTERNAL_DELAY_API_BASE_URL", "https://postman-echo.com/delay"),
			DelayAPISeconds: getEnvAsInt("EXTERNAL_DELAY_API_DELAY_SECONDS", 1),
		},
		Logging: LoggingConfig{
			Level: getEnv("LOG_LEVEL", "info"),
		},
	}
}

func (c *Config) GetDSN() string {
	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.Database.Host,
		c.Database.Port,
		c.Database.User,
		c.Database.Password,
		c.Database.Name,
		c.Database.SSLMode,
	)
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if value, err := strconv.Atoi(valueStr); err == nil {
		return value
	}
	return defaultValue
}

func getEnvAsDuration(key string, defaultValue time.Duration) time.Duration {
	valueStr := os.Getenv(key)
	if value, err := time.ParseDuration(valueStr); err == nil {
		return value
	}
	return defaultValue
}

func (c *Config) Print() {
	log.Printf("=== Application Configuration ===")
	log.Printf("Server Port: %s", c.Server.Port)
	log.Printf("Database Host: %s", c.Database.Host)
	log.Printf("Database Port: %s", c.Database.Port)
	log.Printf("Database Name: %s", c.Database.Name)
	log.Printf("Database User: %s", c.Database.User)
	log.Printf("Max Open Connections: %d", c.Database.MaxOpenConns)
	log.Printf("Max Idle Connections: %d", c.Database.MaxIdleConns)
	log.Printf("Connection Max Lifetime: %s", c.Database.ConnMaxLifetime)
	log.Printf("Connection Max Idle Time: %s", c.Database.ConnMaxIdleTime)
	log.Printf("External API URL: %s", c.External.URL)
	log.Printf("External Delay API: %s", c.External.DelayAPIBaseURL)
	log.Printf("External Delay Seconds: %d", c.External.DelayAPISeconds)
	log.Printf("Log Level: %s", c.Logging.Level)
	log.Printf("================================")
}
