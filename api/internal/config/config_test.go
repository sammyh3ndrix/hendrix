package config

import "testing"

func TestLoadDefaults(t *testing.T) {
	t.Setenv("HENDRIX_ENV", "")
	t.Setenv("API_ALLOWED_ORIGINS", " http://a.test , ,http://b.test")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.Env != "local" || c.Addr != ":8080" {
		t.Fatalf("unexpected defaults: %+v", c)
	}
	if len(c.AllowedOrigins) != 2 || c.AllowedOrigins[1] != "http://b.test" {
		t.Fatalf("origins not split and trimmed: %q", c.AllowedOrigins)
	}
}

func TestLoadRejectsUnknownEnv(t *testing.T) {
	t.Setenv("HENDRIX_ENV", "prod")
	if _, err := Load(); err == nil {
		t.Fatal("expected an error for an unknown environment")
	}
}
