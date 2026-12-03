package net

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/invopop/gobl/cal"

	"github.com/invopop/gobl/dsig"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// tokenPayload extracts the unverified claims from a compact token.
func tokenPayload(t *testing.T, token string) *TokenClaims {
	t.Helper()
	sig, err := dsig.ParseSignature(token)
	require.NoError(t, err)
	claims := new(TokenClaims)
	require.NoError(t, sig.UnsafePayload(claims))
	return claims
}

// signClaims mints a token with arbitrary claims, bypassing NewToken's
// clamping, for freshness edge cases.
func signClaims(t *testing.T, key *dsig.PrivateKey, claims *TokenClaims) string {
	t.Helper()
	sig, err := dsig.NewSignature(key, claims)
	require.NoError(t, err)
	return sig.String()
}

func TestNewToken(t *testing.T) {
	key := dsig.NewES256Key()
	requester := Address("sender.example.com")
	target := Address("receiver.example.com")

	t.Run("mints default window claims", func(t *testing.T) {
		token, err := NewToken(key, requester, target)
		require.NoError(t, err)
		claims := tokenPayload(t, token)
		assert.Equal(t, requester, claims.Iss)
		assert.Equal(t, target, claims.Aud)
		assert.NotEmpty(t, claims.JTI)
		assert.WithinDuration(t, time.Now(), time.Unix(claims.Iat, 0), 5*time.Second)
	})

	t.Run("has no exp, and a jti of its own", func(t *testing.T) {
		token, err := NewToken(key, requester, target)
		require.NoError(t, err)
		sig, err := dsig.ParseSignature(token)
		require.NoError(t, err)
		raw := map[string]any{}
		require.NoError(t, sig.UnsafePayload(&raw))
		assert.NotContains(t, raw, "exp")

		other, err := NewToken(key, requester, target)
		require.NoError(t, err)
		assert.NotEqual(t, tokenPayload(t, token).JTI, tokenPayload(t, other).JTI)
	})

	t.Run("canonicalizes addresses", func(t *testing.T) {
		token, err := NewToken(key, "Sender.Example.COM.", "RECEIVER.example.com")
		require.NoError(t, err)
		claims := tokenPayload(t, token)
		assert.Equal(t, requester, claims.Iss)
		assert.Equal(t, target, claims.Aud)
	})

	t.Run("rejects an invalid address", func(t *testing.T) {
		_, err := NewToken(key, "not valid!", target)
		require.Error(t, err)
		assert.True(t, errors.Is(err, ErrAddressInvalid))
	})
}

