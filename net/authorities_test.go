package net

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/invopop/gobl"
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/dsig"
	"github.com/invopop/gobl/head"
	"github.com/invopop/gobl/note"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRegisterAuthority(t *testing.T) {
	original := Authorities
	t.Cleanup(func() { Authorities = original })
	Authorities = nil

	RegisterAuthority("kyc.example.com")
	RegisterAuthority("auth.example.org")

	assert.Equal(t, []Address{"kyc.example.com", "auth.example.org"}, Authorities)
}

func TestNewClientAuthoritiesIndependent(t *testing.T) {
	original := Authorities
	t.Cleanup(func() { Authorities = original })
	Authorities = []Address{"kyc.example.com"}

	c := NewClient()
	assert.Equal(t, []Address{"kyc.example.com"}, c.authorities)

	// Mutating the global after construction must not affect the client.
	Authorities = append(Authorities, "auth.example.org")
	assert.Equal(t, []Address{"kyc.example.com"}, c.authorities)
}

func TestWithAuthorities(t *testing.T) {
	original := Authorities
	t.Cleanup(func() { Authorities = original })
	Authorities = nil

	c := NewClient(WithAuthorities("kyc.example.com", "auth.example.org"))
	assert.Equal(t, []Address{"kyc.example.com", "auth.example.org"}, c.authorities)
}

// mapFetcher is a URL-keyed Fetcher for tests that need to serve
// different blobs for different URLs (e.g. multiple per-key
// endpoints), with optional per-URL errors.
type mapFetcher struct {
	data map[string][]byte
	errs map[string]error
}

func (m *mapFetcher) Fetch(_ context.Context, url string, _ http.Header) ([]byte, error) {
	if err, ok := m.errs[url]; ok {
		return nil, err
	}
	if d, ok := m.data[url]; ok {
		return d, nil
	}
	if strings.HasSuffix(url, "/keys/"+testSubjectKey.ID()) {
		return json.Marshal(testSubjectKey.Public())
	}
	if strings.HasSuffix(url, "/keys/"+testAttestorKey.ID()) {
		return json.Marshal(testAttestorKey.Public())
	}
	return nil, ErrFetchFailed
}

func (m *mapFetcher) Post(_ context.Context, _ string, _ []byte) error {
	return ErrFetchFailed
}

// testSubjectKey signs subject envelopes in authority tests; any
// address's key endpoint serves it under its kid.
var testSubjectKey = dsig.NewES256Key()

// countersignAt adds a countersignature by iss for sub to env, made at the
// given time. An authority names att; an attestor leaves it empty.
func countersignAt(t *testing.T, env *gobl.Envelope, key *dsig.PrivateKey, at time.Time, iss, sub, att Address) {
	t.Helper()
	sig, err := dsig.NewSignature(key, &head.SigningPayload{
		UUID:     env.Head.UUID,
		Digest:   env.Head.Digest,
		Iss:      iss.String(),
		Sub:      sub.String(),
		Att:      att.String(),
		IssuedAt: at.Unix(),
	})
	require.NoError(t, err)
	env.Signatures = append(env.Signatures, sig)
}

// testAttestor countersigns subjects in authority tests; any address's
// key endpoint serves testAttestorKey under its kid.
var (
	testAttestor    = Address("attest.test.example")
	testAttestorKey = dsig.NewES256Key()
)

// regAttestor names testAttestor on an authority countersignature.
func regAttestor() head.SignOption {
	return head.WithAttestor(testAttestor.String())
}

// addAttestation countersigns env as testAttestor for subject, binding
// testSubjectKey.
func addAttestation(t *testing.T, env *gobl.Envelope, subject Address) {
	t.Helper()
	require.NoError(t, env.Sign(testAttestorKey,
		head.WithIssuer(testAttestor.String()),
		head.WithSubject(subject.String())))
}

// signPair signs env with testSubjectKey for its from and to.
func signPair(t *testing.T, env *gobl.Envelope) {
	t.Helper()
	from, err := ParseAddress(env.Head.From.Opaque())
	require.NoError(t, err)
	to, err := ParseAddress(env.Head.To.Opaque())
	require.NoError(t, err)
	require.NoError(t, Sign(env, testSubjectKey, from, to))
}

