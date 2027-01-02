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
		assert.ErrorContains(t, rules.Validate(c), "GOBL-ACC-TAXROW-05")
	})
	t.Run("rate in regime", func(t *testing.T) {
		c := testTaxTable()
		c.Rows[0].Rate = "unknown"
		assert.ErrorContains(t, rules.Validate(c), "GOBL-ACC-TAXROW-07")
	})
	t.Run("deductible only on purchases", func(t *testing.T) {
		c := testTaxTable()
		c.Rows[1].Side = acc.TaxRowSideSale
		assert.ErrorContains(t, rules.Validate(c), "GOBL-ACC-TAXROW-11")
		c.Rows[1].Side = acc.TaxRowSidePurchase
		c.Rows[1].Deductible = num.NewPercentage(1500, 3)
		assert.ErrorContains(t, rules.Validate(c), "GOBL-ACC-TAXROW-10")
	})
	t.Run("valid keys", func(t *testing.T) {
		c := testTaxTable()
		c.Rows[0].Profile = "other"
		c.Rows[0].Exigibility = "later"
		c.Rows[0].Match[0].Parties = []cbc.Key{"moon"}
		err := rules.Validate(c)
		assert.ErrorContains(t, err, "GOBL-ACC-TAXROW-08")
		assert.ErrorContains(t, err, "GOBL-ACC-TAXROW-09")
		assert.ErrorContains(t, err, "GOBL-ACC-TAXROW-12")
	})
}

func TestTaxTableCalculate(t *testing.T) {
	t.Run("country override", func(t *testing.T) {
		c := testTaxTable()
		c.Rows = append(c.Rows, &acc.TaxRow{
			Code:     "P-FR-VAT20",
			Name:     "Purchases with French VAT at the general rate",
			Side:     acc.TaxRowSidePurchase,
			Category: tax.CategoryVAT,
			Country:  "FR",
			Rate:     tax.RateGeneral,
			Profile:  acc.TaxRowProfileCharged,
		})
		require.NoError(t, c.Calculate())
		assert.Equal(t, tax.KeyStandard, c.RowFor("P-FR-VAT20").Key, "the key comes from the French regime")
		assert.NoError(t, rules.Validate(c))
		c.RowFor("P-FR-VAT20").Rate = "super-reduced-plus"
		assert.ErrorContains(t, rules.Validate(c), "GOBL-ACC-TAXROW-07")
	})
	t.Run("keys kept", func(t *testing.T) {
		c := testTaxTable()
		c.Rows[0].Key = tax.KeyExempt
		c.Rows[0].Rate = cbc.KeyEmpty
		require.NoError(t, c.Calculate())
		assert.Equal(t, tax.KeyExempt, c.Rows[0].Key)
		assert.NoError(t, rules.Validate(c))
	})
	t.Run("categories without keys", func(t *testing.T) {
		c := testTaxTable()
		require.NoError(t, c.Calculate())
		assert.Equal(t, cbc.KeyEmpty, c.RowFor("P-IRPF15").Key)
	})
	t.Run("nil rows", func(t *testing.T) {
		c := testTaxTable()
		c.Rows = append(c.Rows, nil)
		require.NoError(t, c.Calculate())
		assert.NoError(t, rules.Validate(c))
	})
}

func TestTaxRowValidation(t *testing.T) {
	t.Run("required", func(t *testing.T) {
		c := testTaxTable()
		c.Rows = append(c.Rows, &acc.TaxRow{})
		err := rules.Validate(c)
		for _, code := range []string{"01", "02", "04"} {
			assert.ErrorContains(t, err, "GOBL-ACC-TAXROW-"+code)
		}
	})
	t.Run("side", func(t *testing.T) {
		c := testTaxTable()
		c.Rows[0].Side = "both"
		assert.ErrorContains(t, rules.Validate(c), "GOBL-ACC-TAXROW-03")
	})
	t.Run("key in category", func(t *testing.T) {
		c := testTaxTable()
		c.Rows[0].Key = "unknown"
		assert.ErrorContains(t, rules.Validate(c), "GOBL-ACC-TAXROW-06")
	})
	t.Run("deductible must be positive", func(t *testing.T) {
		c := testTaxTable()
		c.Rows[1].Deductible = num.NewPercentage(-10, 2)
		assert.ErrorContains(t, rules.Validate(c), "GOBL-ACC-TAXROW-10")
	})
	t.Run("deductible needs a side", func(t *testing.T) {
		c := testTaxTable()
		c.Rows[1].Side = cbc.KeyEmpty
		assert.ErrorContains(t, rules.Validate(c), "GOBL-ACC-TAXROW-11")
	})
	t.Run("payment exigibility and capital goods", func(t *testing.T) {
		c := testTaxTable()
		c.Rows[1].Exigibility = acc.TaxRowExigibilityPayment
		c.Rows[1].CapitalGoods = true
		require.NoError(t, c.Calculate())
		assert.NoError(t, rules.Validate(c))
	})
}
