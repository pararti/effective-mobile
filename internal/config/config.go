package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	ListenAddress string `mapstructure:"LISTEN_ADDRESS"`
	DBHost        string `mapstructure:"DB_HOST"`
	DBPort        int    `mapstructure:"DB_PORT"`
	DBUser        string `mapstructure:"DB_USER"`
	DBPassword    string `mapstructure:"DB_PASSWORD"`
	DBName        string `mapstructure:"DB_DBNAME"`
	DBSSLMode     string `mapstructure:"DB_SSLMODE"`
	LogLevel      string `mapstructure:"LOG_LEVEL"`
}

func (c *Config) Validate() error {
	if c.ListenAddress == "" {
		c.ListenAddress = ":8080"
	}
	if c.DBSSLMode == "" {
		c.DBSSLMode = "disable"
	}
	if c.DBPort == 0 {
		c.DBPort = 5432
	}
	return nil
}

func (c *Config) DSN() string {
	pswd := c.DBPassword
	if strings.Contains(pswd, " ") {
		pswd = fmt.Sprintf(`"%s"`, pswd)
	}

	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.DBHost, c.DBPort, c.DBUser, pswd, c.DBName, c.DBSSLMode)
}

func Load() (*Config, error) {
	cfg := &Config{}

	// Load from environment variables directly
	if addr := os.Getenv("LISTEN_ADDRESS"); addr != "" {
		cfg.ListenAddress = addr
	}
	if host := os.Getenv("DB_HOST"); host != "" {
		cfg.DBHost = host
	}
	if portStr := os.Getenv("DB_PORT"); portStr != "" {
		if port, err := strconv.Atoi(portStr); err == nil {
			cfg.DBPort = port
		}
	}
	if user := os.Getenv("DB_USER"); user != "" {
		cfg.DBUser = user
	}
	if pwd := os.Getenv("DB_PASSWORD"); pwd != "" {
		cfg.DBPassword = pwd
	}
	if name := os.Getenv("DB_DBNAME"); name != "" {
		cfg.DBName = name
	}
	if ssl := os.Getenv("DB_SSLMODE"); ssl != "" {
		cfg.DBSSLMode = ssl
	}
	if level := os.Getenv("LOG_LEVEL"); level != "" {
		cfg.LogLevel = level
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}
