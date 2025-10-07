package config

import (
	"os"
)

type Config struct {
	MySQL MySQLConfig
	ServerID uint32
}

type MySQLConfig struct {
	Host     string
	Port     uint16
	User     string
	Password string
	Database string
}

func Load() (*Config, error) {
	return &Config{
		MySQL: MySQLConfig{
			Host:     getEnv("MYSQL_HOST", "127.0.0.1"),
			Port:     3306,
			User:     getEnv("MYSQL_USER", "jules"),
			Password: getEnv("MYSQL_PASSWORD", "jules"),
			Database: getEnv("MYSQL_DATABASE", "testdb"),
		},
		ServerID: 100, // ID unique pour ce replica
	}, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}