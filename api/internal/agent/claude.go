package agent

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"github.com/sammyh3ndrix/hendrix/api/internal/store"
)

const (
	chatModel = "claude-opus-5-5"
	// maxTokens covers thinking as well as the reply. Replies themselves are short.
	maxTokens = 16000
	// maxSteps bounds one turn: look up, simulate, fix a rejected input or two, test, then answer.
	maxSteps = 8
	// Older messages are left out of long chats, so one reply can't cost an unbounded amount.
	// The current assumptions are always sent, so the model on the canvas is never forgotten.
	maxHistoryMessages = 40
	maxHistoryBytes    = 60_000
)

//go:embed prompt.md
var systemPrompt string

// Claude writes replies with the Claude API, calling the engine as a tool.
type Claude struct {
	client anthropic.Client
	rates  Rater
	tools  []anthropic.BetaToolUnionParam
}

// NewClaude builds the client. rates may be nil, and then every amount must be in the model's
// own currency.
func NewClaude(apiKey string, rates Rater, opts ...option.RequestOption) *Claude {
	return &Claude{
		client: anthropic.NewClient(append([]option.RequestOption{option.WithAPIKey(apiKey)}, opts...)...),
		rates:  rates, tools: tools(),
	}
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
		Tools:        c.tools,
		OutputConfig: anthropic.BetaOutputConfigParam{Effort: anthropic.BetaOutputConfigEffortMedium},
		// If a safety check wrongly declines an ordinary idea, the API retries it on another model.
		Betas:     []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01},
		Fallbacks: anthropic.BetaFallbacksParamOfDefault(),
		Messages:  history(t),
	}

	box := &toolbox{turn: t, rates: c.rates, today: time.Now(), current: t.Current}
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
				input, err := json.Marshal(call.Input)
				if err != nil {
					return use, fmt.Errorf("tool input: %w", err)
				}
				text, failed := box.run(ctx, call.Name, input)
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
				t.Status(map[string]string{
					lookUpTool: "Looking up similar businesses", simulateTool: "Building the model",
					evidenceTool: "Adding what happened", similarTool: "Checking how similar businesses did", goalTool: "Setting up the goal", stressTool: "Choosing stress tests",
				}[e.ContentBlock.Name])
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
