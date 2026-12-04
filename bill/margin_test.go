package bill_test

import (
	"testing"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func marginInvoice(t *testing.T) *bill.Invoice {
	t.Helper()
	inv := baseInvoice(t,
		&bill.Line{
			Quantity: num.MakeAmount(1, 0),
			Item:     &org.Item{Name: "Oil painting", Price: num.NewAmount(100000, 2)},
			Taxes:    tax.Set{{Category: tax.CategoryVAT, Key: tax.KeyMarginArt, Rate: tax.RateGeneral}},
		},
		&bill.Line{
			Quantity: num.MakeAmount(1, 0),
			Item:     &org.Item{Name: "Frame", Price: num.NewAmount(10000, 2)},
			Taxes:    tax.Set{{Category: tax.CategoryVAT, Rate: tax.RateGeneral}},
		},
	)
	inv.Tax.PricesInclude = ""
	return inv
}

func TestMarginSchemeTotals(t *testing.T) {
	for _, rr := range []cbc.Key{tax.RoundingRulePrecise, tax.RoundingRuleCurrency} {
		t.Run(rr.String(), func(t *testing.T) {
			inv := marginInvoice(t)
			inv.Tax.Rounding = rr
			require.NoError(t, inv.Calculate())
			require.NoError(t, rules.Validate(inv))

			assert.Equal(t, "21.0%", inv.Lines[0].Taxes[0].Percent.String(), "rate kept")
			rates := inv.Totals.Taxes.Category(tax.CategoryVAT).Rates
			require.Len(t, rates, 2, "margin kept apart from standard at the same percent")
			assert.Equal(t, tax.KeyMarginArt, rates[0].Key)
			assert.Equal(t, "1000.00", rates[0].Base.String())
			assert.Equal(t, "21.0%", rates[0].Percent.String())
			assert.Equal(t, "0.00", rates[0].Amount.String())
			assert.Equal(t, "21.00", rates[1].Amount.String())

			assert.Equal(t, "1100.00", inv.Totals.Total.String())
			assert.Equal(t, "21.00", inv.Totals.Tax.String())
			assert.Equal(t, "1121.00", inv.Totals.Payable.String())
		})
	}
}

func TestMarginSchemePricesInclude(t *testing.T) {
	inv := marginInvoice(t)
	inv.Tax.PricesInclude = tax.CategoryVAT
	require.NoError(t, inv.Calculate())
	rates := inv.Totals.Taxes.Category(tax.CategoryVAT).Rates
	assert.Equal(t, "1000.00", rates[0].Base.String(), "nothing removed from margin price")
	assert.Equal(t, "0.00", rates[0].Amount.String())
	assert.Equal(t, "82.64", rates[1].Base.String())
	assert.Equal(t, "1100.00", inv.Totals.Payable.String())

	require.NoError(t, inv.RemoveIncludedTaxes())
	assert.Equal(t, "1000.00", inv.Lines[0].Item.Price.String())
	assert.Equal(t, "1100.00", inv.Totals.Payable.String())
}

func TestMarginSchemeRecalculateTotal(t *testing.T) {
	inv := marginInvoice(t)
	require.NoError(t, inv.Calculate())
	tt := inv.Totals.Taxes
	tt.Calculate("EUR", tax.RoundingRulePrecise)
	assert.Equal(t, "0.00", tt.Category(tax.CategoryVAT).Rates[0].Amount.String())
	assert.Equal(t, "21.00", tt.Sum.String())
}

func TestMarginSchemeValidation(t *testing.T) {
	inv := marginInvoice(t)
	inv.Lines[0].Taxes[0].Rate = ""
	inv.Lines[0].Taxes[0].Percent = nil
	require.NoError(t, inv.Calculate())
	err := rules.Validate(inv)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "tax combo percent required or invalid for key in regime")
}