func TestVerifyToken(t *testing.T) {
	ctx := context.Background()
	key := dsig.NewES256Key()
	requester := Address("sender.example.com")
	target := Address("receiver.example.com")

	keyData, err := json.Marshal(key.Public())
	require.NoError(t, err)
	client := NewClient(WithFetcher(&mapFetcher{data: map[string][]byte{
		requester.KeyURL(key.ID()): keyData,
	}}))

	t.Run("verifies a fresh token", func(t *testing.T) {
		token, err := NewToken(key, requester, target)
		require.NoError(t, err)
		iss, err := client.VerifyToken(ctx, token, target)
		require.NoError(t, err)
		assert.Equal(t, requester, iss)
	})

	t.Run("rejects an empty token", func(t *testing.T) {
		_, err := client.VerifyToken(ctx, "", target)
		assert.True(t, errors.Is(err, ErrTokenInvalid))
	})

	t.Run("rejects garbage", func(t *testing.T) {
		_, err := client.VerifyToken(ctx, "not.a.token", target)
		assert.True(t, errors.Is(err, ErrTokenInvalid))
	})

	t.Run("rejects an audience mismatch", func(t *testing.T) {
		token, err := NewToken(key, requester, "other.example.com")
		require.NoError(t, err)
		_, err = client.VerifyToken(ctx, token, target)
		assert.True(t, errors.Is(err, ErrTokenInvalid))
		assert.Contains(t, err.Error(), "audience mismatch")
	})

	t.Run("rejects a signer whose key is not published", func(t *testing.T) {
		otherKey := dsig.NewES256Key()
		token, err := NewToken(otherKey, requester, target)
		require.NoError(t, err)
		_, err = client.VerifyToken(ctx, token, target)
		assert.True(t, errors.Is(err, ErrTokenInvalid))
	})

	t.Run("rejects a key substitution", func(t *testing.T) {
		// Signed with another key but claiming the published kid: the
		// signature must not verify against the published key.
		otherKey := dsig.NewES256Key()
		otherData, err := json.Marshal(otherKey.Public())
		require.NoError(t, err)
		c := NewClient(WithFetcher(&mapFetcher{data: map[string][]byte{
			requester.KeyURL(otherKey.ID()): otherData,
			requester.KeyURL(key.ID()):      otherData,
		}}))
		token, err := NewToken(key, requester, target)
		require.NoError(t, err)
		_, err = c.VerifyToken(ctx, token, target)
		assert.True(t, errors.Is(err, ErrTokenInvalid))
	})

	t.Run("rejects a non-address issuer", func(t *testing.T) {
		now := time.Now().UTC()
		token := signClaims(t, key, &TokenClaims{
			Iss: "https://sender.example.com",
			Aud: target,
			Iat: now.Unix(),
		})
		_, err := client.VerifyToken(ctx, token, target)
		assert.True(t, errors.Is(err, ErrTokenInvalid))
	})

	t.Run("rejects a missing iat", func(t *testing.T) {
		token := signClaims(t, key, &TokenClaims{
			Iss: requester,
			Aud: target,
		})
		_, err := client.VerifyToken(ctx, token, target)
		assert.True(t, errors.Is(err, ErrTokenInvalid))
		assert.Contains(t, err.Error(), "iat is required")
	})

	t.Run("accepts an iat within the maximum age and clock skew", func(t *testing.T) {
		now := time.Now().UTC()
		for _, age := range []time.Duration{4 * time.Minute, maxTokenAge + tokenClockSkew - 5*time.Second, -tokenClockSkew + 5*time.Second} {
			token := signClaims(t, key, &TokenClaims{Iss: requester, Aud: target, Iat: now.Add(-age).Unix()})
			_, err := client.VerifyToken(ctx, token, target)
			require.NoError(t, err, age)
		}
	})

	t.Run("ignores an exp claim", func(t *testing.T) {
		now := time.Now().UTC()
		payload := map[string]any{
			"iss": requester, "aud": target,
			"iat": now.Add(-2 * time.Minute).Unix(),
			"exp": now.Add(-time.Minute).Unix(),
		}
		sig, err := dsig.NewSignature(key, payload)
		require.NoError(t, err)
		_, err = client.VerifyToken(ctx, sig.String(), target)
		require.NoError(t, err)
	})

	t.Run("rejects an iat older than the maximum age", func(t *testing.T) {
		now := time.Now().UTC()
		token := signClaims(t, key, &TokenClaims{
			Iss: requester,
			Aud: target,
			Iat: now.Add(-10 * time.Minute).Unix(),
		})
		_, err := client.VerifyToken(ctx, token, target)
		assert.True(t, errors.Is(err, ErrTokenExpired))
		assert.Contains(t, err.Error(), "too old")
	})

	t.Run("rejects an iat in the future", func(t *testing.T) {
		now := time.Now().UTC()
		token := signClaims(t, key, &TokenClaims{
			Iss: requester,
			Aud: target,
			Iat: now.Add(5 * time.Minute).Unix(),
		})
		_, err := client.VerifyToken(ctx, token, target)
		assert.True(t, errors.Is(err, ErrTokenExpired))
		assert.Contains(t, err.Error(), "future")
	})
}

