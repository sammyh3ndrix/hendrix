// Package config reads the API's settings from environment variables.
// Secrets arrive the same way: locally from .env, on AWS from SSM Parameter Store.
package config

import (
	"fmt"
	"os"
	"strings"
)

// Config holds everything the server needs at start-up.
type Config struct {
	Env            string   // local, ci, staging, production
	Addr           string   // listen address, e.g. ":8080"
	Version        string   // build version, set at build time
	AllowedOrigins []string // CORS allow-list
}

// Load reads the environment and validates it.
func Load() (Config, error) {
	c := Config{
		Env:            get("HENDRIX_ENV", "local"),
		Addr:           get("API_ADDR", ":8080"),
		Version:        get("HENDRIX_VERSION", "dev"),
		AllowedOrigins: split(get("API_ALLOWED_ORIGINS", "http://localhost:3000")),
	}
	switch c.Env {
	case "local", "ci", "staging", "production":
	default:
		return Config{}, fmt.Errorf("HENDRIX_ENV must be local, ci, staging or production, got %q", c.Env)
	}
	return c, nil
}

func get(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func split(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}
