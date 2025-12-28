package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	ServerPort      string
	PostgresHost    string
	PostgresPort    string
	PostgresUser    string
	PostgresPassword string
	PostgresDB      string
	RedisHost       string
	RedisPort       string
	RedisPassword   string
	ZohoWebhookToken string
	TallyHost       string
	TallyPort       string
	Environment     string
}

func Load() (*Config, error) {
	cfg := &Config{
		ServerPort:       getEnv("SERVER_PORT", "8080"),
		PostgresHost:     getEnv("POSTGRES_HOST", "localhost"),
		PostgresPort:     getEnv("POSTGRES_PORT", "5432"),
		PostgresUser:     getEnv("POSTGRES_USER", "postgres"),
		PostgresPassword: getEnv("POSTGRES_PASSWORD", ""),
		PostgresDB:       getEnv("POSTGRES_DB", "diesel_tracking"),
		RedisHost:        getEnv("REDIS_HOST", "localhost"),
		RedisPort:        getEnv("REDIS_PORT", "6379"),
		RedisPassword:    getEnv("REDIS_PASSWORD", ""),
		ZohoWebhookToken: getEnv("ZOHO_WEBHOOK_TOKEN", ""),
		TallyHost:        getEnv("TALLY_HOST", "localhost"),
		TallyPort:        getEnv("TALLY_PORT", "9000"),
		Environment:      getEnv("ENVIRONMENT", "development"),
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) Validate() error {
	if c.PostgresPassword == "" {
		return fmt.Errorf("POSTGRES_PASSWORD is required")
	}
	if c.ZohoWebhookToken == "" && c.Environment == "production" {
		return fmt.Errorf("ZOHO_WEBHOOK_TOKEN is required in production")
	}
	return nil
}

func (c *Config) GetPostgresConnString() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		c.PostgresHost, c.PostgresPort, c.PostgresUser, c.PostgresPassword, c.PostgresDB,
	)
}

func (c *Config) GetRedisAddr() string {
	return fmt.Sprintf("%s:%s", c.RedisHost, c.RedisPort)
}

func (c *Config) GetTallyURL() string {
	return fmt.Sprintf("http://%s:%s", c.TallyHost, c.TallyPort)
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}
