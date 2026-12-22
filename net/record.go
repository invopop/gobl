package net

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/invopop/gobl"
	"github.com/invopop/gobl/dsig"
	"github.com/invopop/gobl/head"
)

// maxAuthorityKeyPeriod is the longest validity period of a key an
// authority countersigns with (README.md §4.1).
const maxAuthorityKeyPeriod = 24 * time.Hour

// HeaderOnly returns a copy of env without its document, as a subject
// sends it to an authority to be countersigned (README.md §7.1, §7.3).
// The copy has its own header, so addressing or signing it leaves env
// as it was.
func HeaderOnly(env *gobl.Envelope) *gobl.Envelope {
	out := *env
	out.Document = nil
	if env.Head != nil {
		h := *env.Head
		out.Head = &h
	}
	out.Signatures = append([]*dsig.Signature(nil), env.Signatures...)
	return &out
}

// Countersign adds issuer's countersignature for subject to env, replacing
// any earlier one by issuer for the same subject. An authority names the
// attestor with head.WithAttestor. The envelope needs no document. A
// countersignature has no audience, so head.WithAudience is ignored.
func Countersign(env *gobl.Envelope, key *dsig.PrivateKey, issuer, subject Address, opts ...head.SignOption) error {
	if env == nil || env.Head == nil {
		return fmt.Errorf("%w: envelope has no header", ErrVerifyFailed)
	}
	issuer, err := ParseAddress(string(issuer))
	if err != nil {
		return err
	}
	subject, err = ParseAddress(string(subject))
	if err != nil {
		return err
	}
	opts = append(opts, head.WithIssuer(issuer.String()), head.WithSubject(subject.String()), head.WithAudience(""))
	sig, err := env.Head.Sign(key, opts...)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrVerifyFailed, err)
	}
	env.Signatures = append(withoutCountersignatures(env.Signatures, issuer, subject), sig)
	return nil
}

// AddCountersignatures copies the countersignatures on src to dst,
// replacing any dst has from the same issuer for the same subject. The
// two must have the same UUID and digest: src is typically an envelope
// without its document, returned by an attestor or authority. The
// signatures are not checked against keys.
func AddCountersignatures(dst, src *gobl.Envelope) error {
	if dst == nil || dst.Head == nil || src == nil || src.Head == nil {
		return fmt.Errorf("%w: envelope has no header", ErrVerifyFailed)
	}
	for _, sig := range src.Signatures {
		p, err := head.SignedPayload(sig)
		if err != nil || p.Sub == "" || p.Aud != "" {
			continue
		}
		if err := dst.Head.Verify(sig); err != nil {
			return fmt.Errorf("%w: countersignature is for another envelope", ErrVerifyFailed)
		}
		issuer, err := ParseAddress(p.Iss)
		if err != nil {
			continue
		}
		subject, err := ParseAddress(p.Sub)
		if err != nil {
			continue
		}
		dst.Signatures = append(withoutCountersignatures(dst.Signatures, issuer, subject), sig)
	}
	return nil
}

// withoutCountersignatures returns sigs without the countersignatures by
// issuer for subject.
func withoutCountersignatures(sigs []*dsig.Signature, issuer, subject Address) []*dsig.Signature {
	out := make([]*dsig.Signature, 0, len(sigs)+1)
	for _, sig := range sigs {
		if p, err := head.SignedPayload(sig); err == nil && p.Sub != "" {
			iss, _ := ParseAddress(p.Iss)
			sub, _ := ParseAddress(p.Sub)
			if iss == issuer && sub == subject {
				continue
			}
		}
		out = append(out, sig)
	}
	return out
}

// Record is an authority's countersignature on a document, as a holder
// reads it long after it was made (README.md §7.3): the subject was
// registered with the authority through the attestor, and held the
// document, at some time between NotBefore and NotAfter.
type Record struct {
	// Authority is the trusted authority that countersigned.
	Authority Address
	// Subject is the address it countersigned for.
	Subject Address
	// Attestor is the attestor the authority names. Its own signature is
	// not on the envelope.
	Attestor Address
	// SignedAt is the countersignature's iat.
	SignedAt time.Time
	// NotBefore and NotAfter are the validity period of the authority's
	// key, a day at most, which bounds SignedAt.
	NotBefore, NotAfter time.Time
	// Timestamp is the RFC 3161 time-stamp token published with the key,
	// in base64, and Imprint the SHA-256 it must cover, in hexadecimal.
	Timestamp string
	Imprint   string
}