func TestVerifyAuthorization(t *testing.T) {
	ctx := context.Background()
	key := dsig.NewES256Key()
	requester := Address("sender.example.com")
	target := Address("receiver.example.com")

	keyData, err := json.Marshal(key.Public())
	require.NoError(t, err)
	client := NewClient(WithFetcher(&mapFetcher{data: map[string][]byte{
		requester.KeyURL(key.ID()): keyData,
	}}))

	token, err := NewToken(key, requester, target)
	require.NoError(t, err)

	t.Run("accepts a bearer header", func(t *testing.T) {
		iss, err := client.VerifyAuthorization(ctx, "Bearer "+token, target)
		require.NoError(t, err)
		assert.Equal(t, requester, iss)
	})

	t.Run("scheme is case-insensitive", func(t *testing.T) {
		iss, err := client.VerifyAuthorization(ctx, "bearer "+token, target)
		require.NoError(t, err)
		assert.Equal(t, requester, iss)
	})

	t.Run("rejects a missing scheme", func(t *testing.T) {
		_, err := client.VerifyAuthorization(ctx, token, target)
		assert.True(t, errors.Is(err, ErrTokenInvalid))
	})

	t.Run("rejects another scheme", func(t *testing.T) {
		_, err := client.VerifyAuthorization(ctx, "Basic dXNlcjpwdw==", target)
		assert.True(t, errors.Is(err, ErrTokenInvalid))
	})

	t.Run("rejects an empty header", func(t *testing.T) {
		_, err := client.VerifyAuthorization(ctx, "", target)
		assert.True(t, errors.Is(err, ErrTokenInvalid))
	})
}

// headerRecorder wraps a Fetcher and records the headers sent per URL.
type headerRecorder struct {
	inner Fetcher
	byURL map[string]http.Header
}

func (h *headerRecorder) Fetch(ctx context.Context, url string, header http.Header) ([]byte, error) {
	h.byURL[url] = header
	return h.inner.Fetch(ctx, url, header)
}

func (h *headerRecorder) Post(ctx context.Context, url string, body []byte) error {
	return h.inner.Post(ctx, url, body)
}

func TestWhoAuthorization(t *testing.T) {
	ctx := context.Background()
	subject := Address("supplier.example.com")
	subjKey := dsig.NewES256Key()
	self, selfKey := testRequester, testRequesterKey

	subjKeyData, err := json.Marshal(subjKey.Public())
	require.NoError(t, err)

	t.Run("attaches a bearer token when the client has an identity", func(t *testing.T) {
		rec := &headerRecorder{
			inner: &mapFetcher{data: map[string][]byte{
				subject.WhoURL():             buildPartyEnvelope(t, subjKey, subject, nil, "", ""),
				subject.KeyURL(subjKey.ID()): subjKeyData,
			}},
			byURL: map[string]http.Header{},
		}
		c := NewClient(WithFetcher(rec), WithIdentity(self, selfKey))
		_, err := c.Who(ctx, subject)
		require.NoError(t, err)

		auth := rec.byURL[subject.WhoURL()].Get("Authorization")
		require.NotEmpty(t, auth)
		require.True(t, len(auth) > 7 && auth[:7] == "Bearer ")
		claims := tokenPayload(t, auth[7:])
		assert.Equal(t, self, claims.Iss)
		assert.Equal(t, subject, claims.Aud)

		// Key fetches go out bare.
		assert.Empty(t, rec.byURL[subject.KeyURL(subjKey.ID())].Get("Authorization"))
	})

	t.Run("makes no request without an identity", func(t *testing.T) {
		rec := &headerRecorder{inner: &mapFetcher{}, byURL: map[string]http.Header{}}
		c := NewClient(WithFetcher(rec))
		_, err := c.Who(ctx, subject)
		require.ErrorIs(t, err, ErrFetchFailed)
		assert.Empty(t, rec.byURL)
	})

	t.Run("202 reports ErrPending", func(t *testing.T) {
		c := NewClient(WithIdentity(self, selfKey), WithFetcher(&mockFetcher{err: ErrPending}))
		_, err := c.Who(ctx, subject)
		require.Error(t, err)
		assert.True(t, errors.Is(err, ErrPending))
	})
}

// signWithoutKID builds a compact ES256 JWS with no kid header, which
// dsig cannot produce but a hostile client could.
func signWithoutKID(t *testing.T, payload any) string {
	t.Helper()
	raw, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.ES256, Key: raw}, nil)
	require.NoError(t, err)
	data, err := json.Marshal(payload)
	require.NoError(t, err)
	jws, err := signer.Sign(data)
	require.NoError(t, err)
	token, err := jws.CompactSerialize()
	require.NoError(t, err)
	return token
}

