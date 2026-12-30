// Package in provides models for dealing with India.
package in

import (
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/i18n"
	"github.com/invopop/gobl/norm"
	"github.com/invopop/gobl/pkg/here"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/gobl/tax"
)

// CountryCode is the tax country code for India.
const CountryCode = "IN"

func init() {
	tax.RegisterRegimeDef(New())
	rules.Register("in",
		rules.GOBL.Add(CountryCode),
		orgIdentityRules(),
		orgItemRules(),
		taxIdentityRules(),
	)
	norm.Register(
		norm.When(tax.IdentityIn(CountryCode), norm.For(normalizeTaxIdentity)),
	)
	norm.RegisterWithGuard(is.InContext(tax.RegimeIn(CountryCode)),
		norm.For(normalizeOrgIdentity),
	)
}

// New provides the tax region definition for India.
func New() *tax.RegimeDef {
	return &tax.RegimeDef{
		Country:   CountryCode,
		Currency:  currency.INR,
		TaxScheme: tax.CategoryGST,
		Name: i18n.String{
			i18n.EN: "India",
		},
		Description: i18n.String{
			i18n.EN: here.Doc(`
				India follows a dual GST (Goods and Services Tax) model, where both the Central
				and State Governments levy taxes. CGST (Central GST) is levied by the Central
				Government, SGST/UTGST (State/Union Territory GST) by state governments, and
				IGST (Integrated GST) on interstate supplies and imports.

				For intrastate supplies, CGST and SGST/UTGST apply in equal proportions. For
				interstate supplies and imports, IGST applies at a rate equivalent to CGST plus
				SGST. A Compensation Cess may apply on luxury and sin goods. Due to the dual
				model, tax rate allocations between central and state must be managed at the
				application level.

				GST rates vary by goods and services across multiple rate slabs. Exports and
				supplies to Special Economic Zones are zero-rated. Exempt supplies include
				fresh fruits and vegetables, educational services, and public road tolls.

				Businesses are identified by their GSTIN (Goods and Services Tax Identification
				Number), a unique 15-digit identifier with format and checksum validation.
				Items on invoices must include HSN (Harmonized System of Nomenclature) codes
				for goods classification. India supports both credit notes and debit notes for
				invoice corrections.

				An invoice number may only contain letters, digits, hyphens and slashes, so
				the series and code can be joined with the "dash", "slash" or "none"
				separators. Any other separator is replaced with a dash.
			`),
		},
		// CGST Rules 2017, rule 46(b): a serial number of up to sixteen characters
		// containing letters, numerals, and the hyphen and slash.
		Separators: []cbc.Separator{cbc.SeparatorDash, cbc.SeparatorSlash, cbc.SeparatorNone},
		Sources: []*cbc.Source{
			{
				Title: i18n.NewString("GST Portal"),
				URL:   "https://www.gst.gov.in/",
			},
		},
		TimeZone: "Asia/Kolkata",
		Scenarios: []*tax.ScenarioSet{
			invoiceScenarios,
		},
		Corrections: []*tax.CorrectionDefinition{
			{
				Schema: bill.ShortSchemaInvoice,
				Types: []cbc.Key{
					bill.InvoiceTypeCreditNote,
					bill.InvoiceTypeDebitNote,
				},
			},
		},
		Categories: taxCategories,
	}
}
