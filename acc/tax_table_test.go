package acc_test

import (
	"testing"

	"github.com/invopop/gobl/acc"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/num"
	_ "github.com/invopop/gobl/regimes"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testTaxTable() *acc.TaxTable {
	return &acc.TaxTable{
		Regime: tax.WithRegime("ES"),
		Code:   "ES-VAT",
		Name:   "Spanish VAT and IRPF",
		Rows: []*acc.TaxRow{
			{
				Code:     "S-VAT21",
				Name:     "Sales with VAT at the general rate",
				Side:     acc.TaxRowSideSale,
				Category: tax.CategoryVAT,
				Key:      tax.KeyStandard,
				Rate:     tax.RateGeneral,
				Profile:  acc.TaxRowProfileCharged,
				Match:    []*acc.TaxRowMatch{{Keys: []cbc.Key{tax.KeyStandard}, Parties: []cbc.Key{acc.TaxRowPartyDomestic}}},
			},
			{
				Code:       "P-VAT21-ND",
				Name:       "Purchases with VAT at the general rate, half deductible",
				Side:       acc.TaxRowSidePurchase,
				Category:   tax.CategoryVAT,
				Rate:       tax.RateGeneral,
				Deductible: num.NewPercentage(500, 3),
			},
			{
				Code:     "P-IRPF15",
				Name:     "Professional withholding",
				Side:     acc.TaxRowSidePurchase,
				Category: "IRPF",
				Percent:  num.NewPercentage(150, 3),
				Profile:  acc.TaxRowProfileRetained,
			},
		},
	}
}

func TestTaxTableValidation(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		c := testTaxTable()
		require.NoError(t, c.Calculate())
		assert.NoError(t, rules.Validate(c))
		assert.Equal(t, "P-IRPF15", c.RowFor("P-IRPF15").Code.String())
		assert.Nil(t, c.RowFor("X"))
		combo := c.RowFor("S-VAT21").Combo()
		assert.Equal(t, tax.CategoryVAT, combo.Category)
		assert.Nil(t, combo.Percent, "the percent follows the rate on a line's date")
	})
	t.Run("requires code, name and codes", func(t *testing.T) {
		err := rules.Validate(&acc.TaxTable{})
		assert.ErrorContains(t, err, "GOBL-ACC-TAXTABLE-01")
		assert.ErrorContains(t, err, "GOBL-ACC-TAXTABLE-02")
		assert.ErrorContains(t, err, "GOBL-ACC-TAXTABLE-03")
	})
	t.Run("unique codes", func(t *testing.T) {
		c := testTaxTable()
		c.Rows = append(c.Rows, c.Rows[0])
		assert.ErrorContains(t, rules.Validate(c), "GOBL-ACC-TAXTABLE-04")
	})
	t.Run("category in regime", func(t *testing.T) {
		c := testTaxTable()
		c.Rows[0].Category = "GST"
		assert.ErrorContains(t, rules.Validate(c), "GOBL-ACC-TAXTABLE-09")
	})
	t.Run("rate in regime", func(t *testing.T) {
		c := testTaxTable()
		c.Rows[0].Rate = "unknown"
		assert.ErrorContains(t, rules.Validate(c), "GOBL-ACC-TAXTABLE-11")
	})
	t.Run("deductible only on purchases", func(t *testing.T) {
		c := testTaxTable()
		c.Rows[1].Side = acc.TaxRowSideSale
		assert.ErrorContains(t, rules.Validate(c), "GOBL-ACC-TAXTABLE-15")
		c.Rows[1].Side = acc.TaxRowSidePurchase
		c.Rows[1].Deductible = num.NewPercentage(1500, 3)
		assert.ErrorContains(t, rules.Validate(c), "GOBL-ACC-TAXTABLE-14")
	})
	t.Run("valid keys", func(t *testing.T) {
		c := testTaxTable()
		c.Rows[0].Profile = "other"
		c.Rows[0].Exigibility = "later"
		c.Rows[0].Match[0].Parties = []cbc.Key{"moon"}
		err := rules.Validate(c)
		assert.ErrorContains(t, err, "GOBL-ACC-TAXTABLE-12")
		assert.ErrorContains(t, err, "GOBL-ACC-TAXTABLE-13")
		assert.ErrorContains(t, err, "GOBL-ACC-TAXTABLE-16")
	})
}