// spoofKID re-labels a published JWK with another signature's kid so
// the per-key fetch succeeds but the crypto check must fail.
func spoofKID(t *testing.T, key *dsig.PrivateKey, kid string) []byte {
	t.Helper()
	data, err := json.Marshal(key.Public())
	require.NoError(t, err)
	m := map[string]any{}
	require.NoError(t, json.Unmarshal(data, &m))
	m["kid"] = kid
	out, err := json.Marshal(m)
	require.NoError(t, err)
	return out
}

func TestNewTokenEdgeCases(t *testing.T) {
	key := dsig.NewES256Key()

	t.Run("rejects an invalid audience", func(t *testing.T) {
		_, err := NewToken(key, "sender.example.com", "not valid!")
		require.Error(t, err)
		assert.True(t, errors.Is(err, ErrAddressInvalid))
	})

	t.Run("rejects an unusable key", func(t *testing.T) {
		_, err := NewToken(new(dsig.PrivateKey), "sender.example.com", "receiver.example.com")
		require.Error(t, err)
	})
}

func TestVerifyTokenEdgeCases(t *testing.T) {
	ctx := context.Background()
	key := dsig.NewES256Key()
	requester := Address("sender.example.com")
	target := Address("receiver.example.com")

	keyData, err := json.Marshal(key.Public())
	require.NoError(t, err)
	client := NewClient(WithFetcher(&mapFetcher{data: map[string][]byte{
		requester.KeyURL(key.ID()): keyData,
	}}))

	t.Run("rejects an invalid audience argument", func(t *testing.T) {
		token, err := NewToken(key, requester, target)
		require.NoError(t, err)
		_, err = client.VerifyToken(ctx, token, "not valid!")
		require.Error(t, err)
		assert.True(t, errors.Is(err, ErrAddressInvalid))
	})

	t.Run("rejects a non-object payload", func(t *testing.T) {
		sig, err := dsig.NewSignature(key, "not-an-object")
		require.NoError(t, err)
		_, err = client.VerifyToken(ctx, sig.String(), target)
		require.Error(t, err)
		assert.True(t, errors.Is(err, ErrTokenInvalid))
	})

	t.Run("rejects a token without a key ID", func(t *testing.T) {
		now := time.Now().UTC()
		token := signWithoutKID(t, &TokenClaims{
			Iss: requester,
			Aud: target,
			Iat: now.Unix(),
		})
		_, err := client.VerifyToken(ctx, token, target)
		require.Error(t, err)
		assert.True(t, errors.Is(err, ErrTokenInvalid))
		assert.Contains(t, err.Error(), "no key ID")
	})

	t.Run("rejects a signature that fails against the published key", func(t *testing.T) {
		// The published JWK claims the signer's kid but holds another
		// key's material, so the fetch succeeds and the crypto fails.
		other := dsig.NewES256Key()
		c := NewClient(WithFetcher(&mapFetcher{data: map[string][]byte{
			requester.KeyURL(key.ID()): spoofKID(t, other, key.ID()),
		}}))
		token, err := NewToken(key, requester, target)
		require.NoError(t, err)
		_, err = c.VerifyToken(ctx, token, target)
		require.Error(t, err)
		assert.True(t, errors.Is(err, ErrTokenInvalid))
	})

	t.Run("rejects a token outside the key's validity window", func(t *testing.T) {
		// The published key retired an hour ago; a token minted now
		// carries an iat the key no longer allows.
		data, err := json.Marshal(key.Public())
		require.NoError(t, err)
		pk := new(dsig.PublicKey)
		require.NoError(t, json.Unmarshal(data, pk))
		until := cal.TimestampOf(time.Now().Add(-time.Hour))
		pk.ValidUntil = &until
		retired, err := json.Marshal(pk)
		require.NoError(t, err)

		c := NewClient(WithFetcher(&mapFetcher{data: map[string][]byte{
			requester.KeyURL(key.ID()): retired,
		}}))
		token, err := NewToken(key, requester, target)
		require.NoError(t, err)
		_, err = c.VerifyToken(ctx, token, target)
		require.Error(t, err)
		assert.True(t, errors.Is(err, ErrTokenInvalid))
	})
}

