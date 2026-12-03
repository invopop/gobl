package net

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/invopop/gobl/dsig"
	"github.com/invopop/gobl/uuid"
)

// Request token limits: clients keep issuing windows short, and the
// server receiving a token enforces a hard ceiling on its age
// regardless of the token's own exp claim.
const (
	minTokenTTL     = 30 * time.Second
	maxTokenTTL     = 5 * time.Minute
	defaultTokenTTL = time.Minute
	tokenClockSkew  = 30 * time.Second
)

// TokenClaims is the signed payload of a request token. Iss is the
// requester and Aud the address queried. Htm and Htu, when set, are the
// HTTP method and URL the token was made for.
type TokenClaims struct {
	Iss Address `json:"iss"`
	Aud Address `json:"aud"`
	Iat int64   `json:"iat"`
	Exp int64   `json:"exp"`
	JTI string  `json:"jti,omitempty"`
	Htm string  `json:"htm,omitempty"`
	Htu string  `json:"htu,omitempty"`
}

// TokenOption configures NewToken, or the request VerifyToken checks a token
// against.
type TokenOption func(*tokenRequest)

type tokenRequest struct {
	bound  bool
	method string
	url    string
}

// WithRequest binds a token to an HTTP method and URL. Given to NewToken, it
// sets the htm and htu claims. Given to VerifyToken or VerifyAuthorization, it
// is the request the token arrived with, as the requester addressed it, which
// those claims must match. The URL must be absolute and without user
// information; its query and fragment are ignored.
func WithRequest(method, url string) TokenOption {
	return func(r *tokenRequest) {
		r.bound = true
		r.method = method
		r.url = url
	}
}

func requestOf(opts []TokenOption) tokenRequest {
	var r tokenRequest
	for _, opt := range opts {
		opt(&r)
	}
	return r
}

// NewToken creates a compact ES256 request token from iss to aud. A zero TTL
// uses one minute; other values are clamped to 30 seconds through five minutes.
func NewToken(key *dsig.PrivateKey, iss, aud Address, ttl time.Duration, opts ...TokenOption) (string, error) {
	iss, err := ParseAddress(string(iss))
	if err != nil {
		return "", err
	}
	aud, err = ParseAddress(string(aud))
	if err != nil {
		return "", err
	}
	req := requestOf(opts)
	var htu string
	if req.bound {
		if req.method == "" {
			return "", errors.New("net: request token: method is required")
		}
		if htu, err = requestURL(req.url); err != nil {
			return "", fmt.Errorf("net: request token: %w", err)
		}
	}
	switch {
	case ttl == 0:
		ttl = defaultTokenTTL
	case ttl < minTokenTTL:
		ttl = minTokenTTL
	case ttl > maxTokenTTL:
		ttl = maxTokenTTL
	}
	now := time.Now().UTC()
	claims := &TokenClaims{
		Iss: iss,
		Aud: aud,
		Iat: now.Unix(),
		Exp: now.Add(ttl).Unix(),
		JTI: uuid.V7().String(),
		Htm: req.method,
		Htu: htu,
	}
	sig, err := dsig.NewSignature(key, claims)
	if err != nil {
		return "", fmt.Errorf("net: signing request token: %w", err)
	}
	return sig.String(), nil
}

// VerifyToken verifies a request token's signature, audience, key validity,
// freshness, and any htm and htu claims against the request given with
// WithRequest, then returns the canonical requester address.
func (c *Client) VerifyToken(ctx context.Context, token string, aud Address, opts ...TokenOption) (Address, error) {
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
	if err := checkRequest(verified, requestOf(opts)); err != nil {
		return "", err
	}
	if verified.Iat == 0 || verified.Exp == 0 {
		return "", fmt.Errorf("%w: iat and exp are required", ErrTokenInvalid)
	}
	now := time.Now().UTC()
	iat := time.Unix(verified.Iat, 0)
	if iat.After(now.Add(tokenClockSkew)) {
		return "", fmt.Errorf("%w: issued in the future", ErrTokenExpired)
	}
	if now.After(time.Unix(verified.Exp, 0).Add(tokenClockSkew)) {
		return "", fmt.Errorf("%w: exp has passed", ErrTokenExpired)
	}
	if now.Sub(iat) > maxTokenTTL+tokenClockSkew {
		return "", fmt.Errorf("%w: iat is too old", ErrTokenExpired)
	}
	if err := key.Allows(iat); err != nil {
		return "", fmt.Errorf("%w: %v", ErrTokenInvalid, err)
	}
	return issuer, nil
}

