package tax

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
	"github.com/invopop/gobl/uuid"
	"github.com/invopop/jsonschema"
)

// Sides of a business's books a chart code applies to.
const (
	ChartSideSale     cbc.Key = "sale"
	ChartSidePurchase cbc.Key = "purchase"
)

// ChartSides describes the sides a chart code may be limited to.
var ChartSides = []*cbc.Definition{
	{
		Key:  ChartSideSale,
		Name: i18n.String{i18n.EN: "Sale"},
		Desc: i18n.String{i18n.EN: "Lines of the documents the business issues as the supplier."},
	},
	{
		Key:  ChartSidePurchase,
		Name: i18n.String{i18n.EN: "Purchase"},
		Desc: i18n.String{i18n.EN: "Lines of the documents the business receives as the customer."},
	},
}

// Profiles describing how the tax of a chart code reaches the books.
const (
	ChartProfileCharged      cbc.Key = "charged"
	ChartProfileSelfAssessed cbc.Key = "self-assessed"
	ChartProfileRetained     cbc.Key = "retained"
	ChartProfileNone         cbc.Key = "none"
)

// ChartProfiles describes the profiles a chart code may have.
var ChartProfiles = []*cbc.Definition{
	{
		Key:  ChartProfileCharged,
		Name: i18n.String{i18n.EN: "Charged"},
		Desc: i18n.String{i18n.EN: "Tax charged on the document, by the supplier or by customs on an import."},
	},
	{
		Key:  ChartProfileSelfAssessed,
		Name: i18n.String{i18n.EN: "Self-assessed"},
		Desc: i18n.String{i18n.EN: here.Doc(`
			Tax the customer accounts for itself, as under a reverse charge or an intra-community
			purchase, which is both input and output tax at once.
		`)},
	},
	{
		Key:  ChartProfileRetained,
		Name: i18n.String{i18n.EN: "Retained"},
		Desc: i18n.String{i18n.EN: "Tax withheld by the customer and paid over to the tax authority."},
	},
	{
		Key:  ChartProfileNone,
		Name: i18n.String{i18n.EN: "None"},
		Desc: i18n.String{i18n.EN: "No tax is due, as for exempt, not subject, or exported supplies."},
	},
}

// When the tax of a chart code is due.
const (
	ChartExigibilityInvoice cbc.Key = "invoice"
	ChartExigibilityPayment cbc.Key = "payment"
)

// ChartExigibilities describes when the tax of a chart code may be due.
var ChartExigibilities = []*cbc.Definition{
	{
		Key:  ChartExigibilityInvoice,
		Name: i18n.String{i18n.EN: "Invoice"},
		Desc: i18n.String{i18n.EN: "Due when the document is issued."},
	},
	{
		Key:  ChartExigibilityPayment,
		Name: i18n.String{i18n.EN: "Payment"},
		Desc: i18n.String{i18n.EN: "Due when the document is paid, as under a cash accounting scheme."},
	},
}

// Where the other party of a document is, from the point of view of the
// business whose chart it is.
const (
	ChartPartyDomestic cbc.Key = "domestic"
	ChartPartyEU       cbc.Key = "eu"
	ChartPartyForeign  cbc.Key = "foreign"
)

// ChartParties describes where the other party of a document may be.
var ChartParties = []*cbc.Definition{
	{
		Key:  ChartPartyDomestic,
		Name: i18n.String{i18n.EN: "Domestic"},
		Desc: i18n.String{i18n.EN: "In the same tax country as the business."},
	},
	{
		Key:  ChartPartyEU,
		Name: i18n.String{i18n.EN: "EU"},
		Desc: i18n.String{i18n.EN: "In another member state of the European Union."},
	},
	{
		Key:  ChartPartyForeign,
		Name: i18n.String{i18n.EN: "Foreign"},
		Desc: i18n.String{i18n.EN: "Anywhere else."},
	},
}

// ChartKeyNone may be used in a chart match to describe a line without any tax
// of the code's category.
const ChartKeyNone cbc.Key = "none"

// Chart is the list of tax codes a business uses to classify the taxes on the
// lines of its documents, as its books and tax returns need them. Each code
// stands for a single combination of a tax category, key and rate, so a line
// with several taxes has one code for each of its categories.
//
// Charts are documents in their own right: a chart may be published for a
// country and copied or referred to by the businesses that use it.
type Chart struct {
	Regime
	uuid.Identify

	// Code used to identify the chart, such as "es-pgc".
	Code cbc.Code `json:"code" jsonschema:"title=Code"`
	// Name of the chart.
	Name string `json:"name" jsonschema:"title=Name"`
	// Description of the chart and what it is used for.
	Description string `json:"description,omitempty" jsonschema:"title=Description"`
	// Codes in the chart.
	Codes []*ChartCode `json:"codes" jsonschema:"title=Codes"`
	// Additional semi-structured information about the chart.
	Meta cbc.Meta `json:"meta,omitempty" jsonschema:"title=Meta"`
}

// ChartCode describes a single tax code of a chart: the tax combination it
// stands for, and how its tax is treated.
type ChartCode struct {
	// Code that identifies the tax code in the chart.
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
	Ext Extensions `json:"ext,omitzero" jsonschema:"title=Extensions"`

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
	Match []*ChartMatch `json:"match,omitempty" jsonschema:"title=Match"`
	// Period in which the code may be used. Empty means always.
	Period *cal.Period `json:"period,omitempty" jsonschema:"title=Period"`

	// Additional semi-structured information about the code, such as the code
	// another system knows it by.
	Meta cbc.Meta `json:"meta,omitempty" jsonschema:"title=Meta"`
}

