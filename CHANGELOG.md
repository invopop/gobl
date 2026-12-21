# Change Log

All notable changes to GOBL will be documented in this file.

The format is based on [Keep a Changelog](http://keepachangelog.com/) and this project adheres to [Semantic Versioning](http://semver.org/). See also the [GOBL versions](https://docs.gobl.org/overview/versions) documentation site for more details.

This file is generated from the change files in the [changes](./changes) directory. Add new entries to `changes/unreleased` instead of editing this file; see [changes/README.md](./changes/README.md).

## [v0.513.0] - 2026-12-04

### Added

- `l10n`: `XK` extension code for Kosovo, usable as a tax country code (for example in a customer's tax ID) but not as an ISO country code, as Kosovo has no official ISO 3166-1 code.
- `addons`: approved `cz-eet-v1` as an external addon implemented by [`github.com/invopop/gobl.cz.eet`](https://github.com/invopop/gobl.cz.eet), so it is now a valid `$addons` value.
- `bill`: payment lines accept `ext`, so an addon can mark what a single line of a payment is for, as invoice lines already allow. Payment lines have their own schema, `bill/payment-line`, for extensions to name in their usage.
- `ae`: identity types for the Tax Identification Number (`TIN`), trade licence (`TL`), Emirates ID (`EID`) and Cabinet Decision (`CD`). TINs must be 10 digits starting with 1 (`GOBL-AE-ORG-IDENTITY-01`) and end in a Luhn check digit (`GOBL-AE-ORG-IDENTITY-02`), as the Federal Tax Authority registered them under ISO 6523. Emirates ID numbers must be 15 digits starting with 784 (`GOBL-AE-ORG-IDENTITY-03`). Shown in the new `invoice-ae-identities` example.
- `ae`: identity type `TRN`, only for the TRN of another party an invoice refers to without describing it, such as the PINT AE beneficiary or principal; a party's own TRN stays its tax ID. Checked like a VAT TRN: 15 digits starting with 1 (`GOBL-AE-ORG-IDENTITY-04`), a Luhn check digit in the first 10 (`GOBL-AE-ORG-IDENTITY-05`) and ending in `03` (`GOBL-AE-ORG-IDENTITY-06`).
- `untdid`: document type code `480` ("Invoice out of scope of tax") to the `untdid-document-type` catalogue extension.
- `hr`: added the Croatia tax regime, covering the 25% general rate and the 13% and 5% reduced rates of Article 38 of the VAT Act (NN 73/2013), plus normalization and ISO 7064 MOD 11,10 validation of OIB tax codes and `OIB` identities. Rates are dated from the Act's commencement on 1 July 2013, including the reduced rate's rise from 10% to 13% on 1 January 2014.
- `hr`: added the `cash-basis` invoice tag for suppliers that apply the cash accounting scheme of Article 125.i of the VAT Act. It adds the required "Obračun prema naplaćenim naknadama" VAT note.
- `sk`: identity type `ICO` for the IČO, with separators removed and validated as 8 digits with its mod 11 check digit, following Peppol participant identifier scheme 0158.

### Changed

- `eu-en16931-v2017`: **breaking**: an invoice customer must have a name (BR-7), with or without a tax ID. Customers without a name now fail with `GOBL-EU-EN16931-BILL-INVOICE-09`.
- `ae`: **breaking**: the tax ID code (TRN) must be 15 digits starting with 1 (`GOBL-AE-TAX-IDENTITY-01`), its first 10 digits, the TIN, must end in a Luhn check digit (`GOBL-AE-TAX-IDENTITY-02`), and it must end with `03`, the VAT registration suffix (`GOBL-AE-TAX-IDENTITY-03`). Made-up numbers such as `123456789012345` now fail.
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
- `net`: **breaking**: GOBL Net envelopes must carry header `from` and `to` fields holding `gobl:` addresses, and a valid signature whose `iss` is `from` and whose `aud` is `to`. Envelopes are no longer forwarded on another participant's behalf.
- `net`: **breaking**: `Client.VerifyParty` is removed. `Client.VerifyDelivery` checks any GOBL Net envelope against the `from` and `to` pair, and returns only an error; the sender is the `from` address.
- `net`: **breaking**: a party envelope's subject is its `from` address, instead of the party's `gobl:` endpoint, which is now optional and only a hint. A party can be verified before it has an address, and used at several addresses, each holding its own copy of the envelope.
- `net`: `Sign` sets an envelope's `from` and `to` and signs it for that pair.
- `net`: **breaking**: `Client.Send(ctx, env)` posts to the envelope's `to` address and sends no request token; inbox deliveries are authenticated by the envelope's signature alone. `Fetcher.Post` no longer takes a header.
- `net`: **breaking**: `Client.Who` requires a client identity, and accepts a response only from the queried address to that identity, signed for it by the subject.
- `net`: attestor countersignatures need an `iat` no later than the present.
- `sk`: **breaking**: the tax ID code must start with 1 to 7, the types of person of Peppol participant identifier scheme 0245. A code starting with 8 or 9 now fails `GOBL-SK-TAX-IDENTITY-01`.
- `sk`: the description explains the DIČ, the IČ DPH and the IČO, and exports and intra-EU supplies are described as exempt with the right to deduct.

### Removed

- `ae`: the scenarios that added "Reverse Charge" and "Simplified Tax Invoice" notes. PINT AE carries these cases in structured fields, and neither text met the VAT Executive Regulation's wording requirements.
- `ae`: the `invoice-ae-simplified` example and the regime description's paragraph on simplified invoices, which do not apply to PINT AE e-invoices.

### Fixed

- `eu-en16931-v2017`: the charge and line discount reason rules cite BR-38 and BR-42, not BR-36 (charge amount) and BR-41 (line allowance amount). Fault codes are unchanged.
- `bill`: under the `precise` rounding rule, fixed document-level discount and charge amounts keep their precision, so recalculating a document, for example after `RemoveIncludedTaxes`, no longer changes its totals.
- `net`: `HTTPFetcher` dials the addresses it has checked, follows no redirects, and refuses every address range that is not globally reachable.
- `net`: an envelope whose document is missing or does not match its digest is rejected.
- `net`: an unreachable key is reported as `ErrUnavailable`, over an old or invalid signature.
- `net`: a delivery with no valid signature reports why the last candidate failed.
- `net`: deliveries signed as a key becomes valid are accepted from a sender whose clock is up to 30 seconds ahead.

## [v0.512.0] - 2026-11-11

### Added

- `addons`: approved `ro-efactura-v1` as an external addon implemented by [`github.com/invopop/gobl.ro.anaf`](https://github.com/invopop/gobl.ro.anaf), so it is now a valid `$addons` value.
- `ro`: new tax regime for Romania, with the VAT rate history, CIF/CUI tax identity validation, and credit note and corrective invoice corrections.
- `ro`: examples for the most common Romanian invoices: domestic, in EUR, to a consumer, with domestic reverse charge, and a credit note.
- `convert`: `Input.Requested` holds the format keys an import was limited to, so a detector can claim a requested format it would not pick on its own, such as one whose documents only differ from another's by their container.
- `cz`: new tax regime for the Czech Republic, with CZK as the currency, VAT at 21 % standard and 12 % reduced (with the rate history since 2010), DIČ validation for legal and natural persons, and an example domestic invoice.
- `icc`: new International Chamber of Commerce catalogue with the `icc-incoterms-2010` and `icc-incoterms-2020` extensions for the Incoterms® 2010 and 2020 rule codes on delivery details.
- `untdid`: `untdid-delivery-terms` extension for the UNTDID 4053 delivery terms codes `1` (arranged by the supplier) and `2` (arranged by a logistic service provider) on delivery details.

### Changed

- `convert`: **breaking**: `Converter.Import` takes the `*ImportOptions`, as `Export` takes the `*ExportOptions`, so converters receive the requested formats.

## [v0.511.1] - 2026-10-26

### Added

- `bill`, `org`, `pay`, `tax`: `ShortSchema` constants for the objects used
  inside documents that may contain extensions, such as `tax.ShortSchemaCombo`
  or `org.ShortSchemaIdentity`.

### Changed

- `cbc`: the `Usage` schema validation message refers to short schema IDs.

## [v0.511.0] - 2026-10-26

### Added

- `addons`: approved `peppol-bis-v3` and `peppol-pint-v1` as external addons implemented by [`github.com/invopop/gobl.peppol`](https://github.com/invopop/gobl.peppol), so they are now valid `$addons` values.
- `cbc`: `Usage` on `Definition`, with keys, codes, schema IDs, and JSON
  paths that describe where a definition may be used, such as the addons
  or regimes that offer it and the objects that may contain it.
- `cbc`: `DefinitionRegistry`, an ordered set of definitions by key that can
  be filtered by usage.
- `head`: stamp definitions register, with `RegisterStamp`, `StampDefFor`,
  `AllStampDefs`, and `FilterStampDefs`. Stamp names are prefixed with the
  issuer, such as "TicketBAI: QR Code".
- `tax`: `AllExtensionDefs` and `FilterExtensionDefs`.
- `tax`: `Stamps` in `RegimeDef` and `AddonDef`, registered as stamp
  definitions in `head`.
- `tax`, `bill`: schemas for `Combo`, `RateTotal`, `LineCharge`, and
  `LineDiscount`, so every object with extensions has a schema ID.
- `pt`, `mx`, `el`: stamp definitions for the stamps issued by the AT, SAT,
  and IAPR.
- `es-tbai-v1`, `it-ticket-v1`: stamp definitions for the TicketBAI and AdE
  stamps.
- `pt`, `br`, `es-sii-v1`, `es-tbai-v1`, `fr-choruspro-v1`, `gr-mydata-v1`,
  `it-ticket-v1`: extension usage with the addon key or regime code, and the
  schemas of the objects that contain each extension.
- `cef`, `iso`, `untdid`: extension usage with the schemas of the objects
  that contain each extension.
- `bill`: `DeliveryDetails` gains `ext` for extension codes that apply to the
  delivery, such as the delivery terms a format or addon defines.

### Changed

- `pt`, `br`, `es-sii-v1`, `es-tbai-v1`, `fr-choruspro-v1`, `gr-mydata-v1`,
  `it-ticket-v1`, `cef`, `iso`, `untdid`: extension names are prefixed with
  the issuer, such as "SII: Invoice Type" or "UNTDID 1001: Document Type".
- `tax`: **breaking** registering a different extension definition with a key
  that is already in use panics.
- `tax`: `RegisterExtension` accepts multiple definitions.

### Fixed

- `org`: `Inbox` codes use the default `cbc.NormalizeCode` instead of strict
  normalization, so participant IDs such as
  `0225:533304358_53330435800013_DEF0__CODIAL` are kept as issued.

## [v0.510.0] - 2026-10-15

### Added

- `convert`: `Attachment`, a file to embed in an exported document, such as a
  PDF version of an invoice, passed with the `WithAttachments` export option.
  `Format.Attachments` says whether a format can embed them; other formats
  refuse envelopes exported with attachments.
- `convert`: `Import` provides the files embedded in the data, such as a PDF
  version of an invoice, as `Attachments` in its `ImportResult`.

### Changed

- `convert`: **breaking** `Export(env, key, opts...)` takes a single format
  key, with further keys to try passed with the `WithAlternatives` option.
- `convert`: **breaking** `Converter.Export` receives the `ExportOptions`,
  including the attachments to embed.
- `convert`: **breaking** `Import(data, opts...)` returns an `ImportResult`
  with the detected `Format`, the `Envelope` and the `Attachments`. Detection
  is limited to some formats with the `WithFormats` option.
- `convert`: **breaking** `Converter.Import` returns an `ImportResult`.
- `convert`: **breaking** `Output` is renamed `ExportResult`.

## [v0.509.0] - 2026-10-15

### Changed

- `es-facturae-v3`: **breaking** the FacturaE addon moved to its own module,
  [gobl.es.facturae](https://github.com/invopop/gobl.es.facturae), which must
  be imported (`github.com/invopop/gobl.es.facturae/addon`) to calculate or
  validate documents that declare it. The key stays valid in the `$addons`
  JSON Schema as an approved external addon. Fault codes are unchanged.
- `de-xrechnung-v3`, `de-zugferd-v2`: **breaking** the German addons moved to
  [gobl.de.xinvoice](https://github.com/invopop/gobl.de.xinvoice), imported
  from `github.com/invopop/gobl.de.xinvoice/addon/xrechnung` and
  `github.com/invopop/gobl.de.xinvoice/addon/zugferd`. The keys stay valid as
  approved external addons. Fault codes are unchanged.
- `fr-facturx-v1`: **breaking** the Factur-X addon moved to
  [gobl.fr.ctc](https://github.com/invopop/gobl.fr.ctc), imported from
  `github.com/invopop/gobl.fr.ctc/addon/facturx`. The key stays valid as an
  approved external addon.
- `addons/es/verifactu`: **breaking**: the Spanish VERI*FACTU (`es-verifactu-v1`) addon moved to the standalone [`github.com/invopop/gobl.es.verifactu`](https://github.com/invopop/gobl.es.verifactu) module, alongside the VeriFactu converter that consumes it. Add a blank import (`_ "github.com/invopop/gobl.es.verifactu/addon"`) to keep using the `es-verifactu-v1` addon key. The key itself is unchanged, and remains a valid `$addons` value through the approved external addon list.

### Removed

- `addons/es/facturae`: moved to gobl.es.facturae. The Spanish examples no
  longer declare the addon.
- `addons/de/xrechnung`, `addons/de/zugferd`: moved to gobl.de.xinvoice.
- `addons/fr/facturx`: moved to gobl.fr.ctc.
- Examples `invoice-de-de-xr`, `invoice-de-es-xr` and `invoice-fr-fr-facturx`
  are now `invoice-de-de-en16931`, `invoice-de-es-en16931` and
  `invoice-fr-fr-en16931`, declaring only `eu-en16931-v2017`.

### Fixed

- `rules/is`: `Length` and `RuneLength` describe a bound that is open on one
  side as "at least" or "at most", where they used to print "between 2 and 0".

## [v0.508.1] - 2026-10-15

### Added

- `convert`: `Rules` provides a rule set for a format, with fault codes
  prefixed by the format key, and `RequireAddons` a rule that faults when a
  document does not include the addons a format needs.
- `rules`: `JoinFaults` combines several collections of faults into one.

### Changed

- `convert`: **breaking** `Converter.Accepts` returns an error with the reason
  a document cannot be exported, preferably as rules faults, instead of a bool.
  When no requested format accepts a document, `Export` returns
  `ErrNotSupported` with the reasons from each format, as faults when they all
  are.

### Removed

- `convert`: **breaking** `Format.Addons`. Converters check the addons each
  exported schema needs in `Accepts`.

## [v0.508.0] - 2026-10-14

### Added

- `convert`: a central register of converters between GOBL and external
  formats. Converter packages call `convert.Register` from `init` to add their
  formats. `convert.Import` detects the format of incoming data and converts
  it into an envelope, `convert.Export` converts an envelope into the first of
  a list of preferred formats that accepts it, and `convert.Formats`,
  `convert.FormatsFor`, and `convert.Conversions` list what is available.
- `regimes/bs`: Commonwealth of the Bahamas regime. We contemplate the TIN as the tax identification, plus the VAT at a standard and a reduced rate.
- `bill`: `Charge` accepts an `informative` flag. An informative charge is
  calculated, validated, and kept on the document, but is left out of the
  charge total, the taxable base, and every amount that follows, and cannot
  carry taxes. It models costs that must be declared on an invoice while being
  borne by the supplier, such as the Italian *Marca da Bollo* when the issuer
  absorbs the €2 instead of passing it on to the customer.
- `org`: `Item` supports the EN 16931 price details (BG-29): `list`, the list
  price before the price discount (BT-148); `discount`, the amount deducted
  from the list price (BT-147); and `per`, the number of units the price
  applies to (BT-149). When a list price is set, the price is calculated as
  the list price less the discount.
- `org`: `Item.UnitPrice` provides the item's price for a single unit, taking
  `per` into account.
- `bill`: line sums divide the item's price by `per`, so a price per 100 kg
  applied to 250 kg gives a sum of 2.5 times the price.
- `tax`: `Filter` selects rate totals by category and, optionally, key and extensions. `Total.FilteredAmount` sums the matching rate amounts.
- `pay`: `Record.Taxes` takes tax filters as an alternative to `percent`, so the amount is the sum of the matching rate totals. Setting both fails validation, as does using taxes on `bill.Payment` methods.
- `pay`: `Record.Waiver` gives the reason an amount was waived and not collected from the customer, such as a tax refunded at the point of sale, as an alternative to the means `key`. GOBL doesn't define the values, and `bill.Payment` methods don't accept it.
- `pay`: `CreditTransfer`, `Card`, and `DirectDebit` accept a `label` and `meta`, and `Online` accepts `meta`.

### Changed

- `co-dian-v2`: **breaking**: the Colombia DIAN addon moved to the standalone
  [`github.com/invopop/gobl.co.dian`](https://github.com/invopop/gobl.co.dian)
  module. Add a blank import (`_ "github.com/invopop/gobl.co.dian/addon"`) to
  keep using the `co-dian-v2` addon key. The key itself is unchanged, and
  remains a valid `$addons` value through the approved external addon list. The
  Colombian tax regime (`regimes/co`) stays in GOBL core.
- `addons/ar/arca`: **breaking**: the Argentina ARCA (`ar-arca-v4`) addon moved to the standalone [`github.com/invopop/gobl.ar.arca`](https://github.com/invopop/gobl.ar.arca) module. Add a blank import (`_ "github.com/invopop/gobl.ar.arca/addon"`) to keep using the `ar-arca-v4` addon key. The key itself is unchanged, and remains a valid `$addons` value through the approved external addon list.
- `bill`, `org`, `tax`, `head`, `pay`, `cbc`, `cal`, `currency`, `dsig`, `l10n`, `note`: reviewed and shortened the JSON Schema field descriptions. Descriptions no longer repeat the field name, several typos and factual slips were corrected (order issue date and currency described as "invoice", `ISO 3166-2` where `ISO 3166-1 alpha-2` was meant, a truncated `CorrectionDefinition` comment), and long explanations were tightened.
- `bill`: due date percentages are calculated from the amount due after advances, falling back to the payable amount. When nothing remains due, their amounts are removed.
- `bill`: advances with tax filters take their amount from the invoice's rounded tax totals.
- **breaking**: `pay`: `Record.Ref` and `DirectDebit.Ref` are `cbc.Code` instead of `string`, matching `Instructions.Ref`. JSON documents are unchanged, but references are limited to 128 characters and Go code assigning a `string` needs a conversion.

### Removed

- **breaking**: `data`: the generated addon definitions under `data/addons` are
  gone, along with the generator that produced them. They could only ever
  describe the addons still compiled into core, so as addons moved to their own
  modules the directory became a shrinking subset that looked complete: of the
  25 addon keys GOBL recognises — 13 built in, 12 on the approved external
  list — only the built-in 13 had a file. Build the definition from the
  registry instead, which covers every addon a binary has loaded:
  `schema.NewObject(tax.AddonForKey(key))` marshalled with two-space indent
  reproduces exactly what these files contained.
- `data`: `data/regimes/gr.json` is gone. Greece registers under `EL`, so this
  was a leftover from before that rename, unreachable from the registry and
  last regenerated in 2024 while `el.json` kept moving. Nothing generates it.

### Fixed

- `num`: `AmountFromString` rejects a sign in the fraction. `1.-25` was read as `0.975`. `-245.12` still parses.
- `l10n`: country codes are trimmed and uppercased during normalization, so `de` becomes `DE`.
- `l10n`: `ISOCountryCode` and `TaxCountryCode` are validated by the rules engine (`GOBL-L10N-ISOCOUNTRYCODE-01`, `GOBL-L10N-TAXCOUNTRYCODE-01`).
- `bill`: an `issue_time` of midnight (`00:00:00`) is no longer treated as unset. Previously the calculators replaced it, along with the `issue_date`, with the current date and time. The issue time is now always kept as provided; only a missing `issue_date` is still filled in with today's date.
- `bill`: `ConvertInto` converts the items, discounts, and charges of
  breakdown and substituted sub-lines, not only those of the line itself.
- `bill`: `RemoveIncludedTaxes` no longer panics on lines without a price.

## [v0.507.0] - 2026-09-15

### Added

- `org`: `Attribute` accepts an `ext` extension map, so codes that accompany an
  attribute can be preserved alongside its value. During normalization, legacy
  UN/ECE unit values move to the `untdid-unit` extension without being
  interpreted, matching `org.Item`.
- `eu-en16931-v2017`: the `portion` unit maps to the UNTDID `13` (ration) code,
  so it can satisfy BR-23, which requires a unit code on every invoice line.
  Every unit GOBL defines now has an exact UNTDID equivalent.

### Changed

- `addons/pl/favat`: **breaking**: the Polish KSeF FA_VAT (`pl-favat-v3`) addon moved to the standalone [`github.com/invopop/gobl.pl.ksef`](https://github.com/invopop/gobl.pl.ksef) module, alongside the KSeF converter that consumes it. Add a blank import (`_ "github.com/invopop/gobl.pl.ksef/addon"`) to keep using the `pl-favat-v3` addon key. The key itself is unchanged, and remains a valid `$addons` value through the approved external addon list.
- **breaking**: `catalogues/untdid`: the GOBL unit key to UN/ECE unit code
  mapping lives here rather than in the `eu-en16931-v2017` addon, as `UnitCode`
  and `UnitKey`, so that formats outside the EN 16931 family built on the same
  codes, such as the Mexican CFDI's `ClaveUnidad`, can share one table. The
  addon's `UnitToUNTDID` and `UnitFromUNTDID` are gone; call the catalogue
  directly.
- **breaking**: `eu-en16931-v2017`: an item's unit takes priority over its
  `untdid-unit` extension, which is aligned with the code the unit defines.
  Only when no unit is given does the extension determine one, which is left
  empty for a code GOBL has no key for. Normalization corrects the extension
  but never adds nor removes it, so a document that carries a standard code
  keeps it alongside the unit, and one that does not is left alone. Item
  attributes are normalized the same way.
- **breaking**: `eu-en16931-v2017`: BR-23 accepts a unit code that is
  determinable, from either the unit key or the extension, rather than one
  stored in the extension. The generic `one` unit only stands in when the
  document gives neither, so a code with no GOBL equivalent no longer produces
  a unit that contradicts it.

### Removed

- **breaking**: `org`: the non-standard `6pack` and `tetrabrik` units, which had
  no UN/ECE equivalent and so could never satisfy BR-23. Normalization replaces
  them with `pkg` and `carton` respectively, so existing documents keep
  validating.

## [v0.506.0] - 2026-09-15

### Added

- `regimes/sk`: added the Slovakia (SK) tax regime: VAT at the 23% standard,
  19% reduced and 5% super-reduced rates, and IČ DPH tax identity validation
  with a mod-11 checksum.
- `bill`: `RoundToCurrency` recalculates an invoice with the `currency` rounding rule so that every amount fits the currency's precision, with any change in the amount payable carried in the totals' `rounding`.
- `changes`: release notes are now written as one file per pull request in `changes/unreleased`, merged into a dated note in `changes/releases` when a version is published. `CHANGELOG.md` is generated from those notes and is no longer edited by hand; see [changes/README.md](changes/README.md).
- `pkg/changes`: the tooling behind the changes directory, for any project that lays its release notes out the same way.
- `regimes/pe`: added the core Peru (PE) tax regime: the general IGV rate,
  RUC normalization and mod-11 validation, and corrections limited to
  credit and debit notes.
- `untdid`: new `untdid-unit` extension for preserving any UN/ECE
  Recommendations 20 or 21 unit code. The EN16931 addon provides
  `UnitToUNTDID` and `UnitFromUNTDID` converters.
- `regimes/cr`: new tax regime for Costa Rica.

### Changed

- `bill`: `RemoveIncludedTaxes` only switches to the `precise` rounding rule when the rule was inherited from the tax regime. A rule set on the document itself is now respected.
- **breaking**: removed `org.Unit`; unit fields and constants now use `cbc.Key`,
  consistent with other GOBL key-based vocabularies. `UnitDefinitions`,
  `HasValidUnitKey`, and `ExtendUnitKeySchema` provide shared definitions,
  contextual validation, and schema choices. During normalization, `org.Item`
  moves legacy UN/ECE unit values to the `untdid-unit` extension without
  interpreting them. The `eu-en16931-v2017` addon owns bidirectional mapping
  between that extension and GOBL unit keys.

### Fixed

- `bill`: `RemoveIncludedTaxes` maintains the amount payable instead of the total with tax, adds to any `rounding` total already present instead of replacing it, and calculates documents whose totals have not been prepared, which previously panicked when they were absent and took the amount payable from totals assembled by hand.
- `bill`: fixed discount and charge amounts inside lines are rounded to the currency's precision when the `currency` rounding rule applies, instead of keeping the decimals they were given.
- `bill`: the delivery `type` is marked as calculated in the JSON schema, which was previously rendered as `"enum": "advice"`.
- `org`: `Inbox` normalization no longer re-interprets the `code` as a URL or email
  when a `scheme` is set or the key is `peppol`. Dotted participant IDs such as French
  `0225` routing codes were previously moved into the `url` field on every save.

## [v0.505.0] - 2026-09-09

### Added

- `regimes/au`: New tax regime for Australia — GST and ABN tax identity validation (weighted modulus-89 checksum).
- `regimes/nz`: New tax regime for New Zealand — GST, IRD number validation (weighted modulus-11 checksum), and te reo Māori (`mi`) translations.
- `sg`: UEN check character validation for the ROB, ROC, and "Others" formats,
  applied to both `UEN` org identities and tax identity codes.
- `org`/`bill`: parties may now identify a single-level agent acting on their
  behalf, and ordering details may identify the addressee alongside the document issuer.
- `addons/eu/en16931`: the party electronic address (BT-34, BT-49) is now
  validated on `org.Endpoint` instead of the deprecated `org.Inbox`: at most one
  ISO 6523 endpoint per party, and its URI must carry both a scheme and a code.
- `cbc`: `URISchemeIn` and `URIOpaqueMatches` rules tests, so a rule can be
  scoped to one kind of URI, or applied to the address it carries, instead of
  parsing the URI inside a custom function.
- `catalogues/iso`: `ActorIDScheme`, the `iso6523-actorid-upis` URI scheme, so
  addons no longer redeclare the literal.
- `gr-mydata-v1`: new `gr-mydata-branch` party extension to declare the AADE
  branch (establishment) number on suppliers and customers. When absent, the
  headquarters branch (`0`) is assumed. Values are validated on the invoice's
  supplier and customer extensions.
- `net`: added `SandboxAuthorities` (defaulting to `lookup.sandbox.gobl.org`)
  and `WithSandbox`. Sandbox and live trust lists remain separate.

### Changed

- `addons/eu/en16931`: the deprecated `org.Inbox` no longer carries
  addon rules. These are now handled by `org.Endpoint`.
- `cal`: **breaking**: `Period` `start` and `end` are now pointers, and only one
  of the two is required. A period with neither fails with the new
  `GOBL-CAL-PERIOD-11`.
- `addons/it/sdi`: **breaking**: the Italian SDI FatturaPA (`it-sdi-v1`) addon moved to the standalone [`github.com/invopop/gobl.it.sdi`](https://github.com/invopop/gobl.it.sdi) module. Add a blank import (`_ "github.com/invopop/gobl.it.sdi/addon"`) to keep using the `it-sdi-v1` addon key.
- `gr-mydata-v1`: the `gr-mydata-income-cat` extension may now be set to
  `category1_95` (Other Income-related Information) without an accompanying
  `gr-mydata-income-type`, as required by IAPR for informative amounts such as
  the 0.5% municipality duty. Setting an income type alongside `category1_95`
  is now rejected. All other income categories still require both extensions.
- `org`: `Attribute` no longer requires a `key` or `type` when a `label` is present.
- `net`: signatures are no longer interpreted by position. `Client.VerifyEnvelope`
  is replaced by `Client.VerifyParty`, which verifies the address declared by a
  party, and `Client.VerifyDelivery`, which finds the sole issuer bound to an
  inbox. `Client.Who` now requires an audience-free self-signature.
- `net`: registration and verification may pass the same party envelope between
  participants; request tokens convey delivery intent. Ordinary document
  deliveries and deferred `/who` responses remain audience-bound.
- `net`: a party that countersigns an envelope must replace its own previous
  countersignature. It may not remove signatures from other parties.
- `net`: registration authorities can no longer verify their own endorsements;
  the named identity verifier must be a different participant.
- `net`: `Client.VerifyAuthority` returns `ErrUnavailable`, rather than
  `ErrVerifyFailed`, when authority keys are temporarily unreachable and no
  endorsement can be verified.
- `catalogues/cef`: the `cef-vatex` extension now reflects the official VATEX code list version 8.0, growing from 59 to 88 enumerated codes. The 26 French codes admitted by the CTC profiles, such as `VATEX-FR-CGI261-1`, are included, along with the new EU codes `VATEX-EU-135-1`, `VATEX-EU-144`, `VATEX-EU-146-1E`, `VATEX-EU-153` and `VATEX-EU-159`, so the shape-only pattern is no longer needed. Every code now carries the source list's `nationality`, `deprecated` and `first-version` columns as metadata — plus `last-version` and `remark` where the list provides them — and its context of exemption as the description. The extension itself records the code list `version` and where it came from.
- `pay`: `DueDate` no longer requires an `amount`; due dates parsed from
  documents that don't include partial payment amounts (e.g. CII payment terms)
  are no longer assigned a zero amount that fails `GOBL-PAY-DUEDATE-02`. An
  amount that is set must still not be zero, and it is still calculated from
  `percent` when present.
- `es-facturae-v3`: due dates now require an `amount`
  (`GOBL-ES-FACTURAE-PAY-DUEDATE-01`), preserving the guarantee behind
  FacturaE's mandatory `InstallmentAmount` element — the original reason
  `pay.DueDate` required an amount globally — now that the core requirement is
  relaxed.

### Fixed

- `sg`: tax identity codes now accept IRAS-assigned GST registration numbers
  ending in a digit (e.g. `M201189853`), previously rejected because a trailing
  letter was required.
- `bill`: removing taxes included in prices from a document using the `currency` rounding rule now switches it to `precise`, so that the resulting tax bases and amounts match those of the original document. Before, the tax-exclusive line totals were rounded to the currency's precision, which drifted from the original tax amounts by an amount that grew with the number of lines and left the difference in the document's `rounding` total.
- `head`: `SignedPayload` and `Header.Verify` now return an error for `null`
  signature entries instead of panicking.
- `regimes/ar`: CUIT/CUIL tax identities with the `24` prefix (an individual
  contingency prefix) are no longer wrongly rejected as having an invalid prefix.
- `bill`: unmarshalling an `Invoice` under the `jsonv2` implementation of
  `encoding/json`, the default from Go 1.27, no longer re-enters
  `Invoice.UnmarshalJSON` until the process dies with a fatal stack overflow.

## [v0.504.0] - 2026-08-05

### Added

- `pay`: `CreditTransfer` now supports a `clearing` code for national bank or branch identifiers such as Danish registration numbers, UK sort codes, and US routing numbers. Its `iban`, `bic`, `number`, and `clearing` identifiers use the flexible `cbc.Code` type; the descriptive bank `name` remains a string.
- `pay`: `IsIBAN` and `IsBIC` rules tests for bank details — the ISO 13616 structure with its ISO 7064 mod 97-10 check digits, and the ISO 9362 structure. Available to rule sets that need them; no core rule applies them.
- `rules/is`: `AllOf` composes several tests into one that passes only when all of them do, alongside the existing `AnyOf` and `OneOf`.
- `fi-finvoice-v3`: approved as an external addon implemented by [`github.com/invopop/gobl.fi.finvoice`](https://github.com/invopop/gobl.fi.finvoice) — Finland's Finvoice 3.0 e-invoicing format. As with other external addons, the module must be imported (`_ "github.com/invopop/gobl.fi.finvoice/addon"`) for documents declaring the key to calculate and validate.
- `net`: request tokens (README §5.5): short-lived ES256 JWTs sent as `Authorization: Bearer` on `/who` and `/inbox` requests, identifying the requester — possibly a trusted intermediary distinct from the envelope's signer. `net.NewToken` mints one, `Client.VerifyToken` / `Client.VerifyAuthorization` verify inbound tokens against the issuer's published key, audience, and a 30s–5m freshness window, and the `net.WithIdentity` client option attaches one to every who and inbox request. New `ErrTokenInvalid` and `ErrTokenExpired` sentinels.
- `net`: `Client.Send` delivers a signed envelope to an address's inbox: 202 is success, other non-retryable 4xx report `ErrInboxRejected`. The `Poster` interface extends a `Fetcher` with POST support; `HTTPFetcher` implements it.
- `net`: `/who` may answer `202 Accepted` (new `ErrPending` sentinel) to record the authenticated request for deferred disclosure: the owner decides per requester and, if approved, delivers its party envelope to the requester's inbox later.
- `net`: `Client.FetchKey` caches fetched keys per URL for a short TTL (5 minutes by default, tunable with `net.WithKeyCacheTTL`, zero disables; successes only, size-capped), so a token and an envelope signed by the same key verify with a single key fetch.
- `regimes/dk`: new `IdentityTypeCPR` alongside the existing `IdentityTypeCVR`, and the supplier rule (`GOBL-DK-BILL-INVOICE-01`) now accepts either -- a CPR-identified supplier (a natural person, not a VAT-registered business) had no way to satisfy it before, even though this is a valid, schematron-permitted OIOUBL shape. The fault is now reported at `$.supplier.identities` instead of `$.supplier`.
- `addons`: registered `dk-oioubl-v2` (implementation in `github.com/invopop/gobl.dk.oioubl`) on the approved external addon list, so it's now a valid `$addons` value.
- `rules/is`: new `Not` test that passes when the wrapped test does not.
- `org`: new `PartyHasTaxIDCode` test for a party with a tax identity code.
- `org`: new `PartyHasIdentityTypeIn` and `PartyHasIdentityKeyIn` tests for a party carrying an identity with one of the given types or keys.

### Changed

- `org`: an `Attribute` may now hold more than one of the `text`, `code`, `amount`, or `date` values, where before exactly one was required, so that formats grouping related values under a single name can be mapped directly. At least one value is still needed.
- `net`: requests to `/who` and `/inbox` without a valid request token are rejected with 401; servers may keep an audit log of requester identities. `/who` responses are no longer publicly cacheable (`Cache-Control: private`); clients cache the verified party envelope locally instead. The `Fetcher` interface gains an `http.Header` parameter to carry the token.

- `head`/`net`: signed `iss`/`aud`/`verifier` claims and request-token claims now carry bare GOBL Net addresses (FQDNs) instead of `gobl:` URIs — the scheme carried no information inside the protocol, and an FQDN can never contain a colon, so URI forms could still be admitted unambiguously later. `head.SigningPayload` fields and the `WithIssuer`/`WithAudience`/`WithVerifier` options are plain strings (use `Address.String()`); `Client.VerifyEnvelope` takes an `expectedAud net.Address`. The `gobl:` scheme remains where multiple schemes coexist: `org.Endpoint` URIs and the unsigned header `from`/`to`.
- `net`: `Authorities` now defaults to the network's default registration authority, `lookup.gobl.org` (implemented in [`gobl.lookup`](https://github.com/invopop/gobl.lookup)), instead of an empty list.
- `head`/`net`: the `scope` claim is replaced by structural verification (spec §5.3). A registration authority's countersignature alone asserts a registered identity; a new `verifier` claim (`head.WithVerifier`) names the authority that performed KYC/KYB, confirmed by that verifier's own countersignature on the same envelope — the two carry independent `exp` lifecycles (90-day registration renewals vs long-lived verifications). `Client.VerifyAuthority` now returns an `Endorsement{Authority, Verifier}`; `Client.VerifySender` takes a `requireVerified` bool and reports the new `ErrNotVerified` sentinel. `head.WithScope`, `head.ScopeRegistered`/`ScopeVerified`, `Client.VerifyAuthorityWithScope`, and `ErrScopeInsufficient` are removed.

- `net`: transient failures are now distinguished from permanent ones by the new `ErrUnavailable` sentinel (network failures, 429, 5xx): token and envelope verification surface it instead of `ErrTokenInvalid`/`ErrVerifyFailed` (servers respond 503, not 401), a verifier countersignature that cannot be *checked* no longer silently degrades a verified endorsement to registered, and `Client.Send` retries key on `ErrUnavailable` rather than `ErrFetchFailed`.
- `net`: `WithAuthorities` now replaces the client's trust list instead of appending, so closed deployments can exclude the default authority; `RegisterAuthority` still appends to the global default. `VerifyAuthority` prefers an endorsement with a confirmed verifier over a registered-only one regardless of signature order, and refuses envelopes with more than 32 signatures (fetch-amplification defense). `Client.FlushKeyCache` empties the key cache on demand. `Post` is now part of the `Fetcher` interface (the optional `Poster` interface is removed), so custom transports fail at compile time rather than when `Client.Send` is first called.

### Removed

- `net`: `Address.Topic()` and the spec's topic-derivation section — the reversed-label topic form had no consumers.

### Fixed

- `rules/is`: `AllOf`, `AnyOf`, and `OneOf` now prepare the tests they wrap, so that `Expr` and `Matches` work inside them.

## [v0.503.0] - 2026-07-15

### Added

- `org`: new `Attribute` model with `Item.Attributes` for named item features such as color or size (EN 16931 BG-32). Attributes replace the previous practice of mapping `Item.Meta` into output formats — meta is internal-only data. Each attribute is identified by a `key` or `type` and holds exactly one of a `text`, `code`, `amount` (with optional `unit`), or `date` value. Standard keys cover physical properties of the item, dates, nutritional declarations, and CO2e emissions. Item attribute keys must be unique.
- `org`: `kj` (kilojoule) and `kcal` (kilocalorie) units.
- `net`: `Client.Who` fetches and verifies a domain's public identity from `GET /.well-known/gobl/who`, and `Client.VerifySender` additionally requires a countersignature from a trusted authority at a minimum scope. New `ErrNoContent` (HTTP 204: the account exists but publishes no identity details) and `ErrScopeInsufficient` sentinel errors.
- `head`: optional `exp` claim (JWT-standard, RFC 7519 §4.1.4) in the signed payload, set with `head.WithExpiration`, marking the time after which the signature's assertions should no longer be relied upon. `net.VerifyAuthority` rejects countersignatures whose `exp` has passed with the new `ErrSignatureExpired` sentinel; signatures without `exp` do not expire.

### Changed

- `net`: `/who` is now an open GET returning the domain's self-signed party envelope, replacing the authenticated POST exchange; allow-list support is removed. `Client.VerifyAuthorityWithScope` enforces a minimum scope on top of the `Client.VerifyAuthority` check. `Client.VerifyEnvelope` verifies only the first signature, so envelopes carrying authority countersignatures now verify.
- `tax`: the `currency` rounding rule combined with `prices_include` now determines each rate's tax amount from the sum of the tax-inclusive line totals and shares it back over the lines, so that bases, tax amounts, and document totals always add up, including when other categories such as retained taxes are present.
- `addons/eu/en16931`: party identities are now validated so that at most one may carry the `legal` scope (BT-30, BT-47) and at most one the `tax` scope (BT-31, BT-48).
- `addons/it/sdi`: item attribute `type` is validated to be at most 10 characters, matching the FatturaPA `AltriDatiGestionali/TipoDato` (BT-160) field it maps to.

### Fixed

- `tax`: totals now reset the retained tax and category surcharge sums before recalculating, so repeated calculations over the same totals no longer accumulate stale amounts.

## [v0.502.2] - 2026-07-06

### Changed

- `cbc.Code`: maximum length increased from 64 to 128 characters.

## [v0.502.1] - 2026-07-02

### Removed

- `dk-oioubl-v2`: removed from the approved external addons list. The [`github.com/invopop/gobl.dk.oioubl`](https://github.com/invopop/gobl.dk.oioubl) module is not yet ready for release; it was approved prematurely in v0.502.0. It will be re-added once the module ships a stable release.

## [v0.502.0] - 2026-07-02

### Fixed

- `pkg/examples`: normalize path separators before skip-list matching so example discovery works correctly on Windows.

### Added

- `fi`: added the Finnish (FI) tax regime.
- `dk-oioubl-v2`: approved as an external addon implemented by [`github.com/invopop/gobl.dk.oioubl`](https://github.com/invopop/gobl.dk.oioubl) — Denmark's OIOUBL 2.1 standard for the NemHandel network. As with other external addons, the module must be imported (`_ "github.com/invopop/gobl.dk.oioubl/addon"`) for documents declaring the key to calculate and validate. The EN 16931 rules that OIOUBL deliberately relaxes are handled inside that addon via `rules.Ignore`, keeping `addons/eu/en16931` free of OIOUBL-specific coupling.
- `bill`: `PaymentDetails.Payer` party — the party responsible for making payment of the invoice if not the customer, the counterpart of the existing `Payee`.
- `regimes/is`: New tax regime for Iceland — VAT (virðisaukaskattur / VSK) at standard 24% and reduced 11% rates with historical values, and Kennitala tax-identity validation using the weighted modulus-11 algorithm.
- `regimes/pt`: `IRS` and `IRC` retained tax categories for Portugal income tax withholdings (*retenção na fonte*).

### Changed

- `addons/pt/saft`: **breaking**: the Portuguese SAF-T addon moved to the standalone [`github.com/invopop/gobl.pt.saft`](https://github.com/invopop/gobl.pt.saft) module. Add a blank import of `gobl.pt.saft/addon` to keep using the `pt-saft-v1` addon key.
- `addons/br`: **breaking**: the Brazil NF-e/NFC-e (`br-nfe-v4`) and NFS-e (`br-nfse-v1`) addons moved to their own standalone modules, [`github.com/invopop/gobl.br.nfe`](https://github.com/invopop/gobl.br.nfe) and [`github.com/invopop/gobl.br.nfse`](https://github.com/invopop/gobl.br.nfse) respectively. Add a blank import of `gobl.br.nfe/addon` and/or `gobl.br.nfse/addon` to keep using the `br-nfe-*` / `br-nfse-*` addon keys.
- `addons/mx`: **breaking**: the Mexico CFDI (`mx-cfdi-v4`) addon — including the fuel account balance and food voucher complements — moved to the standalone [`github.com/invopop/gobl.mx.cfdi`](https://github.com/invopop/gobl.mx.cfdi) module. Add a blank import of `gobl.mx.cfdi/addon` to keep using the `mx-cfdi-*` addon keys.

### Removed

- `addons`: `fr-ctc-v1` generic addon removed, no longer used by [gobl.fr.ctc](https://github.com/invopop/gobl.fr.ctc).

## [v0.501.0] - 2026-06-16

### Added

- `cbc.Code`: `HasPrefix`, `HasSuffix`, `TrimPrefix`, and `TrimSuffix` helpers.
- `org`: `Registration` object includes `ext` for addon-specific registration details.
- `regimes/br`: Party address country is now inferred automatically from tax ID or identities.
- `addons/br/nfe`: Allow foreign customers to provide an identity (e.g. a passport) alternatively to a tax ID.
- `addons/br/nfe`: Supplier and customer addresses now require the `country` field, as mandated by the NF-e spec.

### Changed

- `addons/br/nfe`: Customer address `state` presence validation and the `br-ibge-municipality` extension are now applied to Brazilian parties only.
- `it-sdi`: `it-sdi-liquidation-state` and `it-sdi-shareholder-state` registration extensions for the FatturaPA `IscrizioneREA` block (`StatoLiquidazione` and `SocioUnico`).

### Fixed

- `regimes/no`: Norwegian VAT identities now keep — and gain, when given as a bare organisation number — the `MVA` suffix, so serialized VAT numbers take the `NO<orgnr>MVA` form that the EHF and Peppol national rules (NO-R-001) require. Validation expects the suffixed form; organisation-number identities are unchanged.

### Removed

- `addons/eu-en16935-v2017`: Exemption reason rule (BR-E-10) validation has been removed as it is was incorrectly enforcing a VATEX code.

## [v0.500.0] - 2026-06-10

GOBL is now a pure document library. The CLI, HTTP API, MCP server, and WASM build have moved to the [gobl.dev](https://github.com/invopop/gobl.dev) project, which composes this library with the complete set of addons. Install the CLI from its new home: `go install github.com/invopop/gobl.dev/cmd/gobl@latest`.

Normalization has been rebuilt around the new `norm` package — the counterpart to `rules` — replacing the previous per-type `Normalize` methods with registered normalizers. Addons can now also live in their own modules: approved external addon keys are recognised by core while the implementation is maintained separately, starting with the French CTC ([gobl.fr.ctc](https://github.com/invopop/gobl.fr.ctc)) and Saudi Arabia ZATCA ([gobl.sa.zatca](https://github.com/invopop/gobl.sa.zatca)) addons.

### Changed

- **breaking**: the GOBL CLI (`cmd/gobl`), HTTP API handler (`pkg/api`), MCP server, and WASM build have moved to [`github.com/invopop/gobl.dev`](https://github.com/invopop/gobl.dev). Install the CLI with `go install github.com/invopop/gobl.dev/cmd/gobl@latest`.
- **breaking**: normalization moved to the new `norm` package — normalizers are registered against a type (with optional guards) instead of declared as `Normalize` methods. Removed `tax.Normalizers`/`tax.Normalize`, the `Normalizer` field on `tax.AddonDef` and `tax.RegimeDef`, and the per-type `Normalize` methods. Addons can no longer be added during normalization — declare all required `$addons` up front.
- `addons/fr/ctc`: **breaking**: the French CTC addon moved to the standalone [`github.com/invopop/gobl.fr.ctc`](https://github.com/invopop/gobl.fr.ctc) module. Add a blank import of `gobl.fr.ctc/addon` to keep using the `fr-ctc-*` addon keys.
- `head`: signing payload is now `{uuid, dig, iss, aud, iat}` — each signature carries the signer's GOBL Net identity (`iss`), an optional audience (`aud`), and an issued-at claim (`iat`). `iss` and `aud` are set with the `head.WithIssuer` and `head.WithAudience` signing options; `Contains` is deprecated in favour of `Verify`.
- `dsig`: **breaking**: `PublicKey` gains optional `valid_from`/`valid_until` validity-window fields, enforced automatically by `head.Header.Verify`; `Allows` now takes a `time.Time`. Removed `WithGN`/`Signature.GN()` and the `gn` JWS header. Key IDs are now time-ordered UUIDv7.
- `net`: **breaking**: public keys are fetched individually from `/.well-known/gobl/keys/<kid>` via `Client.FetchKey`; the `KeySet`/`PublishedKey` types and bulk `/keys` endpoint are removed.
- `net`: the default `HTTPFetcher` refuses to dial loopback, private, link-local, multicast, or unspecified addresses; tests should inject their own `Fetcher` via `WithFetcher`.
- `net`: `ParseAddress` normalizes internationalized domain names (IDN) to their ASCII/Punycode form and rejects invalid labels.
- `cbc.Code`: **breaking**: default normalization and validation are now lenient — Unicode NFC, control-character removal, and whitespace trimming only. The previous strict behavior remains available via `NormalizeStrictCode` and the `cbc.StrictCode` validator.

### Added

- `norm`: new package providing registered, reflective normalization — `norm.For`, `Register`/`RegisterWithGuard`, and a single-pass engine that applies matching normalizers across the document graph.
- `tax`: approved external-addon registry (`tax.RegisterApprovedAddon`, `tax.ApprovedAddons`) — addon keys implemented in separate modules are recognised as valid `$addons` values in the JSON Schema, though the implementing module must still be imported for `Calculate`/`Validate`. First entries: the French CTC keys and `sa-zatca-v1`.
- `pkg/examples`: reusable golden-test helpers (`Run`, `Convert`, `Sources`, etc.) so external addon and converter modules can test example documents with the same conventions as core.
- `net`: new package for GOBL Net remote verification using FQDN-based addresses, with `Address`, `Client.FetchPublicKey`/`VerifyEnvelope`/`VerifyAuthority`, and an `Authorities` registry.
- `head`: `Sign`/`Verify` methods on `Header`, a `Scope` signing payload field with `head.WithScope` option, unsigned `from`/`to` routing fields, and envelope-level fault ignoring for dropping rule fault codes during validation.
- `cbc`: new `URI` scalar type (generic `scheme:opaque` URI).
- `org`: `Endpoint` model and `Party.Endpoints` as the going-forward way to carry routing addresses; `org.Inbox` is retained for formats that still need it. The `eu/en16931` addon copies `peppol` inboxes into equivalent endpoints.
- `gobl.EndpointResolver`: documents implementing `FromEndpoint`/`ToEndpoint` have header `from`/`to` filled automatically during `Calculate()`; implemented by all `bill` document types with direction based on document type and tags.
- `bill`: document lifecycle support — new `bill.Status` model and `bill.Payment` advice/receipt types for clearance and lifecycle messages.
- `org`: new units with UN/ECE codes (`wk`, `yr`, `dl`, `kl`, `cg`, `lm`, `lft`, `pkt`, `bdl`, `blk`) and a `Symbol` field on unit definitions.
- `rules`: `is.OneOf` and `is.AnyOf` testers, plus `rules.Ignore` for by-code fault dropping.
- `tax`: `Addons.AddAddons` helper; `en16931.NormalizeTaxCombo` made public.
- `regimes/sa`: new tax regime for Saudi Arabia (ZATCA), including VAT identity validation and commercial-registration identities. The `sa-zatca-v1` e-invoicing addon lives in [`github.com/invopop/gobl.sa.zatca`](https://github.com/invopop/gobl.sa.zatca).
- `regimes/no`: new tax regime for Norway.
- `data/catalogues/cef`: Saudi Arabia VAT exemption codes (`VATEX-SA-*`).
- `bill`: added `other` delivery type for deliveries that don't fit standard categories.
- `pt-saft-v1`: delivery returns support — new `return` delivery tag, used alongside a regular delivery type, which sets the `GD` (Guia de Devolução) movement type extension; plus rules for delivery `preceding` references.
- `regimes/pt`: added `at-doc-code` stamp provider key for the AT document code.
- `br-nfe-v4`: NF-e invoice lines now require the `br-nfe-cfop` extension; new `sefaz-key`/`sefaz-auth` stamp constants in the BR regime.
- `es-tbai-v1`: added `es-tbai-regime` and `es-tbai-identity-type` extensions.

### Fixed

- `num`: `Amount` arithmetic now uses `math/big` internally, fixing silent `int64` overflows with values that have many significant digits.
- `norm`: normalization prunes `nil` entries from slices in the document graph, preventing panics in normalizers and validators that iterate them.
- `tax`: `CorrectionDefinition.Merge` deduplicates merged types, extensions, and stamps.
- `pt-saft-v1`: removed correction definition types already defined in the PT regime.
- `de`: corrected historical VAT rates and replaced the OECD source with official German government sources.

## [v0.403.0] - 2026-05-13

### Changed

- `pay`: **breaking**: `pay.Advance` renamed to `pay.Record` — a Record is a single payment event (means + amount + currency + optional date/percent/extensions) and is the shape used both for advances on invoices and for payment methods on payment documents. The previous names (`pay.Advance` and the transitional `pay.Method`) are **removed** with no aliases; consumers must update to `pay.Record`. The schema URL is now `https://gobl.org/draft-0/pay/record` (the previous `pay/advance` schema is gone). The `description` field is no longer required by validation (it was a poor fit for payment-document methods); contexts that need it should enforce it themselves. The `pay.Record.Grant` boolean field has been **removed** — FacturaE consumers should set the new `es-facturae-subsidy` extension (`"S"`) on the record's `ext` map instead.
- `bill`: **breaking**: `bill.Payment.Method` (`*pay.Instructions`) replaced by `bill.Payment.Methods` (`[]*pay.Record`) so a single payment document can record multiple methods with their own amounts and currencies (required for Portugal's SAF-T, among others). Documents that use the old singular `method` JSON field are migrated transparently via `UnmarshalJSON` into a single-element `methods` array. When exactly one method is present and its `amount` is zero, `Calculate()` auto-fills it from the document `Total`. Validation now also enforces that the sum of method amounts (converted to the document currency via `ExchangeRates` where needed) equals the document `Total` — partial payments must have method amounts that line up with the line totals being paid.
- `tax`: **breaking**: removed the `tax.ExtMap` type alias introduced in v0.402.0. `tax.Extensions` now wraps `cbc.CodeMap` directly, and `tax.ExtensionsOf` accepts a `cbc.CodeMap`. Callers should replace `tax.ExtMap{...}` with `cbc.CodeMap{...}`.

### Added

- `tax`: Added `CorrectionNormalize` callback type and `Normalize` field on `CorrectionDefinition` for addon-specific correction logic.
- `bill`: Added `CorrectionOptionsValue()` accessor on `Invoice` for use by correction normalizers.
- `cbc.CodeMap`: added `Lookup` method that returns the code matching a given key, falling back hierarchically to less specific keys.
- `pay`: added `MeansKeyCredit` and `MeansKeyDebit` qualifiers, enabling the `card+credit` and `card+debit` payment means. Adapted all addons mapping payment means to extensions to use the two new qualified means.
- `es-tbai-v1`: added `es-tbai-bi-activity` extension for the Bizkaia activity code (epígrafe) required for individual suppliers.
- `pt-saft-v1`: added rule to check that advance payment amounts on invoices are no less than 0 as required by the SAF-T spec.
- `regimes/es`: added `IRNR` (Impuesto sobre la Renta de no Residentes) tax category for non-resident income tax withholdings. Rates depend on the type of income and recipient, so they are supplied per invoice rather than predefined.
- `pay`: `pay.Record` gains `DirectDebit` and `Online` fields so it can fully describe any payment means recorded on a payment document. Its `Normalize` method now accepts `tax.Normalizers` and threads them through to the means-specific nested structs (`Card`, `CreditTransfer`, `DirectDebit`, `Online`) so addons can extend or transform those directly.
- `addons/es/facturae`: new `es-facturae-subsidy` extension (values `S`/`N`, matching the Spanish convention used by `es/sii` and `es/verifactu`) for flagging advance payments that come from a public grant or subsidy. Replaces the removed `pay.Record.Grant` boolean.
- `ar-arca-v4`: Type T tourism invoice support (WSCT) with new extension keys `ar-arca-tourism-type` and `ar-arca-tourism-item`.

### Fixed

- `ar-arca-v4`: Correction flow now uses `CorrectionNormalize` to properly route doc-type to the invoice and copy original extensions to preceding.
- `es-verifactu-v1`: Migrated doc-type extension routing from normalizer hack to `CorrectionNormalize`.
- `es-sii-v1`: Migrated doc-type extension routing from normalizer hack to `CorrectionNormalize`.

- `bill`: payment line validation now correctly rejects an `amount` greater than `payable - advances` when advances fully cover the payable, instead of falling through to a misleading "due must be zero or positive" error on the calculated `due` field.

## [v0.402.0] - 2026-04-30

### Changed

- `addons/pl/favat`: Moved supplier tax ID code requirement from the PL regime to the pl-favat addon.
- `bill`: removed the default exchange-rate / regime-currency conversion check; addons now enforce currency convertibility where required.
- `addons`: **breaking**: rule fault codes no longer include the addon version segment. `GOBL-AR-ARCA-V4-BILL-INVOICE-24` is now `GOBL-AR-ARCA-BILL-INVOICE-24`. Generated rule files in `data/rules/` are likewise unversioned (`ar-arca.json`, not `ar-arca-v4.json`). Each addon package now exposes a `Key` constant for the unversioned family; version constants such as `V4` are derived from it. Assertion IDs are now guaranteed stable across versions of an addon family — preserved rules keep their numeric IDs on version bumps, and an ID must never be reassigned to a different rule. Consumers pinning fault-code strings should drop the version segment.
- `tax`: **breaking**: `tax.Extensions` is now an immutable struct wrapping an unexported map, replacing the previous `map[cbc.Key]cbc.Code` type alias. JSON output is now deterministic — keys are emitted in alphabetical order. All mutation methods (`Set`, `SetIfEmpty`, `SetOneOf`, `Delete`, `Merge`, `Clean`) clone the underlying map and return a new instance, so callers must assign the result (`x.Ext = x.Ext.Set(...)`); the old "Set on nil gets silently lost" footgun no longer exists. New helpers: `tax.MakeExtensions()`, `tax.ExtensionsOf(tax.ExtMap{...})`, `tax.ExtMap` alias for `map[cbc.Key]cbc.Code`, plus `Clone`, `Keys`, `All` (iter.Seq2), `IsZero`, and `Len` methods. Struct-field tags changed from `json:"ext,omitempty"` to `json:"ext,omitzero"` (requires Go 1.24). Validation guards that previously type-asserted `value.(tax.Extensions)` should use `tax.ExtensionsFromValue(val)`, which also accepts the `*tax.Extensions` the rules framework now produces for struct-typed fields. The `tax.CleanExtensions(em)` free function has been removed; use `em.Clean()`.
- `cbc`: `cbc.Meta` JSON output is now deterministic — keys are emitted in alphabetical order via a custom `MarshalJSON`. Type definition is unchanged (still `map[cbc.Key]string`), so indexing, `len`, `range`, and `make` continue to work as before.

### Added

- `currency`: new `CanConvertTo` test that will ensure a document has or can convert to the provided currency.
- `addons/es/verifactu`: Country is now required on customer identities when the identity type is not NIF-VAT (02).
- `cbc`: `Meta.Keys()`, `Meta.Values()`, and `Meta.All()` (iter.Seq2) for ordered iteration over meta entries.

### Fixed

- `rules`: Anonymous embedded struct fields are now also checked from the parent.

## [v0.401.0] - 2026-04-17

### Changed

- `addons/pl/favat`: Customer tax ID no longer required for FA(3) invoices. Polish NIP code still validated when a customer tax ID is present.
- `schema`: `Object` model will now handle anonymous or undefined schemas and simply pass through the data. This is useful for complementary schema implementations that are very domain specific and cannot easily be included inside GOBL.
- `pkg/api`: HTTP API handler promoted from `internal/api` to a public package so external projects can embed and compose it. `NewHandler` now accepts functional options (`WithMCP`, `WithFavicon`, `WithRoutes`) and exports helpers (`WithETag`, `WriteJSON`, `WriteError`, `WriteRawJSON`, `VersionPrefix`) for custom route handlers.
- `internal/ops`: Renamed from `internal/cli` to better reflect its role as the operational layer shared by the API, CLI, MCP server, and WASM. `internal/iotools` merged in as an unexported helper.

### Added

- `bill`: Status model added for dealing with special billing events.
- `cal`: `Timestamp` model for dealing with precise times.
- `.github/workflows/release.yaml`: `repository_dispatch` step notifying [gobl.dev](https://github.com/invopop/gobl.dev) when a new GOBL version is tagged.

### Removed

- `internal/api`: Built-in web editor UI and its assets; the editor now lives in the [gobl.dev](https://github.com/invopop/gobl.dev) repository, which consumes `pkg/api` directly.
- `fly.toml`, `.github/workflows/deploy-api.yaml`: API deployment is now handled by the gobl.dev repository. The `Dockerfile` is retained for general-purpose GOBL CLI container builds.

## [v0.400.0] - 2026-04-15

Final release of the rules based changes.

## [v0.400.0-rc2] - 2026-04-14

### Added

- `rules`: `NewSet` function for standalone use of rule sets with namespaced error codes, without requiring global registration.
- `rules`: `Set.Validate` now accepts optional `WithContext` values for context-aware guards.

### Changed

- `rules`: `Set.Name` field replaced with `Set.Package` (set by `Register`) and `Set.Object` (set by `For`).
- `rules`: `Register` and `RegisterWithGuard` first parameter renamed from `name` to `pkg` for clarity.
- `rules`: Input sets are now cloned internally by `Register`, `RegisterWithGuard`, and `NewSet`, so the same `For` output can be safely reused.

## [v0.400.0-rc1] - 2026-04-13

Major GOBL release: migrating from the old validation methods to the new "rules" package. This is a very significant change and solves one of the most frequently requested features in GOBL, the ability to know what validations and checks will be performed on the data before they are applied. Now every validation is assigned a specific unique reference code that allows them to be easily identified. The rules package is designed to be useable in any project, not just GOBL, so we're hoping to see in broader use through all the systems that depend on GOBL as an alternative to other validation packages.

In addition, the "serve" CLI command has been improved to offer a self-hosted version of the GOBL Builder and API that includes support to use as an MCP (model context protocol) server.

### Added

- `rules`: new package to help define validation rules and execute them on top of any object.
- `cmd/gobl`: MCP server support via `gobl mcp` CLI command using stdio transport.
- `internal/api`: New framework-free HTTP API package replacing the previous Echo-based serve handler, with versioned route prefix (e.g. `/v0/build`).
- `internal/api`: Built-in web editor UI served at the root path.
- `internal/api`: OpenAPI spec served at `/v0/openapi.json`.
- `internal/api`: MCP over Streamable HTTP endpoint at `/v0/mcp`.
- `internal/api`: New endpoints for regime, addon, and schema lookups (`GET /v0/regimes`, `/v0/addons`, `/v0/schemas`).
- `internal/api`: ETag-based caching for static reference data, CORS, and request timing middleware.
- `schema`: `BundleSchema` function to produce self-contained JSON Schema documents with all transitive dependencies inlined.

### Removed

- `mx`/`co`: Tax Identity Zone migration removed.
- `cmd/gobl`: Removed Echo framework dependency from the serve command.
- `cli`: No longer provides HTTP error codes, only keys are used now.

### Changed

- `cmd/gobl`: `serve` command now uses the new `internal/api` handler instead of inline Echo routes.
- `tax`: `Extensions.Values()` now returns codes in deterministic sorted order.
- `schema`: JSON Schemas updated to include package names in models, i.e. `bill.Invoice` vs `Invoice`.

## [v0.309.0] - 2026-04-01

### Added

- `bill`: `Point` field on `Tax` to define the tax point date (issue, delivery, payment).
- `eu-en16935-v2017`: Exemption reason notes (BT-120)
- `bill`: `Tax` now includes specific Note field (`tax.Note`).
- `eu-en16931-v2017`: BR-32 validation requiring taxes on document-level discounts.
- `pl-favat-v3`: Tax combos with a non-Polish country are normalized as outside scope (category 8).
- `br-nfse-v1`: NBS extension for service classification codes.

### Removed

- `pl-favat-v3`: Preceding no longer required when it is a credit note.

### Changed

- `tax`: Update scenarios to use `tax.Note` instead of `ScenarioNote`.
- `bill`: `Invoice.Invert()` returns an error if the invoice has the `bypass` tag.
- `num`: `AmountFromString` now limits precision to 18 significant digits.
- `tax`: Added `$defs` and `$refs` to the `tax.RegimeCode` JSON schema.
- `es-tbai-v1`: Customer validation now only required for non-simplified invoices.

### Fixed

- `tax`: Fixed `Since` date comparison to be inclusive.
- `gr-mydata-v1`: Corrected exemption codes 3 and 4 mapping to `outside-scope`.
- `gr-mydata-v1`: Fixed panic on `other` type invoices without `bill.Tax`.
- `gr`: Corrected key for the reduced island tax rate.
- `bill`: Payment Line tax always calculated.

## [v0.308.0] - 2026-02-17

### Added

- `pt-saft-v1`: Added correction definitions

- `fr-ctc-v1`: French CTC Flow 2 B2B e-invoicing addon
- `fr`: SIREN and SIRET identity types format validation
- `org`: New note keys: `payment-method` and `payment-term`

### Removed

- `pkg/template`: removed as no longer used.

### Changed

- `eu-en16931-v2017`: Identity normalization now supports type-based identities
- `dk`: Updated CVR identity to use Type instead of Key

### Fixed

- `bill`: Invoice, Order, Payment, and Delivery now normalize Notes fields
- `bill`: Invoice and Order now normalize Attachments fields

## [v0.307.0] - 2026-01-27

### Added

- `dk`: Added the Danish regime
- `de`: Added support for NW Steuernummer
- `pl-favat-v3`: Added Poland FAVAT V3 addon

### Fixed

- `l10n`: `UnionDef` method `HasMemberOn` now correctly handles empty codes

## [v0.306.0] - 2026-01-19

### Changed

- `bill`: `Line` and `SubLine` now normalize negative item prices to quantity.
- `org`: `Item` requires zero or positive price.

### Added

- `head`: `Link` support for category and improved file support.
- `pt-saft-v1`: Add new exemption codes (M44, M45, M46)

## [v0.305.1] - 2026-01-09

### Fixed

- `eu-en16931-v2017`: Allow 0 item prices.

## [v0.305.0] - 2026-01-08

### Added

- `ar-arca-v4`: Added initial Argentina ARCA addon.
- `eu-en16931-v2017`: Added check for negative prices.
- `br-nfse-v1`: Add extensions for IBS/CBS tax determination (RTC)
- `br`: Add CBS and IBS tax categories
- `gr-mydata-v1`: New charge types: fees, stamp duties and other taxes.

### Removed

- `eu-en16931-v2017`: Removed constraint for payment terms in Credit Notes.
- `bill`: `LineDiscount` and `LineCharge` no longer return an error when the amount is 0.

## [v0.304.0] - 2025-12-10

### Added

- `bill`: Add replicate logic to payments, orders and deliveries.
- `tax`: `Tags.RemoveTags()` method for removing tags from a list.
- `es-verifactu-v1`: Bill Lines require at least one of the main tax categories.
- `org`: `Item` now defines `services` and `goods` as predefined options, required by some formats/regimes.
- `org`: `Identity` has a `scope` field for defining where an identity should be used, such as for tax or legal purposes.
- `es-sii-v1`: Added initial Spain SII addon.

### Changed

- `bill`: Refactor replicate logic to rely on calculations to set default values.

### Fixed

- `es-verifactu-v1`: Simplified invoices no longer require a tax ID.

### Removed

- `org`: `Attachment.Name` field is no longer required.
- `it-sdi-v1`: removed IBAN length validation.

## [v0.303.0] - 2025-11-17

### Added

- `org`: `Identity` now has `gln` as a possible Key.
- `eu-en16931-v2017`: `Identity` normalization adds iso scheme codes extension for certain keys.
- `ar`: Argentine regime
- `it-sdi-v1`: Add Italian phone number validation and normalization
- `it-sdi-v1`: Add validation for IBANs.

### Removed

- `pay`: Removed terms.Detail in favour of terms.Notes

### Fixed

- `eu-en16931-v2017`: Remove address constraint for all parties, keep for Supplier and Customer.
- `be`: Update regex to account for new VAT numbers starting with 1.

## [v0.302.1] - 2025-10-31

### Fixed

- `l10n`: union will now check alternative country codes: fixes issue with GR and EL codes in the EU.

## [v0.302.0] - 2025-10-29

### Added

- `co`: Add new INC tax defenition.
- `sg`: Singaporean regime
- `tax`: `keys` for GST
- `bill`: `Line` with `seller` property, to be used in Mexico.
- `org`: `DocumentRef` supports the `schema` field.
- `se`: Swedish regime.
- `luhn`: package for handling luhn Mod10 calculations.
- `br-nfe-v4`: added Brazil NF-e addon for NF-e and NFC-e documents
- `regimes/ie`: Irish regime.

### Fixed

- `eu-en16931-v2017`: fixed issue with payment details when due is zero

### Removed

- `es-verifactu-v1`: validation to prevent forbidden characters in names.
- `org`: `Attachment.data` field removed in favour of URL. We don't believe that embedding binary data inside a JSON object is aligned with the objectives of GOBL to be lightweight and easy to use.

### Changed

- `it-sdi-v1`: Updated mapping of exemption (natura) codes to reflect CIUS mapping guide.

## [v0.301.0] - 2025-10-03

### Added

- `it-sdi-v1`: added validation for name and persons so that at least one is set.
- `eu-en16931-v2017`: Add missing scenario for self billing credit notes.
- `es-verifactu-v1`: validation to prevent forbidden characters in names.

### Changed

- `eu-en16931-v2017`: Add missing Business Rules with labels at implementation level.
- `de-xrechnung-v3`: Add missing validation from CIUS.
- `fr`: Add identity validation and normalization.
- `it-sdi-v1`: Modify address validation to accept postbox.
- `bill`: support for `bypass` tag, to prevent billing total calculations (experimental).
- Updated normalizer ordering so that inside fields/objects are processed before the parent object

### Removed

- `pt`: migrations for Zone, no longer needed

### Fixed

- `pt-saft`: minimum exemption note length corrected to 6 characters

## [v0.300.2] - 2025-09-18

### Added

- `org`: `Item` - `images` field for storing links to images of the item.
- `it-sdi-v1`: added fund contributions via charges and validation for despatch (delivery documents)
- `it`: added new tax category for `CP` to handle code `RT06` for retained taxes
- `pt-saft-v1`: positive quantity validation
- `pt-saft-v1`: tax rate normalization to prevent rate extension and percent mismatches
- `pt-saft-v1`: exemption note text length validation

### Removed

- `es-verifactu-v1`: removed preceding validations for credit notes and `F3` invoice type

### Fixed

- `es`: IGIC now uses VAT keys
- `bill`: fixed zero-percent handling in charges and discounts

## [v0.300.1] - 2025-09-12

### Fixed

- `gr-mydata-v1`: Fix incorrect VAT rate mapping.

## [v0.300.0] - 2025-09-11

### Fixed

- `tax`: Combo `exempt` rate will be migrated to `key`. Addons need to handle specific migrations.
- `pt-saft-v1`: fixed `exempt` rate handling.
- `it-sdi-v1`: fixed `exempt` rate handling.

## [v0.300.0-rc2] - 2025-09-09

### Added

- `pt-saft-v1`: added extensions to handle integration of documents (other systems, manually issued or recovered)

### Changed

- `pt`: added comprehensive validations to regime
- `pt-saft-v1`: added comprehensive validations to addon

- `cbc`: new `NormalizeString` method to help clean texts used throughout GOBL to trim whitespace and remove invalid or nil UTF-8 characters.
- `tax`: `Combo`: removing migration of `exempt` `rate` field to `key`, so as not to make assumptions about manually assigned extensions.
- `pl`: moved to new addon `pl-favat-v2` - only basic implementation at this time to remove restrictions on regime, expect more changes in future.

### Fixed

- `mx`: normalize codes with `MX` code at the beginning
- `es-verifactu-v1`: correct `N2` operation code scenario

## [v0.300.0-rc1] - 2025-09-02

**IMPORTANT**: Significant refactor of tax combo handling with the addition of tax "keys" that help identify the sub-classification of a tax, specifically VAT, ensuring that they can be correctly mapped.

Unmarshalling JSON GOBL documents will be migrated automatically to the new structure, including any rate tags or addon extensions, but consuming may require changes if using the tax combo `rate` property.

### Added

- `tax`: `Combo` now includes a `key` field with VAT values taken from the EN16931. We've tried to normalize all common use-cases from the `rate` field, so no changes should be required.
- `br`: added retained taxes CSLL, INSS and IRRF
- `tax`: added support for `informative` tax categories that will be calculated and reported but will not affect the invoice totals.
- `br`: made ISS an informative tax

### Fixed

- `fr`: handle exception cases in Tax Identity Codes.

### Changed

- `tax`: renamed `standard` rate to `general` to more closely reflect usage and differentiate from new `standard` key using the `Combo`.
- `pt-saft-v1`: moved exemption notes to line-level and added validations

## [v0.220.6] - 2025-08-12

### Changed

- `org.Party`: avoid panic when regime's normalizer is not present
- `br`: set missing normalizer in regime definition
- `tax`: `Normalizers()` method in `RegimeDef`

### Added

- `br`: tax identity validation for CPF code.

## [v0.220.5] - 2025-07-21

### Changed

- `pt-saft-v1`: restore generic notes for M99 and M19 exemption codes for backwards compatibility.

## [v0.220.4] - 2025-07-17

### Added

- `es`: tax identity codes for nationals will be zero padded.

### Changed

- `es`: refactored tax identity code checks for easier re-use, removed old specific errors and replaces `DetermineTaxCodeType` method with `TaxIdentityKey`.
- `es`: removed old tax identity zone check.

### Fixes

- `bill`: Correcting `ConvertInto` to handle item level currency values.

## [v0.220.3] - 2025-07-15

### Added

- `tax`: `Identity#InEU` method for checking if Identity is in the EU on a specific date.

### Changed

- `es-verifactu-v1`: refining copy related to identity handling.

## [v0.220.2] - 2025-07-14

### Added

- `co-dian-v2`: added `co-dian-fiscal-responsibility` extension for suppliers and customers

### Changed

- `es-verifactu-v1`:
  - Refining customer validation to support Tax ID or identity with extension.
  - New `replacement` tag to use when simplified invoices are replaced with a complete version.
  - Setting credit-note default document type to `R1` if not set in correction process.
  - Improved extension documentation and usage.

## [v0.220.1] - 2025-07-09

### Fixes

- `tax`: Correcting `$tags` JSON Schema properties from OneOf to AnyOf.

## [v0.220.0] - 2025-07-09

### Added

- `bill`: `Ordering` now includes an `issuer` field.
- `es/verifactu`: Support for `es-verifactu-simplified-art7273` and `es-verifactu-issuer-type` extensions.

### Changed

- `bill`: All invoices will now have a default set of `$tags` that can be used.

## [v0.219.0] - 2025-07-08

### Changed

- `es-verifactu-v1`: `[]*org.Note` validation will check the note's length if `key=general`
- `pt-saft-v1`: adapted and additional validations for the new `bill.Payment` structure
- `pt-saft-v1`: updated `pt-exemption-code` extension list and related scenarios to use the texts complaint with the regulations.
- `fr-choruspro`: `bill.Line` `quantity` field will now be normalized to four decimal places.

### Added

- `mx-cfdi-v4`: Validate price greater than 0.
- `it-sdi-v1`: Validate names and addresses contain only latin characters as required by SDI.
- `it-sdi-v1`: Payment means now support `online` key as a card payment.
- `org`: `Unit` additional standard units.
- `es/verifactu`: map identity keys for specific codes.
- `org`: `Person`: new `key`, `addresses`, and `identities` properties.

## [v0.218.0] - 2025-06-12

### Changed

- `bill`: `PaymentLine` will recalculate tax totals based on proportional amounts paid per-line, alongside the total advances and amount due.
- `bill`: `PaymentLine` removed the `debit` and `credit` fields which were confusing, especially alongside the advances. Please now use the `refund` flag.
- `bill`: `Payment` will check the line document's currency and require an exchange rate if different from the document's.
- `bill`: `Payment` `tax` field is no longer supported, we assume convertors will deal with tax for each payment line.
- `fr`: Removed unnecessary length check when validating the SIREN.

### Added

- `bill`: `PaymentLine` includes a `refund` boolean to indicate flow of funds, and impacts the `Payment`'s total potentially making it negative.
- `org`: `DocumentRef` now includes a `payable` property.
- `bill`: `PaymentLine` includes `description`, `installment`, `payable`, `advances`, `due`, and `tax` properties.
- `mx-cfdi-v4`: Define payment method in document.
- `fr-choruspro-v1`: Created addon for Chorus Pro to handle invoice types and identity schemes

## [v0.217.1] - 2025-06-02

### Fixed

- `tax`: Simple `Normalize` method support.

## [v0.217.0] - 2025-06-02

### Changed

- `mx`: updated examples to use postcodes in the central timezone (most common)
- `cbc`: Code: allow `,` (comma) as separator.
- `org`: Telephone normalized and format restrictions removed.

### Fixed

- `es-verifactu-v1`: only validate presence of tax in preceding rows for corrective types.
- `org`: normalizing Item Ref field.

## [v0.216.3] - 2025-05-20

### Changed

- `tools`: removed as considered too opinionated for other projects using GOBL.
- `org`: normalize inboxes with the `peppol` key, splitting participant ID between scheme and code.

### Fixed

- `cal`: JSON Schema pattern for time.

## [v0.216.1] - 2025-05-20

### Added

- `regimes`: template.
- `tools`: explicit dependency for golangci-lint via tools.go.
- CONTRIBUTING.md file.

### Changed

- `num`: improved `MakePercentage` documentation.

### Fixed

- `es`: small typo in the description for simplified scheme description.
- `it-sdi-v1`: Do not enforce Italian postcode format on foreign addresses.

## [v0.216.0] - 2025-05-12

### Added

- `bill.Line`: Add extensions to line.
- `it-ticket-v1`: Stamp key for document number added and void document number.
- `it-ticket-v1`: Extension for customer lottery code.
- `it-ticket-v1`: Add line extension for line ID that will be issued by the AdE.
- `it-ticket-v1`: Add corrections to addon with document number stamp.
- `tax`: Totals now have public `Round` method.

### Fixed

- `bill`: Rounding _before_ payment calculations.
- `tax`: Rounding bug in totals calculations.
- `it-sdi-v1` : Removed `isItalian` check on customer address

## [v0.215.0] - 2025-04-28

### Changed

- `bill`: `Totals` now separates retained from indirect taxes, with a new `RetainedTax` field applied between the `TotalWithTax` and `Payable` amounts.
- `tax`: `Totals` will now calculate sum with separate `Retained` amount.

### Added

- `bill`: Support for `issue_time` field, which will be updated automatically if provided with a zero value. Nil issue times will always be ignored.
- `bill`: Payment will now set issue date automatically, alongside issue time if provided.
- `mx-cfdi-v4`: Support for "Global" B2C invoice reporting that group together B2C sales into a single document.
- `mx-cfdi-v4`: Automatically set the `issue_time` if not already provided.
- `tax`: `ExtensionsRequireAllOrNone` validation rule.
- `es-verifactu-v1`: validation for export exemption codes.
- `tax`: `ExtensionsExcludeCodes` validation rule.

### Removed

- `tax`: `ExtensionsHas` usage should be replaced with `ExtensionsRequire` validator.

## [v0.214.1] - 2025-04-09

### Fixed

- `es-tbai-v1`: removing series presence check

## [v0.214.0] - 2025-04-09

### Added

- `bill`: `Ordering` with `cost` code for accounting.
- `it-sdi-v1`: Normalize address codes with 0 padding.
- `eu-en16931-v2017`: Validating inboxes.
- `org`: `Inbox` now with `scheme` field.

### Fixed

- `dsig`: Upgraded signing packages.

## [v0.213.0] - 2025-03-25

### Added

- `it-sdi-v1`: validation for non latin and latin-1 characters in item names.
- `pt-saft-v1`: support for stock movements (from `bill.Delivery`) and work documents (from `bill.Invoice` and `bill.Order`)
- `tax`: Regime Definition now supports a primary `TaxScheme` property for usage in converting to other formats.
- `tax`: `Identity` now supports an override `Scheme` field and `GetScheme` method that will fallback to the Regime's tax scheme default.

### Changed

- `bill`: line rounding will now check for nil item and nil item price.
- `bill`: `code` field now "recommended" in Order, Delivery, Invoice, & Payment schemas, but should not raise JSON Schema warnings. Validation will continue to fail when signing.
- `bill`: more sub-schemas published for re-use by main document schemas.

## [v0.212.1] - 2025-03-11

### Changed

- `bill`: reverting back to maintaining precision in line totals for `precise` rounding for consistency with old data. Use `currency` rounding for compatibility with EN16931 specs.
- `bill`: line sum rounded to currency precision in `currency` rounding.

## [v0.212.0] - 2025-03-10

Significant refinements to rounding and clarifying the naming for more clarity and widespread usage.

### Added

- `it-ticket-v1`: implemented addon for AdE e-receipt format
- `bill`: line discount and charge `base` property, to use instead of the line sum in order to comply with EN16931.
- `bill`: line Charge support for Quantity and Rate special cases for charges like tariffs that result in a fixed amount base on a rate, like, 1 cent for every 100g of sugar.

### Changed

- `bill`: line totals will be rounded to currency precision for presentation only
- `bill`: document Discount and Charge base and amounts always rounded to currency's precision
- `bill`: line Discount and Charge base and amounts always rounded to currency's precision
- `tax`: renamed rounding rules `sum-then-round` to `precise`, and `round-then-sum` to `currency`, to more accurately reflect their objectives.
- `bill`: `currency` rounding rule implies that line totals will be calculated with the currency's precisions, bringing closer alliance with EN16931 requirements.

## [v0.211.0] - 2025-02-28

Another significant release that adds more documents related to the order-to-payment billing flows, and renames the "Receipt" document to simply "Payment". There are now 4 primary billing documents:

- Order
- Delivery
- Invoice
- Payment (renamed from Receipt)

Each document class has a subset of types to cover multiple situations. Its been tough, but we've tried to keep naming as simple and down to earth as possible so that every combination of document class and type should be easy to understand.

**NOTE:** the new billing document types are still considered experimental and subject to significant changes. Please use with caution.

### Added

- `bill`: `Delivery` document now supported.
- `bill`: `Order` document now supported.
- `bill`: `Payment` - `request` type now supported.
- `bill`: `Line` now includes a `breakdown` array of sub-lines that will be used to calculate the item's price, including individual discounts and charges. This effectively implements grouping, while maintaining compatibility with all other formats that do not support breakdowns.
- `bill`: `Line` new `substituted` array of sub-lines for informational purposes when the originally requested line could not be fulfilled, especially relevant for orders.
- `bill`: `Tax` includes `rounding` field to be able to override the tax regimes default rounding mechanism.
- `bill`: `CorrectionOptions` now includes `copy_tax` flag, and will automatically copy tax details from a previous document.
- `org`: `DocumentRef` includes `tax` property with the Tax Totals of a previous document.

### Changed

- `bill`: renaming `Payment` to `PaymentDetails`, and `Delivery` to `DeliveryDetails`, to make room for new document types.
- `bill`: renaming `Receipt` to `Payment`, and associated payment types to simply `advice` and `receipt`.
- `org`: `Item` price is now a pointer and optional, so that items without prices can be used in `bill.Order` and `bill.Delivery` documents. `bill.Invoice` continues to validate for the presence of an item's price, as expected.
- `bill`: `PaymentLine` `tax` property moved to the `document`.

### Fixed

- `pay`: `Terms`, replaced `NA` option with explicit `undefined` key, to avoid defining empty constants in JSON.

## [v0.210.0] - 2025-02-19

### Added

- `pt-saft-v1`: support for payments and receipts

### Changed

- `pt-saft-v1`: changed default unit to `one`
- `bill`: `Line` now incudes three new fields intended for greater EN16931 compatibility: `identifier`, `period`, `order`, and `cost`.
- `org`: `Attachment` new structure for dealing with attachments.
- `bill`: `Attachments` added to invoices.
- `eu-en16931-v2017`: addon now includes additional validation for attachment codes.

### Fixed

- `eu-en16931-v2017`: removing validation of advanced payment means extension.
- `pay`: `Card` fields now optional.
- `bill.Receipt`: fixed panic calculating receipts with no lines
- `bill.Receipt`: require code only to sign
- `bill.Receipt`: calculate line indexes

## [v0.209.0] - 2025-02-04

This significant release adds support for the new `bill.Receipt` schema, to be used to represent payments (sent from suppliers) and remittance advice (sent from customers). This is still in testing phases, so may still require significant changes.

### Added

- `bill`: new `Receipt` model, including `ReceiptLine`.
- `l10n`: support for unions, including filtering members by date.
- `l10n`: european union including members.
- `num`: `Negate` method in amounts and percentages.
- `fr-facturx-v1`: addon placeholder dependent on `eu-en16931-v2017`
- `de-zugferd-v2`: addon placeholder dependent on `eu-en16931-v2017`
- `pt`, `pt-saft-v1`: new extensions, normalizations and validations.
- `here`: package will now convert unescaped `~` to backticks in documents.
- `cbc`: `Source` type, for defining sources of data.
- `org`: Unit `one` for generic use-cases.

### Changed

- `tax`: (internal) tax total calculation moved to `Total` model from calculator.
- `num`: `Invert` now has deprecated warning.
- `tax`: `CalculatorRoundingRule` renamed to just `RoundingRule`
- `eu-en16931-v2017`: validate presence of item unit (BR-23).
- `eu-en16931-v2017`: improving validation of tax combos.
- `eu-en16931-v2017`: normalization with reasonable defaults for minimal invoices.

## [v0.208.0] - 2025-01-07

### Added

- `gr-mydata`: added `gr-mydata-other-tax` extension to set the category of other taxes in charges.
- `untdid`: 4451 - `untdid-text-subject` (Text Subject Qualifier) catalogue.

### Changed

- `org`: Moved `cbc.Note` to `org.Note` in order to include extensions.
- `tax`: using `ScenarioNote` instead of `cbc.Note` to avoid cyclic dependency issues.

## [v0.207.0] - 2024-12-12

### Added

- `es-verifactu-v1`: added initial Spain VeriFactu addon.
- `tax`: Extensions `Get` convenience method that helps when using extensions using sub-keys.
- `tax`: `ExtensionsExclude` validator for checking that extensions do **not** include certain keys.
- `tax`: `ExtValue.In` for comparing extension values.
- `bill`: `Tax.MergeExtensions` convenience method for adding extensions to tax objects and avoid nil panics.
- `cbc`: `Key.Pop` method for splitting keys with sub-keys, e.g. `cbc.Key("a+b").Pop() == cbc.Key("a")`.
- `in`: added Indian regime
- `cef`: catalogue for CEF VATEX reason codes.
- `untdid`: 1153 - `untdid-reference` (Reference Code Qualifier) and 7143 - `untdid-item-type` (Item Type Identification) extensions.

### Changed

- `tax`: renamed `ExtensionsRequires` to `ExtensionsRequire`, to bring in line with `ExtensionsExclude`.
- `cbc`: refactored `KeyDefinition` and `ValueDefinition` into a single `Definition` object that supports `key` and `code`.
- `tax`: removed `ExtValue` and replaced with `cbc.Code` which is now much more flexible.
- `tax`: Catalogue definitions now loaded from JSON source as opposed to Go code. This improves memory efficiency, especially when the source data is large.

### Fixed

- `bill`: corrected issues around correction definitions and merging types.
- `bill`: removed `Outlays` from totals.

## [v0.206.1] - 2024-11-28

### Fixed

- `org`: Party validation now working with regimes when defined.

## [v0.206.0] - 2024-11-26

### Added

- `ae`: added UAE regime
- `br-nfse-v1`: new extensions, validations & identities for the typical service note and supplier.

### Changed

- `es-tbai-v1`: always add `es-tbai-product` extension to items, indicating default value.

### Fixed

- `es-tbai-v1`: issue with preceding validation.

## [v0.205.1] - 2024-11-19

### Added

- `org`: `Address` includes `LineOne()`, `LineTwo()`, `CompleteNumber()` methods to help with conversion to other formats with some regional formatting.

### Changes

- `bill`: `Invoice` can now have empty lines if discounts or charges present.

### Fixes

- `ch`: Deleted Supplier validation (not needed for under 2300 CHF/year)
- `bill`: `Invoice` `GetExtensions` method now works correctly if missing totals [Issue #424](https://github.com/invopop/gobl/issues/424).

## [v0.205.0] - 2024-11-12

### Added

- `org`: `Address` now includes a `state` code, for countries that require them.
- `es-tbai-v1`: normalize address information to automatically add new `es-tbai-region` extension to invoices.
- `org`: `Inbox` now supports `email` field, with auto-normalization of URLs and emails in the `code` field.
- `currency`: Exchange rate "source" field.

### Changes

- Moved regime examples into single `/examples` folder.
- `org`: `Address`, `code` for the post code is now typed as a `cbc.Code`, like the new `state` field.

### Fixes

- `cal`: Fixing json schema issue with date times.

## [v0.204.1] - 2024-11-04

### Added

- `bill`: normalize line discounts and charges to remove empty rows.

### Fixed

- `tax`: identity code handling will skip default validation for specific countries that use special characters.

## [v0.204.0] - 2024-10-31

### Added

- `br-nfse-v1`: added initial Brazil NFS-e addon

### Changed

- `mx`: deprecated the `mx-cfdi-post-code` extension in favor of the customer address post code.
- New "tax catalogues" used for defining extensions for specific standards.
- `tax`: New "tax catalogues" used for defining extensions for specific standards.
- `iso`: catalogue created with `iso-schema-id` extensions.
- `untdid`: catalogue created with extensions: `untdid-document-type`, `untdid-payment-means`, `untdid-tax-category`, `untdid-allowance`, and `untdid-charge`.
- `eu-en16931-v2017`: addon for underlying support of the EN16931 semantic specifications.
- `de-xrechnung-v3`: addon with extra normalization for XRechnung specification in Germany.
- `pay`: Added `sepa` payment means key extension in main definition to be used with Credit Transfers and Direct Debit.
- `org`: `Identity` and `Inbox` support for extensions.
- `tax`: tags for `export` and `eea` (european economic area) for use with rates.
- `bill`: support for extensions in `Discount`, `Charge`, `LineDiscount`, and `LineCharge`.
- `bill`: specifically defined keys for Discounts and Charges.

- `tax`: rate keys can now be extended, so `exempt+reverse-charge` will be accepted and may be used by addons to included additional codes.
- `tax`: Addons can now depend on other addons, whose keys will be automatically added during normalization.
- `cbc`: Code now allows `:` separator.

### Removed

- `pay`: UNTDID 4461 mappings from payment means table, now provided by catalogues
- `bill`: `Outlay` has been removed in favour of Charges, we've also not seen any evidence this field has been used.
- `bill`: `ref` field from discounts and charges in favour of `code`.
- `tax`: Regime `ChargeKeys` removed. Keys now provided in `bill` package.
- `it`: Charge keys no longer defined, no migration required, already supported.

### Fixed

- `mx`: Tax ID validation now correctly supports `&` and `Ñ` symbols in codes.

## [v0.203.0] - 2024-10-21

### Added

- `br`: added basic Brazil regime
- `uuid`: SQL library compatibility for type conversion.
- `it-sdi-v1`: added `it-sdi-vat-liability` extension for EsigibilitaIVA.

### Fixed

- `bill.Invoice`: remove empty taxes instances.
- `tax.Identity`: support Calculate method to normalize IDs.
- `tax.Regime`: properly set regime when alternative codes is given.

## [v0.202.0] - 2024-10-14

### Changed

- `org.DocumentRef`: renamed `line` to `lines` that accepts an array of integers making it possible to define a selection of reference lines in another document as opposed to just one.

### Added

- `cbc.Code`: new `Join` and `JoinWith` methods to help concatenate codes.
- `it-sdi-v1`: added CIG and CUP identity type codes.
- `de`: added validation and normalization for tax identities (not VAT).

### Fixed

- `mx`: fixed panic when normalizing an invoice with `tax` but no `ext` inside.

## [v0.201.0] - 2024-10-07

### Fixed

- `es-tbai-v1`: added validation for presense of `series` and `general` notes in Invoices.
- `es`: moving invoice customer validation to the facturae and tbai addons.
- `it-sdi-v1`: fixing validation issue for payment terms with no due dates.

### Changed

- `pt`: reduced rate category for PT-MA was updated to reflect latest value of 4%
- `co-dian-v2`: moved from `co` tax regime into own addon.

## [v0.200.1] - 2024-09-30

### Fixed

- `pt`: moving invoice tags from saft addon to regime, ensure defaults present.

## [v0.200.0] - 2024-09-26

Another ~~significant~~ epic release. Introducing "add-ons" which move the normalization and validation rules from Tax Regimes to specific packages that need to be enabled inside a document to be used.

Tax Regimes are now also defined using the `$regime` keyword at the top of the document under the `$schema` and alongside `$addons` and `$tags`. This is a significant move with the aim of making the core GOBL project as flexible as possible, while allowing greater levels of validation and customization to be added as needed.

Another very significant internal change is around normalization. There is now a much clearer difference internally between `Calculate` and `Normalize` methods. Calculate methods are used when there is some type of math operation to perform, and normalize will simply clean the data as much as possible. The three key steps in order are: normalize, calculate, and validate.

Finally, the `draft` flag has been removed from the header, and much more emphasis has been placed on the signatures for validation. For example, the invoice's "code" property will only be required in order to sign the envelope.

(We've made a big jump in minor version numbers to clarify the extent of the changes.)

### Changed

- `head.Header`: Removed the `draft` flag. Instead envelopes must now be signed in order to activate additional validation rules such as requiring the invoice code, and allow "stamps" in the header.
- Renamed `Calculate` methods to `Normalize` and removed errors, to clearly differentiate between the two processes.
- `bill`: Moved tax `tags` to the invoice level `$tags` property.
- `tax`: Renamed `Regime` to `RegimeDef`.
- `tax`: Renamed `Category` to `CategoryDef`.
- `tax`: Renamed `Rate` to `RateDef`.
- `tax`: Renamed `RateValue` to `RateValueDef`.
- `mx`: local normalization, validation, and extensions moved to the `addons/mx/cfdi` package to use with the `mx-cfdi-v4` key.
- `es`: moved FacturaE and TicketBAI extensions to the `addons/es/facturae` and `addons/es/tbai` packages respecitvely.
- `pt`: moved SAF-T specific extensions to `addons/pt/saft`.
- `it`: moved SDI and FatturaPA extensions to `addons/it/sdi` with key `it-sdi-v1`.
- `gr`: moved MyDATA to `addons/gr/mydata`, key `gr-mydata-v1`.
- `bill.Preceding`: replaced with `org.DocumentRef`.
- `bill.Invoice`: Ordering now using arrays of `org.DocumentRef`.
- `bill.Invoice`: `series` and `code` now use `cbc.Code` and normalization instead of the independent invoice code.
- `cbc`: `Code` now allows spaces, dashes, and lower-case letters. Normalization will remove duplicate symbols.

### Added

- `tax`: `Regime` type now used to add `$regime` attribute to documents.
- `tax`: `Addons` type which uses the `$addons` attribute to control which addons apply to the document.
- `tax`: `Tags` type which adds the `$tags` attribute.
- `tax`: `Scenario` now has `Filter` property to set a code function.
- `tax`: `AddonDef` provides support for defining addon extension packs.
- `gr`: `gr-mydata-invoice-type` extension with related tags and scenarios.
- `org`: `DocumentRef` consolidates references to previous documents in a single place.
- `bill`: invoice type option `other` for usage when regular scenarios do not apply.

## [v0.115.1] - 2024-09-10

### Fixes

- `tax`: totals calculator was ignoring tax combos with rate and percent, when they should be classed as exempt.

## [v0.115.0] - 2024-09-10

This one is big...

Significant set of changes around Scenario handling. Scenarios defined by tax regimes can now set tax extensions at the document level automatically. The objective here is to move away from external projects using scenario summaries directly, and instead use the absolute values set in the document.

For example, the document format and type in Italy are now set inside the extensions and can be overriden if needed manually. This will be especially important when receiving and converting invoices into GOBL from external formats; its much easier to set specific values than trying to determine the appropriate tags.

Also included is support for defining the country in tax combos, making it possible for taxes from a customers country to applied directly if needed. Typical use case would be for selling digital goods into or between EU states for B2C customers.

Invoices in GOBL can now also finally produced for any country in the world, even if not explicitly defined inside the tax regimes.

### Changed

- `bill.Invoice`: `customer` can now be empty by default, the `simplified` simplified tag will have no effect on the document unless used by regime scenarios.
- `bill.Invoice`: using the `customer-rates` tag will now automatically copy the customer's country code, if available, to the individual tax combo lines.
- `tax`: moved `NormalizeIdentity` method from the regimes common package so that it can be applied to all tax IDs, regardless of if they have a regime defined or not.
- `pt`: VAT rate key is now optional if `pt-saft-tax-rate` is provided.
- `gr`: simplified validation to use tax categories.
- `it`: always add `it-sdi-fiscal-regime` to Invoice suppliers.
- `it`: renamed extension `it-sdi-retained-tax` to `it-sdi-retained`, now with validation on retained taxes.
- `it`: renamed extension `it-sdi-natura` to `it-sdi-exempt`.
- `bill.Invoice`: deprecated the `ScenarioSummary` method, as tax regimes themselves should be using extensions to apply all the correct data to a document up front.
- `mx`: scenarios will now copy the document and relation types to the tax extensions.
- `cbc`: consolidated "keys" and "codes" lists from key definitions into a single values array.
- `gr`: switched to use the new `round-then-sum` calculation method
- `tax.Combo`: rates when defined will always update the combo.
- `bill.Invoice`: tax tags will always cause scenarios to update the document.
- `es`: support for `facturae` tag which will correct set local extensions instead of using scenario summary codes.

### Added

- `tax`: `Combo` now supports a `country` field.
- `tax.Category`: added `Validation` method support for custom validation of a tax combo for a specific tax category.
- `tax.Scenario`: added "extensions" to be able to automatically update document level extensions based on the scenario detected.
- `it`: added `ExtKeySDIDocumentType` as an extension that will be automatically included according to the scenario.
- `it`: now adding `ExtKeySDIFormat` value to document instead of just referencing from scenarios.
- `cbc.Note`: now provides `SameAs` method that will compare key attributes, but not the text payload. This is now used in Schema Summaries.
- `bill.Line`: added `RequireLineTaxCategory` validation helper method.
- `cbc`: added new `ValueDefinition`.
- `gr`: added "Income Classification" extensions.
- `tax.TotalCalculator`: now supports `round-then-sum` as an alternative to the default `sum-then-round` calculation method to meet the requirements of regimes like Greece.

### Removed

- `tax.Category`: removed `RateRequired` flag, regimes should instead should help users determine valid extensions (eg. PT and GR).
- `cbc`: removed `CodeDefinition`.

### Fixed

- `tax.Scenario`: potential issue around matching notes.
- `tax.Set`: improved validation embedded error handling.

## [v0.114.0] - 2024-08-26

### Changed

- `org.Name`: either given **or** surname are required, as opposed to both at the same time.

## [v0.113.0] - 2024-08-01

### Added

- `head`: validation rule to check for the presence of stamps
- GR: support for credit notes

## [v0.112.0] - 2024-07-29

Significant set of small changes related to renaming of the `l10n.CountryCode` type. The main reason for this is an attempt to reduce confusion between regular ISO country selection, and the specific country codes used for tax purposes. Normally they coincide, but exception cases like for Greece, whose ISO code is `GR` but use `EL` for tax purposes, or `XI` for companies in Northern Ireland, mean that there needs to be a clear selection.

### Changed

- CO: improved regime's documentation
- `l10n`: split "CountryCode" into "ISOCountryCode" and "TaxCountryCode", for the two explicit use-cases.
- `l10n`: renamed `CountryDefinitions` variable to `Countries()` method.

### Added

- Code coverage report (still a lot to improve there!)
- GR: support for simplified invoices
- `l10n`: ISO and Tax lists of country definitions available, e.g. `l10n.Countries().ISO()`
- `tax`: support for alternative country codes
- `tax`: Scenarios now handle extension key and value for filtering.
- PT: exemption text handling moved to scenarios.

### Upgraded

- [invopop/validation](https://github.com/invopop/validation) - upgrade to latest version with nil pointer fix.

### Fixed

- GR: fixed certain tax combos not getting calculated by the regime

## [v0.111.1] - 2024-07-25

### Added

- `org.Address`: recommended fields added

### Changed

- `org.Address`: `locality` no longer required.

## [v0.111.0] - 2024-07-24

### Added

- Including `recommended` array in more JSON Schema objects.
- `bill.Invoice`: validation and changes around acceptance of simplified invoices with customer name. A customer without a tax ID now implies that a name is also not required.
- `uuid`: Compact Base64 encoding and decoding of UUIDs for compact URLs.
- `head`: New `Link` model for associating Envelopes with static URLs.
- `head.Header`: Link array in addition to stamps.
- PT: support for debit notes
- PT: validations for debit and credit notes

### Changed

- CO: renamed credit and debit extension names to fit in UIs.
- `org.Party`: `name` is now optional, but recommended.

### Fixed

- `org.People`: `name` is now correctly validated.

## [v0.110.2] - 2024-07-23

### Added

- `org.Person`: now has `label` field.

### Changed

- `org`: Refining availability of `label` field.

## [v0.110.0] - 2024-07-23

Multiple version upgrade after merging the [gobl.cli](https://github.com/invopop/gobl.cli) project directly here instead.

### Added

- CLI: move the command line interface and wasm binary support directly into GOBL.

## [v0.83.0] - 2024-07-23

### Added

- CO: support debit notes with additional validations for required reason extensions.

### Changed

- CO: renaming `co-dian-correction` code to `co-dian-credit-code` while also adding `co-dian-debit-code` to extensions.
- CO: support debit notes
- CO: updated validation for simplified invoices
- GR: renamed greece country code to `EL` to reflect local naming in tax code, package still named `gr` for ease of use.
- l10n: extension countries like EL, XI, EU for special tax cases
- l10n: country definition extension flag to be able to filter ISO codes

### Fixed

- IT: Company fiscal code can be the same as the VAT code.

## [v0.82.0] - 2024-07-19

### Added

- `bill.Invoice`: experimental `ConvertInto` method to convert the invoice's amounts from one currency into another.
- DE: support for "de-tax-number" identity which can be used instead of regular tax ID code inside Germany.
- DE: "simplified" tax tag removes requirement for supplier tax identification.

## [v0.81.0] - 2024-07-17

### Added

- `tax.Regime`: added new "Identity Keys" definition.
- IT: `it-sdi-format` extension added with the two main document formats in Italy: `FPA12` and `FPR12` (default for B2B/C if none assigned).

### Changed

- `tax.Identity`: deprecated the `type` field, and directly removed the `uuid` and `meta` fields which no longer make sense here.
- `tax.Regime`: standardised naming around key definitions to always include `_keys` as suffix.
- IT: moved fiscal code (codice fiscale) from the `org.Party` Tax ID to the Identities array with the specific key `it-fiscal-code`. This implies that invoices can now be issued with **both** a VAT code (partita IVA) and a fiscal code (codice fiscale).
- IT: data will be normalized automatically to move the fiscal code from the tax ID to the identities array.
- IT: removed explicit support for Tax ID type field.
- ES: moved Tax ID `type` usage to the `identities` array.
- CO: moved Tax ID type definitions to `identities` array.

## [v0.80.1] - 2024-07-11

### Added

- GR: Invoice and address validations
- GR: Payment means key definitions

### Changed

- GB: removed requirement for suppliers to have a tax ID code (country is still required!)

## [v0.80.0] - 2024-06-27

### Added

- `num.Amount` - `RescaleDown` method, that helps reduce accuracy from a number if higher.
- `num.Amount` - `RescaleRange` method, ensures that the exponent is within a specific range.
- Greece tax regime
- `tax.Combo` - regime specific calculations now supported.

## [v0.79.3] - 2024-06-18

### Added

- `org.Registration`: added `other` field.

### Fixed

- Field descriptions of `org.Website`

## [v0.79.2] - 2024-06-18

### Added

- PT: `at-app-id` stamp for the application ID used to register a document.

## [v0.79.1] - 2024-06-18

### Added

- `num.AmountFromFloat64` method helps avoid rounding issues when using floats.
- PT: `at-hash` stamp to store the AT's hash of an invoice

### Changed

- MX: Fuel account balance totals calculated maintaining item price precision.

## [v0.79.0] - 2024-06-05

### Added

- ISO 3166-1 alpha-3 codes (and a function to access them) added to the country definitions (`l10n.CountryDef`)
- MX: `mx.TaxIdentityCodeGeneric` constant added with the generic RFC for final consumers

### Changed

- MX: customer extensions no longer required for foreign customers

## [v0.78.1] - 2024-05-30

### Fixed

- CH: fixing tax ID checksum validation that ends in `0`.

## [v0.78.0] - 2024-05-23

### Added

- Default values added to correction options schema based on values from previous invoice.

### Changed

- In `pay.Online`, renamed `name` property to `label`, and `addr` to `URL`. Also added `key` property. Auto-migration included.

### Fixed

- `bill.Invoice`: fixed issue with invalid currency codes that don't have a definition, will always resort to Tax Regime's currency.

## [v0.77.0] - 2024-05-16

Fixing important bugs with some tax regimes and tax identity code validation, along with a new 'series' property for correction options.

### Added

- `series` property added to bill Correction Options to allow a series for a credit note to be added.
- `label` property added to `org.Party`.

### Changed

- Invoice Discounts and Charges will no longer update the `base` property according to the document's sum.
- Exempt rate in `tax.Combo` no longer required when percent is empty.
- When correcting an invoice, if no new series is provided, the previous document's series will be maintained.

### Fixed

- Precision handling of calculated invoice discounts and charges.
- Multiple tax regime were not validating the presence of supplier identity code.

## [v0.76.0] - 2024-05-13

Finally, invoice multi-currency support! It's been a very long time coming, but we've finalized the details on how to handle currency conversion in invoices and potentially other documents.

### Added

- Invoice Line Item alternative pricing added to be able to define custom prices in different currencies: `line.AltPrices`
- Automatic conversion of invoice line item prices into invoice currency based on exchange rates defined in invoice if no alternative prices provided.
- If an invoice has a currency that is different from that of the tax regime, a validation rule ensures that an exchange rate is defined.
- `currency.Amount` - new model that combines a currency with an amount.
- BE: added Belgium regime.

### Changed

- _BREAKING_: refactor of `currency.ExchangeRate` to clearly define `from` and `to` currencies (this was never supported, so we're not expecting anything to actually break).
- Removed all regime specific currency validation, this is now performed by the invoice and depends on the available exchange rates.
- MX: invoice line totals validated to be **zero** or more, instead of positive.

### Fixed

- Removing code requirement from Tax ID validation in all regimes so that when issuing a document to another country, the customers tax ID code will be validated if present, but will **not** be required. Any local rules for the issuing country for foreign IDs will continue to be applied.

## [v0.75.1] - 2024-05-07

### Change

- MX: allow line taxes to be empty.

## [v0.75.0] - 2024-05-06

### Added

- Bill Invoice Tax objects now support tax extensions.
- MX Stamps for signatures from CFDI and SAT.
- MX: extension for Place of Issue code: `mx-cfdi-issue-place` that replaces previous post code option in the supplier. Automatic normalization added.
- `head` package now has `GetStamp` method to find a stamp by its provider from an array.
- `num.Percentage` has `Base()` method to access base amount.
- MX: FuelAccountBalance complement now supports `percent` as an alternative to `rate`.
- ES: added extra TicketBAI exemption reasons
- Envelope `Replicate()` and supporting methods to be able to clone/replicate an envelope or document without any potentially conflicting data.

### Changed

- `reverse-charge` tag will no longer have impact on tax calculations, each tax combo per line should define if taxes are exempt or not.
- Renaming `mx.StampProviderSATUUID` constant to just `mx.StampSATUUID`.
- MX: FuelAccountBalance complement renamed tax `code` to `cat` (Category) with explicit usage of regular tax codes to be more aligned with other usage of tax categories.

### Fixed

- UUID `IsNotZero` will not raise error for empty UUIDs.

## [v0.74.1] - 2024-05-23

UUID Unmarshal fix.

### Fixed

- UUID: parsing empty strings from JSON no longer causes error.

## [v0.74.0] - 2024-05-23

Refining UUID library and moving to using version 7 as the default in GOBL.

### Added

- Additional UUID validation rules: `Valid`, `IsV6`, `Isv7`, `HasTimestamp`, and `Timeless`.

### Changed

- Using Version 7 UUIDs as default in GOBL. This version enables ordering by UUID and uses random extra data instead of a node ID.

### Fixed

- Parsing empty UUIDs now returns an empty UUID instead of an error.

## [v0.73.0] - 2024-04-22

Refactoring UUID support.

**IMPORTANT:** When running `Calculate()`, a uuid will now be assigned automatically to the document embedded in an Envelope if not already set. This is important to ensure that links between documents can always be maintained, no matter the source.

### Added

- Schema Object: `Calculate()` will now inject UUIDs.
- Schema Object: `UUID()` method will provide the UUID of the underlying document.
- `schema.Identifiable` interface to be able to read and set UUIDs on documents.
- `uuid.Identify` that makes it easier to embed UUIDs into documents with helper methods.

### Changed

- UUID: refactored to use underlying string type instead of external package. This makes it easier to manage empty values, and avoids usage of pointers.
- Removed all pointers to UUIDs and many cases replaced with `uuid.Identify` embedded structure.

### Fixed

- none

## [v0.72.0] - 2024-04-18

Refactoring region handling for Portugal VAT and now supporting `-` in `cbc.Code`.

### Added

- Regimes: Extensions can now be used to match tax rates.
- Tax: Extensions helper methods: `Merge` and `Contains`.

### Changed

- `cbc.Code`: Now supports `-` symbol alongside `.` as a separator. Mixed feelings on this as we wanted to avoid normalization complications, but it became clear with the PT changes that a bit more flexibility here is useful. (Side note: the original intent of `cbc.Code` was to avoid dashes in tax IDs, but these are now normalized automatically.)
- PT: moving from tax tags `azores` and `madeira` to `pt-region` extension provided in taxes combo for each line.
- PT: auto-migrate invoice supplier tax ID zone to appropriate line tax combo extension.

### Fixed

- none

## [v0.71.0] - 2024-04-08

New number formatting support! Expect some possible breaking SDK changes with the `num` packages. No significant schema changes.

### Added

- This CHANGELOG.md file (finally!)
- Swiss (CH) tax regime.
- Austrian (AT) tax regime.
- `num` package now provides advanced number formatting.
- `currency` provides "definitions" loaded from JSON with support for formatting.
- Polish (PL) correction and preceding validation.
- Polish (PL) header stamps for QR code.

### Changed

- `num` package refactored so that `num.Percentage` is independent from `num.Amount`.

### Fixed

- Minor fixes around tax regime definitions.
- [invopop/yaml](https://github.com/invopop/yaml) upgraded.

## [v0.70.1] - 2024-03-25

- Last version before CHANGELOG.md.
