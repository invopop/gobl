package net

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/invopop/gobl"
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/dsig"
	"github.com/invopop/gobl/head"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// authorityJWK publishes key as an authority does: valid for the given
// period, with a time stamp.
func authorityJWK(t *testing.T, key *dsig.PrivateKey, from, until time.Time, stamp string) []byte {
	t.Helper()
	pk := new(dsig.PublicKey)
	require.NoError(t, json.Unmarshal(jwkFromKey(t, key), pk))
	f, u := cal.TimestampOf(from), cal.TimestampOf(until)
	pk.ValidFrom, pk.ValidUntil, pk.Timestamp = &f, &u, stamp
	out, err := json.Marshal(pk)
	require.NoError(t, err)
	return out
}

func TestHeaderOnlyExchange(t *testing.T) {
	ctx := context.Background()
	subject := Address("supplier.example.com")
	authority := Address("lookup.example.org")
	attestor := Address("attest.example.net")
	subjectKey, authKey, attKey := dsig.NewES256Key(), dsig.NewES256Key(), dsig.NewES256Key()
	client := NewClient(WithFetcher(&mapFetcher{data: map[string][]byte{
		subject.KeyURL(subjectKey.ID()): jwkFromKey(t, subjectKey),
		authority.KeyURL(authKey.ID()):  jwkFromKey(t, authKey),
		attestor.KeyURL(attKey.ID()):    jwkFromKey(t, attKey),
	}}))

	// The subject keeps the document and sends the header.
	own := buildDelivery(t, subjectKey, subject, authority)
	own.Signatures = nil
	require.NoError(t, Countersign(own, attKey, attestor, subject))
	req := HeaderOnly(own)
	require.NoError(t, Sign(req, subjectKey, subject, authority))
	assert.Nil(t, req.Document)
	assert.NotNil(t, own.Document)
	assert.Len(t, own.Signatures, 1)

	t.Run("an inbox that needs the document rejects it", func(t *testing.T) {
		require.ErrorIs(t, client.VerifyDelivery(ctx, req, authority), ErrVerifyFailed)
	})

	t.Run("an authority checks and countersigns the header", func(t *testing.T) {
		require.NoError(t, client.VerifyHeaderDelivery(ctx, req, authority))
		vs, err := client.FindAttestations(ctx, req, attestor, subject)
		require.NoError(t, err)
		require.Len(t, vs, 1)
		assert.True(t, vs[0].Current)

		require.NoError(t, Countersign(req, authKey, authority, subject, head.WithAttestor(attestor.String())))
		// Signing again replaces the earlier countersignature.
		require.NoError(t, Countersign(req, authKey, authority, subject, head.WithAttestor(attestor.String())))
		assert.Len(t, req.Signatures, 3)

		require.NoError(t, AddCountersignatures(own, req))
		require.Len(t, own.Signatures, 2)
		for _, sig := range own.Signatures {
			p, err := head.SignedPayload(sig)
			require.NoError(t, err)
			assert.Equal(t, subject.String(), p.Sub)
			assert.Empty(t, p.Aud)
		}
	})

	t.Run("a document that does not match is still rejected", func(t *testing.T) {
		other := buildDelivery(t, subjectKey, subject, authority)
		bad := HeaderOnly(req)
		bad.Document = other.Document
		require.ErrorIs(t, client.VerifyHeaderDelivery(ctx, bad, authority), ErrVerifyFailed)
	})

	t.Run("a header without a digest is rejected", func(t *testing.T) {
		bad := HeaderOnly(req)
		h := *req.Head
		h.Digest = nil
		bad.Head = &h
		require.ErrorIs(t, client.VerifyHeaderDelivery(ctx, bad, authority), ErrVerifyFailed)
		require.ErrorIs(t, client.VerifyHeaderDelivery(ctx, nil, authority), ErrVerifyFailed)
	})

	t.Run("countersignatures for another envelope are refused", func(t *testing.T) {
		other := buildDelivery(t, subjectKey, subject, authority)
		require.ErrorIs(t, AddCountersignatures(other, req), ErrVerifyFailed)
		require.ErrorIs(t, AddCountersignatures(nil, req), ErrVerifyFailed)
	})

	t.Run("countersign rejects bad input", func(t *testing.T) {
		require.ErrorIs(t, Countersign(nil, authKey, authority, subject), ErrVerifyFailed)
		require.Error(t, Countersign(req, authKey, "", subject))
		require.Error(t, Countersign(req, authKey, authority, ""))
	})
}

