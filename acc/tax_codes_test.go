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

func testTaxCodes() *acc.TaxCodes {
	return &acc.TaxCodes{
		Regime: tax.WithRegime("ES"),
		Code:   "ES-VAT",
		Name:   "Spanish VAT and IRPF",
		Codes: []*acc.TaxCode{
			{
				Code:     "S-VAT21",
				Name:     "Sales with VAT at the general rate",
				Side:     acc.TaxCodeSideSale,
				Category: tax.CategoryVAT,
				Key:      tax.KeyStandard,
				Rate:     tax.RateGeneral,
				Profile:  acc.TaxCodeProfileCharged,
				Match:    []*acc.TaxCodeMatch{{Keys: []cbc.Key{tax.KeyStandard}, Parties: []cbc.Key{acc.TaxCodePartyDomestic}}},
			},
			{
				Code:       "P-VAT21-ND",
				Name:       "Purchases with VAT at the general rate, half deductible",
				Side:       acc.TaxCodeSidePurchase,
				Category:   tax.CategoryVAT,
				Rate:       tax.RateGeneral,
				Deductible: num.NewPercentage(500, 3),
			},
			{
				Code:     "P-IRPF15",
				Name:     "Professional withholding",
				Side:     acc.TaxCodeSidePurchase,
				Category: "IRPF",
				Percent:  num.NewPercentage(150, 3),
				Profile:  acc.TaxCodeProfileRetained,
			},
		},
	}
}

func TestTaxCodesValidation(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		c := testTaxCodes()
		require.NoError(t, c.Calculate())
		assert.NoError(t, rules.Validate(c))
		assert.Equal(t, "P-IRPF15", c.CodeFor("P-IRPF15").Code.String())
		assert.Nil(t, c.CodeFor("X"))
		combo := c.CodeFor("S-VAT21").Combo()
		assert.Equal(t, tax.CategoryVAT, combo.Category)
		assert.Nil(t, combo.Percent, "the percent follows the rate on a line's date")
	})
	t.Run("requires code, name and codes", func(t *testing.T) {
		err := rules.Validate(&acc.TaxCodes{})
		assert.ErrorContains(t, err, "GOBL-ACC-TAXCODES-01")
		assert.ErrorContains(t, err, "GOBL-ACC-TAXCODES-02")
		assert.ErrorContains(t, err, "GOBL-ACC-TAXCODES-03")
	})
	t.Run("unique codes", func(t *testing.T) {
		c := testTaxCodes()
		c.Codes = append(c.Codes, c.Codes[0])
		assert.ErrorContains(t, rules.Validate(c), "GOBL-ACC-TAXCODES-04")
	})
	t.Run("category in regime", func(t *testing.T) {
		c := testTaxCodes()
		c.Codes[0].Category = "GST"
		assert.ErrorContains(t, rules.Validate(c), "GOBL-ACC-TAXCODE-05")
	})
	t.Run("rate in regime", func(t *testing.T) {
		c := testTaxCodes()
		c.Codes[0].Rate = "unknown"
		assert.ErrorContains(t, rules.Validate(c), "GOBL-ACC-TAXCODE-07")
	})
	t.Run("deductible only on purchases", func(t *testing.T) {
		c := testTaxCodes()
		c.Codes[1].Side = acc.TaxCodeSideSale
		assert.ErrorContains(t, rules.Validate(c), "GOBL-ACC-TAXCODE-11")
		c.Codes[1].Side = acc.TaxCodeSidePurchase
		c.Codes[1].Deductible = num.NewPercentage(1500, 3)
		assert.ErrorContains(t, rules.Validate(c), "GOBL-ACC-TAXCODE-10")
	})
	t.Run("valid keys", func(t *testing.T) {
		c := testTaxCodes()
		c.Codes[0].Profile = "other"
		c.Codes[0].Exigibility = "later"
		c.Codes[0].Match[0].Parties = []cbc.Key{"moon"}
		err := rules.Validate(c)
		assert.ErrorContains(t, err, "GOBL-ACC-TAXCODE-08")
		assert.ErrorContains(t, err, "GOBL-ACC-TAXCODE-09")
		assert.ErrorContains(t, err, "GOBL-ACC-TAXCODE-12")
	})
}
