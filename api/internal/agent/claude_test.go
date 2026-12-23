package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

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

// call is a tool call in a scripted reply.
type call struct {
	name  string
	input any
}

// reply scripts one streamed message. Blocks are text or tool calls.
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
			c := b.(call)
			input, _ := json.Marshal(c.input)
			block = map[string]any{"type": "tool_use", "id": fmt.Sprintf("toolu_%d", i), "name": c.name, "input": map[string]any{}}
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
	text  string
	runs  []sim.Model
	shown []string
	use   store.Usage
	err   error
}

func play(t *testing.T, f *fakeClaude, current *sim.Model) outcome {
	t.Helper()
	srv := httptest.NewServer(f)
	defer srv.Close()
	var o outcome
	c := NewClaude("test", fixedRates{}, option.WithBaseURL(srv.URL), option.WithMaxRetries(0))
	o.use, o.err = c.Reply(context.Background(), Turn{
		Messages: []store.Message{{Role: "user", Content: "phone cases"}},
		Current:  current,
		Seed:     1,
		Text:     func(s string) { o.text += s },
		Status:   func(string) {},
		Show:     func(kind string, _ any) { o.shown = append(o.shown, kind) },
		Simulate: func(_ context.Context, m sim.Model) (sim.Result, error) {
			o.runs = append(o.runs, m)
			return sim.Run(m, 1)
		},
	})
	return o
}

// fixedRates says one euro is 1.10 dollars.
type fixedRates struct{}

func (fixedRates) Convert(_ context.Context, from, to string) (float64, string, error) {
	if from == "EUR" && to == "USD" {
		return 1.1, "2026-12-16", nil
	}
	return 0, "", errors.New("no rate")
}

var demo = DemoModel(time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC))

func simulate(m sim.Model) call { return call{simulateTool, m} }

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
		reply("tool_use", "Let me model that.", simulate(demo)),
		reply("end_turn", "It could work."),
	}}
	o := play(t, f, &demo)
	if o.err != nil {
		t.Fatal(o.err)
	}
	if len(o.runs) != 1 || !reflect.DeepEqual(o.runs[0].Blocks, demo.Blocks) || o.runs[0].Priors == "" {
		t.Fatalf("engine got %+v", o.runs)
	}
	if o.text != "Let me model that.\n\nIt could work." {
		t.Errorf("text = %q", o.text)
	}
	if text, isErr := toolResult(t, f.requests[1]); isErr || !strings.Contains(text, "odds_of_earning_the_money_back") || !strings.Contains(text, "what_matters_most") {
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
	if tools, _ := first["tools"].([]any); len(tools) != 6 {
		t.Errorf("sent %d tools, want 6", len(tools))
	}
}

