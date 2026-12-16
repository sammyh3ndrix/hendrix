package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"github.com/sammyh3ndrix/hendrix/api/internal/sim"
	"github.com/sammyh3ndrix/hendrix/api/internal/store"
)

// fakeClaude answers each request with the next scripted stream and records what it was sent.
type fakeClaude struct {
	replies  []string
	requests []map[string]any
}

func (f *fakeClaude) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	var req map[string]any
	_ = json.Unmarshal(body, &req)
	f.requests = append(f.requests, req)
	w.Header().Set("Content-Type", "text/event-stream")
	_, _ = io.WriteString(w, f.replies[len(f.requests)-1])
}

func event(name string, data map[string]any) string {
	data["type"] = name
	b, _ := json.Marshal(data)
	return fmt.Sprintf("event: %s\ndata: %s\n\n", name, b)
}

// reply scripts one streamed message. Blocks are either text or a tool input.
func reply(stop string, blocks ...any) string {
	var s strings.Builder
	s.WriteString(event("message_start", map[string]any{"message": map[string]any{
		"id": "msg_1", "type": "message", "role": "assistant", "model": chatModel, "content": []any{},
		"usage": map[string]any{"input_tokens": 100, "output_tokens": 1},
	}}))
	for i, b := range blocks {
		block, delta := map[string]any{"type": "text", "text": ""}, map[string]any{}
		if text, ok := b.(string); ok {
			delta = map[string]any{"type": "text_delta", "text": text}
		} else {
			input, _ := json.Marshal(b)
			block = map[string]any{"type": "tool_use", "id": fmt.Sprintf("toolu_%d", i), "name": toolName, "input": map[string]any{}}
			delta = map[string]any{"type": "input_json_delta", "partial_json": string(input)}
		}
		s.WriteString(event("content_block_start", map[string]any{"index": i, "content_block": block}))
		s.WriteString(event("content_block_delta", map[string]any{"index": i, "delta": delta}))
		s.WriteString(event("content_block_stop", map[string]any{"index": i}))
	}
	s.WriteString(event("message_delta", map[string]any{
		"delta": map[string]any{"stop_reason": stop}, "usage": map[string]any{"output_tokens": 20},
	}))
	s.WriteString(event("message_stop", map[string]any{}))
	return s.String()
}

type outcome struct {
	text string
	runs []sim.Assumptions
	use  store.Usage
	err  error
}

func play(t *testing.T, f *fakeClaude, current *sim.Assumptions) outcome {
	t.Helper()
	srv := httptest.NewServer(f)
	defer srv.Close()
	var o outcome
	c := NewClaude("test", option.WithBaseURL(srv.URL), option.WithMaxRetries(0))
	o.use, o.err = c.Reply(context.Background(), Turn{
		Messages: []store.Message{{Role: "user", Content: "phone cases"}},
		Current:  current,
		Text:     func(s string) { o.text += s },
		Status:   func(string) {},
		Simulate: func(_ context.Context, a sim.Assumptions) (sim.Result, error) {
			o.runs = append(o.runs, a)
			return sim.Run(a, 1)
		},
	})
	return o
}

func toolResult(t *testing.T, req map[string]any) (text string, isError bool) {
	t.Helper()
	b, _ := json.Marshal(req["messages"])
	var msgs []struct {
		Content []struct {
			Type    string `json:"type"`
			IsError bool   `json:"is_error"`
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
		} `json:"content"`
	}
	if err := json.Unmarshal(b, &msgs); err != nil {
		t.Fatal(err)
	}
	last := msgs[len(msgs)-1].Content[0]
	if last.Type != "tool_result" {
		t.Fatalf("last block is %q, want tool_result", last.Type)
	}
	return last.Content[0].Text, last.IsError
}