func TestVerifyRecord(t *testing.T) {
	ctx := context.Background()
	subject := Address("supplier.example.com")
	authority := Address("lookup.example.org")
	attestor := Address("attest.example.net")
	authKey := dsig.NewES256Key()
	from := time.Now().Add(-time.Hour).Truncate(time.Second)
	until := from.Add(24 * time.Hour)

	client := func(jwk []byte) *Client {
		return NewClient(
			WithAuthorities(authority),
			WithFetcher(&mapFetcher{data: map[string][]byte{authority.KeyURL(authKey.ID()): jwk}}),
		)
	}
	good := client(authorityJWK(t, authKey, from, until, "dG9rZW4="))
	newEnv := func(t *testing.T, opts ...head.SignOption) *gobl.Envelope {
		env := buildDelivery(t, dsig.NewES256Key(), subject, authority)
		env.Signatures = nil
		require.NoError(t, Countersign(env, authKey, authority, subject, opts...))
		return env
	}
	att := head.WithAttestor(attestor.String())

	t.Run("returns the record", func(t *testing.T) {
		rec, err := good.VerifyRecord(ctx, newEnv(t, att))
		require.NoError(t, err)
		assert.Equal(t, authority, rec.Authority)
		assert.Equal(t, subject, rec.Subject)
		assert.Equal(t, attestor, rec.Attestor)
		assert.WithinDuration(t, time.Now(), rec.SignedAt, time.Minute)
		assert.True(t, from.Equal(rec.NotBefore))
		assert.True(t, until.Equal(rec.NotAfter))
		assert.Equal(t, "dG9rZW4=", rec.Timestamp)
		assert.Len(t, rec.Imprint, 64)
	})

	t.Run("counts after the key has ended", func(t *testing.T) {
		env := newEnv(t)
		env.Signatures = nil
		at := time.Now().Add(-48 * time.Hour)
		countersignAt(t, env, authKey, at, authority, subject, attestor)
		c := client(authorityJWK(t, authKey, at.Add(-time.Hour), at.Add(time.Hour), "dG9rZW4="))
		rec, err := c.VerifyRecord(ctx, env)
		require.NoError(t, err)
		assert.WithinDuration(t, at, rec.SignedAt, time.Second)
	})

	t.Run("rejects a signing time outside the key's period", func(t *testing.T) {
		c := client(authorityJWK(t, authKey, from.Add(-48*time.Hour), from.Add(-24*time.Hour), "dG9rZW4="))
		_, err := c.VerifyRecord(ctx, newEnv(t, att))
		require.ErrorIs(t, err, ErrVerifyFailed)
	})

	t.Run("rejects an authority key valid for more than a day", func(t *testing.T) {
		c := client(authorityJWK(t, authKey, from, from.Add(25*time.Hour), "dG9rZW4="))
		_, err := c.VerifyRecord(ctx, newEnv(t, att))
		require.ErrorIs(t, err, ErrVerifyFailed)
		assert.Contains(t, err.Error(), "a day or less")
	})

	t.Run("rejects an authority key without a period or time stamp", func(t *testing.T) {
		_, err := client(jwkFromKey(t, authKey)).VerifyRecord(ctx, newEnv(t, att))
		require.ErrorIs(t, err, ErrVerifyFailed)
		assert.Contains(t, err.Error(), "no validity period")
		_, err = client(authorityJWK(t, authKey, from, until, "")).VerifyRecord(ctx, newEnv(t, att))
		require.ErrorIs(t, err, ErrVerifyFailed)
		assert.Contains(t, err.Error(), "no time stamp")
	})

	t.Run("rejects a countersignature naming no attestor, or itself", func(t *testing.T) {
		_, err := good.VerifyRecord(ctx, newEnv(t))
		require.ErrorIs(t, err, ErrVerifyFailed)
		_, err = good.VerifyRecord(ctx, newEnv(t, head.WithAttestor(authority.String())))
		require.ErrorIs(t, err, ErrVerifyFailed)
	})

	t.Run("ignores other signatures", func(t *testing.T) {
		env := buildDelivery(t, dsig.NewES256Key(), subject, authority)
		env.Signatures = nil
		require.NoError(t, env.Sign(authKey, att,
			head.WithIssuer(authority.String()),
			head.WithSubject(subject.String()),
			head.WithAudience(subject.String())))
		_, err := good.VerifyRecord(ctx, env)
		require.ErrorIs(t, err, ErrNotEndorsed)

		env = buildDelivery(t, dsig.NewES256Key(), subject, authority)
		_, err = good.VerifyRecord(ctx, env)
		require.ErrorIs(t, err, ErrNotEndorsed)

		// An authority the client does not trust.
		env = newEnv(t, att)
		_, err = NewClient(WithAuthorities("other.example.org")).VerifyRecord(ctx, env)
		require.ErrorIs(t, err, ErrNotEndorsed)
	})

	t.Run("needs the document", func(t *testing.T) {
		_, err := good.VerifyRecord(ctx, HeaderOnly(newEnv(t, att)))
		require.ErrorIs(t, err, ErrVerifyFailed)
		_, err = good.VerifyRecord(ctx, nil)
		require.ErrorIs(t, err, ErrVerifyFailed)
	})

	t.Run("reports a key that cannot be fetched", func(t *testing.T) {
		c := NewClient(WithAuthorities(authority), WithFetcher(&mapFetcher{data: map[string][]byte{}}))
		_, err := c.VerifyRecord(ctx, newEnv(t, att))
		require.Error(t, err)
	})

	t.Run("rejects too many signatures", func(t *testing.T) {
		env := newEnv(t, att)
		for len(env.Signatures) <= maxEnvelopeSignatures {
			env.Signatures = append(env.Signatures, env.Signatures[0])
		}
		_, err := good.VerifyRecord(ctx, env)
		require.ErrorIs(t, err, ErrVerifyFailed)
	})
}

