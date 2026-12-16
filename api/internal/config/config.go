// Package config reads the API's settings from environment variables.
// Secrets arrive the same way: locally from .env, on AWS from SSM Parameter Store.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config holds everything the server needs at start-up.
type Config struct {
	Env            string   // local, ci, staging, production
	Addr           string   // listen address, e.g. ":8080"
	Version        string   // build version, set at build time
	AllowedOrigins []string // CORS allow-list

	DatabaseURL         string
	SupabaseURL         string // the address browsers use, which is also the token issuer
	SupabaseInternalURL string // how this server reaches Supabase, when that differs (Docker)
	AnthropicAPIKey     string // empty means demo mode, allowed only in local and ci

	// Limits on AI use. 0 means no limit.
	GuestIdeaLimit        int
	GuestMessageLimit     int // in total
	UserDailyMessageLimit int
}

// Demo reports whether the app runs without Claude.
func (c Config) Demo() bool { return c.AnthropicAPIKey == "" }

// Load reads the environment and validates it.
func Load() (Config, error) {
	c := Config{
		Env:            get("HENDRIX_ENV", "local"),
		Addr:           get("API_ADDR", ":8080"),
		Version:        get("HENDRIX_VERSION", "dev"),
		AllowedOrigins: split(get("API_ALLOWED_ORIGINS", "http://localhost:3000")),

		DatabaseURL:     get("DATABASE_URL", ""),
		SupabaseURL:     strings.TrimRight(get("SUPABASE_URL", ""), "/"),
		AnthropicAPIKey: get("ANTHROPIC_API_KEY", ""),
	}
	c.SupabaseInternalURL = strings.TrimRight(get("SUPABASE_INTERNAL_URL", c.SupabaseURL), "/")

	var errs []error
	for _, l := range []struct {
		key      string
		fallback int
		into     *int
	}{
		{"GUEST_IDEA_LIMIT", 1, &c.GuestIdeaLimit},
		{"GUEST_MESSAGE_LIMIT", 10, &c.GuestMessageLimit},
		{"USER_DAILY_MESSAGE_LIMIT", 50, &c.UserDailyMessageLimit},
	} {
		n, err := strconv.Atoi(get(l.key, strconv.Itoa(l.fallback)))
		if err != nil || n < 0 {
			errs = append(errs, fmt.Errorf("%s must be a whole number, 0 or more", l.key))
		}
		*l.into = n
	}
	switch c.Env {
	case "local", "ci":
	case "staging", "production":
		if c.Demo() {
			errs = append(errs, errors.New("ANTHROPIC_API_KEY is required in staging and production"))
		}
	default:
		errs = append(errs, fmt.Errorf("HENDRIX_ENV must be local, ci, staging or production, got %q", c.Env))
	}
	if c.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL is required"))
	}
	if c.SupabaseURL == "" {
		errs = append(errs, errors.New("SUPABASE_URL is required"))
	}
	return c, errors.Join(errs...)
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
