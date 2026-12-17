// Command server runs the Hendrix API.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sammyh3ndrix/hendrix/api/internal/agent"
	"github.com/sammyh3ndrix/hendrix/api/internal/auth"
	"github.com/sammyh3ndrix/hendrix/api/internal/config"
	"github.com/sammyh3ndrix/hendrix/api/internal/fx"
	"github.com/sammyh3ndrix/hendrix/api/internal/httpapi"
	"github.com/sammyh3ndrix/hendrix/api/internal/store"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := store.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	verifier, err := auth.NewSupabase(ctx, cfg.SupabaseURL, cfg.SupabaseInternalURL)
	if err != nil {
		return err
	}
	var ai agent.Agent = agent.Demo{Delay: 40 * time.Millisecond}
	if cfg.Demo() {
		log.Warn("ANTHROPIC_API_KEY is not set: running in demo mode with sample numbers")
	} else {
		ai = agent.NewClaude(cfg.AnthropicAPIKey, fx.New(fx.DailyURL))
	}

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           httpapi.New(cfg, log, httpapi.Deps{Auth: verifier, Store: db, Agent: ai}),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		IdleTimeout:       120 * time.Second,
		// No WriteTimeout: chat replies stream over SSE for as long as they take.
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("listening", "addr", cfg.Addr, "env", cfg.Env, "version", cfg.Version)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
