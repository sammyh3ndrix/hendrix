// Package httpapi wires the REST routes (under /api/v1/) and shared middleware.
package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"slices"
	"time"

	"github.com/sammyh3ndrix/hendrix/api/internal/agent"
	"github.com/sammyh3ndrix/hendrix/api/internal/auth"
	"github.com/sammyh3ndrix/hendrix/api/internal/config"
	"github.com/sammyh3ndrix/hendrix/api/internal/priors"
	"github.com/sammyh3ndrix/hendrix/api/internal/sim"
	"github.com/sammyh3ndrix/hendrix/api/internal/store"
)

// Deps are the parts the routes are built on.
type Deps struct {
	Auth  auth.Verifier
	Store *store.Store
	Agent agent.Agent
}

// New returns the root handler with every route and middleware attached.
func New(cfg config.Config, log *slog.Logger, d Deps) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/health", health(cfg))
	mux.HandleFunc("GET /api/v1/engine", engine)

	h := &ideas{cfg: cfg, log: log, store: d.Store, agent: d.Agent}
	mux.HandleFunc("GET /api/v1/ideas", signedIn(d.Auth, h.list))
	mux.HandleFunc("POST /api/v1/ideas", signedIn(d.Auth, h.create))
	mux.HandleFunc("GET /api/v1/ideas/{id}", signedIn(d.Auth, h.get))
	mux.HandleFunc("POST /api/v1/ideas/{id}/messages", signedIn(d.Auth, h.message))
	return recoverer(log, logRequests(log, securityHeaders(cors(cfg.AllowedOrigins, mux))))
}

// signedIn lets a request through only with a valid token. Guests have one too.
func signedIn(v auth.Verifier, next func(http.ResponseWriter, *http.Request, auth.User)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, err := v.Verify(r)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "unauthorized", "Please reload the page to sign in again.")
			return
		}
		next(w, r, u)
	}
}

func health(cfg config.Config) http.HandlerFunc {
	ai := "claude"
	if cfg.Demo() {
		ai = "demo"
	}
	return func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{
			"status":  "ok",
			"service": "api",
			"env":     cfg.Env,
			"version": cfg.Version,
			"ai":      ai,
		})
	}
}

// engine describes the building blocks, so the web app can label and format every number.
func engine(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Cache-Control", "public, max-age=3600")
	writeJSON(w, http.StatusOK, map[string]any{"version": sim.Version, "priors": priors.Version(), "kinds": sim.Kinds})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// securityHeaders sets the headers every API response carries.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

// cors allows only the origins in the allow-list.
func cors(allowed []string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && slices.Contains(allowed, origin) {
			h := w.Header()
			h.Set("Access-Control-Allow-Origin", origin)
			h.Set("Access-Control-Allow-Credentials", "true")
			h.Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Last-Event-ID")
			h.Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
			h.Add("Vary", "Origin")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

// Flush keeps server-sent events working through the recorder.
func (s *statusRecorder) Flush() {
	if f, ok := s.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// Unwrap lets http.ResponseController reach the connection's deadlines.
func (s *statusRecorder) Unwrap() http.ResponseWriter { return s.ResponseWriter }

func logRequests(log *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		log.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

func recoverer(log *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				log.Error("panic", "error", v, "path", r.URL.Path)
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
			}
		}()
		next.ServeHTTP(w, r)
	})
}
