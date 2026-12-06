package acc

import (
	"encoding/json"

	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/i18n"
	"github.com/invopop/gobl/l10n"
	"github.com/invopop/gobl/norm"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/pkg/here"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/gobl/tax"
	"github.com/invopop/gobl/uuid"
	"github.com/invopop/jsonschema"
)

// Sides of a business's books a tax table row applies to.
const (
	TaxRowSideSale     cbc.Key = "sale"
	TaxRowSidePurchase cbc.Key = "purchase"
)

// TaxRowSides describes the sides a tax table row may be limited to.
var TaxRowSides = []*cbc.Definition{
	{
		Key:  TaxRowSideSale,
		Name: i18n.String{i18n.EN: "Sale"},
		Desc: i18n.String{i18n.EN: "Lines of the documents the business issues as the supplier."},
	},
	{
		Key:  TaxRowSidePurchase,
		Name: i18n.String{i18n.EN: "Purchase"},
		Desc: i18n.String{i18n.EN: "Lines of the documents the business receives as the customer."},
	},
}

// Profiles describing how the tax of a tax table row reaches the books.
const (
	TaxRowProfileCharged      cbc.Key = "charged"
	TaxRowProfileSelfAssessed cbc.Key = "self-assessed"
	TaxRowProfileRetained     cbc.Key = "retained"
	TaxRowProfileNone         cbc.Key = "none"
)

// TaxRowProfiles describes the profiles a tax table row may have.
var TaxRowProfiles = []*cbc.Definition{
	{
		Key:  TaxRowProfileCharged,
		Name: i18n.String{i18n.EN: "Charged"},
		Desc: i18n.String{i18n.EN: "Tax charged on the document, by the supplier or by customs on an import."},
	},
	{
		Key:  TaxRowProfileSelfAssessed,
		Name: i18n.String{i18n.EN: "Self-assessed"},
		Desc: i18n.String{i18n.EN: here.Doc(`
			Tax the customer accounts for itself, as under a reverse charge or an intra-community
			purchase, which is both input and output tax at once.
		`)},
	},
	{
		Key:  TaxRowProfileRetained,
		Name: i18n.String{i18n.EN: "Retained"},
		Desc: i18n.String{i18n.EN: "Tax withheld by the customer and paid over to the tax authority."},
	},
	{
		Key:  TaxRowProfileNone,
		Name: i18n.String{i18n.EN: "None"},
		Desc: i18n.String{i18n.EN: "No tax is due, as for exempt, not subject, or exported supplies."},
	},
}

// When the tax of a tax table row is due.
const (
	TaxRowExigibilityInvoice cbc.Key = "invoice"
	TaxRowExigibilityPayment cbc.Key = "payment"
)

// TaxRowExigibilities describes when the tax of a tax table row may be due.
var TaxRowExigibilities = []*cbc.Definition{
	{
		Key:  TaxRowExigibilityInvoice,
		Name: i18n.String{i18n.EN: "Invoice"},
		Desc: i18n.String{i18n.EN: "Due when the document is issued."},
	},
	{
		Key:  TaxRowExigibilityPayment,
		Name: i18n.String{i18n.EN: "Payment"},
		Desc: i18n.String{i18n.EN: "Due when the document is paid, as under a cash accounting scheme."},
	},
}

// Where the other party of a document is, from the point of view of the
// business whose tax table it is.
const (
	TaxRowPartyDomestic cbc.Key = "domestic"
	TaxRowPartyEU       cbc.Key = "eu"
	TaxRowPartyForeign  cbc.Key = "foreign"
)

// TaxRowParties describes where the other party of a document may be.
var TaxRowParties = []*cbc.Definition{
	{
		Key:  TaxRowPartyDomestic,
		Name: i18n.String{i18n.EN: "Domestic"},
		Desc: i18n.String{i18n.EN: "In the same tax country as the business."},
	},
	{
		Key:  TaxRowPartyEU,
		Name: i18n.String{i18n.EN: "EU"},
		Desc: i18n.String{i18n.EN: "In another member state of the European Union."},
	},
	{
		Key:  TaxRowPartyForeign,
		Name: i18n.String{i18n.EN: "Foreign"},
		Desc: i18n.String{i18n.EN: "Anywhere else."},
	},
}

// TaxRowKeyNone may be used in a tax table row match to describe a line
// without any tax of the row's category.
const TaxRowKeyNone cbc.Key = "none"

// TaxTable lists the tax codes a business uses to classify the taxes on the
// lines of its documents, as its books and tax returns need them, one in each
// row. Each row stands for a single combination of a tax category, key and
// rate, so a line with several taxes has one code for each of its categories.
// A ledger links to the tax table it uses, as it does to its chart of
// accounts.
//
// A tax table may be published for a country and copied or linked to by the
// businesses that use it.
type TaxTable struct {
	tax.Regime
	uuid.Identify

	// Code used to identify the table, such as "ES-VAT".
	Code cbc.Code `json:"code" jsonschema:"title=Code"`
	// Name of the table.
	Name string `json:"name" jsonschema:"title=Name"`
	// Description of the table and what it is used for.
	Description string `json:"description,omitempty" jsonschema:"title=Description"`
	// Rows of the table, one for each tax code.
	Rows []*TaxRow `json:"rows" jsonschema:"title=Rows"`
	// Additional semi-structured information about the table.
	Meta cbc.Meta `json:"meta,omitempty" jsonschema:"title=Meta"`
}

