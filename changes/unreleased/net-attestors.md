## Changed

- `head`/`net`: **breaking**: verifiers are now attestors, and the `verifier` claim is `att`: `head.WithVerifier` is `head.WithAttestor`, and `Endorsement.Verifier` is `Endorsement.Attestor`.
- `head`/`net`: **breaking**: countersignatures name the address they vouch for in `sub` (`head.WithSubject`) and have no `aud`. They count only for that address, and never confirm a delivery.
- `head`: **breaking**: signatures have no `exp`: `WithExpiration` and `SigningPayload.ExpiresAt` are removed. A registration counts for 30 days from its `iat` and an attestation for a year.
- `net`: **breaking**: `Client.VerifyEndorsement` replaces `Client.VerifyAuthority`. A registration must name an attestor whose attestation is valid; there is no registered-only status, and `ErrNotEndorsed` replaces `ErrUnknownAuthority` and `ErrNotVerified`.
- `net`: **breaking**: `Client.VerifySender(ctx, env)` takes a delivered envelope and requires a verified sender.
- `net`: **breaking**: a delivery's key must be valid both at its `iat` and on receipt. A countersignature's key must be valid at its `iat`.
- `net`: **breaking**: the default authorities are `authority.gobl.org` and `authority.sandbox.gobl.org`, replacing `lookup.gobl.org` and `lookup.sandbox.gobl.org`.
- `net`: `WithAttestors` sets attestors a client accepts directly, without an authority. There are none by default.
- `net`: `HeaderOnly`, `Client.VerifyHeaderDelivery`, `Countersign` and `AddCountersignatures` let an attestor or authority countersign an envelope without receiving its document.
- `net`: `Client.FindAttestations` reads an attestor's valid countersignatures, for authorities registering a subject.
- `net`: `Client.VerifyRecord` reads an authority's countersignature on any document as a `Record` of when its subject was registered.
- `dsig`: `PublicKey.Timestamp` holds a key's `timestamp` member, an RFC 3161 token.
- `net`: only the first four signatures by one issuer are checked against its keys, and `Client.FetchKey` rejects a malformed `kid` without fetching it.
- `net`: `WithKeyCacheTTL` keeps fetched keys for at most an hour.
- `net`: **breaking**: request tokens have no `exp`: `NewToken` takes no TTL, `TokenClaims.Exp` is removed, and a token is accepted for five minutes from its `iat`. A token with an `exp` is still accepted, and the claim ignored.

## Fixed

- `net`: `HTTPFetcher` dials the addresses it has checked, follows no redirects, and refuses every address range that is not globally reachable.
- `net`: an envelope whose document is missing or does not match its digest is rejected.
- `net`: an unreachable key is reported as `ErrUnavailable`, over an old or invalid signature.
- `net`: a delivery with no valid signature reports why the last candidate failed.
- `net`: deliveries signed as a key becomes valid are accepted from a sender whose clock is up to 30 seconds ahead.