func TestVerifyEndorsement(t *testing.T) {
	ctx := context.Background()
	authorityAddr := Address("kyc.example.com")
	subjectAddr := Address("subject.example")
	authKey := dsig.NewES256Key()
	subjKey := dsig.NewES256Key()

	jwkOf := func(k *dsig.PrivateKey) []byte {
		t.Helper()
		out, err := json.Marshal(k.Public())
		require.NoError(t, err)
		return out
	}

	t.Run("rejects an authority countersignature naming no attestor", func(t *testing.T) {
		msg := &note.Message{Content: "party doc"}
		msg.SetUUID(uuid.V7())
		env, err := gobl.Envelop(msg)
		require.NoError(t, err)
		env.Head.From = subjectAddr.URI()
		env.Head.To = testRequester.URI()
		signPair(t, env)
		// Subject's self-signature (not an authority) + authority countersignature.
		require.NoError(t, env.Sign(subjKey, head.WithIssuer(subjectAddr.String())))
		require.NoError(t, env.Sign(authKey,
			head.WithIssuer(authorityAddr.String()),
			head.WithSubject(subjectAddr.String())))

		c := NewClient(
			WithAuthorities(authorityAddr),
			WithFetcher(&mapFetcher{data: map[string][]byte{
				authorityAddr.KeyURL(authKey.ID()): jwkOf(authKey),
			}}),
		)
		_, err = c.VerifyEndorsement(ctx, env)
		require.ErrorIs(t, err, ErrVerifyFailed)
		assert.Contains(t, err.Error(), "names no attestor")
	})

	t.Run("rejects an envelope its subject did not sign for the pair", func(t *testing.T) {
		msg := &note.Message{Content: "party doc"}
		msg.SetUUID(uuid.V7())
		env, err := gobl.Envelop(msg)
		require.NoError(t, err)
		env.Head.From = subjectAddr.URI()
		env.Head.To = testRequester.URI()
		require.NoError(t, env.Sign(authKey, regAttestor(),
			head.WithIssuer(authorityAddr.String()),
			head.WithSubject(subjectAddr.String())))
		addAttestation(t, env, subjectAddr)

		c := NewClient(
			WithAuthorities(authorityAddr),
			WithFetcher(&mapFetcher{data: map[string][]byte{
				authorityAddr.KeyURL(authKey.ID()): jwkOf(authKey),
			}}),
		)
		_, err = c.VerifyEndorsement(ctx, env)
		require.ErrorIs(t, err, ErrVerifyFailed)
		assert.ErrorContains(t, err, "no valid signature from")
	})

	t.Run("confirms an attestor named by the authority", func(t *testing.T) {
		attestorAddr := Address("attest.example.net")
		attKey := dsig.NewES256Key()
		msg := &note.Message{Content: "party doc"}
		msg.SetUUID(uuid.V7())
		env, err := gobl.Envelop(msg)
		require.NoError(t, err)
		env.Head.From = subjectAddr.URI()
		env.Head.To = testRequester.URI()
		signPair(t, env)
		require.NoError(t, env.Sign(subjKey, head.WithIssuer(subjectAddr.String())))
		require.NoError(t, env.Sign(authKey,
			head.WithIssuer(authorityAddr.String()),
			head.WithSubject(subjectAddr.String()),
			head.WithAttestor(attestorAddr.String())))
		require.NoError(t, env.Sign(attKey,
			head.WithIssuer(attestorAddr.String()),
			head.WithSubject(subjectAddr.String())))

		c := NewClient(
			WithAuthorities(authorityAddr),
			WithFetcher(&mapFetcher{data: map[string][]byte{
				authorityAddr.KeyURL(authKey.ID()): jwkOf(authKey),
				attestorAddr.KeyURL(attKey.ID()):   jwkOf(attKey),
			}}),
		)
		end, err := c.VerifyEndorsement(ctx, env)
		require.NoError(t, err)
		assert.Equal(t, authorityAddr, end.Authority)
		assert.Equal(t, attestorAddr, end.Attestor)
	})

	t.Run("authority cannot attest itself", func(t *testing.T) {
		msg := &note.Message{Content: "party doc"}
		msg.SetUUID(uuid.V7())
		env, err := gobl.Envelop(msg)
		require.NoError(t, err)
		env.Head.From = subjectAddr.URI()
		env.Head.To = testRequester.URI()
		signPair(t, env)
		require.NoError(t, env.Sign(authKey,
			head.WithSubject(subjectAddr.String()),
			head.WithIssuer(authorityAddr.String()),
			head.WithAttestor(authorityAddr.String())))

		c := NewClient(
			WithAuthorities(authorityAddr),
			WithFetcher(&mapFetcher{data: map[string][]byte{
				authorityAddr.KeyURL(authKey.ID()): jwkOf(authKey),
			}}),
		)
		_, err = c.VerifyEndorsement(ctx, env)
		require.ErrorIs(t, err, ErrVerifyFailed)
		assert.Contains(t, err.Error(), "names itself")
	})

	t.Run("rejects when the attestor signature is missing", func(t *testing.T) {
		msg := &note.Message{Content: "party doc"}
		msg.SetUUID(uuid.V7())
		env, err := gobl.Envelop(msg)
		require.NoError(t, err)
		env.Head.From = subjectAddr.URI()
		env.Head.To = testRequester.URI()
		signPair(t, env)
		require.NoError(t, env.Sign(authKey,
			head.WithSubject(subjectAddr.String()),
			head.WithIssuer(authorityAddr.String()),
			head.WithAttestor("attest.example.net")))

		c := NewClient(
			WithAuthorities(authorityAddr),
			WithFetcher(&mapFetcher{data: map[string][]byte{
				authorityAddr.KeyURL(authKey.ID()): jwkOf(authKey),
			}}),
		)
		_, err = c.VerifyEndorsement(ctx, env)
		require.ErrorIs(t, err, ErrVerifyFailed)
		assert.Contains(t, err.Error(), "no signature from")
	})

	t.Run("rejects when the attestor signature is over a year old", func(t *testing.T) {
		attestorAddr := Address("attest.example.net")
		attKey := dsig.NewES256Key()
		msg := &note.Message{Content: "party doc"}
		msg.SetUUID(uuid.V7())
		env, err := gobl.Envelop(msg)
		require.NoError(t, err)
		env.Head.From = subjectAddr.URI()
		env.Head.To = testRequester.URI()
		signPair(t, env)
		require.NoError(t, env.Sign(authKey,
			head.WithSubject(subjectAddr.String()),
			head.WithIssuer(authorityAddr.String()),
			head.WithAttestor(attestorAddr.String())))
		countersignAt(t, env, attKey, time.Now().Add(-367*24*time.Hour), attestorAddr, subjectAddr, "")

		c := NewClient(
			WithAuthorities(authorityAddr),
			WithFetcher(&mapFetcher{data: map[string][]byte{
				authorityAddr.KeyURL(authKey.ID()): jwkOf(authKey),
				attestorAddr.KeyURL(attKey.ID()):   jwkOf(attKey),
			}}),
		)
		_, err = c.VerifyEndorsement(ctx, env)
		require.ErrorIs(t, err, ErrSignatureExpired)
	})

	t.Run("rejects when the attestor signature does not verify", func(t *testing.T) {
		// The attestor countersigned, but its published key is a
		// different one, so the crypto check fails.
		attestorAddr := Address("attest.example.net")
		attKey := dsig.NewES256Key()
		msg := &note.Message{Content: "party doc"}
		msg.SetUUID(uuid.V7())
		env, err := gobl.Envelop(msg)
		require.NoError(t, err)
		env.Head.From = subjectAddr.URI()
		env.Head.To = testRequester.URI()
		signPair(t, env)
		require.NoError(t, env.Sign(authKey,
			head.WithSubject(subjectAddr.String()),
			head.WithIssuer(authorityAddr.String()),
			head.WithAttestor(attestorAddr.String())))
		require.NoError(t, env.Sign(attKey, head.WithSubject(subjectAddr.String()), head.WithIssuer(attestorAddr.String())))

		other := dsig.NewES256Key()
		c := NewClient(
			WithAuthorities(authorityAddr),
			WithFetcher(&mapFetcher{data: map[string][]byte{
				authorityAddr.KeyURL(authKey.ID()): jwkOf(authKey),
				attestorAddr.KeyURL(attKey.ID()):   jwkOf(other),
			}}),
		)
		_, err = c.VerifyEndorsement(ctx, env)
		require.ErrorIs(t, err, ErrVerifyFailed)
	})

	t.Run("rejects a malformed attestor claim", func(t *testing.T) {
		msg := &note.Message{Content: "party doc"}
		msg.SetUUID(uuid.V7())
		env, err := gobl.Envelop(msg)
		require.NoError(t, err)
		env.Head.From = subjectAddr.URI()
		env.Head.To = testRequester.URI()
		signPair(t, env)
		require.NoError(t, env.Sign(authKey,
			head.WithSubject(subjectAddr.String()),
			head.WithIssuer(authorityAddr.String()),
			head.WithAttestor("https://attest.example.net")))

		c := NewClient(
			WithAuthorities(authorityAddr),
			WithFetcher(&mapFetcher{data: map[string][]byte{
				authorityAddr.KeyURL(authKey.ID()): jwkOf(authKey),
			}}),
		)
		_, err = c.VerifyEndorsement(ctx, env)
		require.ErrorIs(t, err, ErrVerifyFailed)
		assert.Contains(t, err.Error(), "invalid attestor")
	})

	t.Run("rejects a registration over 30 days old", func(t *testing.T) {
		msg := &note.Message{Content: "party doc"}
		msg.SetUUID(uuid.V7())
		env, err := gobl.Envelop(msg)
		require.NoError(t, err)
		env.Head.From = subjectAddr.URI()
		env.Head.To = testRequester.URI()
		signPair(t, env)
		countersignAt(t, env, authKey, time.Now().Add(-31*24*time.Hour), authorityAddr, subjectAddr, "")

		c := NewClient(
			WithAuthorities(authorityAddr),
			WithFetcher(&mapFetcher{data: map[string][]byte{
				authorityAddr.KeyURL(authKey.ID()): jwkOf(authKey),
			}}),
		)
		_, err = c.VerifyEndorsement(ctx, env)
		require.Error(t, err)
		assert.True(t, errors.Is(err, ErrSignatureExpired))
	})

	t.Run("canonicalizes a non-canonical authority iss", func(t *testing.T) {
		// The countersignature names the authority in mixed case with a
		// trailing dot; it must still match the registered authority.
		msg := &note.Message{Content: "party doc"}
		msg.SetUUID(uuid.V7())
		env, err := gobl.Envelop(msg)
		require.NoError(t, err)
		env.Head.From = subjectAddr.URI()
		env.Head.To = testRequester.URI()
		signPair(t, env)
		require.NoError(t, env.Sign(authKey, regAttestor(),
			head.WithSubject(subjectAddr.String()),
			head.WithIssuer("KYC.Example.COM.")))
		addAttestation(t, env, subjectAddr)

		c := NewClient(
			WithAuthorities(authorityAddr),
			WithFetcher(&mapFetcher{data: map[string][]byte{
				authorityAddr.KeyURL(authKey.ID()): jwkOf(authKey),
			}}),
		)
		_, err = c.VerifyEndorsement(ctx, env)
		assert.NoError(t, err)
	})

	t.Run("age outlives later candidate failures", func(t *testing.T) {
		// A registration too old to count followed by a candidate whose key
		// cannot be fetched must still surface ErrSignatureExpired, not
		// the generic ErrVerifyFailed from the later failure.
		otherAuth := Address("auth.example.org")
		otherKey := dsig.NewES256Key()
		msg := &note.Message{Content: "party doc"}
		msg.SetUUID(uuid.V7())
		env, err := gobl.Envelop(msg)
		require.NoError(t, err)
		env.Head.From = subjectAddr.URI()
		env.Head.To = testRequester.URI()
		signPair(t, env)
		countersignAt(t, env, authKey, time.Now().Add(-31*24*time.Hour), authorityAddr, subjectAddr, "")
		require.NoError(t, env.Sign(otherKey,
			head.WithSubject(subjectAddr.String()), head.WithIssuer(otherAuth.String())))

		c := NewClient(
			WithAuthorities(authorityAddr, otherAuth),
			WithFetcher(&mapFetcher{data: map[string][]byte{
				// Only the first authority's key resolves.
				authorityAddr.KeyURL(authKey.ID()): jwkOf(authKey),
			}}),
		)
		_, err = c.VerifyEndorsement(ctx, env)
		require.Error(t, err)
		assert.True(t, errors.Is(err, ErrSignatureExpired))
	})

	t.Run("accepts a registration 20 days old", func(t *testing.T) {
		msg := &note.Message{Content: "party doc"}
		msg.SetUUID(uuid.V7())
		env, err := gobl.Envelop(msg)
		require.NoError(t, err)
		env.Head.From = subjectAddr.URI()
		env.Head.To = testRequester.URI()
		signPair(t, env)
		countersignAt(t, env, authKey, time.Now().Add(-20*24*time.Hour), authorityAddr, subjectAddr, testAttestor)
		addAttestation(t, env, subjectAddr)

		c := NewClient(
			WithAuthorities(authorityAddr),
			WithFetcher(&mapFetcher{data: map[string][]byte{
				authorityAddr.KeyURL(authKey.ID()): jwkOf(authKey),
			}}),
		)
		end, err := c.VerifyEndorsement(ctx, env)
		require.NoError(t, err)
		assert.Equal(t, authorityAddr, end.Authority)
	})

	t.Run("rejects an envelope with only a self-signature", func(t *testing.T) {
		msg := &note.Message{Content: "party doc"}
		msg.SetUUID(uuid.V7())
		env, err := gobl.Envelop(msg)
		require.NoError(t, err)
		env.Head.From = subjectAddr.URI()
		env.Head.To = testRequester.URI()
		signPair(t, env)
		require.NoError(t, env.Sign(subjKey, head.WithIssuer(subjectAddr.String())))

		c := NewClient(
			WithAuthorities(authorityAddr),
			WithFetcher(&mapFetcher{data: map[string][]byte{}}),
		)
		_, err = c.VerifyEndorsement(ctx, env)
		require.Error(t, err)
		assert.True(t, errors.Is(err, ErrNotEndorsed))
	})

	t.Run("skips undecodable signature payloads", func(t *testing.T) {
		msg := &note.Message{Content: "party doc"}
		msg.SetUUID(uuid.V7())
		env, err := gobl.Envelop(msg)
		require.NoError(t, err)
		env.Head.From = subjectAddr.URI()
		env.Head.To = testRequester.URI()
		signPair(t, env)
		require.NoError(t, env.Sign(authKey, regAttestor(),
			head.WithSubject(subjectAddr.String()),
			head.WithIssuer(authorityAddr.String())))
		addAttestation(t, env, subjectAddr)
		// Prepend a signature whose payload does not decode; it must be
		// stepped past, not fail the whole check.
		bad, err := dsig.NewSignature(authKey, "not-an-object")
		require.NoError(t, err)
		env.Signatures = append([]*dsig.Signature{bad}, env.Signatures...)

		c := NewClient(
			WithAuthorities(authorityAddr),
			WithFetcher(&mapFetcher{data: map[string][]byte{
				authorityAddr.KeyURL(authKey.ID()): jwkOf(authKey),
			}}),
		)
		_, err = c.VerifyEndorsement(ctx, env)
		assert.NoError(t, err)
	})

	t.Run("skips an invalid iss FQDN", func(t *testing.T) {
		msg := &note.Message{Content: "party doc"}
		msg.SetUUID(uuid.V7())
		env, err := gobl.Envelop(msg)
		require.NoError(t, err)
		env.Head.From = subjectAddr.URI()
		env.Head.To = testRequester.URI()
		signPair(t, env)
		require.NoError(t, env.Sign(authKey,
			head.WithSubject(subjectAddr.String()), head.WithIssuer("localhost")))

		c := NewClient(WithAuthorities(authorityAddr))
		_, err = c.VerifyEndorsement(ctx, env)
		require.Error(t, err)
		assert.True(t, errors.Is(err, ErrNotEndorsed))
	})

	t.Run("rejects a tampered envelope", func(t *testing.T) {
		// The countersignature fetches its key fine but no longer
		// matches the (mutated) header digest.
		msg := &note.Message{Content: "party doc"}
		msg.SetUUID(uuid.V7())
		env, err := gobl.Envelop(msg)
		require.NoError(t, err)
		env.Head.From = subjectAddr.URI()
		env.Head.To = testRequester.URI()
		signPair(t, env)
		require.NoError(t, env.Sign(authKey,
			head.WithSubject(subjectAddr.String()), head.WithIssuer(authorityAddr.String())))
		env.Head.Digest = dsig.NewSHA256Digest([]byte("tampered"))

		c := NewClient(
			WithAuthorities(authorityAddr),
			WithFetcher(&mapFetcher{data: map[string][]byte{
				authorityAddr.KeyURL(authKey.ID()): jwkOf(authKey),
			}}),
		)
		_, err = c.VerifyEndorsement(ctx, env)
		require.Error(t, err)
		assert.True(t, errors.Is(err, ErrVerifyFailed))
	})

	t.Run("rejects signatures without a header", func(t *testing.T) {
		// A malformed envelope carrying signatures but no head must be
		// rejected, not panic.
		msg := &note.Message{Content: "party doc"}
		msg.SetUUID(uuid.V7())
		env, err := gobl.Envelop(msg)
		require.NoError(t, err)
		env.Head.From = subjectAddr.URI()
		env.Head.To = testRequester.URI()
		signPair(t, env)
		require.NoError(t, env.Sign(authKey,
			head.WithSubject(subjectAddr.String()), head.WithIssuer(authorityAddr.String())))
		env.Head = nil

		c := NewClient(
			WithAuthorities(authorityAddr),
			WithFetcher(&mapFetcher{data: map[string][]byte{
				authorityAddr.KeyURL(authKey.ID()): jwkOf(authKey),
			}}),
		)
		_, err = c.VerifyEndorsement(ctx, env)
		require.Error(t, err)
		assert.True(t, errors.Is(err, ErrVerifyFailed))
	})

	t.Run("rejects an envelope with no signatures at all", func(t *testing.T) {
		msg := &note.Message{Content: "x"}
		msg.SetUUID(uuid.V7())
		env, err := gobl.Envelop(msg)
		require.NoError(t, err)
		env.Head.From = subjectAddr.URI()
		env.Head.To = testRequester.URI()

		c := NewClient(WithAuthorities(authorityAddr))
		_, err = c.VerifyEndorsement(ctx, env)
		require.Error(t, err)
		assert.True(t, errors.Is(err, ErrVerifyFailed))
	})

	t.Run("rejects when client has no authorities registered", func(t *testing.T) {
		original := Authorities
		t.Cleanup(func() { Authorities = original })
		Authorities = nil

		msg := &note.Message{Content: "x"}
		msg.SetUUID(uuid.V7())
		env, err := gobl.Envelop(msg)
		require.NoError(t, err)
		env.Head.From = subjectAddr.URI()
		env.Head.To = testRequester.URI()
		signPair(t, env)
		require.NoError(t, env.Sign(authKey,
			head.WithSubject(subjectAddr.String()), head.WithIssuer(authorityAddr.String())))

		c := NewClient() // empty authorities
		_, err = c.VerifyEndorsement(ctx, env)
		require.Error(t, err)
		assert.True(t, errors.Is(err, ErrNotEndorsed))
	})

	t.Run("trusts the default authority out of the box", func(t *testing.T) {
		authorityKey := dsig.NewES256Key()
		authority := Address("authority.gobl.org")
		msg := &note.Message{Content: "party doc"}
		msg.SetUUID(uuid.V7())
		env, err := gobl.Envelop(msg)
		require.NoError(t, err)
		env.Head.From = subjectAddr.URI()
		env.Head.To = testRequester.URI()
		signPair(t, env)
		require.NoError(t, env.Sign(authorityKey, regAttestor(),
			head.WithSubject(subjectAddr.String()), head.WithIssuer(authority.String())))
		addAttestation(t, env, subjectAddr)

		c := NewClient(WithFetcher(&mapFetcher{data: map[string][]byte{
			authority.KeyURL(authorityKey.ID()): jwkOf(authorityKey),
		}}))
		end, err := c.VerifyEndorsement(ctx, env)
		require.NoError(t, err)
		assert.Equal(t, authority, end.Authority)
	})

	t.Run("rejects when authority signature does not verify against published key", func(t *testing.T) {
		// The envelope claims to be signed by the authority, but the
		// fetcher returns a different key, so the crypto verification
		// fails. ErrVerifyFailed is returned (not ErrNotEndorsed).
		msg := &note.Message{Content: "x"}
		msg.SetUUID(uuid.V7())
		env, err := gobl.Envelop(msg)
		require.NoError(t, err)
		env.Head.From = subjectAddr.URI()
		env.Head.To = testRequester.URI()
		signPair(t, env)
		require.NoError(t, env.Sign(authKey,
			head.WithSubject(subjectAddr.String()), head.WithIssuer(authorityAddr.String())))

		other := dsig.NewES256Key()
		c := NewClient(
			WithAuthorities(authorityAddr),
			WithFetcher(&mapFetcher{data: map[string][]byte{
				// Wrong key for the authority's claimed kid.
				authorityAddr.KeyURL(authKey.ID()): jwkOf(other),
			}}),
		)
		_, err = c.VerifyEndorsement(ctx, env)
		require.Error(t, err)
		assert.True(t, errors.Is(err, ErrVerifyFailed))
	})

	t.Run("skips signatures with non-gobl iss schemes", func(t *testing.T) {
		// A signature whose iss isn't a gobl: URI cannot be an
		// authority signature — VerifyEndorsement just steps past it.
		msg := &note.Message{Content: "x"}
		msg.SetUUID(uuid.V7())
		env, err := gobl.Envelop(msg)
		require.NoError(t, err)
		env.Head.From = subjectAddr.URI()
		env.Head.To = testRequester.URI()
		signPair(t, env)
		require.NoError(t, env.Sign(subjKey, head.WithIssuer("mailto:a@b")))

		c := NewClient(WithAuthorities(authorityAddr))
		_, err = c.VerifyEndorsement(ctx, env)
		require.Error(t, err)
		assert.True(t, errors.Is(err, ErrNotEndorsed))
	})
}

