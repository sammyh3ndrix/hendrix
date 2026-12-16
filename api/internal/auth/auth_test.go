package auth

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	issuer = "https://project.test/auth/v1"
	userID = "00000000-0000-0000-0000-00000000000a"
)

func TestVerify(t *testing.T) {
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	other, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	s := &Supabase{issuer: issuer, keys: func(*jwt.Token) (any, error) { return &key.PublicKey, nil }}

	good := func() jwt.MapClaims {
		return jwt.MapClaims{
			"iss": issuer, "aud": "authenticated", "sub": userID, "role": "authenticated",
			"is_anonymous": true, "exp": time.Now().Add(time.Hour).Unix(),
		}
	}
	sign := func(c jwt.MapClaims, k *ecdsa.PrivateKey) string {
		signed, err := jwt.NewWithClaims(jwt.SigningMethodES256, c).SignedString(k)
		if err != nil {
			t.Fatal(err)
		}
		return signed
	}
	with := func(name string, value any) jwt.MapClaims {
		c := good()
		if value == nil {
			delete(c, name)
		} else {
			c[name] = value
		}
		return c
	}
	unsigned, _ := jwt.NewWithClaims(jwt.SigningMethodNone, good()).SignedString(jwt.UnsafeAllowNoneSignatureType)
	shared, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, good()).SignedString([]byte("test"))

	for name, tc := range map[string]struct {
		token string
		ok    bool
	}{
		"valid guest":            {sign(good(), key), true},
		"no token":               {"", false},
		"signed by someone else": {sign(good(), other), false},
		"expired":                {sign(with("exp", time.Now().Add(-time.Minute).Unix()), key), false},
		"never expires":          {sign(with("exp", nil), key), false},
		"other project":          {sign(with("iss", "https://evil.test/auth/v1"), key), false},
		"wrong audience":         {sign(with("aud", "other"), key), false},
		"anon role":              {sign(with("role", "anon"), key), false},
		"subject not a user":     {sign(with("sub", "me"), key), false},
		"unsigned":               {unsigned, false},
		"shared-secret signed":   {shared, false},
	} {
		t.Run(name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/", nil)
			if tc.token != "" {
				r.Header.Set("Authorization", "Bearer "+tc.token)
			}
			u, err := s.Verify(r)
			if (err == nil) != tc.ok {
				t.Fatalf("err = %v, want ok = %v", err, tc.ok)
			}
			if tc.ok && (u.ID.String() != userID || !u.Guest) {
				t.Fatalf("user = %+v", u)
			}
		})
	}
}