func TestVerifyTokenUnavailableKeyEndpoint(t *testing.T) {
	// A transient failure to reach the issuer's key endpoint is not an
	// invalid token: servers respond 503, not 401.
	key := dsig.NewES256Key()
	requester := Address("sender.example.com")
	target := Address("receiver.example.com")

	c := NewClient(WithFetcher(&mapFetcher{errs: map[string]error{
		requester.KeyURL(key.ID()): fmt.Errorf("%w: HTTP 503", ErrUnavailable),
	}}))
	token, err := NewToken(key, requester, target)
	require.NoError(t, err)
	_, err = c.VerifyToken(context.Background(), token, target)
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrUnavailable))
	assert.False(t, errors.Is(err, ErrTokenInvalid))
}

func TestTokenRequest(t *testing.T) {
	ctx := context.Background()
	key := dsig.NewES256Key()
	requester := Address("sender.example.com")
	target := Address("receiver.example.com")
	const uri = "https://api.receiver.example.com/catalog"

	keyData, err := json.Marshal(key.Public())
	require.NoError(t, err)
	client := NewClient(WithFetcher(&mapFetcher{data: map[string][]byte{
		requester.KeyURL(key.ID()): keyData,
	}}))

	t.Run("sets htm and htu without query or fragment", func(t *testing.T) {
		token, err := NewToken(key, requester, target, WithRequest(http.MethodGet, uri+"?q=bolt#top"))
		require.NoError(t, err)
		claims := tokenPayload(t, token)
		assert.Equal(t, "GET", claims.Htm)
		assert.Equal(t, uri, claims.Htu)
	})

	t.Run("omits htm and htu by default", func(t *testing.T) {
		token, err := NewToken(key, requester, target)
		require.NoError(t, err)
		claims := tokenPayload(t, token)
		assert.Empty(t, claims.Htm)
		assert.Empty(t, claims.Htu)
	})

	t.Run("rejects a request without method or absolute URL", func(t *testing.T) {
		_, err := NewToken(key, requester, target, WithRequest("", uri))
		assert.ErrorContains(t, err, "method is required")
		_, err = NewToken(key, requester, target, WithRequest(http.MethodGet, "/catalog"))
		assert.ErrorContains(t, err, "not an absolute URL")
		_, err = NewToken(key, requester, target, WithRequest(http.MethodGet, "//api.receiver.example.com/catalog"))
		assert.ErrorContains(t, err, "not an absolute URL")
		_, err = NewToken(key, requester, target, WithRequest("", ""))
		assert.ErrorContains(t, err, "method is required")
		_, err = NewToken(key, requester, target, WithRequest(http.MethodGet, "https://alice@api.receiver.example.com/catalog"))
		assert.ErrorContains(t, err, "user information")
	})

	t.Run("accepts the request it was made for", func(t *testing.T) {
		token, err := NewToken(key, requester, target, WithRequest(http.MethodGet, uri))
		require.NoError(t, err)
		iss, err := client.VerifyToken(ctx, token, target, WithRequest(http.MethodGet, uri+"?page=2"))
		require.NoError(t, err)
		assert.Equal(t, requester, iss)
		iss, err = client.VerifyAuthorization(ctx, "Bearer "+token, target, WithRequest(http.MethodGet, uri))
		require.NoError(t, err)
		assert.Equal(t, requester, iss)
	})

	t.Run("compares normalized URLs", func(t *testing.T) {
		token, err := NewToken(key, requester, target, WithRequest(http.MethodGet, "HTTPS://API.Receiver.example.com:443/a/./b/../%7euser/%2f"))
		require.NoError(t, err)
		assert.Equal(t, "https://api.receiver.example.com/a/~user/%2F", tokenPayload(t, token).Htu)
		_, err = client.VerifyToken(ctx, token, target, WithRequest(http.MethodGet, "https://api.receiver.example.com/a/~user/%2f"))
		require.NoError(t, err)
	})

	t.Run("rejects another method or URL", func(t *testing.T) {
		token, err := NewToken(key, requester, target, WithRequest(http.MethodGet, uri))
		require.NoError(t, err)
		_, err = client.VerifyToken(ctx, token, target, WithRequest(http.MethodPost, uri))
		assert.ErrorIs(t, err, ErrTokenInvalid)
		_, err = client.VerifyToken(ctx, token, target, WithRequest(http.MethodGet, "https://api.receiver.example.com/orders"))
		assert.ErrorIs(t, err, ErrTokenInvalid)
	})

	t.Run("rejects a bound token checked without a request", func(t *testing.T) {
		token, err := NewToken(key, requester, target, WithRequest(http.MethodGet, uri))
		require.NoError(t, err)
		_, err = client.VerifyToken(ctx, token, target)
		assert.ErrorIs(t, err, ErrTokenInvalid)
		assert.ErrorContains(t, err, "none was given")
	})

	t.Run("accepts an unbound token checked with a request", func(t *testing.T) {
		token, err := NewToken(key, requester, target)
		require.NoError(t, err)
		_, err = client.VerifyToken(ctx, token, target, WithRequest(http.MethodGet, uri))
		require.NoError(t, err)
	})

	t.Run("rejects htm without htu", func(t *testing.T) {
		now := time.Now().UTC()
		token := signClaims(t, key, &TokenClaims{
			Iss: requester,
			Aud: target,
			Iat: now.Unix(),
			Htm: http.MethodGet,
		})
		_, err := client.VerifyToken(ctx, token, target, WithRequest(http.MethodGet, uri))
		assert.ErrorIs(t, err, ErrTokenInvalid)
		assert.ErrorContains(t, err, "together")
	})
}

