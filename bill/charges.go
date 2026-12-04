package bill

import (
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/i18n"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/gobl/tax"
	"github.com/invopop/gobl/uuid"
	"github.com/invopop/jsonschema"
)

// Charge keys for identifying the type of charge being applied.
// These are based on a subset of the UN/CEFACT UNTDID 7161 codes,
// and are intentionally kept lean.
const (
	ChargeKeyStampDuty cbc.Key = "stamp-duty"
	// Deprecated: use invoice outlays for amounts charged on behalf of a third party.
	ChargeKeyOutlay    cbc.Key = "outlay"
	ChargeKeyTax       cbc.Key = "tax"
	ChargeKeyCustoms   cbc.Key = "customs"
	ChargeKeyDelivery  cbc.Key = "delivery"
	ChargeKeyPacking   cbc.Key = "packing"
	ChargeKeyHandling  cbc.Key = "handling"
	ChargeKeyInsurance cbc.Key = "insurance"
	ChargeKeyStorage   cbc.Key = "storage"
	ChargeKeyAdmin     cbc.Key = "admin" // administration
	ChargeKeyCleaning  cbc.Key = "cleaning"
)

var chargeKeyDefinitions = []*cbc.Definition{
	{
		Key:  ChargeKeyStampDuty,
		Name: i18n.NewString("Stamp Duty"),
	},
	{
		Key:  ChargeKeyOutlay,
		Name: i18n.NewString("Outlay"),
	},
	{
		Key:  ChargeKeyTax,
		Name: i18n.NewString("Tax"),
	},
	{
		Key:  ChargeKeyCustoms,
		Name: i18n.NewString("Customs"),
	},
	{
		Key:  ChargeKeyDelivery,
		Name: i18n.NewString("Delivery"),
	},
	{
		Key:  ChargeKeyPacking,
		Name: i18n.NewString("Packing"),
	},
	{
		Key:  ChargeKeyHandling,
		Name: i18n.NewString("Handling"),
	},
	{
		Key:  ChargeKeyInsurance,
		Name: i18n.NewString("Insurance"),
	},
	{
		Key:  ChargeKeyStorage,
		Name: i18n.NewString("Storage"),
	},
	{
		Key:  ChargeKeyAdmin,
		Name: i18n.NewString("Administration"),
	},
	{
		Key:  ChargeKeyCleaning,
		Name: i18n.NewString("Cleaning"),
	},
}

// Charge represents a surcharge applied to the complete document
// independent from the individual lines.
type Charge struct {
	uuid.Identify
	// Line number inside the list of charges (calculated).
	Index int `json:"i" jsonschema:"title=Index" jsonschema_extras:"calculated=true"`
	// Key for grouping or identifying charges for tax purposes. A suggested list of
	// keys is provided, but these may be extended by the issuer.
	Key cbc.Key `json:"key,omitempty" jsonschema:"title=Key"`
	// Code used by the issuer to refer to this charge.
	Code cbc.Code `json:"code,omitempty" jsonschema:"title=Code"`
	// Reason why the charge was applied.
	Reason string `json:"reason,omitempty" jsonschema:"title=Reason"`
	// When true, the charge amount is calculated and reported but does not affect the
	// document totals. Used for costs that must be declared while being borne by the
	// supplier, such as a stamp duty the issuer absorbs instead of passing on to the customer.
	Informative bool `json:"informative,omitempty" jsonschema:"title=Informative"`
	// Value used as the base for percent calculations instead of the invoice's sum of lines.
	Base *num.Amount `json:"base,omitempty" jsonschema:"title=Base"`
	// Percentage to apply to the sum of all lines.
	Percent *num.Percentage `json:"percent,omitempty" jsonschema:"title=Percent"`
	// Amount to apply (calculated if percent present).
	Amount num.Amount `json:"amount" jsonschema:"title=Amount" jsonschema_extras:"calculated=true"`
	// List of taxes to apply to the charge. Not allowed on informative charges.
	Taxes tax.Set `json:"taxes,omitempty" jsonschema:"title=Taxes"`
	// Extension codes that apply to the charge.
	Ext tax.Extensions `json:"ext,omitzero" jsonschema:"title=Extensions"`
	// Additional semi-structured information.
	Meta cbc.Meta `json:"meta,omitempty" jsonschema:"title=Meta"`
}

