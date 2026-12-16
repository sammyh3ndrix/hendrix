// Package agent turns a conversation into a reply. The AI proposes assumptions; the engine does
// all the math; the AI explains the engine's numbers.
package agent

import (
	"context"
	"errors"

	"github.com/sammyh3ndrix/hendrix/api/internal/sim"
	"github.com/sammyh3ndrix/hendrix/api/internal/store"
)

// ErrDeclined means the AI's safety system refused the request.
var ErrDeclined = errors.New("the AI declined this request")

const runningStatus = "Running 10,000 simulations"

// Turn is everything an agent needs to write one reply.
type Turn struct {
	Messages []store.Message  // the whole chat, ending with the user's new message
	Current  *sim.Assumptions // what the canvas shows now, if anything

	// Text receives each piece of the reply as it's written.
	Text func(string)
	// Status says what is happening right now.
	Status func(string)
	// Simulate runs the engine, saves the run and updates the canvas.
	Simulate func(context.Context, sim.Assumptions) (sim.Result, error)
}

// Agent writes replies.
type Agent interface {
	Model() string
	Reply(context.Context, Turn) (store.Usage, error)
}