func TestVerifySignatureByEdgeCases(t *testing.T) {
	ctx := context.Background()
	subjectAddr := Address("subject.example")
	authorityAddr := Address("kyc.example.com")
	attestorAddr := Address("attest.example.net")
	authKey := dsig.NewES256Key()
	attKey := dsig.NewES256Key()

	jwkOf := func(k *dsig.PrivateKey) []byte {
		out, err := json.Marshal(k.Public())
		require.NoError(t, err)
		return out
	}

	t.Run("steps past undecodable payloads and rejects a kid-spoofed key", func(t *testing.T) {
		// The attestor's published JWK claims its kid but holds other
		// key material, so the fetch succeeds and the crypto fails —
		// the endorsement is rejected. A non-object payload
		// signature is stepped past on the way.
		msg := &note.Message{Content: "party doc"}
		msg.SetUUID(uuid.V7())
		env, err := gobl.Envelop(msg)
		require.NoError(t, err)
		env.Head.From = subjectAddr.URI()
		env.Head.To = testRequester.URI()
		signPair(t, env)
		require.NoError(t, env.Sign(authKey,
			head.WithSubject(subjectAddr.String()),
			head.WithIssuer(authorityAddr.String()),
			head.WithAttestor(attestorAddr.String())))
		require.NoError(t, env.Sign(attKey, head.WithSubject(subjectAddr.String()), head.WithIssuer(attestorAddr.String())))
		bad, err := dsig.NewSignature(attKey, "not-an-object")
		require.NoError(t, err)
		env.Signatures = append(env.Signatures, bad)

		other := dsig.NewES256Key()
		c := NewClient(
			WithAuthorities(authorityAddr),
			WithFetcher(&mapFetcher{data: map[string][]byte{
				authorityAddr.KeyURL(authKey.ID()): jwkOf(authKey),
				attestorAddr.KeyURL(attKey.ID()):   spoofKID(t, other, attKey.ID()),
			}}),
		)
		_, err = c.VerifyEndorsement(ctx, env)
		require.ErrorIs(t, err, ErrVerifyFailed)
	})

	t.Run("skips an authority countersignature naming no attestor", func(t *testing.T) {
		// Two trusted authorities countersign: the first names no
		// attestor, while the second names an independent one.
		secondAddr := Address("auth.example.org")
		secondKey := dsig.NewES256Key()
		attestorAddr := Address("attest.example.org")
		attestorKey := dsig.NewES256Key()
		msg := &note.Message{Content: "party doc"}
		msg.SetUUID(uuid.V7())
		env, err := gobl.Envelop(msg)
		require.NoError(t, err)
		env.Head.From = subjectAddr.URI()
		env.Head.To = testRequester.URI()
		signPair(t, env)
		require.NoError(t, env.Sign(authKey,
			head.WithSubject(subjectAddr.String()), head.WithIssuer(authorityAddr.String())))
		require.NoError(t, env.Sign(secondKey,
			head.WithSubject(subjectAddr.String()),
			head.WithIssuer(secondAddr.String()),
			head.WithAttestor(attestorAddr.String())))
		require.NoError(t, env.Sign(attestorKey, head.WithSubject(subjectAddr.String()),
			head.WithIssuer(attestorAddr.String())))

		c := NewClient(
			WithAuthorities(authorityAddr, secondAddr),
			WithFetcher(&mapFetcher{data: map[string][]byte{
				authorityAddr.KeyURL(authKey.ID()):    jwkOf(authKey),
				secondAddr.KeyURL(secondKey.ID()):     jwkOf(secondKey),
				attestorAddr.KeyURL(attestorKey.ID()): jwkOf(attestorKey),
			}}),
		)
		end, err := c.VerifyEndorsement(ctx, env)
		require.NoError(t, err)
		assert.Equal(t, secondAddr, end.Authority)
		assert.Equal(t, attestorAddr, end.Attestor)
	})
}