func TestBadInputGoesBackToClaude(t *testing.T) {
	bad := DemoModel(time.Now())
	bad.Blocks = slices.Clone(bad.Blocks)
	bad.Blocks[0].Values = slices.Clone(bad.Blocks[0].Values)
	bad.Blocks[0].Values[2].Range = sim.Range{Low: 5, Likely: 6, High: 12} // percent instead of a share
	f := &fakeClaude{replies: []string{
		reply("tool_use", simulate(bad)), reply("tool_use", simulate(demo)), reply("end_turn", "Done."),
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

// A cited benchmark always carries the benchmark's own numbers, whatever Claude sent.
func TestBenchmarksComeFromTheServer(t *testing.T) {
	m := demo
	m.Blocks = slices.Clone(m.Blocks)
	m.Blocks[0].Values = slices.Clone(m.Blocks[0].Values)
	m.Blocks[0].Values[2] = sim.Value{Name: "monthly_churn", Range: sim.Range{Low: 0.001, Likely: 0.002, High: 0.003}, Source: "P47"}
	o := play(t, &fakeClaude{replies: []string{
		reply("tool_use", call{lookUpTool, map[string]string{"business_type": "subscription", "country": ""}}, simulate(m)),
		reply("end_turn", "Done."),
	}}, nil)
	if o.err != nil || len(o.runs) != 1 {
		t.Fatalf("%v, %d runs", o.err, len(o.runs))
	}
	churn := o.runs[0].Blocks[0].Values[2]
	if churn.Low < 0.01 || churn.Fit != sim.Tenths {
		t.Errorf("churn = %+v, want the benchmark", churn)
	}

	m.Blocks[0].Values[2].Source = "P1" // a gross margin, not churn
	f := &fakeClaude{replies: []string{reply("tool_use", simulate(m)), reply("end_turn", "Done.")}}
	if o := play(t, f, nil); len(o.runs) != 0 {
		t.Error("a mismatched source was accepted")
	}
	if text, isErr := toolResult(t, f.requests[1]); !isErr || !strings.Contains(text, `"P1"`) {
		t.Errorf("result = %q", text)
	}
}

func TestPrepare(t *testing.T) {
	today := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	m := demo
	m.Start = ""
	m.Blocks = slices.Clone(m.Blocks)
	m.Blocks[1].Currency = "EUR"
	m.Blocks[1].Season = []float64{}
	if err := prepare(context.Background(), &m, nil, fixedRates{}, today); err != nil {
		t.Fatal(err)
	}
	if m.Start != "2027-01-01" || m.Rates["EUR"] != 1.1 || m.RatesDate != "2026-12-16" || m.Blocks[1].Season != nil {
		t.Errorf("prepared = %+v", m)
	}
	// The next version keeps the opening day, the rates and the evidence.
	before := m
	before.Rates = map[string]float64{"EUR": 1.05}
	before.Evidence = []sim.Evidence{{Target: "members.price", Source: "sales", Count: 3, Average: 18}, {Target: "gone.price", Source: "sales"}}
	next := demo
	next.Start = ""
	next.Blocks = slices.Clone(m.Blocks)
	if err := prepare(context.Background(), &next, &before, fixedRates{}, today.AddDate(0, 3, 0)); err != nil {
		t.Fatal(err)
	}
	if next.Start != "2027-01-01" || next.Rates["EUR"] != 1.05 || len(next.Evidence) != 1 {
		t.Errorf("next = %+v", next)
	}
	m = demo
	m.Blocks = slices.Clone(m.Blocks)
	m.Blocks[1].Currency = "NGN"
	if err := prepare(context.Background(), &m, nil, fixedRates{}, today); err == nil || !strings.Contains(err.Error(), "NGN") {
		t.Errorf("naira: %v", err)
	}
}

func TestEvidenceStressAndGoals(t *testing.T) {
	f := &fakeClaude{replies: []string{
		reply("tool_use", call{evidenceTool, map[string]any{"target": "members.new_customers_per_month", "source": "sales", "count": 9,
			"trials": 0, "months": 1, "average": 0, "sd": 0, "from": "", "to": "", "note": "first month"}}),
		reply("tool_use", call{stressTool, map[string]any{}}),
		reply("tool_use", call{goalTool, map[string]any{"metric": "paid_back", "target": 0, "by_month": 18, "odds": 0.5,
			"vary": []string{"members.price", "members.new_customers_per_month"}}}),
		reply("end_turn", "Done."),
	}}
	o := play(t, f, &demo)
	if o.err != nil {
		t.Fatal(o.err)
	}
	if len(o.runs) != 1 || len(o.runs[0].Evidence) != 1 {
		t.Fatalf("runs = %+v", o.runs)
	}
	if text, _ := toolResult(t, f.requests[1]); !strings.Contains(text, "changed_by_evidence") {
		t.Errorf("evidence result = %s", text)
	}
	if text, _ := toolResult(t, f.requests[2]); !strings.Contains(text, "Demand is 30% lower") {
		t.Errorf("stress result = %s", text)
	}
	if text, _ := toolResult(t, f.requests[3]); strings.Count(text, `"number"`) != 2 {
		t.Errorf("goal result = %s", text)
	}
	if !reflect.DeepEqual(o.shown, []string{"stress", "goal"}) {
		t.Errorf("shown = %v", o.shown)
	}

	// Without a model there's nothing to test.
	f = &fakeClaude{replies: []string{reply("tool_use", call{stressTool, map[string]any{}}), reply("end_turn", "OK.")}}
	play(t, f, nil)
	if _, isErr := toolResult(t, f.requests[1]); !isErr {
		t.Error("a stress test ran without a model")
	}
}

func TestSimilarBusinesses(t *testing.T) {
	ask := func(state, industry string, amount float64) call {
		return call{similarTool, map[string]any{"amount": amount, "industry": industry, "state": state,
			"new": true, "franchise": false, "jobs": 0, "legal_form": "corporation"}}
	}
	m := demo
	m.Similar = nil
	next := m
	next.Months = 36
	f := &fakeClaude{replies: []string{
		reply("tool_use", ask("Georgia", "722511", 50_000)), // fixable
		reply("tool_use", ask("GA", "722511", 50_000)),
		reply("tool_use", simulate(next)), // a later version keeps it
		reply("end_turn", "Done."),
	}}
	o := play(t, f, &m)
	if o.err != nil || len(o.runs) != 2 {
		t.Fatalf("%v, %d runs", o.err, len(o.runs))
	}
	if text, isErr := toolResult(t, f.requests[1]); !isErr || !strings.Contains(text, "Georgia") {
		t.Errorf("a state in full gave %q", text)
	}
	for i, r := range o.runs {
		if r.Similar == nil || r.Similar.State != "GA" {
			t.Errorf("run %d: similar = %+v", i, r.Similar)
		}
		if text, isErr := toolResult(t, f.requests[i+2]); isErr || !strings.Contains(text, "Full-Service Restaurants (722511)") || !strings.Contains(text, "downturn_like_2007") {
			t.Errorf("result %d = %q", i, text)
		}
	}

	// It changes nothing in the simulation itself.
	with, _ := sim.Run(o.runs[0], 1)
	without, _ := sim.Run(m, 1)
	if with.Similar == nil {
		t.Fatal("no similar businesses in the result")
	}
	with.Similar = nil
	if !reflect.DeepEqual(with, without) {
		t.Error("looking at similar businesses moved the simulation")
	}

	// US only, and it goes if the idea moves abroad.
	abroad := o.runs[0]
	abroad.Country, abroad.Currency = "FRA", "EUR"
	f = &fakeClaude{replies: []string{
		reply("tool_use", simulate(abroad)), reply("tool_use", ask("", "", 50_000)), reply("end_turn", "Done."),
	}}
	o = play(t, f, &o.runs[0])
	if o.err != nil || len(o.runs) != 1 || o.runs[0].Similar != nil {
		t.Fatalf("%v, runs = %+v", o.err, o.runs)
	}
	if text, isErr := toolResult(t, f.requests[2]); !isErr || !strings.Contains(text, "only cover the US") {
		t.Errorf("abroad = %q", text)
	}
}

func TestStopsOnRefusalCutOffAndEndlessTools(t *testing.T) {
	if o := play(t, &fakeClaude{replies: []string{reply("refusal")}}, nil); !errors.Is(o.err, ErrDeclined) {
		t.Errorf("refusal gave %v", o.err)
	}
	if o := play(t, &fakeClaude{replies: []string{reply("max_tokens", simulate(demo))}}, nil); o.err == nil || len(o.runs) != 0 {
		t.Error("a cut-off tool call must not run")
	}
	loop := make([]string, maxSteps)
	for i := range loop {
		loop[i] = reply("tool_use", simulate(demo))
	}
	if o := play(t, &fakeClaude{replies: loop}, nil); o.err == nil {
		t.Error("endless tool calls should end in an error")
	}
}

// The tool description is written from the engine's list of blocks.
func TestToolsDescribeEveryBlock(t *testing.T) {
	d := modelDescription()
	for _, k := range sim.Kinds {
		if !strings.Contains(d, "- "+k.Name+" (") {
			t.Errorf("%s isn't described", k.Name)
		}
	}
}

func TestAfterFallbackDropsWorkFromTheFirstModel(t *testing.T) {
	tool := func(id string) anthropic.BetaContentBlockParamUnion {
		return anthropic.BetaContentBlockParamUnion{OfToolUse: &anthropic.BetaToolUseBlockParam{ID: id, Name: simulateTool}}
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
