// Package auth checks Supabase access tokens. Guests are real (anonymous) Supabase users,
// so everyone who reaches the API has a user ID.
package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// User is the signed-in person behind a request.
type User struct {
	ID    uuid.UUID
	Guest bool
}

// Verifier turns a request into a User, or fails.
type Verifier interface {
	Verify(r *http.Request) (User, error)
}

type claims struct {
	jwt.RegisteredClaims
	Role        string `json:"role"`
	IsAnonymous bool   `json:"is_anonymous"`
}

// Supabase verifies tokens against the project's public signing keys.
type Supabase struct {
	keys   jwt.Keyfunc
	issuer string
}

// NewSupabase loads the signing keys and keeps them fresh until ctx ends. publicURL is the address
// browsers use (it's the token issuer); internalURL is how this server reaches the same project.
func NewSupabase(ctx context.Context, publicURL, internalURL string) (*Supabase, error) {
	keys, err := keyfunc.NewDefaultCtx(ctx, []string{internalURL + "/auth/v1/.well-known/jwks.json"})
	if err != nil {
		return nil, fmt.Errorf("load Supabase signing keys: %w", err)
	}
	return &Supabase{keys: keys.Keyfunc, issuer: publicURL + "/auth/v1"}, nil
}

// Verify checks the bearer token's signature, issuer, audience, expiry and role.
func (s *Supabase) Verify(r *http.Request) (User, error) {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || token == "" {
		return User{}, errors.New("missing bearer token")
	}
	var c claims
	_, err := jwt.ParseWithClaims(token, &c, s.keys,
		jwt.WithValidMethods([]string{"ES256", "RS256"}), // public-key algorithms only
		jwt.WithIssuer(s.issuer),
		jwt.WithAudience("authenticated"),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return User{}, err
	}
	if c.Role != "authenticated" {
		return User{}, fmt.Errorf("unexpected role %q", c.Role)
	}
	id, err := uuid.Parse(c.Subject)
	if err != nil {
		return User{}, fmt.Errorf("bad subject: %w", err)
	}
	return User{ID: id, Guest: c.IsAnonymous}, nil
}