func normalizeCharge(m *Charge) {
	m.Taxes = tax.CleanSet(m.Taxes)
}

func chargeRules() *rules.Set {
	return rules.For(new(Charge),
		rules.When(is.Expr("Base != nil"),
			rules.Field("percent",
				rules.Assert("01", "percent is required when base is set", is.Present),
			),
		),
		rules.When(is.Expr("Informative"),
			rules.Field("taxes",
				rules.Assert("02", "cannot be set on an informative charge", is.Empty),
			),
		),
	)
}

// GetTaxes responds with the array of tax rates applied to this line.
func (m *Charge) GetTaxes() tax.Set {
	return m.Taxes
}

// GetTotal provides the final total for this line, excluding any tax calculations.
func (m *Charge) GetTotal() num.Amount {
	return m.Amount
}

func (m *Charge) removeIncludedTaxes(cat cbc.Code) *Charge {
	accuracy := defaultTaxRemovalAccuracy
	rate := m.Taxes.Get(cat)
	if rate == nil || rate.Percent == nil {
		return m
	}
	m2 := *m
	m2.Amount = m2.Amount.Upscale(accuracy).Remove(*rate.Percent)
	return &m2
}

// JSONSchemaExtend adds the charge key definitions to the schema.
func (Charge) JSONSchemaExtend(schema *jsonschema.Schema) {
	extendJSONSchemaWithChargeKey(schema)
}

func calculateCharges(lines []*Charge, cur currency.Code, sum num.Amount, rr cbc.Key) {
	// COPIED FROM discount.go
	zero := cur.Def().Zero()
	if len(lines) == 0 {
		return
	}
	for i, l := range lines {
		if l == nil {
			continue
		}
		l.Index = i + 1
		if l.Percent != nil {
			base := sum
			if l.Base != nil {
				base = l.Base.RescaleUp(zero.Exp() + linePrecisionExtra)
				base = tax.ApplyRoundingRule(rr, cur, base)
			}
			l.Amount = l.Percent.Of(base)
		}
		l.Amount = tax.ApplyRoundingRule(rr, cur, l.Amount)
	}
}

func calculateChargeSum(charges []*Charge, cur currency.Code) *num.Amount {
	if len(charges) == 0 {
		return nil
	}
	total := cur.Def().Zero()
	found := false
	for _, l := range charges {
		if l == nil || l.Informative {
			// Informative charges are reported but do not affect totals.
			continue
		}
		found = true
		total = total.MatchPrecision(l.Amount)
		total = total.Add(l.Amount)
	}
	if !found {
		return nil
	}
	return &total
}

func (m *Charge) round(cur currency.Code, rr cbc.Key) {
	if rr == tax.RoundingRulePrecise && m.Percent == nil {
		return
	}
	e := cur.Def().Subunits
	if m.Base != nil {
		e = m.Base.Exp()
	}
	m.Amount = m.Amount.RescaleDown(e)
}

func roundCharges(lines []*Charge, cur currency.Code, rr cbc.Key) {
	for _, l := range lines {
		if l != nil {
			l.round(cur, rr)
		}
	}
}

func extendJSONSchemaWithChargeKey(schema *jsonschema.Schema) {
	prop, ok := schema.Properties.Get("key")
	if !ok {
		return
	}
	prop.AnyOf = make([]*jsonschema.Schema, len(chargeKeyDefinitions))
	for i, v := range chargeKeyDefinitions {
		prop.AnyOf[i] = &jsonschema.Schema{
			Const: v.Key,
			Title: v.Name.String(),
		}
	}
	prop.AnyOf = append(prop.AnyOf, &jsonschema.Schema{
		Title:   "Other",
		Pattern: cbc.KeyPattern,
	})
}