func TestKeyTimestampImprint(t *testing.T) {
	key := dsig.NewES256Key()
	pk := new(dsig.PublicKey)
	require.NoError(t, json.Unmarshal(jwkFromKey(t, key), pk))
	assert.Empty(t, KeyTimestampImprint(pk))
	assert.Empty(t, KeyTimestampImprint(nil))

	from := cal.TimestampOf(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC))
	pk.ValidFrom = &from
	a := KeyTimestampImprint(pk)
	assert.Len(t, a, 64)

	later := cal.TimestampOf(from.Time.Add(time.Hour))
	pk.ValidFrom = &later
	assert.NotEqual(t, a, KeyTimestampImprint(pk))
}

func TestHeaderOnlyCopiesHeader(t *testing.T) {
	subject := Address("supplier.example.com")
	authority := Address("lookup.example.org")
	other := Address("attest.example.net")
	key := dsig.NewES256Key()
	own := buildDelivery(t, key, subject, authority)

	req := HeaderOnly(own)
	require.NoError(t, Sign(req, key, subject, other))
	assert.Equal(t, other.URI(), req.Head.To)
	assert.Equal(t, authority.URI(), own.Head.To, "the original keeps its routing")
	assert.NotSame(t, own.Head, req.Head)

	t.Run("without a header", func(t *testing.T) {
		out := HeaderOnly(&gobl.Envelope{})
		assert.Nil(t, out.Head)
	})
}

func TestCountersignHasNoAudience(t *testing.T) {
	subject := Address("supplier.example.com")
	attestor := Address("attest.example.net")
	env := buildDelivery(t, dsig.NewES256Key(), subject, attestor)
	env.Signatures = nil

	require.NoError(t, Countersign(env, dsig.NewES256Key(), attestor, subject, head.WithAudience("other.example")))
	require.Len(t, env.Signatures, 1)
	p, err := head.SignedPayload(env.Signatures[0])
	require.NoError(t, err)
	assert.Empty(t, p.Aud)
	assert.Equal(t, subject.String(), p.Sub)
	assert.Equal(t, attestor.String(), p.Iss)
}

