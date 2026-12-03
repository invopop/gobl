package net

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/invopop/gobl/dsig"
	"github.com/invopop/gobl/uuid"
)

// Request token limits (README.md §6): the server receiving a token
// accepts it for maxTokenAge from its iat, allowing for clock skew.
const (
	maxTokenAge    = 5 * time.Minute
	tokenClockSkew = 30 * time.Second
)

// TokenClaims is the signed payload of a /who request token. Iss is the
// requester and Aud the address queried. JTI is unique to the token, so
// a server can refuse one it has already seen.
type TokenClaims struct {
	Iss Address `json:"iss"`
	Aud Address `json:"aud"`
	Iat int64   `json:"iat"`
	JTI string  `json:"jti,omitempty"`
}

// NewToken creates a compact ES256 request token from iss to aud, issued
// now and with a unique jti. Servers accept it for five minutes.
func NewToken(key *dsig.PrivateKey, iss, aud Address) (string, error) {
	iss, err := ParseAddress(string(iss))
	if err != nil {
		return "", err
	}
	aud, err = ParseAddress(string(aud))
	if err != nil {
		return "", err
	}
	claims := &TokenClaims{
		Iss: iss,
		Aud: aud,
		Iat: time.Now().UTC().Unix(),
		JTI: uuid.V7().String(),
	}
	sig, err := dsig.NewSignature(key, claims)
	if err != nil {
		return "", fmt.Errorf("net: signing request token: %w", err)
	}
	return sig.String(), nil
}

// VerifyToken verifies a request token's signature, audience, key validity, and
// freshness, then returns the canonical requester address.
func (c *Client) VerifyToken(ctx context.Context, token string, aud Address) (Address, error) {
	if token == "" {
		return "", fmt.Errorf("%w: token is empty", ErrTokenInvalid)
	}
	aud, err := ParseAddress(string(aud))
	if err != nil {
		return "", err
	}
	sig, err := dsig.ParseSignature(token)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrTokenInvalid, err)
	}
	claims := new(TokenClaims)
	if err := sig.UnsafePayload(claims); err != nil {
		return "", fmt.Errorf("%w: %v", ErrTokenInvalid, err)
	}
	issuer, err := ParseAddress(string(claims.Iss))
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrTokenInvalid, err)
	}
	kid := sig.KeyID()
	if kid == "" {
		return "", fmt.Errorf("%w: token has no key ID", ErrTokenInvalid)
	}
	key, err := c.FetchKey(ctx, issuer, kid)
	if err != nil {
		if errors.Is(err, ErrUnavailable) {
			// The issuer's key endpoint could not be reached: a
			// transient condition, not an invalid token. Servers
			// respond 503, not 401.
			return "", err
		}
		return "", fmt.Errorf("%w: %v", ErrTokenInvalid, err)
	}
	verified := new(TokenClaims)
	if err := sig.VerifyPayload(key, verified); err != nil {
		return "", fmt.Errorf("%w: %v", ErrTokenInvalid, err)
	}
	if got, err := ParseAddress(string(verified.Aud)); err != nil || got != aud {
		return "", fmt.Errorf("%w: audience mismatch (got %q, want %q)", ErrTokenInvalid, verified.Aud, aud)
	}
	if verified.Iat == 0 {
		return "", fmt.Errorf("%w: iat is required", ErrTokenInvalid)
	}
	now := time.Now().UTC()
	iat := time.Unix(verified.Iat, 0)
	if iat.After(now.Add(tokenClockSkew)) {
		return "", fmt.Errorf("%w: issued in the future", ErrTokenExpired)
	}
	if now.Sub(iat) > maxTokenAge+tokenClockSkew {
		return "", fmt.Errorf("%w: iat is too old", ErrTokenExpired)
	}
	if err := key.Allows(iat); err != nil {
		return "", fmt.Errorf("%w: %v", ErrTokenInvalid, err)
	}
	return issuer, nil
}

// VerifyAuthorization verifies a Bearer Authorization header for aud and
// returns the canonical requester address.
func (c *Client) VerifyAuthorization(ctx context.Context, header string, aud Address) (Address, error) {
	scheme, token, found := strings.Cut(strings.TrimSpace(header), " ")
	if !found || !strings.EqualFold(scheme, "Bearer") {
		return "", fmt.Errorf("%w: authorization header is not a bearer token", ErrTokenInvalid)
	}
	return c.VerifyToken(ctx, strings.TrimSpace(token), aud)
}
