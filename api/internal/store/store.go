// Package store is the only code that talks to Postgres.
//
// Reads, and everything on ideas, run inside asUser, which takes on the user's identity for the
// transaction, so row-level security applies even if a check here is missing. The connection's own
// role writes messages, runs and ai_turns, which users must not be able to write themselves.
package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sammyh3ndrix/hendrix/api/internal/auth"
	"github.com/sammyh3ndrix/hendrix/api/internal/sim"
)

var (
	// ErrNotFound means it doesn't exist or belongs to someone else. Callers can't tell which.
	ErrNotFound = errors.New("not found")
	// ErrIdeaLimit and ErrMessageLimit mean the user has used up their allowance.
	ErrIdeaLimit    = errors.New("idea limit reached")
	ErrMessageLimit = errors.New("message limit reached")
)

// Idea is one saved idea.
type Idea struct {
	ID        uuid.UUID `json:"id"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Message is one chat message.
type Message struct {
	ID        uuid.UUID `json:"id"`
	Role      string    `json:"role"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

// Run is a saved simulation with everything needed to reproduce it.
type Run struct {
	ID            uuid.UUID  `json:"id"`
	Assumptions   sim.Model  `json:"assumptions"`
	Seed          int64      `json:"seed"`
	EngineVersion string     `json:"engine_version"`
	Result        sim.Result `json:"result"`
	CreatedAt     time.Time  `json:"created_at"`
}

// Detail is an idea with its chat and latest run.
type Detail struct {
	Idea
	Messages []Message `json:"messages"`
	Run      *Run      `json:"run"`
}

// Usage is what one AI reply cost, in tokens.
type Usage struct {
	InputTokens, OutputTokens, CacheReadTokens int64
}

// Store wraps the connection pool.
type Store struct{ pool *pgxpool.Pool }

// Open connects and checks the connection.
func Open(ctx context.Context, url string) (*Store, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("reach database: %w", err)
	}
	return &Store{pool}, nil
}

// Close releases every connection.
func (s *Store) Close() { s.pool.Close() }

func (s *Store) asUser(ctx context.Context, u auth.User, fn func(pgx.Tx) error) error {
	claims, err := json.Marshal(map[string]any{
		"sub": u.ID, "role": "authenticated", "is_anonymous": u.Guest,
	})
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		// Both settings are local: they end with the transaction and can't leak to the next user.
		if _, err := tx.Exec(ctx, `select set_config('request.jwt.claims', $1, true)`, string(claims)); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `set local role authenticated`); err != nil {
			return err
		}
		return fn(tx)
	})
}

