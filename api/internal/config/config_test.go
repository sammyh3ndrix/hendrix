package config

import (
	"strings"
	"testing"
)

func set(t *testing.T, env map[string]string) {
	t.Helper()
	for _, key := range []string{"HENDRIX_ENV", "API_ADDR", "SUPABASE_INTERNAL_URL", "ANTHROPIC_API_KEY",
		"GUEST_IDEA_LIMIT", "GUEST_MESSAGE_LIMIT", "USER_DAILY_MESSAGE_LIMIT"} {
		t.Setenv(key, "")
	}
	t.Setenv("DATABASE_URL", "postgresql://db")
	t.Setenv("SUPABASE_URL", "http://supabase.test/")
	for k, v := range env {
		t.Setenv(k, v)
	}
}

func TestLoadDefaults(t *testing.T) {
	set(t, map[string]string{"API_ALLOWED_ORIGINS": " http://a.test , ,http://b.test"})
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.Env != "local" || c.Addr != ":8080" || !c.Demo() {
		t.Fatalf("unexpected defaults: %+v", c)
	}
	if len(c.AllowedOrigins) != 2 || c.AllowedOrigins[1] != "http://b.test" {
		t.Fatalf("origins not split and trimmed: %q", c.AllowedOrigins)
	}
	if c.SupabaseURL != "http://supabase.test" || c.SupabaseInternalURL != c.SupabaseURL {
		t.Fatalf("supabase URLs = %q, %q", c.SupabaseURL, c.SupabaseInternalURL)
	}
	if c.GuestIdeaLimit != 1 || c.GuestMessageLimit != 10 || c.UserDailyMessageLimit != 50 {
		t.Fatalf("unexpected limits: %+v", c)
	}
}

func TestLoadRejects(t *testing.T) {
	for want, env := range map[string]map[string]string{
		"HENDRIX_ENV":         {"HENDRIX_ENV": "prod"},
		"DATABASE_URL":        {"DATABASE_URL": ""},
		"SUPABASE_URL":        {"SUPABASE_URL": ""},
		"ANTHROPIC_API_KEY":   {"HENDRIX_ENV": "production"}, // no demo mode for real users
		"GUEST_MESSAGE_LIMIT": {"GUEST_MESSAGE_LIMIT": "-1"},
	} {
		t.Run(want, func(t *testing.T) {
			set(t, env)
			if _, err := Load(); err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("err = %v, want it to mention %s", err, want)
			}
		})
	}
}
