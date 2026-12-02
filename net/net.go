// Package net implements GOBL Net identity discovery, authentication,
// envelope delivery, and remote signature verification.
//
// EXPERIMENTAL: GOBL Net is under active development. Its API and wire
// protocol may change without notice and carry no stability guarantee yet.
//
// # Relationship to the specification
//
// The protocol itself is defined in README.md alongside this package, and
// that document is the normative one: it is implementation-neutral and names
// no Go API. This package is a reference implementation of it, in the same
// sense that the c14n package is a reference implementation of GOBL's
// canonical JSON — a library in another language can be written from the
// specification alone, and should be.
//
// What follows maps the specification onto this package. Section numbers
// refer to README.md. Where the two disagree the specification is right and
// this package has a bug.
//
//	§3  addresses            Address, ParseAddress
//	§4  keys                 Client.FetchKey, Client.FlushKeyCache
//	§4.1 authority keys      KeyTimestampImprint
//	§5  signatures           (gobl/head)
//	§5.1 party identities    Client.Who
//	§5.2 deliveries          Client.VerifyDelivery
//	§6  request tokens       NewToken, Client.VerifyToken,
//	                         Client.VerifyAuthorization, WithRequest
//	§7  sender policy        WithAuthorities, WithAttestors, WithSandbox
//	§7.2 sender status       Client.VerifyEndorsement, Endorsement,
//	                         Client.VerifySender
//	§7.1 registration        HeaderOnly, Client.VerifyHeaderDelivery,
//	                         Client.FindAttestations, Countersign,
//	                         AddCountersignatures
//	§7.3 other documents     Client.VerifyRecord, Record
//	§8.2 /who                Client.Who
//	§8.3 /inbox              Sign, Client.Send
//	§9  limits               HTTPFetcher, WithKeyCacheTTL
//	§11 failure handling     ErrUnavailable, ErrInboxRejected, and the
//	                         other sentinels below
//
// # Sender status and the Endorsement type
//
// The specification deliberately has no "endorsement" on the wire. It has
// countersignatures — a registration countersignature from an authority, an
// attestation countersignature from an attestor — and a sender status that a
// receiver concludes by evaluating them against its own trust lists
// (§7.2). Status is never transmitted: two receivers with different trust
// lists can read the same envelope and reach different conclusions, and both
// are correct.
//
// Endorsement is this package's representation of a verified status, which
// is why it is a return value and never something you construct or send:
//
//	end, err := client.VerifyEndorsement(ctx, env)
//	// end.Authority  the trusted authority that named the attestor, or
//	//                empty when a trusted attestor was accepted directly
//	// end.Attestor   the attestor that confirmed the subject's identity
//	// end.AttestedAt when the attestor signed
//
// A trusted authority is checked first. Attestors set with WithAttestors are
// accepted without one, for receivers with their own agreements; there are
// none by default.
//
// Client.VerifySender combines delivery verification, the /who lookup and
// this evaluation, and is usually what an inbox wants:
//
//	party, err := client.VerifySender(ctx, env)
//
// # Clients
//
// NewClient returns a client using HTTPFetcher, the default live authority
// list, and a five-minute public-key cache. Configure it with:
//
//	WithIdentity      address and key used to mint request tokens
//	WithAuthorities   replace the trusted registration authorities
//	WithSandbox       replace them with the sandbox authorities
//	WithAttestors     trust attestors directly, without an authority
//	WithKeyCacheTTL   change the key cache lifetime; zero disables it
//	WithFetcher       replace the HTTP transport
//
// A client without an identity can still verify and send; it cannot mint
// request tokens, so it cannot call /who.
//
// The default HTTPFetcher has a 10-second request timeout, a five-second dial
// timeout, and the 1 MiB response limit of §9. Its dialer refuses hosts
// resolving to non-public addresses, and it follows no redirects, as §9
// requires. A custom Fetcher takes that obligation on:
// implement equivalent protection, or confine it to tests and local services.
//
// Keys are cached by URL and only on success, with a maximum of 1,024
// entries. FlushKeyCache forces subsequent verification to fetch again, which
// is the incident-response lever §12 asks for.
//
// # Errors
//
// Classify these with errors.Is rather than by comparison; they are wrapped
// with context. The three classes of §11 map onto them as follows.
//
// Temporary — retry with backoff:
//
//	ErrUnavailable      retryable network, 429, or 5xx failure
//
// Definitive — do not retry without changing the request:
//
//	ErrAddressEmpty     address is empty
//	ErrAddressInvalid   address is not a valid FQDN
//	ErrFetchFailed      permanent fetch, content, or configuration failure
//	ErrTokenInvalid     request token is malformed or invalid
//	ErrTokenExpired     request token failed freshness checks
//	ErrVerifyFailed     envelope or signature verification failed
//	ErrNotEndorsed      no trusted authority or attestor countersignature
//	ErrSignatureExpired a countersignature is too old to count
//	ErrPartyMissing     identity envelope has no org.Party
//	ErrInboxRejected    inbox returned a definitive 4xx
//
// Absent — the peer answered, and the answer is that there is nothing:
//
//	ErrNoContent        endpoint returned 204
//	ErrPending          endpoint returned 202 where a body was expected
//
// ErrUnavailable is the one to be careful with. It means a check could not be
// performed, which §11 distinguishes from a check that failed: surfacing it as
// a rejection turns somebody else's outage into a refusal the caller cannot
// tell apart from a real one.
package net

import "regexp"

const (
	// Scheme is the URI scheme labelling a GOBL Net address in
	// multi-scheme contexts (org.Endpoint lists, the envelope
	// header's from/to routing fields), e.g. "gobl:acme.example.com".
	// Signed iss/aud/sub/attestor claims carry bare addresses instead.
	Scheme = "gobl"

	// WellKnownPath is the base path for GOBL Net well-known URLs.
	WellKnownPath = "/.well-known/gobl"
	// KeysPath is the base of the per-key endpoint; the full path for a
	// single key is KeysPath + "/" + kid.
	KeysPath = WellKnownPath + "/keys"
	// WhoPath is the well-known path serving the signed Party envelope.
	WhoPath = WellKnownPath + "/who"
	// InboxPath is the well-known path accepting envelope deliveries.
	InboxPath = WellKnownPath + "/inbox"
	// JWKSPath is the conventional bulk JWK Set endpoint for generic tooling.
	// GOBL Net verification uses the per-key endpoint instead.
	JWKSPath = "/.well-known/jwks.json"
)

// keyIDPattern matches the key IDs a key is fetched for (README.md §4).
// A kid is a path segment chosen by whoever made the signature.
var keyIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// KeyPath returns the well-known path serving a single public key by
// its key ID. Use this to construct lookup URLs.
func KeyPath(kid string) string {
	return KeysPath + "/" + kid
}
