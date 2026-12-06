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

// Sides of a business's books a tax code applies to.
const (
	TaxCodeSideSale     cbc.Key = "sale"
	TaxCodeSidePurchase cbc.Key = "purchase"
)

// TaxCodeSides describes the sides a tax code may be limited to.
var TaxCodeSides = []*cbc.Definition{
	{
		Key:  TaxCodeSideSale,
		Name: i18n.String{i18n.EN: "Sale"},
		Desc: i18n.String{i18n.EN: "Lines of the documents the business issues as the supplier."},
	},
	{
		Key:  TaxCodeSidePurchase,
		Name: i18n.String{i18n.EN: "Purchase"},
		Desc: i18n.String{i18n.EN: "Lines of the documents the business receives as the customer."},
	},
}

// Profiles describing how the tax of a tax code reaches the books.
const (
	TaxCodeProfileCharged      cbc.Key = "charged"
	TaxCodeProfileSelfAssessed cbc.Key = "self-assessed"
	TaxCodeProfileRetained     cbc.Key = "retained"
	TaxCodeProfileNone         cbc.Key = "none"
)

// TaxCodeProfiles describes the profiles a tax code may have.
var TaxCodeProfiles = []*cbc.Definition{
	{
		Key:  TaxCodeProfileCharged,
		Name: i18n.String{i18n.EN: "Charged"},
		Desc: i18n.String{i18n.EN: "Tax charged on the document, by the supplier or by customs on an import."},
	},
	{
		Key:  TaxCodeProfileSelfAssessed,
		Name: i18n.String{i18n.EN: "Self-assessed"},
		Desc: i18n.String{i18n.EN: here.Doc(`
			Tax the customer accounts for itself, as under a reverse charge or an intra-community
			purchase, which is both input and output tax at once.
		`)},
	},
	{
		Key:  TaxCodeProfileRetained,
		Name: i18n.String{i18n.EN: "Retained"},
		Desc: i18n.String{i18n.EN: "Tax withheld by the customer and paid over to the tax authority."},
	},
	{
		Key:  TaxCodeProfileNone,
		Name: i18n.String{i18n.EN: "None"},
		Desc: i18n.String{i18n.EN: "No tax is due, as for exempt, not subject, or exported supplies."},
	},
}

// When the tax of a tax code is due.
const (
	TaxCodeExigibilityInvoice cbc.Key = "invoice"
	TaxCodeExigibilityPayment cbc.Key = "payment"
)

// TaxCodeExigibilities describes when the tax of a tax code may be due.
var TaxCodeExigibilities = []*cbc.Definition{
	{
		Key:  TaxCodeExigibilityInvoice,
		Name: i18n.String{i18n.EN: "Invoice"},
		Desc: i18n.String{i18n.EN: "Due when the document is issued."},
	},
	{
		Key:  TaxCodeExigibilityPayment,
		Name: i18n.String{i18n.EN: "Payment"},
		Desc: i18n.String{i18n.EN: "Due when the document is paid, as under a cash accounting scheme."},
	},
}

// Where the other party of a document is, from the point of view of the
// business whose tax codes they are.
const (
	TaxCodePartyDomestic cbc.Key = "domestic"
	TaxCodePartyEU       cbc.Key = "eu"
	TaxCodePartyForeign  cbc.Key = "foreign"
)

// TaxCodeParties describes where the other party of a document may be.
var TaxCodeParties = []*cbc.Definition{
	{
		Key:  TaxCodePartyDomestic,
		Name: i18n.String{i18n.EN: "Domestic"},
		Desc: i18n.String{i18n.EN: "In the same tax country as the business."},
	},
	{
		Key:  TaxCodePartyEU,
		Name: i18n.String{i18n.EN: "EU"},
		Desc: i18n.String{i18n.EN: "In another member state of the European Union."},
	},
	{
		Key:  TaxCodePartyForeign,
		Name: i18n.String{i18n.EN: "Foreign"},
		Desc: i18n.String{i18n.EN: "Anywhere else."},
	},
}

// TaxCodeKeyNone may be used in a tax code match to describe a line without any tax
// of the code's category.
const TaxCodeKeyNone cbc.Key = "none"

// TaxCodes is the list of tax codes a business uses to classify the taxes on
// the lines of its documents, as its books and tax returns need them. Each
// code stands for a single combination of a tax category, key and rate, so a
// line with several taxes has one code for each of its categories. A ledger
// links to the tax codes it uses, as it does to its chart of accounts.
//
// A list of tax codes may be published for a country and copied or linked to
// by the businesses that use it.
type TaxCodes struct {
	tax.Regime
	uuid.Identify

	// Code used to identify the list, such as "ES-VAT".
	Code cbc.Code `json:"code" jsonschema:"title=Code"`
	// Name of the list.
	Name string `json:"name" jsonschema:"title=Name"`
	// Description of the list and what it is used for.
	Description string `json:"description,omitempty" jsonschema:"title=Description"`
	// Tax codes in the list.
	Codes []*TaxCode `json:"codes" jsonschema:"title=Codes"`
	// Additional semi-structured information about the list.
	Meta cbc.Meta `json:"meta,omitempty" jsonschema:"title=Meta"`
}

// TaxCode describes a single tax code: the tax combination it
// stands for, and how its tax is treated.
type TaxCode struct {
	// Code that identifies the tax code in the list.
	Code cbc.Code `json:"code" jsonschema:"title=Code"`
	// Name of the tax code.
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
	Match []*TaxCodeMatch `json:"match,omitempty" jsonschema:"title=Match"`
	// Period in which the code may be used. Empty means always.
	Period *cal.Period `json:"period,omitempty" jsonschema:"title=Period"`

	// Additional semi-structured information about the code, such as the code
	// another system knows it by.
	Meta cbc.Meta `json:"meta,omitempty" jsonschema:"title=Meta"`
}

