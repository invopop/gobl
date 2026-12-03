# GOBL Net

> **Experimental:** the API and wire protocol may change without notice.

**Status:** Draft

## Abstract

GOBL Net lets organizations find each other and exchange signed GOBL
documents, such as invoices, without a central operator. Each participant is
identified by a domain name, its *address*, and serves three resources over
HTTPS at that domain:

| Resource | Purpose |
|---|---|
| `/.well-known/gobl/keys/<kid>` | Publish a public key, so others can check the participant's signatures. |
| `/.well-known/gobl/who` | Publish the participant's identity: a signed `org.Party`. |
| `/.well-known/gobl/inbox` | Accept signed GOBL envelopes. |

Documents travel in GOBL envelopes signed by their sender. A receiver checks
the signature with the key published at the sender's domain, and because
HTTPS authenticates the domain, a valid signature proves the envelope came
from whoever controls that address. It proves nothing more: anyone can
register a domain.

Two further roles tell a receiver who is behind an address:

- An **attestor** checks that a participant's details belong to a real
  organization (on a live network, through a KYC/KYB process) and that this
  organization controls the address. It records the result by adding its own
  signature to the participant's identity.
- A **registration authority** decides which attestors to rely on, confirms
  at least every 30 days that the participant still controls its address,
  and adds its own signature naming the attestor.

A receiver that relies on the authority or the attestor treats the sender as
**verified** (§7).

A document that travels some other way, such as inside a PDF, can be
countersigned by an authority that need not see it, as a record that its
signer was registered at the time (§7.3).