// VerifyAuthorization verifies a Bearer Authorization header for aud and
// returns the canonical requester address.
func (c *Client) VerifyAuthorization(ctx context.Context, header string, aud Address, opts ...TokenOption) (Address, error) {
	scheme, token, found := strings.Cut(strings.TrimSpace(header), " ")
	if !found || !strings.EqualFold(scheme, "Bearer") {
		return "", fmt.Errorf("%w: authorization header is not a bearer token", ErrTokenInvalid)
	}
	return c.VerifyToken(ctx, strings.TrimSpace(token), aud, opts...)
}

// checkRequest matches a token's htm and htu claims, when present, with req.
func checkRequest(claims *TokenClaims, req tokenRequest) error {
	if claims.Htm == "" && claims.Htu == "" {
		return nil
	}
	if claims.Htm == "" || claims.Htu == "" {
		return fmt.Errorf("%w: htm and htu must be given together", ErrTokenInvalid)
	}
	if req.method == "" {
		return fmt.Errorf("%w: token is bound to a request, but none was given to check", ErrTokenInvalid)
	}
	want, err := requestURL(req.url)
	if err != nil {
		return fmt.Errorf("net: request URL: %w", err)
	}
	got, err := requestURL(claims.Htu)
	if err != nil {
		return fmt.Errorf("%w: htu: %v", ErrTokenInvalid, err)
	}
	if claims.Htm != req.method || got != want {
		return fmt.Errorf("%w: token is for %s %s, not %s %s", ErrTokenInvalid, claims.Htm, got, req.method, want)
	}
	return nil
}

// requestURL returns raw without query or fragment, normalized as RFC 3986
// §6.2.2 and §6.2.3 describe, for comparing htu claims.
func requestURL(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", err
	}
	if u.Scheme == "" || u.Host == "" {
		return "", fmt.Errorf("%q is not an absolute URL", raw)
	}
	if u.User != nil {
		return "", fmt.Errorf("%q has user information", raw)
	}
	scheme := strings.ToLower(u.Scheme)
	host := strings.ToLower(u.Hostname())
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	defaultPort := map[string]string{"http": "80", "https": "443"}[scheme]
	if port := u.Port(); port != "" && port != defaultPort {
		host += ":" + port
	}
	path := removeDotSegments(normalizePercent(u.EscapedPath()))
	if path == "" {
		path = "/"
	}
	return scheme + "://" + host + path, nil
}

// normalizePercent writes percent-encodings in upper case, and decodes
// those of unreserved characters.
func normalizePercent(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '%' || i+3 > len(s) {
			b.WriteByte(s[i])
			continue
		}
		c, err := strconv.ParseUint(s[i+1:i+3], 16, 8)
		if err != nil {
			b.WriteByte(s[i])
			continue
		}
		if unreserved(byte(c)) {
			b.WriteByte(byte(c))
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
		i += 2
	}
	return b.String()
}

func unreserved(c byte) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' ||
		c == '-' || c == '.' || c == '_' || c == '~'
}

// removeDotSegments resolves the "." and ".." segments of an absolute path
// (RFC 3986 §5.2.4).
func removeDotSegments(path string) string {
	segs := strings.Split(path, "/")
	out := make([]string, 0, len(segs))
	for i, seg := range segs {
		switch seg {
		case ".":
		case "..":
			if len(out) > 1 {
				out = out[:len(out)-1]
			}
		default:
			out = append(out, seg)
			continue
		}
		if i == len(segs)-1 {
			out = append(out, "")
		}
	}
	return strings.Join(out, "/")
}