// TaxCodeMatch describes when a tax code is inferred for a line: all of its
// non-empty lists must match.
type TaxCodeMatch struct {
	// Keys of the line's tax combination for the code's category, with
	// "none" for a line without the category.
	Keys []cbc.Key `json:"keys,omitempty" jsonschema:"title=Keys"`
	// Where the document's other party is.
	Parties []cbc.Key `json:"parties,omitempty" jsonschema:"title=Parties"`
}

// Calculate normalizes the list, and gives the codes of categories with keys
// the standard key when they have none, as the combos of documents get.
func (c *TaxCodes) Calculate() error {
	norm.Normalize(c)
	for _, cc := range c.Codes {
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

// CodeFor provides the tax code with the given code, or nil.
func (c *TaxCodes) CodeFor(code cbc.Code) *TaxCode {
	if c == nil {
		return nil
	}
	for _, cc := range c.Codes {
		if cc != nil && cc.Code == code {
			return cc
		}
	}
	return nil
}

// Combo provides the tax combination the code stands for, without a percent
// unless the code sets one.
func (cc *TaxCode) Combo() *tax.Combo {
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

func taxCodesRules() *rules.Set {
	return rules.For(new(TaxCodes),
		rules.Field("code",
			rules.Assert("01", "tax codes code is required", is.Present),
		),
		rules.Field("name",
			rules.Assert("02", "tax codes name is required", is.Present),
		),
		rules.Field("codes",
			rules.Assert("03", "tax codes require codes", is.Present),
			rules.Assert("04", "tax codes must be unique", is.Func("unique codes", taxCodesUnique)),
		),
	)
}

func taxCodeRules() *rules.Set {
	return rules.For(new(TaxCode),
		rules.Field("code",
			rules.Assert("01", "tax code code is required", is.Present),
		),
		rules.Field("name",
			rules.Assert("02", "tax code name is required", is.Present),
		),
		rules.Field("side",
			rules.AssertIfPresent("03", "tax code side must be valid", cbc.InKeyDefs(TaxCodeSides)),
		),
		rules.Field("cat",
			rules.Assert("04", "tax code category is required", is.Present),
		),
		rules.Assert("05", "tax code category not valid for regime",
			is.FuncContext("category in regime", taxCodeComboValid(tax.ComboCategoryValid)),
		),
		rules.Assert("06", "tax code key not valid for category in regime",
			is.FuncContext("key in category", taxCodeComboValid(tax.ComboKeyValid)),
		),
		rules.Assert("07", "tax code rate not valid for key in regime",
			is.FuncContext("rate in key", taxCodeComboValid(tax.ComboRateValid)),
		),
		rules.Field("profile",
			rules.AssertIfPresent("08", "tax code profile must be valid", cbc.InKeyDefs(TaxCodeProfiles)),
		),
		rules.Field("exigibility",
			rules.AssertIfPresent("09", "tax code exigibility must be valid", cbc.InKeyDefs(TaxCodeExigibilities)),
		),
		rules.Field("deductible",
			rules.AssertIfPresent("10", "tax code deductible must be between 0% and 100%",
				num.ZeroOrPositive,
				num.Max(num.MakePercentage(100, 2)),
			),
		),
		rules.When(is.Expr(`Deductible != nil`),
			rules.Field("side",
				rules.Assert("11", "tax code with a deductible percentage must be for purchases",
					is.In(TaxCodeSidePurchase),
				),
			),
		),
		rules.Field("match",
			rules.Each(
				rules.Field("parties",
					rules.Each(
						rules.Assert("12", "tax code match party must be valid", cbc.InKeyDefs(TaxCodeParties)),
					),
				),
			),
		),
	)
}

// taxCodeComboValid adapts a combo test so that it checks the combination of
// a tax code.
func taxCodeComboValid(test func(rules.Context, any) bool) func(rules.Context, any) bool {
	return func(ctx rules.Context, val any) bool {
		cc, ok := val.(*TaxCode)
		if !ok || cc == nil {
			return true
		}
		return test(ctx, cc.Combo())
	}
}

func taxCodesUnique(val any) bool {
	codes, ok := val.([]*TaxCode)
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
func (TaxCodes) JSONSchemaExtend(s *jsonschema.Schema) {
	exs := here.Bytes(`
		[
			{
				"$regime": "ES",
				"code": "ES-VAT",
				"name": "Spanish VAT and IRPF",
				"codes": [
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

// JSONSchemaExtend adds the definitions of the tax code's keys to the JSON
// Schema.
func (TaxCode) JSONSchemaExtend(s *jsonschema.Schema) {
	extendKeys(s, "side", TaxCodeSides)
	extendKeys(s, "profile", TaxCodeProfiles)
	extendKeys(s, "exigibility", TaxCodeExigibilities)
}

// JSONSchemaExtend adds the definitions of the parties to the JSON Schema.
func (TaxCodeMatch) JSONSchemaExtend(s *jsonschema.Schema) {
	if prop, ok := s.Properties.Get("parties"); ok && prop.Items != nil {
		prop.Items.OneOf = keyDefsSchema(TaxCodeParties)
	}
}

func extendKeys(s *jsonschema.Schema, name string, defs []*cbc.Definition) {
	if prop, ok := s.Properties.Get(name); ok {
		prop.OneOf = keyDefsSchema(defs)
	}
}