func TestVerifyEndorsementSubjectBinding(t *testing.T) {
	ctx := context.Background()
	authorityAddr := Address("kyc.example.com")
	attestorAddr := Address("attest.example.net")
	subjectAddr := Address("subject.example")
	authKey := dsig.NewES256Key()
	attKey := dsig.NewES256Key()

	jwkOf := func(k *dsig.PrivateKey) []byte {
		out, err := json.Marshal(k.Public())
		require.NoError(t, err)
		return out
	}
	client := func() *Client {
		return NewClient(
			WithAuthorities(authorityAddr),
			WithFetcher(&mapFetcher{data: map[string][]byte{
				authorityAddr.KeyURL(authKey.ID()): jwkOf(authKey),
				attestorAddr.KeyURL(attKey.ID()):   jwkOf(attKey),
			}}),
		)
	}
	newEnv := func(t *testing.T) *gobl.Envelope {
		msg := &note.Message{Content: "party doc"}
		msg.SetUUID(uuid.V7())
		env, err := gobl.Envelop(msg)
		require.NoError(t, err)
		env.Head.From = subjectAddr.URI()
		env.Head.To = testRequester.URI()
		signPair(t, env)
		return env
	}
	register := func(t *testing.T, env *gobl.Envelope, aud Address) {
		require.NoError(t, env.Sign(authKey,
			head.WithIssuer(authorityAddr.String()),
			head.WithSubject(aud.String()),
			head.WithAttestor(attestorAddr.String())))
	}

	t.Run("ignores a registration bound to another address", func(t *testing.T) {
		env := newEnv(t)
		register(t, env, "someone-else.example")
		_, err := client().VerifyEndorsement(ctx, env)
		assert.ErrorIs(t, err, ErrNotEndorsed)
	})

	t.Run("rejects an envelope without a from address", func(t *testing.T) {
		env := newEnv(t)
		env.Head.From = ""
		register(t, env, subjectAddr)
		_, err := client().VerifyEndorsement(ctx, env)
		assert.ErrorIs(t, err, ErrVerifyFailed)
	})

	t.Run("ignores a registration without an audience", func(t *testing.T) {
		env := newEnv(t)
		require.NoError(t, env.Sign(authKey, head.WithIssuer(authorityAddr.String())))
		_, err := client().VerifyEndorsement(ctx, env)
		assert.ErrorIs(t, err, ErrNotEndorsed)
	})

	t.Run("an attestation serves only its own address", func(t *testing.T) {
		// A copied envelope registered at another address does not
		// keep the attestation, so the registration fails.
		env := newEnv(t)
		require.NoError(t, env.Sign(attKey,
			head.WithIssuer(attestorAddr.String()),
			head.WithSubject(subjectAddr.String())))
		register(t, env, subjectAddr)
		register(t, env, "copier.example")

		_, err := client().VerifyEndorsement(ctx, env)
		require.NoError(t, err)

		env.Head.From = "gobl:copier.example"
		signPair(t, env)
		_, err = client().VerifyEndorsement(ctx, env)
		require.ErrorIs(t, err, ErrVerifyFailed)
	})

	t.Run("each address needs its own attestation", func(t *testing.T) {
		env := newEnv(t)
		for _, addr := range []Address{subjectAddr, "second.example"} {
			require.NoError(t, env.Sign(attKey,
				head.WithIssuer(attestorAddr.String()),
				head.WithSubject(addr.String())))
			register(t, env, addr)
		}
		for _, addr := range []Address{subjectAddr, "second.example"} {
			env.Head.From = addr.URI()
			signPair(t, env)
			_, err := client().VerifyEndorsement(ctx, env)
			require.NoError(t, err, addr)
		}
	})

	t.Run("attestor signature over a year old is rejected", func(t *testing.T) {
		env := newEnv(t)
		countersignAt(t, env, attKey, time.Now().Add(-367*24*time.Hour), attestorAddr, subjectAddr, "")
		register(t, env, subjectAddr)
		_, err := client().VerifyEndorsement(ctx, env)
		require.ErrorIs(t, err, ErrSignatureExpired)
	})

	t.Run("attestor signature without a subject is rejected", func(t *testing.T) {
		env := newEnv(t)
		require.NoError(t, env.Sign(attKey, head.WithIssuer(attestorAddr.String())))
		register(t, env, subjectAddr)
		_, err := client().VerifyEndorsement(ctx, env)
		require.ErrorIs(t, err, ErrVerifyFailed)
	})

	t.Run("registration without iat is rejected", func(t *testing.T) {
		env := newEnv(t)
		sig, err := dsig.NewSignature(authKey, &head.SigningPayload{
			UUID:   env.Head.UUID,
			Digest: env.Head.Digest,
			Iss:    authorityAddr.String(),
			Sub:    subjectAddr.String(),
		})
		require.NoError(t, err)
		env.Signatures = append(env.Signatures, sig)
		_, err = client().VerifyEndorsement(ctx, env)
		require.ErrorIs(t, err, ErrVerifyFailed)
		assert.Contains(t, err.Error(), "no iat")
	})

	t.Run("registration over 30 days old is rejected", func(t *testing.T) {
		env := newEnv(t)
		countersignAt(t, env, authKey, time.Now().Add(-31*24*time.Hour), authorityAddr, subjectAddr, attestorAddr)
		_, err := client().VerifyEndorsement(ctx, env)
		require.ErrorIs(t, err, ErrSignatureExpired)
	})

	t.Run("a countersignature counts by its key's period, not by now", func(t *testing.T) {
		ended := cal.TimestampOf(time.Now().Add(-time.Hour))
		keys := func(auth, att []byte) *Client {
			return NewClient(
				WithAuthorities(authorityAddr),
				WithFetcher(&mapFetcher{data: map[string][]byte{
					authorityAddr.KeyURL(authKey.ID()): auth,
					attestorAddr.KeyURL(attKey.ID()):   att,
				}}),
			)
		}
		authEnded := keys(publishedJWK(t, authKey, nil, &ended), jwkOf(attKey))
		attEnded := keys(jwkOf(authKey), publishedJWK(t, attKey, nil, &ended))

		// Signed before the keys ended: still counts.
		env := newEnv(t)
		before := time.Now().Add(-2 * time.Hour)
		countersignAt(t, env, attKey, before, attestorAddr, subjectAddr, "")
		countersignAt(t, env, authKey, before, authorityAddr, subjectAddr, attestorAddr)
		_, err := authEnded.VerifyEndorsement(ctx, env)
		require.NoError(t, err)
		_, err = attEnded.VerifyEndorsement(ctx, env)
		require.NoError(t, err)
		vs, err := attEnded.FindAttestations(ctx, env, attestorAddr, subjectAddr)
		require.NoError(t, err)
		require.Len(t, vs, 1)
		assert.False(t, vs[0].Current)

		// Signed after: does not.
		env = newEnv(t)
		require.NoError(t, env.Sign(attKey,
			head.WithIssuer(attestorAddr.String()),
			head.WithSubject(subjectAddr.String())))
		register(t, env, subjectAddr)
		_, err = authEnded.VerifyEndorsement(ctx, env)
		require.ErrorIs(t, err, ErrVerifyFailed)
		assert.Contains(t, err.Error(), "valid_until")
		_, err = attEnded.VerifyEndorsement(ctx, env)
		require.ErrorIs(t, err, ErrVerifyFailed)
		_, err = attEnded.FindAttestations(ctx, env, attestorAddr, subjectAddr)
		require.ErrorIs(t, err, ErrVerifyFailed)
	})

	t.Run("endorsement reports when the attestor signed", func(t *testing.T) {
		env := newEnv(t)
		require.NoError(t, env.Sign(attKey,
			head.WithIssuer(attestorAddr.String()),
			head.WithSubject(subjectAddr.String())))
		register(t, env, subjectAddr)
		end, err := client().VerifyEndorsement(ctx, env)
		require.NoError(t, err)
		assert.WithinDuration(t, time.Now(), end.AttestedAt, time.Minute)
	})

	t.Run("old registrations do not use up the authority's checks", func(t *testing.T) {
		env := newEnv(t)
		for range maxIssuerCandidates {
			countersignAt(t, env, dsig.NewES256Key(), time.Now().Add(-31*24*time.Hour), authorityAddr, subjectAddr, attestorAddr)
		}
		require.NoError(t, env.Sign(attKey,
			head.WithIssuer(attestorAddr.String()),
			head.WithSubject(subjectAddr.String())))
		register(t, env, subjectAddr)
		_, err := client().VerifyEndorsement(ctx, env)
		require.NoError(t, err)
	})

	t.Run("checks a bounded number of signatures per authority", func(t *testing.T) {
		// Signatures under unknown kids each cost a key fetch: only
		// the first few are tried.
		env := newEnv(t)
		for range 2 * maxIssuerCandidates {
			require.NoError(t, env.Sign(dsig.NewES256Key(),
				head.WithIssuer(authorityAddr.String()),
				head.WithSubject(subjectAddr.String())))
		}
		f := &countingFetcher{inner: &mapFetcher{}, n: map[string]int{}}
		c := NewClient(WithAuthorities(authorityAddr), WithFetcher(f))
		_, err := c.VerifyEndorsement(ctx, env)
		require.Error(t, err)
		assert.Len(t, f.n, maxIssuerCandidates)
	})

	t.Run("attestor signature without iat is rejected", func(t *testing.T) {
		env := newEnv(t)
		sig, err := dsig.NewSignature(attKey, &head.SigningPayload{
			UUID:   env.Head.UUID,
			Digest: env.Head.Digest,
			Iss:    attestorAddr.String(),
			Sub:    subjectAddr.String(),
		})
		require.NoError(t, err)
		env.Signatures = append(env.Signatures, sig)
		register(t, env, subjectAddr)
		_, err = client().VerifyEndorsement(ctx, env)
		require.ErrorIs(t, err, ErrVerifyFailed)
	})

	t.Run("attestor signature issued in the future is rejected", func(t *testing.T) {
		env := newEnv(t)
		sig, err := dsig.NewSignature(attKey, &head.SigningPayload{
			UUID:     env.Head.UUID,
			Digest:   env.Head.Digest,
			Iss:      attestorAddr.String(),
			Sub:      subjectAddr.String(),
			IssuedAt: time.Now().Add(time.Hour).Unix(),
		})
		require.NoError(t, err)
		env.Signatures = append(env.Signatures, sig)
		register(t, env, subjectAddr)
		_, err = client().VerifyEndorsement(ctx, env)
		require.ErrorIs(t, err, ErrVerifyFailed)
	})
}

