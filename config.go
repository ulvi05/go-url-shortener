package main

import (
	"fmt"
	"net/url"
	"os"
	"strings"
)

type config struct {
	Port     string
	BaseURL  string
	DBPath   string
	selfHost string
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func loadConfig() (config, error) {
	cfg := config{
		Port:    getenv("PORT", "8080"),
		BaseURL: strings.TrimRight(getenv("BASE_URL", "http://localhost:8080"), "/"),
		DBPath:  getenv("DB_PATH", "links.db"),
	}

	u, err := url.Parse(cfg.BaseURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return config{}, fmt.Errorf("invalid BASE_URL: %q (example: https://sho.rt)", cfg.BaseURL)
	}
	cfg.selfHost = u.Host

	return cfg, nil
}