// Ideas lists the user's ideas, newest activity first.
func (s *Store) Ideas(ctx context.Context, u auth.User) ([]Idea, error) {
	var out []Idea
	err := s.asUser(ctx, u, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select id, title, created_at, updated_at from public.ideas
			order by updated_at desc limit 200`)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Idea])
		return err
	})
	return out, err
}

// CreateIdea saves a new idea. limit is the most ideas this user may have; 0 means no limit.
func (s *Store) CreateIdea(ctx context.Context, u auth.User, title string, limit int) (Idea, error) {
	var idea Idea
	err := s.asUser(ctx, u, func(tx pgx.Tx) error {
		if limit > 0 {
			if err := lockUser(ctx, tx, u); err != nil {
				return err
			}
			var n int
			if err := tx.QueryRow(ctx, `select count(*) from public.ideas`).Scan(&n); err != nil {
				return err
			}
			if n >= limit {
				return ErrIdeaLimit
			}
		}
		return tx.QueryRow(ctx, `insert into public.ideas (title) values ($1)
			returning id, title, created_at, updated_at`, title).
			Scan(&idea.ID, &idea.Title, &idea.CreatedAt, &idea.UpdatedAt)
	})
	return idea, err
}

// Idea loads one idea with its chat and latest run.
func (s *Store) Idea(ctx context.Context, u auth.User, id uuid.UUID) (Detail, error) {
	var d Detail
	err := s.asUser(ctx, u, func(tx pgx.Tx) error {
		var err error
		d, err = loadIdea(ctx, tx, id)
		return err
	})
	return d, err
}

func loadIdea(ctx context.Context, tx pgx.Tx, id uuid.UUID) (Detail, error) {
	var d Detail
	err := tx.QueryRow(ctx, `select id, title, created_at, updated_at from public.ideas where id = $1`, id).
		Scan(&d.ID, &d.Title, &d.CreatedAt, &d.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return d, ErrNotFound
	}
	if err != nil {
		return d, err
	}
	rows, err := tx.Query(ctx, `select id, role, content, created_at from public.messages
		where idea_id = $1 order by seq`, id)
	if err != nil {
		return d, err
	}
	if d.Messages, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Message]); err != nil {
		return d, err
	}
	var r Run
	// Runs from the walking skeleton have a different shape. Nothing was deployed with them, so
	// those ideas just show no model until the next reply.
	err = tx.QueryRow(ctx, `select id, assumptions, seed, engine_version, result, created_at
		from public.simulation_runs where idea_id = $1 and engine_version <> 'skeleton-1'
		order by seq desc limit 1`, id).
		Scan(&r.ID, &r.Assumptions, &r.Seed, &r.EngineVersion, &r.Result, &r.CreatedAt)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
	case err != nil:
		return d, err
	default:
		d.Run = &r
	}
	return d, nil
}

// Users can read their messages and runs but not write them, so the functions below use the
// connection's own role. Each statement checks the owner itself.

// AddUserMessage saves what the user said and returns the idea including it.
func (s *Store) AddUserMessage(ctx context.Context, u auth.User, idea uuid.UUID, text string) (Detail, error) {
	if err := s.addMessage(ctx, u, idea, "user", text); err != nil {
		return Detail{}, err
	}
	return s.Idea(ctx, u, idea)
}

// AddReply saves the AI's reply.
func (s *Store) AddReply(ctx context.Context, u auth.User, idea uuid.UUID, text string) error {
	return s.addMessage(ctx, u, idea, "assistant", text)
}

func (s *Store) addMessage(ctx context.Context, u auth.User, idea uuid.UUID, role, text string) error {
	tag, err := s.pool.Exec(ctx, `with owned as (
			update public.ideas set updated_at = now() where id = $1 and owner_id = $2 returning id)
		insert into public.messages (idea_id, role, content) select id, $3, $4 from owned`,
		idea, u.ID, role, text)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// AddRun saves a simulation.
func (s *Store) AddRun(ctx context.Context, u auth.User, idea uuid.UUID, a sim.Model, seed int64, res sim.Result) (Run, error) {
	r := Run{Assumptions: a, Seed: seed, EngineVersion: sim.Version, Result: res}
	err := s.pool.QueryRow(ctx, `insert into public.simulation_runs
		(idea_id, assumptions, seed, engine_version, result)
		select id, $3, $4, $5, $6 from public.ideas where id = $1 and owner_id = $2
		returning id, created_at`, idea, u.ID, a, seed, sim.Version, res).Scan(&r.ID, &r.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, ErrNotFound
	}
	return r, err
}

// StartTurn reserves one AI reply before any money is spent. Guests get limit replies in total,
// everyone else gets limit per day; 0 means no limit. It fails with ErrNotFound unless the idea
// belongs to the user.
func (s *Store) StartTurn(ctx context.Context, u auth.User, idea uuid.UUID, model string, limit int) (uuid.UUID, error) {
	var id uuid.UUID
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := lockUser(ctx, tx, u); err != nil { // two tabs can't both take the last one
			return err
		}
		var used int
		if err := tx.QueryRow(ctx, `select count(*) from public.ai_turns
			where owner_id = $1 and status <> 'failed'
			  and ($2 or created_at > now() - interval '1 day')`, u.ID, u.Guest).Scan(&used); err != nil {
			return err
		}
		if limit > 0 && used >= limit {
			return ErrMessageLimit
		}
		err := tx.QueryRow(ctx, `insert into public.ai_turns (owner_id, idea_id, model)
			select $1, i.id, $3 from public.ideas i where i.id = $2 and i.owner_id = $1
			returning id`, u.ID, idea, model).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	})
	return id, err
}

// FinishTurn records what the reply cost. ok is whether the turn counts against the allowance.
func (s *Store) FinishTurn(ctx context.Context, turn uuid.UUID, ok bool, use Usage) error {
	status := "done"
	if !ok {
		status = "failed"
	}
	_, err := s.pool.Exec(ctx, `update public.ai_turns set status = $2, input_tokens = $3,
		output_tokens = $4, cache_read_tokens = $5, finished_at = now() where id = $1`,
		turn, status, use.InputTokens, use.OutputTokens, use.CacheReadTokens)
	return err
}

func lockUser(ctx context.Context, tx pgx.Tx, u auth.User) error {
	_, err := tx.Exec(ctx, `select pg_advisory_xact_lock(hashtextextended($1, 0))`, u.ID.String())
	return err
}