func TestWithAuthoritiesReplacesDefault(t *testing.T) {
	original := Authorities
	t.Cleanup(func() { Authorities = original })
	Authorities = []Address{"authority.gobl.org"}

	// A closed deployment states its full trust list: the default
	// authority must not be implicitly trusted alongside it.
	c := NewClient(WithAuthorities("authority.corp.example"))
	assert.Equal(t, []Address{"authority.corp.example"}, c.authorities)
}

func TestVerifyEndorsementUnavailability(t *testing.T) {
	ctx := context.Background()
	subjectAddr := Address("subject.example")
	authorityAddr := Address("kyc.example.com")
	attestorAddr := Address("attest.example.net")
	authKey := dsig.NewES256Key()
	attKey := dsig.NewES256Key()

	jwkOf := func(k *dsig.PrivateKey) []byte {
		out, err := json.Marshal(k.Public())
		require.NoError(t, err)
		return out
	}

	buildVerified := func(t *testing.T) *gobl.Envelope {
		msg := &note.Message{Content: "party doc"}
		msg.SetUUID(uuid.V7())
		env, err := gobl.Envelop(msg)
		require.NoError(t, err)
		env.Head.From = subjectAddr.URI()
		env.Head.To = testRequester.URI()
		signPair(t, env)
		require.NoError(t, env.Sign(authKey,
			head.WithSubject(subjectAddr.String()),
			head.WithIssuer(authorityAddr.String()),
			head.WithAttestor(attestorAddr.String())))
		require.NoError(t, env.Sign(attKey, head.WithSubject(subjectAddr.String()), head.WithIssuer(attestorAddr.String())))
		return env
	}

	t.Run("unreachable attestor key surfaces instead of degrading", func(t *testing.T) {
		c := NewClient(
			WithAuthorities(authorityAddr),
			WithFetcher(&mapFetcher{
				data: map[string][]byte{
					authorityAddr.KeyURL(authKey.ID()): jwkOf(authKey),
				},
				errs: map[string]error{
					attestorAddr.KeyURL(attKey.ID()): fmt.Errorf("%w: HTTP 503", ErrUnavailable),
				},
			}),
		)
		_, err := c.VerifyEndorsement(ctx, buildVerified(t))
		require.Error(t, err)
		assert.True(t, errors.Is(err, ErrUnavailable))
	})

	t.Run("unreachable authority key surfaces instead of rejecting", func(t *testing.T) {
		// The outcome is indeterminate while the authority's key
		// endpoint is down: callers must see the transient condition
		// (retry) rather than a definitive verification failure.
		c := NewClient(
			WithAuthorities(authorityAddr),
			WithFetcher(&mapFetcher{
				errs: map[string]error{
					authorityAddr.KeyURL(authKey.ID()): fmt.Errorf("%w: HTTP 503", ErrUnavailable),
				},
			}),
		)
		_, err := c.VerifyEndorsement(ctx, buildVerified(t))
		require.Error(t, err)
		assert.True(t, errors.Is(err, ErrUnavailable))
		assert.False(t, errors.Is(err, ErrVerifyFailed))
	})

	t.Run("an unreachable attestor key outranks an old attestation", func(t *testing.T) {
		otherKey := dsig.NewES256Key()
		msg := &note.Message{Content: "party doc"}
		msg.SetUUID(uuid.V7())
		env, err := gobl.Envelop(msg)
		require.NoError(t, err)
		env.Head.From = subjectAddr.URI()
		env.Head.To = testRequester.URI()
		signPair(t, env)
		require.NoError(t, env.Sign(otherKey,
			head.WithSubject(subjectAddr.String()), head.WithIssuer(attestorAddr.String())))
		countersignAt(t, env, attKey, time.Now().Add(-367*24*time.Hour), attestorAddr, subjectAddr, "")
		c := NewClient(
			WithAuthorities(),
			WithAttestors(attestorAddr),
			WithFetcher(&mapFetcher{
				data: map[string][]byte{attestorAddr.KeyURL(attKey.ID()): jwkOf(attKey)},
				errs: map[string]error{attestorAddr.KeyURL(otherKey.ID()): fmt.Errorf("%w: HTTP 503", ErrUnavailable)},
			}),
		)
		_, err = c.VerifyEndorsement(ctx, env)
		require.ErrorIs(t, err, ErrUnavailable)
		_, err = c.FindAttestations(ctx, env, attestorAddr, subjectAddr)
		require.ErrorIs(t, err, ErrUnavailable)
	})

	t.Run("checks at most four signatures per issuer across a whole check", func(t *testing.T) {
		env := buildVerified(t)
		require.NoError(t, env.Sign(authKey,
			head.WithSubject(subjectAddr.String()),
			head.WithIssuer(authorityAddr.String()),
			head.WithAttestor(attestorAddr.String())))
		for range 4 {
			require.NoError(t, env.Sign(dsig.NewES256Key(),
				head.WithSubject(subjectAddr.String()), head.WithIssuer(attestorAddr.String())))
		}
		f := &countingFetcher{inner: &mapFetcher{
			data: map[string][]byte{authorityAddr.KeyURL(authKey.ID()): jwkOf(authKey)},
			errs: map[string]error{attestorAddr.KeyURL(attKey.ID()): fmt.Errorf("%w: HTTP 503", ErrUnavailable)},
		}, n: map[string]int{}}
		c := NewClient(WithAuthorities(authorityAddr), WithAttestors(attestorAddr), WithFetcher(f))
		_, err := c.VerifyEndorsement(ctx, env)
		require.ErrorIs(t, err, ErrUnavailable)
		fetches := 0
		for url, n := range f.n {
			if strings.HasPrefix(url, "https://"+attestorAddr.String()+"/") {
				fetches += n
			}
		}
		assert.Equal(t, maxIssuerCandidates, fetches)
	})

	t.Run("removed attestor key is rejected", func(t *testing.T) {
		// A definitive 404 means the key is gone — revoked.
		c := NewClient(
			WithAuthorities(authorityAddr),
			WithFetcher(&mapFetcher{data: map[string][]byte{
				authorityAddr.KeyURL(authKey.ID()): jwkOf(authKey),
			}}),
		)
		_, err := c.VerifyEndorsement(ctx, buildVerified(t))
		require.ErrorIs(t, err, ErrVerifyFailed)
	})

	t.Run("rejects an envelope with too many signatures", func(t *testing.T) {
		env := buildVerified(t)
		for len(env.Signatures) <= maxEnvelopeSignatures {
			env.Signatures = append(env.Signatures, env.Signatures[0])
		}
		c := NewClient(WithAuthorities(authorityAddr), WithFetcher(&mapFetcher{}))
		_, err := c.VerifyEndorsement(ctx, env)
		require.Error(t, err)
		assert.True(t, errors.Is(err, ErrVerifyFailed))
		assert.Contains(t, err.Error(), "signatures")
	})
}