func TestSimulatesThenExplains(t *testing.T) {
	f := &fakeClaude{replies: []string{
		reply("tool_use", "Let me model that.", DemoAssumptions),
		reply("end_turn", "It could work."),
	}}
	o := play(t, f, &DemoAssumptions)
	if o.err != nil {
		t.Fatal(o.err)
	}
	if len(o.runs) != 1 || o.runs[0] != DemoAssumptions {
		t.Fatalf("engine got %+v", o.runs)
	}
	if o.text != "Let me model that.\n\nIt could work." {
		t.Errorf("text = %q", o.text)
	}
	if text, isErr := toolResult(t, f.requests[1]); isErr || !strings.Contains(text, "odds_of_earning_the_money_back") {
		t.Errorf("tool result = %q (error %v)", text, isErr)
	}
	if o.use.InputTokens != 200 || o.use.OutputTokens != 40 {
		t.Errorf("usage = %+v, want both requests added up", o.use)
	}
	first := f.requests[0]
	if first["model"] != "claude-opus-5-5" || first["fallbacks"] != "default" {
		t.Errorf("model = %v, fallbacks = %v", first["model"], first["fallbacks"])
	}
	if b, _ := json.Marshal(first["messages"]); !strings.Contains(string(b), "current_assumptions") {
		t.Error("Claude wasn't told what's on the canvas")
	}
}

func TestBadInputGoesBackToClaude(t *testing.T) {
	bad := DemoAssumptions
	bad.MonthlyChurn = sim.Range{Low: 5, Likely: 6, High: 12} // percent instead of a share
	f := &fakeClaude{replies: []string{
		reply("tool_use", bad), reply("tool_use", DemoAssumptions), reply("end_turn", "Done."),
	}}
	o := play(t, f, nil)
	if o.err != nil {
		t.Fatal(o.err)
	}
	if text, isErr := toolResult(t, f.requests[1]); !isErr || !strings.Contains(text, "monthly_churn") {
		t.Errorf("bad input result = %q (error %v)", text, isErr)
	}
	if len(o.runs) != 1 {
		t.Errorf("engine ran %d times, want 1", len(o.runs))
	}
}

func TestStopsOnRefusalCutOffAndEndlessTools(t *testing.T) {
	if o := play(t, &fakeClaude{replies: []string{reply("refusal")}}, nil); !errors.Is(o.err, ErrDeclined) {
		t.Errorf("refusal gave %v", o.err)
	}
	if o := play(t, &fakeClaude{replies: []string{reply("max_tokens", DemoAssumptions)}}, nil); o.err == nil || len(o.runs) != 0 {
		t.Error("a cut-off tool call must not run")
	}
	loop := make([]string, maxSteps)
	for i := range loop {
		loop[i] = reply("tool_use", DemoAssumptions)
	}
	if o := play(t, &fakeClaude{replies: loop}, nil); o.err == nil {
		t.Error("endless tool calls should end in an error")
	}
}

func TestAfterFallbackDropsWorkFromTheFirstModel(t *testing.T) {
	tool := func(id string) anthropic.BetaContentBlockParamUnion {
		return anthropic.BetaContentBlockParamUnion{OfToolUse: &anthropic.BetaToolUseBlockParam{ID: id, Name: toolName}}
	}
	got := afterFallback([]anthropic.BetaContentBlockParamUnion{
		{OfThinking: &anthropic.BetaThinkingBlockParam{}}, anthropic.NewBetaTextBlock("partial"), tool("old"),
		{OfFallback: &anthropic.BetaFallbackBlockParam{}}, tool("new"),
	})
	if len(got) != 3 || got[0].OfText == nil || got[1].OfFallback == nil || got[2].OfToolUse == nil || got[2].OfToolUse.ID != "new" {
		t.Errorf("kept the wrong blocks: %+v", got)
	}
}

func TestLongChatsAreTrimmed(t *testing.T) {
	chat := func(n, size int) (out []store.Message) {
		for i := range n {
			role := "user"
			if i%2 == 1 {
				role = "assistant"
			}
			out = append(out, store.Message{Role: role, Content: strings.Repeat("x", size)})
		}
		return out
	}
	for name, tc := range map[string]struct{ messages, size, want int }{
		"short chat":       {5, 10, 5},
		"many messages":    {101, 10, 39}, // 40 would start with a reply
		"long messages":    {21, 10_000, 5},
		"one huge message": {1, 200_000, 1},
	} {
		got := recent(chat(tc.messages, tc.size))
		if len(got) != tc.want || got[0].Role != "user" {
			t.Errorf("%s: kept %d starting with %s, want %d starting with user", name, len(got), got[0].Role, tc.want)
		}
	}
}
