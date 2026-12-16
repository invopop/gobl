package fr

import (
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/gobl/tax"
)

func taxComboRules() *rules.Set {
	return rules.For(new(tax.Combo),
		rules.When(
			is.AnyOf(
				is.Expr(`string(Country) == "FR"`),
				is.AllOf(
					is.Expr(`string(Country) == ""`),
					is.InContext(tax.RegimeIn(CountryCode)),
				),
			),
			rules.Field("ext",
				rules.Assert("01", "fr-region extension must be GP, MQ or RE",
					tax.ExtensionsHasCodes(ExtKeyRegion, RegionGuadeloupe, RegionMartinique, RegionReunion),
				),
			),
		),
	)
}