This document defines the protocol, independent of any programming language.
The Go package alongside it is a reference implementation; its documentation
(`go doc github.com/invopop/gobl/net`) maps each section onto the code. The
reference server and CLI live in
[`github.com/invopop/gobl.dev`](https://github.com/invopop/gobl.dev/#gobl-net).

## 1. Conventions

The terms MUST, MUST NOT, SHOULD, SHOULD NOT, and MAY are interpreted as
described in BCP 14 (RFC 2119 and RFC 8174).

## 2. Terminology

| Term | Meaning |
|---|---|
| **Address** | A domain name identifying a participant, such as `supplier.example.com` (§3). |
| **Participant** | Anyone with an address. One participant may play different roles in different exchanges. |
| **Envelope** | A GOBL envelope: a document, a header, and signatures. The header's `from` and `to` fields hold the sending and receiving addresses. |
| **Signature** | A signature over an envelope's document. It also signs a few fields (§5) saying who made it, who it is for, and when. |
| **Issuer** | The participant that made a signature. |
| **Audience** | The participant a signature is addressed to, when it confirms an envelope's `from` and `to`. |
| **Sender**, **Receiver** | An envelope's `from` and `to`. They count only when a signature by the sender, with the receiver as its audience, confirms them (§5). |
| **Party envelope** | An envelope whose document is an `org.Party`: a participant's name, tax identities, and other details. |
| **Subject** | The participant a party envelope describes: its `from` address. |
| **Requester** | A participant asking another for its party envelope at `/who` (§6). |
| **Countersignature** | A signature added to a subject's envelope by another participant, saying something about the subject, which it names (§5). There are two kinds, below. |
| **Attestor** | A participant that confirms who a subject is: that the party details describe a real organization or person (on a live network, by a KYC/KYB process) that controls the subject's address. It says so with an **attestation countersignature**. |
| **Authority** | A registration authority: a participant that registers subjects an attestor has confirmed. It decides which attestors it will name, and re-confirms control of the address at least every 30 days. It says so with a **registration countersignature** naming the attestor. It does not confirm identity itself, and MUST be a different participant from the attestor it names. |
| **Trust list** | The authorities a receiver relies on, and optionally attestors it relies on directly (§7). |
| **Verified** | The receiver can link the subject to an attestor it relies on, through an authority on its trust list or directly (§7.2). |
| **Unverified** | Anything else. The receiver knows the subject controls its address and key, but the party details are only the subject's own claim. |

Verified and unverified are conclusions a receiver reaches, not values carried
in an envelope. Receivers with different trust lists can reach different
conclusions about the same envelope, and both are correct.

## 3. Addresses

An address is a fully qualified domain name, without a scheme, port, path,
query, or fragment. It is canonicalized by:

1. trimming surrounding whitespace and one trailing dot;
2. converting internationalized names to lowercase ASCII A-labels using the
   IDNA2008 lookup profile;
3. validating DNS label syntax; and
4. requiring at least two labels.

An empty address and one that fails any of these steps are both invalid, and
an implementation SHOULD distinguish them so a caller can tell a missing value
from a malformed one. Protocol fields and comparisons MUST use the canonical
form.

For the address `supplier.example.com`:

```text
supplier.example.com
gobl:supplier.example.com
https://supplier.example.com/.well-known/gobl/keys/<kid>
https://supplier.example.com/.well-known/gobl/who
https://supplier.example.com/.well-known/gobl/inbox
https://supplier.example.com/.well-known/jwks.json
```

The bare form is used inside signatures (§5). The `gobl:` form is used in an
envelope's `from` and `to` fields and in optional `org.Party` endpoints.
Production endpoints MUST use HTTPS.

## 4. Keys

A participant publishes the public keys it signs with at its address. Each key
MUST be available as a single RFC 7517 JSON Web Key at
`/.well-known/gobl/keys/<kid>`, where `kid` is the key's ID; unknown or
removed IDs return `404`. A key ID is 1 to 64 characters from `A-Z`, `a-z`,
`0-9`, `-` and `_`. It becomes part of a URL chosen by whoever made the
signature, so a signature naming any other key ID MUST be rejected without
fetching anything. Signatures name their key by ID and do not carry a `jku`
header. The optional `/.well-known/jwks.json` lists all keys for generic
tooling, but is not used by this protocol.

A published key may include `valid_from` and `valid_until`: the period in
which the key can be trusted. A missing bound is not checked. A signature
MUST be rejected unless its signing time (§5) is within the period.

The signing time is the signer's own claim, so it counts only as far as
whoever checks it has reason to believe it:

- A delivery or `/who` response is checked when it is received, and the
  receiver knows that time itself. Both the signing time and the time of
  receipt MUST be within the key's period.
- A countersignature is checked later, perhaps much later, and its key need
  not still be valid. Its signing time is the word of an attestor or
  authority the checker has chosen to rely on (§7), and an authority's keys
  bound it further (§4.1).
- Any other signature's time is only its signer's word (§5.3).

A participant whose key is compromised first secures its systems, then sets
the key's `valid_until` to the last time the key can be trusted, and signs
with a new key. A period MUST NOT be widened once published. Removing a key
leaves its signatures impossible to check, so a key SHOULD stay published
after its `valid_until`.

How often a participant changes key is its own choice, and a change involves
nobody else: it publishes the new key and signs with it. An operator of
several addresses MAY publish one key at all of them.

### 4.1 Authority keys

An authority's countersignatures are relied on long after they are made
(§7.3), so its keys are held to more:

- Each key MUST have a `valid_from` and a `valid_until` no more than 24
  hours apart, and MUST be published before its `valid_from`.
- The authority MUST destroy the private key at `valid_until`, and MUST keep
  the public key published.
- An authority whose key is compromised sets its `valid_until` to its
  `valid_from`, so that nothing it signed counts: somebody holding the key
  can choose any signing time in the period.

A countersignature by an authority was therefore made within its key's
period, a day at most, whatever its signing time says. A compromise cannot
produce one for an earlier period, whose private key no longer exists.

Somebody who takes over an authority's address could publish a new key with
a period in the past. One more member of each authority key, served with it
at `/.well-known/gobl/keys/<kid>`, lets a holder tell:

| Member | Meaning |
|---|---|
| `timestamp` | An RFC 3161 time-stamp token, in base64, from a provider of the authority's choosing. Its time MUST NOT be later than the key's `valid_from`. |

The token's message imprint is the SHA-256 of this text: the key's RFC 7638
thumbprint in hexadecimal, a space, and its `valid_from` as written in the
key.

A holder checking a countersignature long after it was made (§7.3) checks
the token on the key that made it. Which providers it accepts is its own
decision, like its trust list. A receiver deciding a sender's present status
(§7.2) does not need the token.

## 5. Envelope signatures

A signature is a JSON Web Signature (RFC 7515) covering the envelope's
document UUID and digest, plus these fields, called claims:

| Claim | Name used in this document | Meaning |
|---|---|---|
| `iss` | issuer | The signer's address. |
| `aud` | audience | The address the signature is addressed to. Required on the signature confirming `from` and `to`. A countersignature has none. |
| `sub` | subject | The address the signature vouches for. Required on countersignatures, and what marks a signature as one. No other signature has it. |
| `iat` | signing time | An RFC 7519 NumericDate. Required, and MUST NOT be later than the present, allowing the clock skew of §6. |
| `att` | attestor | The attestor's address. Required on an authority's countersignatures. |

A signature has no expiry. How long one counts depends on what it is used
for, and is measured from its signing time (§7.2).

A signature covers the document only through its digest, so a participant
MUST reject an envelope with no document, or whose document does not match
its digest, before relying on any of its signatures. An authority asked to
countersign needs only the header (§7.1, §8.3).

Every GOBL Net envelope MUST carry `from` and `to` header fields holding
`gobl:` addresses, and a valid signature whose issuer is `from`, whose
audience is `to`, and which has no `sub`: the signature that **confirms**
the envelope. The fields
themselves are not signed, so that signature is what makes them evidence. A
participant MUST reject an envelope missing either field, using another
scheme in either, or with no confirming signature.

A participant passing an envelope on sets `from` to its own address and `to`
to the next recipient, and adds its own confirming signature: nothing is
forwarded on another's behalf. Once an envelope is accepted, its confirming
signature has served its purpose. A holder MAY remove it, and SHOULD before
passing the envelope on, so signatures do not build up towards the limit in
§9. Countersignatures (§7) are the only signatures that matter beyond the
exchange that carries them.

Signature order has no meaning. Implementations MUST search all signatures
and MUST NOT assign roles by position.

### 5.1 Party identities

The subject's address is not part of the party document: it is the envelope's
`from`, confirmed as above. A party can therefore be attested before it has an
address, and one party can serve several addresses, each with its own copy of
the envelope. The party MAY list `gobl:` endpoints, but they are only hints
for display and MUST NOT be used to determine the subject. Nor does the first
signature determine it: anyone holding an envelope can add or reorder
signatures, so the subject MUST NOT be taken from signature order.

The confirming signature shows only that the subject adopted the party details
as its own. Whether anybody vouches for them is §7.

A `/who` response is made for each requester: its `from` MUST be the address
queried and its `to` the requester (the issuer of the request token, §6),
confirmed by the subject's signature. The requester MUST reject a response
from or to anybody else. A server does not keep these per-requester
signatures in the envelope it stores.

### 5.2 Deliveries

A receiver MUST reject a delivered envelope whose `to` is not its own address,
or whose confirming signature was not made with a key valid at the time of
receipt (§4). The sender is the `from` address; signatures by anybody else say
nothing about who sent it.

A delivery's signing time has no maximum age. The receiver goes by the time
of receipt (§4): a key that has ended is refused whatever the signing time
says, and a copy of an earlier delivery is recognised by its UUID (§8.3). A
limit would only force senders to sign again when retrying (§11).

### 5.3 Signatures outside a delivery

A signature with no audience and no `sub` is its issuer's own statement that
it stands behind the document, whoever holds it. It is checked against the
issuer's key like any other, and its signing time must be within the key's
period (§4), but that time is only the issuer's word: somebody holding a
stolen key can choose it. It confirms no delivery and vouches for nobody. A
holder wanting more than the issuer's word looks for an authority's
countersignature (§7.3).

An envelope with no confirming signature is not a GOBL Net envelope, and an
inbox MUST reject it (§8.3).

## 6. Request authentication

Requests to `/who` MUST carry a request token, so the server knows who to
make the response for (§5.1). The token is a compact JSON Web Token
(RFC 7519) signed with ES256, sent as `Authorization: Bearer <token>`
(RFC 6750). Deliveries need no token, because the envelope's own signature
identifies the sender and delivering an envelope twice changes nothing
(§8.3). Key requests need no authentication.

| Claim | Requirement |
|---|---|
| `iss` | The requester's address. |
| `aud` | The address queried. |
| `iat` | Required issue time. |
| `jti` | Optional identifier, unique to the token. |
| `htm` | Optional HTTP method of the request, as in RFC 9449. |
| `htu` | Optional URL of the request, without query and fragment, as in RFC 9449. |

A token has no `exp`: the requester says when it signed, and the server
decides how long that counts. A server checks the token against the
requester's published key: the signature, the audience, the key's validity
bounds, and the age of its `iat`. The limits are normative, because peers
using other values would reject each other's tokens:

| Parameter | Value |
|---|---|
| Maximum age | 5 minutes |
| Permitted clock skew | 30 seconds |

A server MUST reject a token whose `iat` is later than now by more than the
clock skew, or earlier than now by more than the maximum age and the clock
skew together. A requester SHOULD mint a token for each request.

A token is a bearer credential: whoever sees one can present it again to the
same `aud` until it is too old. The response is signed for the requester, so
a replay gains little, but a server MAY refuse one. A requester SHOULD give
each token a `jti` no other of its tokens has. A server that refuses replays
remembers each `jti`, by `iss`, until the token is too old to be accepted,
and rejects another token with the same one.

A requester MAY bind a token to one request with `htm` and `htu`, given
together, so that whoever receives it cannot use it for any other. A server
MUST reject a token with only one of them, or whose `htm` is not the
request's method or whose `htu` is not the URL the requester used, after
syntax-based and scheme-based normalization (RFC 3986 §6.2.2, §6.2.3). A
server behind a proxy compares the URL the requester used, not the one it
receives. An `htu` MUST be an absolute URL without user information. A token
without them is accepted at any URL its `aud` serves.

If the requester's key cannot be fetched because of a temporary failure, the
token cannot be checked, which is not the same as being invalid: the server
SHOULD answer `503`, not `401`, so the caller retries.

## 7. Attestation and registration

Signatures prove control of an address. Attestors and authorities establish
who is behind it, by countersigning the subject's party envelope.

**Attestors.** An attestor confirms that the party details describe a real
organization, and that this organization controls the subject's address. On a
live network that means a KYC/KYB process: the organization exists in a
company registry, the identifiers and legal name in the party match the
registry, and whoever presented them may act for the organization. This is
the only part of the protocol whose evidence comes from outside the network.
An attestor SHOULD publish what it checks, because its address is all a
receiver learns about how thorough the check was (§12).

An attestation countersignature MUST have the subject's address as its
`sub`, and a signing time. It counts for a year (366 days) from then. The
`sub` stops an attestation being reused with a copy of the envelope at
another address. The year limits how long it outlives the subject's control
of its address (§12).

A countersignature says one thing and a confirming signature another, and
neither stands in for the other. A signature with a `sub` never confirms an
envelope's `from` and `to` (§5), and one without never vouches for anybody:
an attestor's confirming signature on an envelope it delivers to a subject
says nothing about that subject. A countersignature MUST NOT have an
audience: a signature with both a `sub` and an audience counts as neither.

What an attestor asks of a subject to attest it again is its own decision.
Typically it signs again without new checks, until its own rules call for
the organization's records to be reviewed.

**Authorities.** An authority registers only attested subjects, and decides
which attestors are worth relying on, so that receivers need not. Its
countersignature MUST have:

- the subject's address as its `sub`, once the authority has confirmed the
  subject controls it (§7.1, step 5);
- a signing time; and
- an `att` naming a different participant from the authority, whose
  attestation of the subject the authority has checked and is less than a
  year old.

On the subject's party envelope this is its **registration**, and counts for
30 days from its signing time. On any other envelope it is a record of that
time (§7.3).

The 30 days limit how long a registration outlives the subject's control of
its address. Like TLS certificates issued through ACME (RFC 8555, the
protocol behind Let's Encrypt), registrations are meant to be renewed
automatically: a subject SHOULD renew at a time it picks at random between
20 and 25 days after the signing time, so that renewals do not arrive
together. An authority under load answers `429` or `503`, and the subject
retries (§11).

**Revocation.** An authority withdraws a registration by refusing to renew
it (§7.1, step 5), and it stops counting within 30 days. An attestor
withdraws an attestation the same way, by refusing to attest the subject
again, within a year.

An authority or attestor whose key is compromised ends it (§4, §4.1). That
withdraws the countersignatures the key no longer covers, for every subject,
and is not a way to withdraw one. Nobody is told. Each subject replaces what
it lost at its next renewal: the authority signs with its current key, and
answers `403` when the attestation no longer counts, at which the subject
asks its attestor again (§7.1, step 2). Until then the subject is
unverified.

A subject whose own key is compromised has nothing to sign again: it ends
the key (§4) and signs with another.

A subject using one party at several addresses keeps a copy of the envelope
at each, each with its own countersignatures.

**Sandbox networks** exist to exercise the exchange, not to establish
anything about anybody, so a sandbox attestor may check as little as control
of the email address in the party. A live authority MUST NOT name such an
attestor. The authority is the safeguard here: a receiver relying on it takes
its word on which attestors are worth naming, since a countersignature does
not say how thorough a check was (§12).

**Trust lists.** Each receiver keeps a trust list of the authorities it
relies on. The default live authority is `authority.gobl.org`, and the default
sandbox authority is `authority.sandbox.gobl.org`. Live and sandbox lists MUST
NOT be combined: their registrations look the same, so a receiver trusting
both could not tell a test identity from a real one.

A receiver MAY also rely on attestors directly, without an authority, where it
has its own agreement with one, say. That list is empty by default. An
authority remains the first choice: it is what other receivers rely on.

Sender status is a policy for sending, not a requirement for receiving. A
receive-only address may publish only an inbox and keys, and may answer
`/who` with `204`.

### 7.1 The attestation exchange

The subject holds its own party envelope throughout and presents it to the
attestor, then to the authority. Nobody delivers it on the subject's behalf.

1. The subject prepares its party envelope.
2. It asks an attestor of its choosing to attest it for an address, by
   opening a session with the attestor and then delivering the envelope to
   the attestor's inbox, from its own address to the attestor's. How a
   session is opened and what is checked in it are the attestor's own: this
   is where the KYC/KYB process happens. The attestor's checks MUST establish
   that the party describes the organization presenting it, and that this
   organization controls the address. The delivery proves control (§5.2)
   but not who holds the address, so the attestor MUST accept it only for an
   address named in a session it has already authenticated. The checks may
   start before the subject has an address; the countersignature cannot. The
   attestor answers the delivery as §8.3 describes, with `403` when it has
   no session open for the address. A `202` means the envelope was received,
   not that the subject is attested.
3. On success the attestor countersigns that exact envelope, unchanged in
   UUID and digest, as issuer, with the subject's address as `sub` and
   a signing time. It removes any
   earlier attestation countersignature of its own. It does not set an
   `att`: that is the authority's to write.
4. The attestor delivers the envelope to the subject's inbox, from its own
   address to the subject's, and retries on temporary failures (§11). Like
   any delivery it carries the attestor's confirming signature (§5),
   separate from the countersignature. The subject removes the confirming
   signature and keeps the countersignature. An attestor MAY offer the
   envelope by other routes as well. One that refuses sends no envelope: it
   tells the subject through the session of step 2, whenever its checks end.
   A countersignature is a statement already made: an attestor MUST NOT treat
   an undeliverable result as a failed attestation, and MUST NOT sign again
   on a retry, which would make the attestation look newer than it is. A subject that
   never received one asks again, at step 2.
5. The subject delivers the envelope to the authority's inbox, from its own
   address to the authority's, which shows it controls the address. It need
   send only the header and signatures, without the document (§8.3): every
   check the authority makes is on these. A subject MAY include the
   document, for example to be listed in a directory the authority offers,
   which is outside this specification. The authority decides when it receives the request, and answers
   as §8.3 describes:
   - Where the envelope carries an attestation countersignature for the
     subject from an attestor the authority accepts, valid and less than a
     year old (§7.2), the authority notes the address, the attestor, and the
     attestation's signing time. The first time it sees an attestation, the
     attestor's key MUST also be valid at that moment (§4).
   - It MUST answer `403` unless it has such a note for the address, less
     than a year old, and has not withdrawn it.
   - A `202` means the subject is registered. The authority countersigns,
     naming the attestor, removes any earlier countersignatures of its own,
     and delivers the result, without the document, to the subject's
     inbox, with its own confirming signature and retries as in step 4.

   The subject adds the countersignature to its envelope and publishes it
   at `/who`. A subject that does not receive it repeats this step.

Steps 3 and 5 may be far apart. Another address needs its own attestation,
though an attestor that has already checked the organization need only confirm
it controls the new address. A subject whose receivers rely on its attestor
directly may stop after step 4 and publish the envelope at `/who`.

**Renewal** repeats step 5 before the registration is 30 days old, with the
attestation countersignature still on the envelope. The new registration
replaces the old one: an envelope carries one countersignature per
authority, so renewals do not build up towards the limits in §9.

For each address it registers, the authority keeps the attestor and the
attestation's signing time, and nothing else about the subject. It also
keeps what it refuses: the addresses it has withdrawn and the attestors it
no longer names. An authority MAY limit how old an attestation it will
accept, using its signing time.

A subject asks its attestor for a new attestation (step 2) before the
current one is a year old, and registers again with it.

An attestor needs no relationship with any authority: whether and where the
subject registers is the subject's choice, and whether to accept the attestor
is the authority's. The subject cannot alter a countersigned envelope, since
countersignatures cover its digest; it can only withhold it, which is its
right.

### 7.2 Determining sender status

A receiver decides a subject's status from the countersignatures on its party
envelope and its own trust lists. The procedure is normative: receivers with
the same trust lists MUST reach the same status for the same envelope.

A countersignature is **valid** when it verifies against its issuer's
published key, its signing time is within that key's period (§4) and no
later than the present (allowing the clock skew of §6), its `sub` is the
subject, and it has no audience. The party envelope itself MUST be confirmed
by the subject (§5).

A countersignature with an `att` is a registration. It never counts as an
attestation, even when its issuer is also trusted as an attestor.

1. **Through an authority.** Consider each countersignature issued by an
   authority on the trust list. It counts if it is valid, its signing time
   is no more than 30 days ago, and its `att` names a different participant
   whose valid countersignature, no more than a year (366 days) old, is on
   the same envelope. The first that counts makes the subject **verified**.
   One whose attestor is missing, malformed, the authority itself, or not
   valid does not count.
2. **Directly.** Failing that, a valid countersignature by an attestor on the
   receiver's own trust list, no more than a year old, makes the subject
   **verified**.
3. Otherwise the subject is **unverified**. Countersignatures from unknown
   authorities or attestors, or for other addresses, are not evidence.

A key that cannot be fetched is not a rejection. A receiver MUST NOT report
unverified because of a temporary failure while a countersignature remains
unchecked, and SHOULD handle it as §11 describes.

A receiver MAY also require the attestor's countersignature to be no older
than a limit of its own, by its signing time, and treat the subject as
unverified otherwise.

A status applies to the address, and so to whoever controls it (§12). Any
key the subject publishes as valid confirms a delivery from it.

### 7.3 Countersigning other documents

An authority countersigns any envelope a registered subject sends it, not
only a party envelope. The exchange and the rule are those of §7.1, step 5:
the subject delivers the header and signatures to the authority's inbox, the
authority answers `403` unless it has a note for the address, and otherwise
delivers them back with its countersignature. Sent a header alone, the
authority cannot tell what the document is.

The countersignature says that at its signing time the subject, registered
with the authority through the attestor it names, presented this document.
With it a document can travel by any means and be checked by whoever holds
it:

1. The document matches the digest in the header.
2. The countersignature's issuer is an authority on the holder's trust list.
   It has a `sub`, an `att` naming a different participant, and no audience.
3. It verifies against the authority's key, and its signing time is within
   that key's period.
4. The key carries a time stamp the holder accepts (§4.1).

The subject was then verified (§2), and had this document, at some time in
that key's period: the signing time, to within a day. Nothing that happens
later undoes this, short of the authority's key being compromised (§4.1).

The holder takes the authority's word for the attestor, whose own signature
is not on this envelope. It learns the subject's address and not its
details: where those are wanted, the subject's party envelope travels with
the document.

## 8. Endpoints

### 8.1 `GET /.well-known/gobl/keys/<kid>`

Public. Returns one JSON Web Key as `application/json`.

| Status | Meaning |
|---|---|
| `200` | Key returned. |
| `404` | Key is unknown or removed. |
| `429`, `5xx` | Temporary failure. |

### 8.2 `GET /.well-known/gobl/who`

Requires a request token (§6). Returns the participant's party envelope, made
for the requester (§5.1), or one of these empty responses:

| Status | Meaning |
|---|---|
| `200` | Party envelope returned. |
| `202` | Not disclosed to this requester for now. It may ask again later. |
| `204` | The participant does not publish identity details. |
| `401` | Request token missing or invalid. |
| `404` | Address does not participate. |
| `503` | A required key could not be fetched. |

A requester MUST check a `200` response as §5.1 describes before using it.
Responses SHOULD use `Cache-Control: private`. A requester may cache a
checked identity, and the status it reached (§7.2), for at most 24 hours, so
the cache does not outlive the countersignatures behind it or a revocation.

### 8.3 `POST /.well-known/gobl/inbox`

Accepts a signed GOBL envelope; no request token. The envelope MUST be
addressed to the inbox's address and confirmed as §5.2 describes. The
receiver may then apply its sender status policy (§7.2).

| Status | Meaning |
|---|---|
| `202` | Envelope accepted and durably recorded. |
| `400` | Body is unreadable or invalid JSON. |
| `401` | The envelope's confirming signature failed. |
| `403` | Sender policy rejected the envelope. |
| `422` | Envelope failed structural validation. |
| `500` | Persistence failed. |
| `503` | A required key could not be fetched. |

An envelope without a document is accepted in two cases only, and answered
with `422` otherwise:

- by an authority, which countersigns the header (§7.1, §7.3); and
- by a participant that already holds the document with that UUID and
  digest, which adds the envelope's countersignatures to its own copy.

Acceptance MUST be idempotent on the envelope UUID and digest: the same
envelope delivered twice is acknowledged twice and stored once, which makes
retries safe (§11). Only `202` means the envelope was accepted; any other
`2xx` MUST NOT be read as success.

## 9. Limits

These protect a participant from a hostile or broken peer. Raising them
weakens the implementation, not the protocol.

| Limit | Value |
|---|---|
| Response body accepted from a peer | 1 MiB |
| Signatures per envelope | 32 |
| Signatures checked against keys, per issuer per envelope | 4 |

An envelope with more signatures than the limit MUST be rejected rather than
partly checked. Signatures by one issuer beyond the second limit are ignored,
so an envelope cannot make a receiver fetch more than a few keys from one
address. A countersignature too old to count (§7.2) is skipped before any key is
fetched, and does not count towards that limit. Each countersignature adds to an envelope, so a participant about to
countersign SHOULD refuse, and say so, if its signature would reach the
limit.

Fetching a key or an identity means requesting an address a peer chose, which
could be used to reach internal services. An implementation MUST refuse to
fetch from hosts resolving to an address that is not globally reachable
(loopback, private, link-local, multicast, unspecified, or listed as not
globally reachable in the IANA special-purpose address registries), or to a
translation range such as NAT64 that can reach one, unless an operator has deliberately configured
otherwise for testing or a local service.

Redirects MUST NOT be followed. A redirect could move a key fetch, a request
token, or a delivery to plain HTTP or to another host, so it is a definitive
failure (§11), and endpoints MUST answer at the URLs of §3 directly.

Fetched keys MAY be cached, by URL and only on success, for at most an hour:
ending a key is how its owner reports a compromise (§4). A cache SHOULD
be bounded in entries (§12).

## 10. Typical delivery flow

1. The sender obtains the receiver's address out of band.
2. The sender may call the receiver's `/who` for its invoicing details.
3. The sender sets `from` and `to` to its own and the receiver's addresses,
   and signs the envelope as issuer with the receiver as audience.
4. The sender posts it to the receiver's inbox.
5. The receiver checks the confirming signature; the sender is the `from`
   address (§5.2).
6. The receiver may fetch the sender's `/who` and decide its status (§7.2).
7. A `202` confirms durable receipt.

A reply is a new delivery, subject to the same rules.

## 11. Failure handling

Every failure falls into one of three classes, and an implementation MUST be
able to tell them apart:

| Class | Examples | Caller behaviour |
|---|---|---|
| **Temporary** | `429`, `5xx`, connection and timeout failures | Retry with backoff. |
| **Definitive** | a `3xx` redirect, a `4xx` other than `429`, a signature that fails to verify | Do not retry without changing the request. |
| **Absent** | `204` from `/who`, `404` for an unknown key or address | Not a failure: the peer answered that there is nothing. |

A check that could not be performed is never reported as one that failed. An
unreachable key endpoint means a signature is unknown, not invalid: a server
answers `503` rather than `401` (§6), and a receiver does not downgrade a
sender's status (§7.2). Otherwise somebody else's outage becomes a rejection
the caller cannot tell from a refusal.

Delivery retries are safe because inbox acceptance is idempotent (§8.3), and
a caller that does not retry can lose a document to a temporary failure.

## 12. Security considerations

- **Web PKI:** whoever controls an address and its TLS certificate controls
  its published keys. An implementation MUST authenticate the HTTPS response
  when fetching a key. Applications must compare the senders they see with
  the ones they expect, or apply a sender status policy (§7.2).
- **Compromised keys:** a key's owner reports a compromise by setting its
  `valid_until` (§4). A cached key may still be accepted after that, until
  the cache entry expires. Key caches SHOULD be short-lived, and an
  implementation SHOULD offer a way to flush them during an incident.
- **Age and revocation:** a registration counts for 30 days and an
  attestation for a year, and withdrawing one means not renewing it (§7).
  Ending a key is faster, reaching receivers within 25 hours at the limits
  of §8.2 and §9, but withdraws everything it no longer covers. Subjects are
  not told, and may be unverified until their next renewal, some 25 days at
  most.
- **Signing times:** a signing time is its signer's claim. Receivers go by
  their own clock for deliveries (§4). For an authority's countersignature
  the bound is the key's period, which rests on the authority destroying
  each private key when its period ends (§4.1): one that kept them, or
  somebody who took one earlier, could sign for a past period. The time
  stamp on a key shows only that the key was not made later.
- **What an authority learns:** it need not be given a document, but it
  learns which addresses ask for countersignatures, how often, and each
  document's UUID and digest (§7.3).
- **Attestation is not graded:** a subject is verified or not, and any
  attestor a trusted authority names counts. A receiver wanting to
  distinguish attestors must read the `att` and decide which it accepts.
  An authority that names a weak attestor weakens every subject it registers
  with it.
- **Attestor scope:** an attestation describes the subject at its address
  when it was signed. It says nothing about documents the subject sends
  later. It counts for a year, and authorities and
  receivers may each apply a shorter limit (§7).
- **Document content:** this protocol establishes who sent an envelope and
  who that sender is, not that the parties named inside the document are who
  they claim. A verified sender can still issue an invoice naming another
  organization as its supplier, so receivers must reconcile the document's
  parties, such as tax identities and legal names, with the sender's verified
  party before acting on it.
- **Address ownership:** the address is the identity, so whoever controls a
  domain and its DNS is the participant. Somebody who takes over a verified
  address, by hijacking its DNS or acquiring a lapsed domain, can publish a
  key, serve the previous holder's party envelope, and send as that verified
  party. Renewal does not stop this, since it only confirms control of the
  address: it lasts until the attestation is a year old, or until the authority
  learns of it and refuses to renew the registration (§7).
  Participants MUST keep control of their domains, and SHOULD protect them
  with a registry lock and DNSSEC. An attestor or authority that learns a
  subject no longer controls its address SHOULD refuse it from then on. Once the rightful
  holder ends the keys published while the address was out of its control,
  what they signed is no longer accepted. An authority MUST re-confirm control of the address on every
  renewal.
- **Hosted addresses:** whoever operates an address holds its keys, and may
  use one key for many addresses (§4). A participant using an address under
  a provider's domain trusts that provider to act as it.
- **Unsigned header data:** `from` and `to` count only when a signature
  confirms them, and even then show only that the sender addressed the
  envelope to the receiver at some point, not that nobody else holds it.
  Stamps, notes, links, and other header fields are not signed at all, and
  are only the sender's claim.
- **Replay:** a delivery may be posted again, intentionally or not. Inbox
  acceptance is idempotent (§8.3), and a receiver SHOULD recognise documents
  it has already processed by their UUID for as long as it keeps them.
- **Privacy:** request tokens identify requesters but do not make party data
  public. Operators should limit how long they keep request logs, which can
  reveal business relationships.

### 12.1 Bindings

A valid signature only says what it binds. Each fact a participant relies on
is tied to the document, the addresses, a published key, and the present by
the checks below. A check with any of these missing lets a valid signature be
reused for something it never said, so a new fact or claim needs its own row,
with each column filled or a reason it need not be.

| Fact | Evidence | Document | Addresses | Key | Time |
|---|---|---|---|---|---|
| `from` sent this envelope to `to` (§5.2) | The confirming signature | UUID and digest, and the digest matches the document | Issuer is `from`, audience is `to`, and `to` is the receiver | Published by `from` | Signing time not in the future; key valid at receipt |
| The party at `/who` is what the subject presents to this requester (§5.1) | The confirming signature on the response | As above | Issuer is the address queried, audience is the requester | Published by the subject | As above |
| An attestor vouches for the party at this address (§7) | An attestation countersignature | As above | `sub` is the subject | Published by the attestor | Signing time within the key's period, not in the future, and at most a year ago |
| An authority registered the subject (§7.2) | A registration countersignature | As above | `sub` is the subject; the named attestor's countersignature has the same `sub` | Published by the authority | Signing time within the key's period, not in the future, and at most 30 days ago |
| A registered subject held this document at a given time (§7.3) | An authority's countersignature | As above | `sub` is the subject | Published by the authority, time-stamped before its period | Signing time within the key's period, a day at most |
| A requester asking `/who` is who it says (§6) | A request token | None, or the request's method and URL when `htm` and `htu` are present | Issuer is the requester, audience is the address queried | Published by the requester | Age limit of §6 |

Whose signatures count is never read from the envelope: only the trust lists
decide which authorities and attestors are evidence, and live and sandbox
lists are never combined (§7).

Nothing ties an attestation or registration to a particular key of the
subject: they hold for the address, whoever controls it (§12, address
ownership).

Nothing binds these, so they are never evidence:

- party endpoints (§5.1), header fields other than `from` and `to`, and
  `from` and `to` without a confirming signature;
- the order of signatures (§5.1);
- the parties named inside a document, which receivers reconcile with the
  sender's verified party (§12, document content); and
- how thorough an attestation was, beyond the attestor's address (§12).

## 13. References

- RFC 2119 and RFC 8174: requirement keywords
- RFC 6750: Bearer token usage
- RFC 7515: JSON Web Signature
- RFC 7517: JSON Web Key
- RFC 7518: JSON Web Algorithms
- RFC 7519: JSON Web Token
- RFC 7638: JSON Web Key Thumbprint
- RFC 3161: Time-Stamp Protocol
- RFC 3986: Uniform Resource Identifier (URI): Generic Syntax
- RFC 8555: Automatic Certificate Management Environment (ACME)
- RFC 9449: OAuth 2.0 Demonstrating Proof of Possession (DPoP)
- `github.com/invopop/gobl/dsig`: signature and key primitives
- `github.com/invopop/gobl/org`: party schema