// VerifyRecord returns the record a trusted authority's countersignature
// makes of env. The document must match its digest, and the
// countersignature must name a subject and a different attestor, have no
// audience, and carry an iat within the validity period of its key, which
// must be no longer than a day.
//
// It does not check the key's time-stamp token. The caller MUST: the token
// must come from a provider the caller accepts, cover Imprint, and be dated
// no later than NotBefore. Without that, somebody controlling the
// authority's address could have published the key later.
func (c *Client) VerifyRecord(ctx context.Context, env *gobl.Envelope) (*Record, error) {
	if env == nil || env.Head == nil || !env.Signed() {
		return nil, fmt.Errorf("%w: envelope is not signed", ErrVerifyFailed)
	}
	if len(env.Signatures) > maxEnvelopeSignatures {
		return nil, fmt.Errorf("%w: envelope carries %d signatures (max %d)",
			ErrVerifyFailed, len(env.Signatures), maxEnvelopeSignatures)
	}
	if err := checkDigest(env); err != nil {
		return nil, err
	}
	auths := canonical(c.authorities)
	budget := make(issuerBudget)
	var errs candidateErrs
	for _, sig := range env.Signatures {
		p, err := head.SignedPayload(sig)
		if err != nil || p.Aud != "" {
			continue
		}
		issuer, err := ParseAddress(p.Iss)
		if err != nil || !auths[issuer] {
			continue
		}
		subject, err := ParseAddress(p.Sub)
		if err != nil {
			continue
		}
		attestor, err := ParseAddress(p.Att)
		if err != nil || attestor == issuer {
			errs.add(fmt.Errorf("%w: signature by %q names no attestor other than itself", ErrVerifyFailed, issuer))
			continue
		}
		if !budget.spend(issuer) {
			continue
		}
		pub, err := c.FetchKey(ctx, issuer, sig.KeyID())
		if err != nil {
			errs.add(err)
			continue
		}
		if err := env.Head.Verify(sig, pub); err != nil {
			errs.add(err)
			continue
		}
		if err := checkIssued(p); err != nil {
			errs.add(err)
			continue
		}
		if err := checkAuthorityKey(pub); err != nil {
			errs.add(err)
			continue
		}
		return &Record{
			Authority: issuer,
			Subject:   subject,
			Attestor:  attestor,
			SignedAt:  issuedAt(p),
			NotBefore: pub.ValidFrom.Time.UTC(),
			NotAfter:  pub.ValidUntil.Time.UTC(),
			Timestamp: pub.Timestamp,
			Imprint:   KeyTimestampImprint(pub),
		}, nil
	}
	if errs.empty() {
		return nil, fmt.Errorf("%w: no countersignature by a trusted authority", ErrNotEndorsed)
	}
	return nil, errs.result()
}

// checkAuthorityKey fails unless pub has the bounded validity period and
// time stamp an authority's key must (README.md §4.1).
func checkAuthorityKey(pub *dsig.PublicKey) error {
	if pub.ValidFrom == nil || pub.ValidUntil == nil {
		return fmt.Errorf("%w: authority key %q has no validity period", ErrVerifyFailed, pub.ID())
	}
	period := pub.ValidUntil.Time.Sub(pub.ValidFrom.Time)
	if period <= 0 || period > maxAuthorityKeyPeriod {
		return fmt.Errorf("%w: authority key %q is not valid for a day or less", ErrVerifyFailed, pub.ID())
	}
	if pub.Timestamp == "" {
		return fmt.Errorf("%w: authority key %q has no time stamp", ErrVerifyFailed, pub.ID())
	}
	return nil
}

// KeyTimestampImprint returns the SHA-256, in hexadecimal, that the
// time-stamp token of an authority's key covers: the key's thumbprint, a
// space, and its valid_from (README.md §4.1). It is empty when the key has
// no valid_from.
func KeyTimestampImprint(pub *dsig.PublicKey) string {
	if pub == nil || pub.ValidFrom == nil {
		return ""
	}
	from, err := json.Marshal(pub.ValidFrom)
	if err != nil || len(from) < 2 {
		return ""
	}
	sum := sha256.Sum256([]byte(pub.Thumbprint() + " " + string(from[1:len(from)-1])))
	return hex.EncodeToString(sum[:])
}