// ChartMatch describes when a chart code is inferred for a line: all of its
// non-empty lists must match.
type ChartMatch struct {
	// Keys of the line's tax combination for the code's category, with
	// "none" for a line without the category.
	Keys []cbc.Key `json:"keys,omitempty" jsonschema:"title=Keys"`
	// Where the document's other party is.
	Parties []cbc.Key `json:"parties,omitempty" jsonschema:"title=Parties"`
}

// Calculate normalizes the chart, and gives the codes of categories with keys
// the standard key when they have none, as the combos of documents get.
func (c *Chart) Calculate() error {
	norm.Normalize(c)
	for _, cc := range c.Codes {
		if cc == nil || cc.Key != cbc.KeyEmpty {
			continue
		}
		country := c.GetRegime()
		if cc.Country != "" {
			country = cc.Country
		}
		if cd := RegimeDefFor(country.Code()).CategoryDef(cc.Category); cd != nil && len(cd.Keys) > 0 {
			cc.Key = KeyStandard
		}
	}
	return nil
}

// CodeFor provides the chart code with the given code, or nil.
func (c *Chart) CodeFor(code cbc.Code) *ChartCode {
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
func (cc *ChartCode) Combo() *Combo {
	return &Combo{
		Category:  cc.Category,
		Country:   cc.Country,
		Key:       cc.Key,
		Rate:      cc.Rate,
		Percent:   cc.Percent,
		Surcharge: cc.Surcharge,
		Ext:       cc.Ext,
	}
}

func chartRules() *rules.Set {
	return rules.For(new(Chart),
		rules.Field("code",
			rules.Assert("01", "chart code is required", is.Present),
		),
		rules.Field("name",
			rules.Assert("02", "chart name is required", is.Present),
		),
		rules.Field("codes",
			rules.Assert("03", "chart codes are required", is.Present),
			rules.Assert("04", "chart codes must be unique", is.Func("unique codes", chartCodesUnique)),
		),
	)
}

func chartCodeRules() *rules.Set {
	return rules.For(new(ChartCode),
		rules.Field("code",
			rules.Assert("01", "chart code code is required", is.Present),
		),
		rules.Field("name",
			rules.Assert("02", "chart code name is required", is.Present),
		),
		rules.Field("side",
			rules.AssertIfPresent("03", "chart code side must be valid", cbc.InKeyDefs(ChartSides)),
		),
		rules.Field("cat",
			rules.Assert("04", "chart code category is required", is.Present),
		),
		rules.Assert("05", "chart code category not valid for regime",
			is.FuncContext("category in regime", chartCodeComboValid(comboCategoryValid)),
		),
		rules.Assert("06", "chart code key not valid for category in regime",
			is.FuncContext("key in category", chartCodeComboValid(comboKeyValid)),
		),
		rules.Assert("07", "chart code rate not valid for key in regime",
			is.FuncContext("rate in key", chartCodeComboValid(comboRateValid)),
		),
		rules.Field("profile",
			rules.AssertIfPresent("08", "chart code profile must be valid", cbc.InKeyDefs(ChartProfiles)),
		),
		rules.Field("exigibility",
			rules.AssertIfPresent("09", "chart code exigibility must be valid", cbc.InKeyDefs(ChartExigibilities)),
		),
		rules.Field("deductible",
			rules.AssertIfPresent("10", "chart code deductible must be between 0% and 100%",
				num.ZeroOrPositive,
				num.Max(num.MakePercentage(100, 2)),
			),
		),
		rules.When(is.Expr(`Deductible != nil`),
			rules.Field("side",
				rules.Assert("11", "chart code with a deductible percentage must be for purchases",
					is.In(ChartSidePurchase),
				),
			),
		),
		rules.Field("match",
			rules.Each(
				rules.Field("parties",
					rules.Each(
						rules.Assert("12", "chart match party must be valid", cbc.InKeyDefs(ChartParties)),
					),
				),
			),
		),
	)
}

// chartCodeComboValid adapts a combo test so that it checks the combination of
// a chart code.
func chartCodeComboValid(test func(rules.Context, any) bool) func(rules.Context, any) bool {
	return func(ctx rules.Context, val any) bool {
		cc, ok := val.(*ChartCode)
		if !ok || cc == nil {
			return true
		}
		return test(ctx, cc.Combo())
	}
}

func chartCodesUnique(val any) bool {
	codes, ok := val.([]*ChartCode)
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
func (Chart) JSONSchemaExtend(s *jsonschema.Schema) {
	exs := here.Bytes(`
		[
			{
				"$regime": "ES",
				"code": "es-basic",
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

// JSONSchemaExtend adds the definitions of the chart code's keys to the JSON
// Schema.
func (ChartCode) JSONSchemaExtend(s *jsonschema.Schema) {
	extendKeys(s, "side", ChartSides)
	extendKeys(s, "profile", ChartProfiles)
	extendKeys(s, "exigibility", ChartExigibilities)
}

// JSONSchemaExtend adds the definitions of the parties to the JSON Schema.
func (ChartMatch) JSONSchemaExtend(s *jsonschema.Schema) {
	if prop, ok := s.Properties.Get("parties"); ok && prop.Items != nil {
		prop.Items.OneOf = keyDefsSchema(ChartParties)
	}
}

func extendKeys(s *jsonschema.Schema, name string, defs []*cbc.Definition) {
	if prop, ok := s.Properties.Get(name); ok {
		prop.OneOf = keyDefsSchema(defs)
	}
}

func keyDefsSchema(defs []*cbc.Definition) []*jsonschema.Schema {
	out := make([]*jsonschema.Schema, len(defs))
	for i, d := range defs {
		out[i] = &jsonschema.Schema{
			Const:       d.Key.String(),
			Title:       d.Name.String(),
			Description: d.Desc.String(),
		}
	}
	return out
}
