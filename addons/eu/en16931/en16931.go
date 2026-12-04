// Package en16931 defines an addon that will apply rules from the EN 16931 specification to
// GOBL documents.
package en16931

import (
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/i18n"
	"github.com/invopop/gobl/norm"
	"github.com/invopop/gobl/pkg/here"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/gobl/tax"
)

const (
	// Key identifies the EN16931 addon family. Individual versions append a
	// suffix; the family key is used as the fault-code namespace so that
	// rules that carry across versions keep stable codes.
	Key cbc.Key = "eu-en16931"

	// V2017 is the key for the EN16931-1:2017 specification.
	V2017 cbc.Key = Key + "-v2017"
)

func init() {
	tax.RegisterAddonDef(newAddon())
	rules.RegisterWithGuard(
		Key.String(),
		rules.GOBL.Add("EU-EN16931"),
		is.InContext(tax.AddonIn(V2017)),
		billInvoiceRules(),
		billDiscountRules(),
		billLineDiscountRules(),
		billChargeRules(),
		billLineChargeRules(),
		payInstructionsRules(),
		payTermsRules(),
		orgItemRules(),
		orgAttachmentRules(),
		orgPartyRules(),
		orgEndpointRules(),
		orgAddressRules(),
		taxComboRules(),
	)
	norm.RegisterWithGuard(
		is.InContext(tax.AddonIn(V2017)),
		norm.For(normalizeBillInvoice),
		norm.For(normalizePayInstructions),
		norm.For(NormalizeTaxCombo),
		norm.For(normalizeBillDiscount),
		norm.For(normalizeBillLineDiscount),
		norm.For(normalizeBillCharge),
		norm.For(normalizeBillLineCharge),
		norm.For(normalizeTaxNote),
		norm.For(normalizeOrgNote),
		norm.For(normalizeOrgItem),
		norm.For(normalizeOrgAttribute),
		norm.For(normalizeOrgIdentity),
		norm.For(normalizeOrgInbox),
		norm.For(normalizeOrgParty),
	)
}

func newAddon() *tax.AddonDef {
	return &tax.AddonDef{
		Key: V2017,
		Name: i18n.String{
			i18n.EN: "EN 16931-1:2017",
		},
		Description: i18n.String{
			i18n.EN: here.Doc(`
				Support for the European Norm (EN) 16931-1:2017 standard for electronic invoicing.

				This addon ensures the basic rules and mappings are applied to the GOBL document
				ensure that it is compliant and easily convertible to other formats.

				We strongly recommend checking the output and specifically the extension codes
				used to ensure that any assumptions do not need be adjusted.

				## Tax Code Extension Mappings

				The following tables show how GOBL tax keys/categories are mapped to UNTDID 5305 tax category codes:

				### VAT

				| GOBL Tax Key | UNTDID 5305 Code | Description |
				|--------------|------------------|-------------|
				| standard | S | Standard rate |
				| zero | Z | Zero rated goods |
				| exempt | E | Exempt from tax |
				| reverse-charge | AE | VAT Reverse Charge |
				| intra-community | K | Intra-community supply |
				| export | G | Export outside the EU |
				| outside-scope | O | Not subject to VAT |

				### Margin schemes

				EN 16931-1:2017 has no tax categories for margin schemes, so they are reported
				as exempt (E), with the CEF VATEX code of the scheme. The key determines the
				VATEX code, replacing any other set in the ` + "`cef-vatex`" + ` extension.

				| GOBL Tax Key | UNTDID 5305 Code | CEF VATEX Code |
				|--------------|------------------|----------------|
				| margin+travel | E | VATEX-EU-D |
				| margin+second-hand | E | VATEX-EU-F |
				| margin+art | E | VATEX-EU-I |
				| margin+antiques | E | VATEX-EU-J |

				An exempt category requires a VAT rate of 0 (BR-E-05), so the percent of
				these combos must be 0%. The ` + "`margin`" + ` key, for national margin schemes,
				is not supported, and neither are margin scheme keys for IGIC.

				### Other

				For Spanish special territories, **IGIC** (Canary Islands) maps to code **L** and **IPSI** (Ceuta and Melilla) maps to code **M**.
				Any other tax category defaults to UNTDID 5305 code **O** (Outside Scope).

				## Exemption Notes

				Exempt tax categories (E, AE, K, G, O) require either a CEF VATEX code
				(` + "`cef-vatex`" + `) on the tax combo, or an exemption note in ` + "`tax.notes`" + `.

				Exemption notes use the ` + "`tax.Note`" + ` struct with ` + "`cat`" + `, ` + "`key`" + `, and ` + "`text`" + ` fields.
				During normalization, the note's ` + "`key`" + ` is mapped to the corresponding
				` + "`untdid-tax-category`" + ` extension (e.g. ` + "`exempt`" + ` → ` + "`E`" + `,
				` + "`reverse-charge`" + ` → ` + "`AE`" + `).

				Each exempt tax category without a VATEX code must have at least one
				exemption note covering it.
			`),
		},
		Scenarios: scenarios,
	}
}