// TaxRow describes a single tax code of a tax table: the tax combination it
// stands for, and how its tax is treated. Rows only exist inside a table.
type TaxRow struct {
	// Tax code that identifies the row in the table, as coding lines use it.
	Code cbc.Code `json:"code" jsonschema:"title=Code"`
	// Name of the row.
	Name string `json:"name" jsonschema:"title=Name"`
	// Description of when the code applies.
	Description string `json:"description,omitempty" jsonschema:"title=Description"`
	// Side of the books the code is limited to. Empty means either.
	Side cbc.Key `json:"side,omitempty" jsonschema:"title=Side"`

	// Tax category code from those available inside the regime.
	Category cbc.Code `json:"cat" jsonschema:"title=Category"`
	// Country code override when the code applies to taxes of another country.
	Country l10n.TaxCountryCode `json:"country,omitempty" jsonschema:"title=Country"`
	// Tax situation within the category.
	Key cbc.Key `json:"key,omitempty" jsonschema:"title=Key"`
	// Rate within the category and key. The percent of a line with the code
	// follows the rate on the line's date.
	Rate cbc.Key `json:"rate,omitempty" jsonschema:"title=Rate"`
	// Percent of the code, when it isn't given by a rate.
	Percent *num.Percentage `json:"percent,omitempty" jsonschema:"title=Percent"`
	// Surcharge applied with the tax, when required.
	Surcharge *num.Percentage `json:"surcharge,omitempty" jsonschema:"title=Surcharge"`
	// Extension codes the tax combination has.
	Ext tax.Extensions `json:"ext,omitzero" jsonschema:"title=Extensions"`

	// How the tax reaches the books.
	Profile cbc.Key `json:"profile,omitempty" jsonschema:"title=Profile"`
	// When the tax is due. Empty means when the document is issued.
	Exigibility cbc.Key `json:"exigibility,omitempty" jsonschema:"title=Exigibility"`
	// Percentage of the tax on a purchase the business may deduct. Empty means
	// all of it.
	Deductible *num.Percentage `json:"deductible,omitempty" jsonschema:"title=Deductible"`
	// Whether the code is for capital goods, which tax returns may report
	// apart.
	CapitalGoods bool `json:"capital_goods,omitempty" jsonschema:"title=Capital Goods"`

	// Conditions under which the code is inferred for a line: any of them.
	// A code without conditions is never inferred.
	Match []*TaxRowMatch `json:"match,omitempty" jsonschema:"title=Match"`
	// Period in which the code may be used. Empty means always.
	Period *cal.Period `json:"period,omitempty" jsonschema:"title=Period"`

	// Additional semi-structured information about the code, such as the code
	// another system knows it by.
	Meta cbc.Meta `json:"meta,omitempty" jsonschema:"title=Meta"`
}

// TaxRowMatch describes when a row's tax code is inferred for a line: all of its
// non-empty lists must match.
type TaxRowMatch struct {
	// Keys of the line's tax combination for the code's category, with
	// "none" for a line without the category.
	Keys []cbc.Key `json:"keys,omitempty" jsonschema:"title=Keys"`
	// Where the document's other party is.
	Parties []cbc.Key `json:"parties,omitempty" jsonschema:"title=Parties"`
}

// Calculate normalizes the table, and gives the rows of categories with keys
// the standard key when they have none, as the combos of documents get.
func (c *TaxTable) Calculate() error {
	norm.Normalize(c)
	for _, cc := range c.Rows {
		if cc == nil || cc.Key != cbc.KeyEmpty {
			continue
		}
		country := c.GetRegime()
		if cc.Country != "" {
			country = cc.Country
		}
		if cd := tax.RegimeDefFor(country.Code()).CategoryDef(cc.Category); cd != nil && len(cd.Keys) > 0 {
			cc.Key = tax.KeyStandard
		}
	}
	return nil
}

// RowFor provides the row with the given tax code, or nil.
func (c *TaxTable) RowFor(code cbc.Code) *TaxRow {
	if c == nil {
		return nil
	}
	for _, cc := range c.Rows {
		if cc != nil && cc.Code == code {
			return cc
		}
	}
	return nil
}

// Combo provides the tax combination the code stands for, without a percent
// unless the code sets one.
func (cc *TaxRow) Combo() *tax.Combo {
	return &tax.Combo{
		Category:  cc.Category,
		Country:   cc.Country,
		Key:       cc.Key,
		Rate:      cc.Rate,
		Percent:   cc.Percent,
		Surcharge: cc.Surcharge,
		Ext:       cc.Ext,
	}
}