func TestWithSandbox(t *testing.T) {
	original := Authorities
	t.Cleanup(func() { Authorities = original })
	Authorities = []Address{"authority.gobl.org"}

	t.Run("switches to the sandbox trust list", func(t *testing.T) {
		c := NewClient(WithSandbox())
		assert.Equal(t, SandboxAuthorities, c.authorities)
	})

	t.Run("live default excludes sandbox authorities", func(t *testing.T) {
		c := NewClient()
		for _, sandbox := range SandboxAuthorities {
			assert.NotContains(t, c.authorities, sandbox,
				"live clients must never trust sandbox endorsements")
		}
	})

	t.Run("last trust option wins", func(t *testing.T) {
		c := NewClient(WithSandbox(), WithAuthorities("authority.corp.example"))
		assert.Equal(t, []Address{"authority.corp.example"}, c.authorities)
	})
}

func TestFindAttestations(t *testing.T) {
	ctx := context.Background()
	subjectAddr := Address("subject.example")
	attestorAddr := Address("attest.example.net")
	attKey := dsig.NewES256Key()
	c := NewClient(WithFetcher(&mapFetcher{data: map[string][]byte{
		attestorAddr.KeyURL(attKey.ID()): jwkFromKey(t, attKey),
	}}))
	newEnv := func(t *testing.T) *gobl.Envelope {
		env, err := gobl.Envelop(&org.Party{Name: "Subject"})
		require.NoError(t, err)
		env.Head.From = "gobl:lookup.example"
		env.Head.To = subjectAddr.URI()
		return env
	}

	t.Run("returns the attestor's times", func(t *testing.T) {
		env := newEnv(t)
		require.NoError(t, env.Sign(attKey,
			head.WithIssuer(attestorAddr.String()),
			head.WithSubject(subjectAddr.String())))
		vs, err := c.FindAttestations(ctx, env, attestorAddr, subjectAddr)
		require.NoError(t, err)
		require.Len(t, vs, 1)
		v := vs[0]
		assert.Equal(t, attestorAddr, v.Attestor)
		assert.WithinDuration(t, time.Now(), v.IssuedAt, time.Minute)
		assert.True(t, v.Current)
	})

	t.Run("ignores a registration by the attestor", func(t *testing.T) {
		env := newEnv(t)
		require.NoError(t, env.Sign(attKey, regAttestor(),
			head.WithIssuer(attestorAddr.String()),
			head.WithSubject(subjectAddr.String())))
		_, err := c.FindAttestations(ctx, env, attestorAddr, subjectAddr)
		require.ErrorIs(t, err, ErrVerifyFailed)
		assert.Contains(t, err.Error(), "no signature from")
	})

	t.Run("rejects party details changed after signing", func(t *testing.T) {
		env := newEnv(t)
		require.NoError(t, env.Sign(attKey,
			head.WithIssuer(attestorAddr.String()),
			head.WithSubject(subjectAddr.String())))
		env = tamper(t, env, `"Subject"`, `"Somebody Else"`)
		_, err := c.FindAttestations(ctx, env, attestorAddr, subjectAddr)
		require.ErrorIs(t, err, ErrVerifyFailed)
		assert.Contains(t, err.Error(), "digest does not match")
	})

	t.Run("ignores a countersignature with an audience", func(t *testing.T) {
		env := newEnv(t)
		require.NoError(t, env.Sign(attKey,
			head.WithIssuer(attestorAddr.String()),
			head.WithSubject(subjectAddr.String()),
			head.WithAudience(subjectAddr.String())))
		_, err := c.FindAttestations(ctx, env, attestorAddr, subjectAddr)
		require.ErrorIs(t, err, ErrVerifyFailed)
	})

	t.Run("ignores a signature naming the subject only as audience", func(t *testing.T) {
		env := newEnv(t)
		require.NoError(t, env.Sign(attKey,
			head.WithIssuer(attestorAddr.String()),
			head.WithAudience(subjectAddr.String())))
		_, err := c.FindAttestations(ctx, env, attestorAddr, subjectAddr)
		require.ErrorIs(t, err, ErrVerifyFailed)
	})

	t.Run("ignores an attestation for another address", func(t *testing.T) {
		env := newEnv(t)
		require.NoError(t, env.Sign(attKey,
			head.WithIssuer(attestorAddr.String()),
			head.WithSubject("other.example")))
		_, err := c.FindAttestations(ctx, env, attestorAddr, subjectAddr)
		require.ErrorIs(t, err, ErrVerifyFailed)
	})

	t.Run("rejects an attestation over a year old", func(t *testing.T) {
		env := newEnv(t)
		countersignAt(t, env, attKey, time.Now().Add(-367*24*time.Hour), attestorAddr, subjectAddr, "")
		_, err := c.FindAttestations(ctx, env, attestorAddr, subjectAddr)
		require.ErrorIs(t, err, ErrSignatureExpired)
	})

	t.Run("rejects an unsigned envelope", func(t *testing.T) {
		_, err := c.FindAttestations(ctx, newEnv(t), attestorAddr, subjectAddr)
		require.ErrorIs(t, err, ErrVerifyFailed)
		_, err = c.FindAttestations(ctx, nil, attestorAddr, subjectAddr)
		require.ErrorIs(t, err, ErrVerifyFailed)
	})

	t.Run("rejects too many signatures", func(t *testing.T) {
		env := newEnv(t)
		for range maxEnvelopeSignatures + 1 {
			require.NoError(t, env.Sign(attKey))
		}
		_, err := c.FindAttestations(ctx, env, attestorAddr, subjectAddr)
		require.ErrorIs(t, err, ErrVerifyFailed)
		assert.ErrorContains(t, err, "signatures (max")
	})

	t.Run("rejects invalid addresses", func(t *testing.T) {
		env := newEnv(t)
		require.NoError(t, env.Sign(attKey,
			head.WithIssuer(attestorAddr.String()),
			head.WithSubject(subjectAddr.String())))
		_, err := c.FindAttestations(ctx, env, "not an address", subjectAddr)
		require.ErrorIs(t, err, ErrAddressInvalid)
		_, err = c.FindAttestations(ctx, env, attestorAddr, "not an address")
		require.ErrorIs(t, err, ErrAddressInvalid)
	})

	t.Run("reports an attestor key that cannot be fetched", func(t *testing.T) {
		env := newEnv(t)
		require.NoError(t, env.Sign(dsig.NewES256Key(),
			head.WithIssuer(attestorAddr.String()),
			head.WithSubject(subjectAddr.String())))
		_, err := c.FindAttestations(ctx, env, attestorAddr, subjectAddr)
		require.ErrorIs(t, err, ErrFetchFailed)
	})

	t.Run("checks a bounded number of attestations", func(t *testing.T) {
		env := newEnv(t)
		for range maxIssuerCandidates + 1 {
			require.NoError(t, env.Sign(attKey,
				head.WithIssuer(attestorAddr.String()),
				head.WithSubject(subjectAddr.String())))
		}
		vs, err := c.FindAttestations(ctx, env, attestorAddr, subjectAddr)
		require.NoError(t, err)
		assert.Len(t, vs, maxIssuerCandidates)
	})

	t.Run("returns every valid attestation", func(t *testing.T) {
		env := newEnv(t)
		for range 2 {
			require.NoError(t, env.Sign(attKey,
				head.WithIssuer(attestorAddr.String()),
				head.WithSubject(subjectAddr.String())))
		}
		vs, err := c.FindAttestations(ctx, env, attestorAddr, subjectAddr)
		require.NoError(t, err)
		require.Len(t, vs, 2)
	})
}

