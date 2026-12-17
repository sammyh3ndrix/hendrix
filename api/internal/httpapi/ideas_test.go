package httpapi

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sammyh3ndrix/hendrix/api/internal/agent"
	"github.com/sammyh3ndrix/hendrix/api/internal/auth"
	"github.com/sammyh3ndrix/hendrix/api/internal/config"
	"github.com/sammyh3ndrix/hendrix/api/internal/sim"
	"github.com/sammyh3ndrix/hendrix/api/internal/store"
)

// The tests below run against a real Supabase database, because row-level security is the point.
// They need TEST_DATABASE_URL (`task test` and the CI database job set it) and are skipped without it.

// headerAuth trusts a plain user ID, so tests can act as anyone. Guests are prefixed "guest:".
type headerAuth struct{}

func (headerAuth) Verify(r *http.Request) (auth.User, error) {
	v := r.Header.Get("Authorization")
	id, guest := strings.CutPrefix(v, "guest:")
	parsed, err := uuid.Parse(id)
	return auth.User{ID: parsed, Guest: guest}, err
}

type harness struct {
	t    *testing.T
	url  string
	pool *pgxpool.Pool
}

func start(t *testing.T, a agent.Agent, readTimeout time.Duration) *harness {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	db, err := store.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{Env: "ci", GuestIdeaLimit: 1, GuestMessageLimit: 2, UserDailyMessageLimit: 50}
	srv := httptest.NewUnstartedServer(New(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)),
		Deps{Auth: headerAuth{}, Store: db, Agent: a}))
	srv.Config.ReadTimeout = readTimeout
	srv.Start()
	t.Cleanup(func() { srv.Close(); db.Close(); pool.Close() })
	return &harness{t, srv.URL, pool}
}

func (h *harness) user(prefix string) string {
	h.t.Helper()
	id := uuid.New()
	if _, err := h.pool.Exec(context.Background(),
		`insert into auth.users (id, email) values ($1, $2)`, id, id.String()+"@test.local"); err != nil {
		h.t.Fatal(err)
	}
	h.t.Cleanup(func() { _, _ = h.pool.Exec(context.Background(), `delete from auth.users where id = $1`, id) })
	return prefix + id.String()
}

func (h *harness) do(as, method, path, body string) (int, string) {
	h.t.Helper()
	req, _ := http.NewRequest(method, h.url+path, strings.NewReader(body))
	req.Header.Set("Authorization", as)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		h.t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(b)
}

func (h *harness) idea(as string) string {
	h.t.Helper()
	code, body := h.do(as, "POST", "/api/v1/ideas", `{"title":"Phone cases"}`)
	if code != http.StatusCreated {
		h.t.Fatalf("create idea: %d %s", code, body)
	}
	var idea store.Idea
	if err := json.Unmarshal([]byte(body), &idea); err != nil {
		h.t.Fatal(err)
	}
	return "/api/v1/ideas/" + idea.ID.String()
}

func (h *harness) detail(as, path string) store.Detail {
	h.t.Helper()
	code, body := h.do(as, "GET", path, "")
	var d store.Detail
	if err := json.Unmarshal([]byte(body), &d); err != nil || code != http.StatusOK {
		h.t.Fatalf("get idea: %d %s", code, body)
	}
	return d
}

func events(stream string) (names []string) {
	s := bufio.NewScanner(strings.NewReader(stream))
	s.Buffer(nil, 1<<20)
	for s.Scan() {
		if name, ok := strings.CutPrefix(s.Text(), "event: "); ok && (len(names) == 0 || names[len(names)-1] != name) {
			names = append(names, name)
		}
	}
	return names
}

