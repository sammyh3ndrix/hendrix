package agent

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"math"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"github.com/sammyh3ndrix/hendrix/api/internal/sim"
	"github.com/sammyh3ndrix/hendrix/api/internal/store"
)

const (
	chatModel = "claude-opus-5-5"
	// maxTokens covers thinking as well as the reply. Replies themselves are short.
	maxTokens = 16000
	// maxSteps bounds one turn: simulate, fix a rejected input or two, then answer.
	maxSteps = 5
	// Older messages are left out of long chats, so one reply can't cost an unbounded amount.
	// The current assumptions are always sent, so the model on the canvas is never forgotten.
	maxHistoryMessages = 40
	maxHistoryBytes    = 60_000
	toolName           = "run_simulation"
)

//go:embed prompt.md
var systemPrompt string

// Claude writes replies with the Claude API, calling the engine as a tool.
type Claude struct{ client anthropic.Client }

// NewClaude builds the client.
func NewClaude(apiKey string, opts ...option.RequestOption) *Claude {
	return &Claude{anthropic.NewClient(append([]option.RequestOption{option.WithAPIKey(apiKey)}, opts...)...)}
}

// Model names the chat model.
func (*Claude) Model() string { return chatModel }

// Reply streams one reply, running the engine as often as Claude asks (up to maxSteps).
func (c *Claude) Reply(ctx context.Context, t Turn) (store.Usage, error) {
	var use store.Usage
	params := anthropic.BetaMessageNewParams{
		Model:     chatModel,
		MaxTokens: maxTokens,
		System: []anthropic.BetaTextBlockParam{{
			Text: systemPrompt, CacheControl: anthropic.NewBetaCacheControlEphemeralParam(),
		}},
		Tools:        []anthropic.BetaToolUnionParam{{OfTool: simulationTool()}},
		OutputConfig: anthropic.BetaOutputConfigParam{Effort: anthropic.BetaOutputConfigEffortMedium},
		// If a safety check wrongly declines an ordinary idea, the API retries it on another model.
		Betas:     []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01},
		Fallbacks: anthropic.BetaFallbacksParamOfDefault(),
		Messages:  history(t),
	}

	wrote := false
	for range maxSteps {
		msg, err := c.stream(ctx, params, t, &wrote)
		use.InputTokens += msg.Usage.InputTokens + msg.Usage.CacheCreationInputTokens
		use.OutputTokens += msg.Usage.OutputTokens
		use.CacheReadTokens += msg.Usage.CacheReadInputTokens
		if err != nil {
			return use, err
		}
		switch msg.StopReason {
		case anthropic.BetaStopReasonToolUse:
		case anthropic.BetaStopReasonRefusal:
			return use, ErrDeclined
		case anthropic.BetaStopReasonMaxTokens:
			return use, errors.New("reply hit the token limit")
		default:
			return use, nil
		}

		echo := msg.ToParam().OfAssistant
		echo.Content = afterFallback(echo.Content)
		var results []anthropic.BetaContentBlockParamUnion
		for _, block := range echo.Content {
			if call := block.OfToolUse; call != nil {
				text, failed := runTool(ctx, t, call)
				results = append(results, anthropic.NewBetaToolResultBlock(call.ID, text, failed))
			}
		}
		if len(results) == 0 {
			return use, errors.New("reply stopped for a tool but has no tool call")
		}
		params.Messages = append(params.Messages,
			anthropic.BetaMessageParam{OfAssistant: echo}, anthropic.NewBetaUserMessage(results...))
	}
	return use, fmt.Errorf("no final reply after %d steps", maxSteps)
}

// stream runs one request, passing text on as it arrives. wrote tracks whether this turn has
// already shown text, so text before and after a simulation is kept apart.
func (c *Claude) stream(ctx context.Context, params anthropic.BetaMessageNewParams, t Turn, wrote *bool) (anthropic.BetaMessage, error) {
	var msg anthropic.BetaMessage
	s := c.client.Beta.Messages.NewStreaming(ctx, params)
	defer func() { _ = s.Close() }()
	first := true
	for s.Next() {
		event := s.Current()
		if err := msg.Accumulate(event); err != nil {
			return msg, fmt.Errorf("read reply: %w", err)
		}
		switch e := event.AsAny().(type) {
		case anthropic.BetaRawContentBlockStartEvent:
			if e.ContentBlock.Type == "tool_use" {
				t.Status("Choosing assumptions")
			}
		case anthropic.BetaRawContentBlockDeltaEvent:
			if d, ok := e.Delta.AsAny().(anthropic.BetaTextDelta); ok && d.Text != "" {
				if first && *wrote {
					t.Text("\n\n")
				}
				first, *wrote = false, true
				t.Text(d.Text)
			}
		}
	}
	return msg, s.Err()
}

// history rebuilds the conversation. The current model rides along with the newest message, so
// Claude knows what's on the canvas without old tool calls being replayed.
func history(t Turn) []anthropic.BetaMessageParam {
	messages := recent(t.Messages)
	out := make([]anthropic.BetaMessageParam, 0, len(messages))
	for i, m := range messages {
		var blocks []anthropic.BetaContentBlockParamUnion
		if i == len(messages)-1 && t.Current != nil {
			if current, err := json.Marshal(t.Current); err == nil {
				blocks = append(blocks, anthropic.NewBetaTextBlock(
					"<current_assumptions>"+string(current)+"</current_assumptions>"))
			}
		}
		blocks = append(blocks, anthropic.NewBetaTextBlock(m.Content))
		if m.Role == "assistant" {
			out = append(out, anthropic.BetaMessageParam{OfAssistant: &anthropic.BetaAssistantMessageParam{Content: blocks}})
		} else {
			out = append(out, anthropic.NewBetaUserMessage(blocks...))
		}
	}
	return out
}