func TestRequestURL(t *testing.T) {
	for raw, want := range map[string]string{
		"https://example.com":                 "https://example.com/",
		"HTTP://Example.com:80/a":             "http://example.com/a",
		"https://example.com:8443/a?q=1#frag": "https://example.com:8443/a",
		"https://[2001:DB8::1]:443/a":         "https://[2001:db8::1]/a",
		"https://example.com/a/b/..":          "https://example.com/a/",
		"https://example.com/../../a/.":       "https://example.com/a/",
		"https://example.com/%7Euser/%2f":     "https://example.com/~user/%2F",
		"http://example.com:080/a":            "http://example.com/a",
		"https://example.com:000443/a":        "https://example.com/a",
		"https://example.com:08443/a":         "https://example.com:8443/a",
		"https://example.com:000/a":           "https://example.com:0/a",
		"https://example.com:/a":              "https://example.com/a",
		"https://example.com/a/%2e%2e/b":      "https://example.com/b",
		"https://example.com/a/%2E/b":         "https://example.com/a/b",
	} {
		got, err := requestURL(raw)
		require.NoError(t, err, raw)
		assert.Equal(t, want, got, raw)
	}
	for _, raw := range []string{
		"://broken",
		"/relative",
		"//example.com/a",
		"mailto:someone@example.com",
		"https://user:pass@example.com/a",
		"https://:443/a",
		"https://[fe80::1%25eth0]/a",
	} {
		_, err := requestURL(raw)
		assert.Error(t, err, raw)
	}
}

func TestCheckRequestURLs(t *testing.T) {
	claims := &TokenClaims{Htm: http.MethodGet, Htu: "https://example.com/a"}

	t.Run("the request URL must be absolute", func(t *testing.T) {
		err := checkRequest(claims, tokenRequest{bound: true, method: http.MethodGet, url: "/a"})
		require.Error(t, err)
		assert.NotErrorIs(t, err, ErrTokenInvalid)
	})

	t.Run("the htu must be absolute and without user information", func(t *testing.T) {
		req := tokenRequest{bound: true, method: http.MethodGet, url: "https://example.com/a"}
		for _, htu := range []string{"/a", "//example.com/a", "https://bob@example.com/a"} {
			err := checkRequest(&TokenClaims{Htm: http.MethodGet, Htu: htu}, req)
			assert.ErrorIs(t, err, ErrTokenInvalid, htu)
		}
		require.NoError(t, checkRequest(claims, req))
	})
}

func TestNormalizePercent(t *testing.T) {
	assert.Equal(t, "~%2F%zz%4", normalizePercent("%7e%2f%zz%4"))
}