func TestMessageStreamsAndSaves(t *testing.T) {
	h := start(t, agent.Demo{}, 0)
	a, b := h.user(""), h.user("")
	path := h.idea(a)

	code, stream := h.do(a, "POST", path+"/messages", `{"text":"I want to sell phone cases"}`)
	if got := strings.Join(events(stream), " "); code != 200 || got != "tool.status canvas.patch text.delta turn.done" {
		t.Fatalf("stream = %d %q", code, got)
	}
	d := h.detail(a, path)
	if len(d.Messages) != 2 || d.Messages[0].Role != "user" || d.Messages[1].Role != "assistant" {
		t.Fatalf("saved messages = %+v", d.Messages)
	}
	if d.Run == nil || len(d.Run.Result.Cash) != 25 || d.Run.Assumptions.Blocks[0].ID != "members" || d.Run.EngineVersion != sim.Version {
		t.Fatalf("saved run = %+v", d.Run)
	}

	// Asking again without changing an assumption must not move the numbers.
	h.do(a, "POST", path+"/messages", `{"text":"again"}`)
	if again := h.detail(a, path); again.Run.ID == d.Run.ID || !reflect.DeepEqual(again.Run.Result, d.Run.Result) {
		t.Error("the same assumptions gave different numbers")
	}

	// Someone else can't see it, write to it, or learn that it exists.
	if code, _ := h.do(b, "GET", path, ""); code != 404 {
		t.Errorf("other user reads: %d", code)
	}
	if code, _ := h.do(b, "POST", path+"/messages", `{"text":"hi"}`); code != 404 {
		t.Errorf("other user writes: %d", code)
	}
	if _, body := h.do(b, "GET", "/api/v1/ideas", ""); strings.Contains(body, "Phone cases") {
		t.Errorf("other user lists: %s", body)
	}
	if code, _ := h.do("nobody", "GET", path, ""); code != 401 {
		t.Errorf("no sign-in: %d", code)
	}
}

func TestGuestLimits(t *testing.T) {
	h := start(t, agent.Demo{}, 0)
	guest := h.user("guest:")
	path := h.idea(guest)
	if code, body := h.do(guest, "POST", "/api/v1/ideas", `{"title":"Second"}`); code != 403 || !strings.Contains(body, "idea_limit") {
		t.Errorf("second idea: %d %s", code, body)
	}
	for range 2 {
		h.do(guest, "POST", path+"/messages", `{"text":"hi"}`)
	}
	if code, body := h.do(guest, "POST", path+"/messages", `{"text":"hi"}`); code != 403 || !strings.Contains(body, "message_limit") {
		t.Errorf("message over the limit: %d %s", code, body)
	}
	// Deleting the idea doesn't hand the messages back.
	if _, err := h.pool.Exec(context.Background(), `delete from public.ideas where id = $1`, strings.TrimPrefix(path, "/api/v1/ideas/")); err != nil {
		t.Fatal(err)
	}
	path = h.idea(guest)
	if code, _ := h.do(guest, "POST", path+"/messages", `{"text":"hi"}`); code != 403 {
		t.Errorf("limit was reset by deleting the idea: %d", code)
	}
}

// broken fails, after optionally writing something.
type broken struct {
	first string
	use   store.Usage
}

func (broken) Model() string { return "broken" }
func (b broken) Reply(_ context.Context, t agent.Turn) (store.Usage, error) {
	if b.first != "" {
		t.Text(b.first)
	}
	return b.use, errors.New("secret detail")
}

func TestFailedReplies(t *testing.T) {
	h := start(t, broken{}, 0)
	guest := h.user("guest:")
	path := h.idea(guest)
	for range 3 { // one more than the limit: our failures are free
		code, stream := h.do(guest, "POST", path+"/messages", `{"text":"hi"}`)
		if code != 200 || !strings.Contains(stream, "reply_failed") || strings.Contains(stream, "secret") {
			t.Fatalf("failed reply: %d %s", code, stream)
		}
	}

	// Once tokens were spent, a failure uses up a message like any other reply.
	h = start(t, broken{use: store.Usage{InputTokens: 1}}, 0)
	guest = h.user("guest:")
	path = h.idea(guest)
	for range 2 {
		h.do(guest, "POST", path+"/messages", `{"text":"hi"}`)
	}
	if code, _ := h.do(guest, "POST", path+"/messages", `{"text":"hi"}`); code != 403 {
		t.Errorf("failures that cost tokens were free: %d", code)
	}

	h = start(t, broken{first: "Half a"}, 0)
	user := h.user("")
	path = h.idea(user)
	h.do(user, "POST", path+"/messages", `{"text":"hi"}`)
	if d := h.detail(user, path); len(d.Messages) != 2 || d.Messages[1].Content != "Half a" {
		t.Errorf("a partial reply should be kept: %+v", d.Messages)
	}
}

func TestReplyOutlivesReadTimeout(t *testing.T) {
	h := start(t, agent.Demo{Delay: 20 * time.Millisecond}, 200*time.Millisecond)
	user := h.user("")
	_, stream := h.do(user, "POST", h.idea(user)+"/messages", `{"text":"hi"}`)
	if !strings.Contains(stream, "turn.done") {
		t.Error("a long reply was cut off by the server's read timeout")
	}
}