func taxTableRules() *rules.Set {
	return rules.For(new(TaxTable),
		rules.Field("code",
			rules.Assert("01", "tax table code is required", is.Present),
		),
		rules.Field("name",
			rules.Assert("02", "tax table name is required", is.Present),
		),
		rules.Field("rows",
			rules.Assert("03", "tax table rows are required", is.Present),
			rules.Assert("04", "tax table row codes must be unique", is.Func("unique codes", taxRowsUnique)),
			rules.Each(
				rules.Field("code",
					rules.Assert("05", "tax table row code is required", is.Present),
				),
				rules.Field("name",
					rules.Assert("06", "tax table row name is required", is.Present),
				),
				rules.Field("side",
					rules.AssertIfPresent("07", "tax table row side must be valid", cbc.InKeyDefs(TaxRowSides)),
				),
				rules.Field("cat",
					rules.Assert("08", "tax table row category is required", is.Present),
				),
				rules.Assert("09", "tax table row category not valid for regime",
					is.FuncContext("category in regime", taxRowComboValid(tax.ComboCategoryValid)),
				),
				rules.Assert("10", "tax table row key not valid for category in regime",
					is.FuncContext("key in category", taxRowComboValid(tax.ComboKeyValid)),
				),
				rules.Assert("11", "tax table row rate not valid for key in regime",
					is.FuncContext("rate in key", taxRowComboValid(tax.ComboRateValid)),
				),
				rules.Field("profile",
					rules.AssertIfPresent("12", "tax table row profile must be valid", cbc.InKeyDefs(TaxRowProfiles)),
				),
				rules.Field("exigibility",
					rules.AssertIfPresent("13", "tax table row exigibility must be valid", cbc.InKeyDefs(TaxRowExigibilities)),
				),
				rules.Field("deductible",
					rules.AssertIfPresent("14", "tax table row deductible must be between 0% and 100%",
						num.ZeroOrPositive,
						num.Max(num.MakePercentage(100, 2)),
					),
				),
				rules.When(is.Expr(`Deductible != nil`),
					rules.Field("side",
						rules.Assert("15", "tax table row with a deductible percentage must be for purchases",
							is.In(TaxRowSidePurchase),
						),
					),
				),
				rules.Field("match",
					rules.Each(
						rules.Field("parties",
							rules.Each(
								rules.Assert("16", "tax table row match party must be valid", cbc.InKeyDefs(TaxRowParties)),
							),
						),
					),
				),
			),
		),
	)
}

// taxRowComboValid adapts a combo test so that it checks the combination of
// a tax table row.
func taxRowComboValid(test func(rules.Context, any) bool) func(rules.Context, any) bool {
	return func(ctx rules.Context, val any) bool {
		cc, ok := val.(*TaxRow)
		if !ok || cc == nil {
			return true
		}
		return test(ctx, cc.Combo())
	}
}

func taxRowsUnique(val any) bool {
	codes, ok := val.([]*TaxRow)
	if !ok {
		return true
	}
	seen := make(map[cbc.Code]bool, len(codes))
	for _, cc := range codes {
		if cc == nil {
			continue
		}
		if seen[cc.Code] {
			return false
		}
		seen[cc.Code] = true
	}
	return true
}

// JSONSchemaExtend adds examples to the JSON Schema.
func (TaxTable) JSONSchemaExtend(s *jsonschema.Schema) {
	exs := here.Bytes(`
		[
			{
				"$regime": "ES",
				"code": "ES-VAT",
				"name": "Spanish VAT and IRPF",
				"rows": [
					{
						"code": "S-VAT21",
						"name": "Sales with VAT at the general rate",
						"side": "sale",
						"cat": "VAT",
						"rate": "general",
						"profile": "charged",
						"match": [{ "keys": ["standard"], "parties": ["domestic"] }]
					},
					{
						"code": "P-VAT21-ND",
						"name": "Purchases with VAT at the general rate, half deductible",
						"side": "purchase",
						"cat": "VAT",
						"rate": "general",
						"profile": "charged",
						"deductible": "50%"
					}
				]
			}
		]`)
	if err := json.Unmarshal(exs, &s.Examples); err != nil {
		panic(err)
	}
}

// JSONSchemaExtend adds the definitions of the row's keys to the JSON
// Schema.
func (TaxRow) JSONSchemaExtend(s *jsonschema.Schema) {
	extendKeys(s, "side", TaxRowSides)
	extendKeys(s, "profile", TaxRowProfiles)
	extendKeys(s, "exigibility", TaxRowExigibilities)
}

// JSONSchemaExtend adds the definitions of the parties to the JSON Schema.
func (TaxRowMatch) JSONSchemaExtend(s *jsonschema.Schema) {
	if prop, ok := s.Properties.Get("parties"); ok && prop.Items != nil {
		prop.Items.OneOf = keyDefsSchema(TaxRowParties)
	}
}

func extendKeys(s *jsonschema.Schema, name string, defs []*cbc.Definition) {
	if prop, ok := s.Properties.Get(name); ok {
		prop.OneOf = keyDefsSchema(defs)
	}
}