func TestFindAttestationsNeedsDigest(t *testing.T) {
	subject := Address("supplier.example.com")
	attestor := Address("attest.example.net")
	attKey := dsig.NewES256Key()
	client := NewClient(WithFetcher(&mapFetcher{data: map[string][]byte{
		attestor.KeyURL(attKey.ID()): jwkFromKey(t, attKey),
	}}))
	env := HeaderOnly(buildDelivery(t, dsig.NewES256Key(), subject, attestor))
	env.Signatures = nil
	env.Head.Digest = nil
	require.NoError(t, Countersign(env, attKey, attestor, subject))

	_, err := client.FindAttestations(context.Background(), env, attestor, subject)
	require.ErrorIs(t, err, ErrVerifyFailed)
	assert.ErrorContains(t, err, "no digest")
}

func TestAddCountersignaturesSkipsBadAddresses(t *testing.T) {
	subject := Address("supplier.example.com")
	authority := Address("lookup.example.org")
	dst := buildDelivery(t, dsig.NewES256Key(), subject, authority)
	src := HeaderOnly(dst)
	src.Signatures = nil
	key := dsig.NewES256Key()
	for _, opts := range [][]head.SignOption{
		{head.WithIssuer("not an address"), head.WithSubject(subject.String())},
		{head.WithIssuer(authority.String()), head.WithSubject("not an address")},
	} {
		sig, err := src.Head.Sign(key, opts...)
		require.NoError(t, err)
		src.Signatures = append(src.Signatures, sig)
	}
	before := len(dst.Signatures)
	require.NoError(t, AddCountersignatures(dst, src))
	assert.Len(t, dst.Signatures, before)
}

func TestKeyTimestampImprintWithoutValidity(t *testing.T) {
	assert.Empty(t, KeyTimestampImprint(nil))
	assert.Empty(t, KeyTimestampImprint(dsig.NewES256Key().Public()))
}

func TestVerifyRecordCandidates(t *testing.T) {
	ctx := context.Background()
	subject := Address("supplier.example.com")
	authority := Address("lookup.example.org")
	attestor := Address("attest.example.net")
	authKey := dsig.NewES256Key()
	from := time.Now().Add(-time.Hour)
	c := NewClient(WithAuthorities(authority), WithFetcher(&mapFetcher{data: map[string][]byte{
		authority.KeyURL(authKey.ID()): authorityJWK(t, authKey, from, from.Add(24*time.Hour), "dG9rZW4="),
	}}))
	att := head.WithAttestor(attestor.String())
	newEnv := func(t *testing.T) *gobl.Envelope {
		env := buildDelivery(t, dsig.NewES256Key(), subject, authority)
		env.Signatures = nil
		return env
	}

	t.Run("skips a signature without a valid subject", func(t *testing.T) {
		env := newEnv(t)
		require.NoError(t, env.Sign(authKey, att, head.WithIssuer(authority.String())))
		_, err := c.VerifyRecord(ctx, env)
		require.ErrorIs(t, err, ErrNotEndorsed)
	})

	t.Run("rejects a countersignature for another envelope", func(t *testing.T) {
		env := newEnv(t)
		other := newEnv(t)
		require.NoError(t, Countersign(other, authKey, authority, subject, att))
		env.Signatures = other.Signatures
		_, err := c.VerifyRecord(ctx, env)
		require.ErrorIs(t, err, ErrVerifyFailed)
	})

	t.Run("checks only the first few by one authority", func(t *testing.T) {
		env := newEnv(t)
		other := newEnv(t)
		for range maxIssuerCandidates {
			sig, err := other.Head.Sign(authKey, att,
				head.WithIssuer(authority.String()), head.WithSubject(subject.String()))
			require.NoError(t, err)
			env.Signatures = append(env.Signatures, sig)
		}
		sig, err := env.Head.Sign(authKey, att,
			head.WithIssuer(authority.String()), head.WithSubject(subject.String()))
		require.NoError(t, err)
		env.Signatures = append(env.Signatures, sig)
		_, err = c.VerifyRecord(ctx, env)
		require.ErrorIs(t, err, ErrVerifyFailed)
	})
}