func TestWithAttestors(t *testing.T) {
	assert.Empty(t, NewClient().attestors, "no attestors are trusted by default")
	c := NewClient(WithAttestors("attest.example.net"))
	assert.Equal(t, []Address{"attest.example.net"}, c.attestors)
}

func TestVerifyEndorsementDirect(t *testing.T) {
	ctx := context.Background()
	subjectAddr := Address("subject.example")
	authorityAddr := Address("kyc.example.com")
	authKey := dsig.NewES256Key()
	newEnv := func(t *testing.T) *gobl.Envelope {
		msg := &note.Message{Content: "party doc"}
		msg.SetUUID(uuid.V7())
		env, err := gobl.Envelop(msg)
		require.NoError(t, err)
		env.Head.From = subjectAddr.URI()
		env.Head.To = testRequester.URI()
		signPair(t, env)
		return env
	}
	client := func(opts ...ClientOption) *Client {
		return NewClient(append([]ClientOption{
			WithAuthorities(authorityAddr),
			WithFetcher(&mapFetcher{data: map[string][]byte{
				authorityAddr.KeyURL(authKey.ID()): jwkFromKey(t, authKey),
			}}),
		}, opts...)...)
	}

	t.Run("accepts a trusted attestor without an authority", func(t *testing.T) {
		env := newEnv(t)
		addAttestation(t, env, subjectAddr)
		end, err := client(WithAttestors(testAttestor)).VerifyEndorsement(ctx, env)
		require.NoError(t, err)
		assert.Empty(t, end.Authority)
		assert.Equal(t, testAttestor, end.Attestor)
	})

	t.Run("does not count a registration as an attestation", func(t *testing.T) {
		env := newEnv(t)
		require.NoError(t, env.Sign(authKey, regAttestor(),
			head.WithIssuer(authorityAddr.String()),
			head.WithSubject(subjectAddr.String())))
		_, err := client(WithAuthorities(), WithAttestors(authorityAddr)).VerifyEndorsement(ctx, env)
		require.ErrorIs(t, err, ErrNotEndorsed)
	})

	t.Run("rejects party details changed after attestation", func(t *testing.T) {
		env := newEnv(t)
		addAttestation(t, env, subjectAddr)
		env = tamper(t, env, "party doc", "other details")
		_, err := client(WithAttestors(testAttestor)).VerifyEndorsement(ctx, env)
		require.ErrorIs(t, err, ErrVerifyFailed)
		assert.Contains(t, err.Error(), "digest does not match")
	})

	t.Run("accepts a trusted attestor with no authorities configured", func(t *testing.T) {
		env := newEnv(t)
		addAttestation(t, env, subjectAddr)
		end, err := client(WithAuthorities(), WithAttestors(testAttestor)).VerifyEndorsement(ctx, env)
		require.NoError(t, err)
		assert.Equal(t, testAttestor, end.Attestor)
	})

	t.Run("ignores an attestor the client does not trust", func(t *testing.T) {
		env := newEnv(t)
		addAttestation(t, env, subjectAddr)
		_, err := client().VerifyEndorsement(ctx, env)
		require.ErrorIs(t, err, ErrNotEndorsed)
	})

	t.Run("prefers the authority", func(t *testing.T) {
		env := newEnv(t)
		addAttestation(t, env, subjectAddr)
		require.NoError(t, env.Sign(authKey, regAttestor(),
			head.WithIssuer(authorityAddr.String()),
			head.WithSubject(subjectAddr.String())))
		end, err := client(WithAttestors(testAttestor)).VerifyEndorsement(ctx, env)
		require.NoError(t, err)
		assert.Equal(t, authorityAddr, end.Authority)
		assert.Equal(t, testAttestor, end.Attestor)
	})

	t.Run("rejects an attestation over a year old", func(t *testing.T) {
		env := newEnv(t)
		countersignAt(t, env, testAttestorKey, time.Now().Add(-367*24*time.Hour), testAttestor, subjectAddr, "")
		_, err := client(WithAttestors(testAttestor)).VerifyEndorsement(ctx, env)
		require.ErrorIs(t, err, ErrSignatureExpired)
	})
}

