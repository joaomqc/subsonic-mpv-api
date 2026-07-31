package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	BaseURL  string
	Username string
	Password string
	Salt     string
	Port     string
	APIKey   string
}

func Load() (Config, error) {
	cfg := Config{
		BaseURL:  getEnv("SUBSONIC_URL", ""),
		Username: getEnv("SUBSONIC_USER", ""),
		Password: getEnv("SUBSONIC_PASS", ""),
		Salt:     getEnv("SUBSONIC_SALT", ""),
		Port:     getEnv("PORT", "5644"),
		APIKey:   getEnv("API_KEY", ""),
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) Validate() error {
	if strings.TrimSpace(c.BaseURL) == "" {
		return errors.New("base URL is required")
	}
	if _, err := url.ParseRequestURI(c.BaseURL); err != nil {
		return fmt.Errorf("invalid base URL: %w", err)
	}
	if strings.TrimSpace(c.Username) == "" {
		return errors.New("username is required")
	}
	if strings.TrimSpace(c.Password) == "" {
		return errors.New("password is required")
	}

	port := strings.TrimSpace(c.Port)
	if port == "" {
		port = "5644"
	}
	parsedPort, err := strconv.Atoi(port)
	if err != nil || parsedPort < 1 || parsedPort > 65535 {
		return fmt.Errorf("port must be a valid TCP port: %s", port)
	}
	return nil
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
