package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/sammyh3ndrix/hendrix/api/internal/agent"
	"github.com/sammyh3ndrix/hendrix/api/internal/auth"
	"github.com/sammyh3ndrix/hendrix/api/internal/config"
	"github.com/sammyh3ndrix/hendrix/api/internal/sim"
	"github.com/sammyh3ndrix/hendrix/api/internal/store"
)

const (
	maxBody         = 64 << 10
	maxTitleChars   = 200
	maxMessageChars = 8000
	turnTimeout     = 5 * time.Minute
	saveTimeout     = 10 * time.Second
)

type ideas struct {
	cfg   config.Config
	log   *slog.Logger
	store *store.Store
	agent agent.Agent
}

func (h *ideas) list(w http.ResponseWriter, r *http.Request, u auth.User) {
	out, err := h.store.Ideas(r.Context(), u)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ideas": out})
}

func (h *ideas) create(w http.ResponseWriter, r *http.Request, u auth.User) {
	var body struct {
		Title string `json:"title"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	title := strings.TrimSpace(body.Title)
	if n := utf8.RuneCountInString(title); n == 0 || n > maxTitleChars {
		writeError(w, http.StatusBadRequest, "bad_request", fmt.Sprintf("A title needs 1 to %d characters.", maxTitleChars))
		return
	}
	limit := 0
	if u.Guest {
		limit = h.cfg.GuestIdeaLimit
	}
	idea, err := h.store.CreateIdea(r.Context(), u, title, limit)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, idea)
}

func (h *ideas) get(w http.ResponseWriter, r *http.Request, u auth.User) {
	id, ok := ideaID(w, r)
	if !ok {
		return
	}
	detail, err := h.store.Idea(r.Context(), u, id)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

// message saves what the user said, then streams the reply as server-sent events:
//
//	tool.status   {"label": "..."}   what is happening right now
//	canvas.patch    {"run": {...}}          a new simulation for the canvas
//	canvas.insight  {"kind", "data"}        a stress test or goal, worked out from the latest run
//	text.delta    {"text": "..."}    the next piece of the reply
//	turn.done     {}                 finished and saved
//	error         {"error", "code"}  stopped early; whatever was written is saved
//
// Closing the connection stops the reply, and stops paying for it.
func (h *ideas) message(w http.ResponseWriter, r *http.Request, u auth.User) {
	id, ok := ideaID(w, r)
	if !ok {
		return
	}
	var body struct {
		Text string `json:"text"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	text := strings.TrimSpace(body.Text)
	if n := utf8.RuneCountInString(text); n == 0 || n > maxMessageChars {
		writeError(w, http.StatusBadRequest, "bad_request", fmt.Sprintf("A message needs 1 to %d characters.", maxMessageChars))
		return
	}

	limit := h.cfg.UserDailyMessageLimit
	if u.Guest {
		limit = h.cfg.GuestMessageLimit
	}
	turn, err := h.store.StartTurn(r.Context(), u, id, h.agent.Model(), limit)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	var use store.Usage
	counts := false // whether this turn uses up one of the user's messages
	defer func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), saveTimeout)
		defer cancel()
		if err := h.store.FinishTurn(ctx, turn, counts, use); err != nil {
			h.log.Error("record turn", "error", err, "turn", turn)
		}
	}()

	detail, err := h.store.AddUserMessage(r.Context(), u, id, text)
	if err != nil {
		h.fail(w, r, err)
		return
	}

	// The server's ReadTimeout would otherwise cancel any reply that outlives it.
	_ = http.NewResponseController(w).SetReadDeadline(time.Time{})
	send := startEvents(w)
	ctx, cancel := context.WithTimeout(r.Context(), turnTimeout)
	defer cancel()

	// An idea keeps its seed, so its numbers move only when an assumption does.
	seed := rand.Int64() // #nosec G404 -- not a secret
	if detail.Run != nil {
		seed = detail.Run.Seed
	}

	var reply strings.Builder
	t := agent.Turn{
		Messages: detail.Messages,
		Text: func(s string) {
			reply.WriteString(s)
			send("text.delta", map[string]string{"text": s})
		},
		Status: func(s string) { send("tool.status", map[string]string{"label": s}) },
		Seed:   uint64(seed), // #nosec G115 -- Int64 is never negative
		Show:   func(kind string, data any) { send("canvas.insight", map[string]any{"kind": kind, "data": data}) },
		Simulate: func(ctx context.Context, a sim.Model) (sim.Result, error) {
			run, err := h.simulate(ctx, u, id, a, seed)
			if err != nil {
				h.log.Error("simulate", "error", err, "idea", id)
				return sim.Result{}, err
			}
			send("canvas.patch", map[string]any{"run": run})
			return run.Result, nil
		},
	}
	if detail.Run != nil {
		t.Current = &detail.Run.Assumptions
	}
	use, err = h.agent.Reply(ctx, t)
	// A turn is free only if it failed before costing anything. Stopping a reply still counts.
	counts = err == nil || reply.Len() > 0 || r.Context().Err() != nil || use != (store.Usage{})

	if written := strings.TrimSpace(reply.String()); written != "" {
		saveCtx, done := context.WithTimeout(context.WithoutCancel(r.Context()), saveTimeout)
		defer done()
		if saveErr := h.store.AddReply(saveCtx, u, id, written); saveErr != nil {
			h.log.Error("save reply", "error", saveErr, "idea", id)
			err = errors.Join(err, saveErr)
		}
	}
	switch {
	case r.Context().Err() != nil: // nobody is listening any more
	case errors.Is(err, agent.ErrDeclined):
		send("error", problem{"The AI declined to answer that. Try describing the business another way.", "declined"})
	case err != nil:
		h.log.Error("reply", "error", err, "idea", id)
		send("error", problem{"The reply stopped early because something went wrong. Please try again.", "reply_failed"})
	default:
		send("turn.done", struct{}{})
	}
}

func (h *ideas) simulate(ctx context.Context, u auth.User, idea uuid.UUID, a sim.Model, seed int64) (store.Run, error) {
	res, err := sim.Run(a, uint64(seed)) // #nosec G115 -- Int64 is never negative
	if err != nil {
		return store.Run{}, err
	}
	return h.store.AddRun(ctx, u, idea, a, seed, res)
}

// startEvents opens a server-sent event stream and returns the function that writes to it.
func startEvents(w http.ResponseWriter) func(event string, data any) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	rc := http.NewResponseController(w)
	_ = rc.Flush()
	return func(event string, data any) {
		b, err := json.Marshal(data)
		if err != nil {
			return
		}
		_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, b)
		_ = rc.Flush()
	}
}

type problem struct {
	Error string `json:"error"`
	Code  string `json:"code"`
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, problem{message, code})
}

// fail turns a store error into a response. Details go to the log, never to the browser.
func (h *ideas) fail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "That idea doesn't exist.")
	case errors.Is(err, store.ErrIdeaLimit):
		writeError(w, http.StatusForbidden, "idea_limit", "Guests can keep one idea. Open it below to carry on.")
	case errors.Is(err, store.ErrMessageLimit):
		writeError(w, http.StatusForbidden, "message_limit", "You've used all your messages for now.")
	case r.Context().Err() != nil:
	default:
		h.log.Error("request failed", "error", err, "path", r.URL.Path)
		writeError(w, http.StatusInternalServerError, "internal", "Something went wrong on our side.")
	}
}

func ideaID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "That idea doesn't exist.")
		return id, false
	}
	return id, true
}

func readJSON(w http.ResponseWriter, r *http.Request, into any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(into); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "That request couldn't be read.")
		return false
	}
	return true
}
