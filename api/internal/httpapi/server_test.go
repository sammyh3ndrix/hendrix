package httpapi

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sammyh3ndrix/hendrix/api/internal/config"
)

func testServer() http.Handler {
	cfg := config.Config{Env: "ci", Version: "test", AllowedOrigins: []string{"http://localhost:3000"}}
	return New(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), Deps{})
}

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	testServer().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/health", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body["status"] != "ok" || body["env"] != "ci" {
		t.Fatalf("unexpected body: %v", body)
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("security headers missing")
	}
}

func TestHealthRejectsPost(t *testing.T) {
	rec := httptest.NewRecorder()
	testServer().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/health", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
}

func TestCORSOnlyForAllowedOrigins(t *testing.T) {
	for origin, want := range map[string]string{
		"http://localhost:3000": "http://localhost:3000",
		"https://evil.example":  "",
	} {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
		req.Header.Set("Origin", origin)
		rec := httptest.NewRecorder()
		testServer().ServeHTTP(rec, req)
		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != want {
			t.Errorf("origin %s: allow-origin = %q, want %q", origin, got, want)
		}
	}
}

func TestEngineDescribesEveryBlock(t *testing.T) {
	rec := httptest.NewRecorder()
	testServer().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/engine", nil))
	var body struct {
		Version string `json:"version"`
		Kinds   []struct {
			Name   string `json:"name"`
			Fields []struct {
				Name  string `json:"name"`
				Money bool   `json:"money"`
			} `json:"fields"`
		} `json:"kinds"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("%d %v", rec.Code, err)
	}
	if body.Version == "" || len(body.Kinds) < 20 || body.Kinds[0].Fields[0].Name != "price" || !body.Kinds[0].Fields[0].Money {
		t.Errorf("body = %+v", body)
	}
}