// recent keeps the newest messages that fit the limits, starting with one from the user.
func recent(all []store.Message) []store.Message {
	from, size := len(all), 0
	for from > 0 && len(all)-from < maxHistoryMessages {
		size += len(all[from-1].Content)
		if size > maxHistoryBytes && from < len(all) { // the newest message always goes
			break
		}
		from--
	}
	for from < len(all)-1 && all[from].Role != "user" {
		from++
	}
	return all[from:]
}

// afterFallback follows the API's rule for replaying a reply that switched models part-way:
// thinking and tool calls from before the last switch are dropped, everything else stays.
func afterFallback(content []anthropic.BetaContentBlockParamUnion) []anthropic.BetaContentBlockParamUnion {
	last := -1
	for i, b := range content {
		if b.OfFallback != nil {
			last = i
		}
	}
	var kept []anthropic.BetaContentBlockParamUnion
	for i, b := range content {
		if i < last && (b.OfThinking != nil || b.OfRedactedThinking != nil || b.OfToolUse != nil) {
			continue
		}
		kept = append(kept, b)
	}
	return kept
}

// runTool runs one call. Bad input goes back to Claude as an error it can fix.
func runTool(ctx context.Context, t Turn, call *anthropic.BetaToolUseBlockParam) (text string, failed bool) {
	if call.Name != toolName {
		return "Unknown tool: " + call.Name, true
	}
	raw, err := json.Marshal(call.Input)
	if err != nil {
		return "Unreadable input: " + err.Error(), true
	}
	var a sim.Assumptions
	if err := json.Unmarshal(raw, &a); err != nil {
		return "Unreadable input: " + err.Error(), true
	}
	if err := a.Validate(); err != nil {
		return "Fix these and try again:\n" + err.Error(), true
	}
	t.Status(runningStatus)
	res, err := t.Simulate(ctx, a)
	if err != nil {
		return "The simulation failed. Tell the user it couldn't run, and don't give any results.", true
	}
	return summary(a, res), false
}

// summary gives Claude the headline numbers in whole currency units: what it may quote.
func summary(a sim.Assumptions, r sim.Result) string {
	units := func(cents int64) int64 { return int64(math.Round(float64(cents) / 100)) }
	last := r.Cash[len(r.Cash)-1]
	out, err := json.Marshal(map[string]any{
		"currency":                         a.Currency,
		"months":                           r.Months,
		"odds_of_earning_the_money_back":   fmt.Sprintf("%.0f%%", r.PaybackOdds*100),
		"typical_payback_month":            r.PaybackMonth, // null: fewer than half the runs get there
		"cash_needed_typical":              units(r.CashNeededTypical),
		"cash_needed_bad_case_1_in_10":     units(r.CashNeededBadCase),
		"cash_at_end_bad_case_1_in_10":     units(last.P10),
		"cash_at_end_typical":              units(last.P50),
		"cash_at_end_good_case_1_in_10":    units(last.P90),
		"cash_totals_include_startup_cost": true,
	})
	if err != nil {
		return "The simulation finished, but its numbers can't be read. Don't give any results."
	}
	return string(out)
}

func simulationTool() *anthropic.BetaToolParam {
	rng := func(description string) map[string]any {
		number := map[string]any{"type": "number"}
		return map[string]any{
			"type": "object", "description": description,
			"properties":           map[string]any{"low": number, "likely": number, "high": number},
			"required":             []string{"low", "likely", "high"},
			"additionalProperties": false,
		}
	}
	return &anthropic.BetaToolParam{
		Name: toolName,
		Description: anthropic.String("Run 10,000 simulations of the business and update the chart the user is looking at. " +
			"Use it for the first description of an idea and after any change to an assumption. " +
			"Every range is low / most likely / high, where low and high are rare but believable. " +
			"The model is: customers = last month's customers minus churn plus new customers; " +
			"profit = customers x (price - variable cost) - fixed costs. Returns the odds of earning the money back, " +
			"the typical payback month, the cash needed and the cash at the end."),
		Strict: anthropic.Bool(true),
		InputSchema: anthropic.BetaToolInputSchemaParam{
			Properties: map[string]any{
				"currency": map[string]any{"type": "string", "description": "ISO 4217 code for where the business operates, such as USD or EUR."},
				"months":   map[string]any{"type": "integer", "description": "How far ahead to look: 6 to 60. Use 24 unless there is a reason not to."},
				"price":    rng("What one customer pays per month. For one-off sales, the average order value."),
				"new_customers_per_month": rng("New paying customers each month, averaged over the whole period, " +
					"for one person or a small team starting out. For one-off sales, orders per month."),
				"monthly_churn": rng("Share of customers who stop paying each month, from 0 to 1. For one-off sales, use 1 for low, likely and high."),
				"variable_cost_per_customer": rng("Cost to serve one customer for a month, or to fulfil one order: " +
					"materials, shipping, payment and marketplace fees, and advertising per sale."),
				"fixed_costs_per_month": rng("Monthly costs that don't depend on sales: rent, software, insurance, salaries. " +
					"Leave out the owner's own pay unless they ask for it."),
				"startup_cost": rng("Money spent before the first sale: equipment, first stock, licences, building the product."),
			},
			Required: []string{"currency", "months", "price", "new_customers_per_month", "monthly_churn",
				"variable_cost_per_customer", "fixed_costs_per_month", "startup_cost"},
			ExtraFields: map[string]any{"additionalProperties": false},
		},
	}
}
