package tax_test

import (
	"testing"

	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/num"
	_ "github.com/invopop/gobl/regimes"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testChart() *tax.Chart {
	return &tax.Chart{
		Regime: tax.WithRegime("ES"),
		Code:   "es-basic",
		Name:   "Spanish VAT and IRPF",
		Codes: []*tax.ChartCode{
			{
				Code:     "S-VAT21",
				Name:     "Sales with VAT at the general rate",
				Side:     tax.ChartSideSale,
				Category: tax.CategoryVAT,
				Key:      tax.KeyStandard,
				Rate:     tax.RateGeneral,
				Profile:  tax.ChartProfileCharged,
				Match:    []*tax.ChartMatch{{Keys: []cbc.Key{tax.KeyStandard}, Parties: []cbc.Key{tax.ChartPartyDomestic}}},
			},
			{
				Code:       "P-VAT21-ND",
				Name:       "Purchases with VAT at the general rate, half deductible",
				Side:       tax.ChartSidePurchase,
				Category:   tax.CategoryVAT,
				Rate:       tax.RateGeneral,
				Deductible: num.NewPercentage(500, 3),
			},
			{
				Code:     "P-IRPF15",
				Name:     "Professional withholding",
				Side:     tax.ChartSidePurchase,
				Category: "IRPF",
				Percent:  num.NewPercentage(150, 3),
				Profile:  tax.ChartProfileRetained,
			},
		},
	}
}

func TestChartValidation(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		c := testChart()
		require.NoError(t, c.Calculate())
		assert.NoError(t, rules.Validate(c))
		assert.Equal(t, "P-IRPF15", c.CodeFor("P-IRPF15").Code.String())
		assert.Nil(t, c.CodeFor("X"))
		combo := c.CodeFor("S-VAT21").Combo()
		assert.Equal(t, tax.CategoryVAT, combo.Category)
		assert.Nil(t, combo.Percent, "the percent follows the rate on a line's date")
	})
	t.Run("requires code, name and codes", func(t *testing.T) {
		err := rules.Validate(&tax.Chart{})
		assert.ErrorContains(t, err, "GOBL-TAX-CHART-01")
		assert.ErrorContains(t, err, "GOBL-TAX-CHART-02")
		assert.ErrorContains(t, err, "GOBL-TAX-CHART-03")
	})
	t.Run("unique codes", func(t *testing.T) {
		c := testChart()
		c.Codes = append(c.Codes, c.Codes[0])
		assert.ErrorContains(t, rules.Validate(c), "GOBL-TAX-CHART-04")
	})
	t.Run("category in regime", func(t *testing.T) {
		c := testChart()
		c.Codes[0].Category = "GST"
		assert.ErrorContains(t, rules.Validate(c), "GOBL-TAX-CHARTCODE-05")
	})
	t.Run("rate in regime", func(t *testing.T) {
		c := testChart()
		c.Codes[0].Rate = "unknown"
		assert.ErrorContains(t, rules.Validate(c), "GOBL-TAX-CHARTCODE-07")
	})
	t.Run("deductible only on purchases", func(t *testing.T) {
		c := testChart()
		c.Codes[1].Side = tax.ChartSideSale
		assert.ErrorContains(t, rules.Validate(c), "GOBL-TAX-CHARTCODE-11")
		c.Codes[1].Side = tax.ChartSidePurchase
		c.Codes[1].Deductible = num.NewPercentage(1500, 3)
		assert.ErrorContains(t, rules.Validate(c), "GOBL-TAX-CHARTCODE-10")
	})
	t.Run("valid keys", func(t *testing.T) {
		c := testChart()
		c.Codes[0].Profile = "other"
		c.Codes[0].Exigibility = "later"
		c.Codes[0].Match[0].Parties = []cbc.Key{"moon"}
		err := rules.Validate(c)
		assert.ErrorContains(t, err, "GOBL-TAX-CHARTCODE-08")
		assert.ErrorContains(t, err, "GOBL-TAX-CHARTCODE-09")
		assert.ErrorContains(t, err, "GOBL-TAX-CHARTCODE-12")
	})
}