func TestDirectAttestorList(t *testing.T) {
	ctx := context.Background()
	subjectAddr := Address("subject.example")
	newEnv := func(t *testing.T) *gobl.Envelope {
		msg := &note.Message{Content: "party doc"}
		msg.SetUUID(uuid.V7())
		env, err := gobl.Envelop(msg)
		require.NoError(t, err)
		env.Head.From = subjectAddr.URI()
		env.Head.To = testRequester.URI()
		return env
	}
	client := func(attestors ...Address) *Client {
		return NewClient(WithAuthorities(), WithAttestors(attestors...), WithFetcher(&mapFetcher{}))
	}

	t.Run("skips invalid and repeated entries", func(t *testing.T) {
		env := newEnv(t)
		signPair(t, env)
		addAttestation(t, env, subjectAddr)
		end, err := client("not an address", testAttestor, testAttestor).VerifyEndorsement(ctx, env)
		require.NoError(t, err)
		assert.Equal(t, testAttestor, end.Attestor)
	})

	t.Run("needs the subject's own signature", func(t *testing.T) {
		env := newEnv(t)
		addAttestation(t, env, subjectAddr)
		_, err := client(testAttestor).VerifyEndorsement(ctx, env)
		require.Error(t, err)
	})
}

func TestLatestIssued(t *testing.T) {
	at := func(sec int64) foundAttestation {
		return foundAttestation{p: &head.SigningPayload{IssuedAt: sec}}
	}
	got := latestIssued([]foundAttestation{at(100), at(300), at(200)})
	assert.Equal(t, time.Unix(300, 0).UTC(), got.UTC())
}
