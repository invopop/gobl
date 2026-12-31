package br_test

import (
	"testing"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/regimes/br"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTaxCategoryBases(t *testing.T) {
	inv := &bill.Invoice{
		Currency:  "BRL",
		IssueDate: cal.MakeDate(2026, 6, 15),
		Series:    "1",
		Code:      "123",
		Supplier: &org.Party{
			Name:  "Fornecedor Ltda",
			TaxID: &tax.Identity{Country: "BR", Code: "55263640000186"},
		},
		Lines: []*bill.Line{
			{
				Quantity: num.MakeAmount(1, 0),
				Item: &org.Item{
					Name:  "Produto",
					Price: num.NewAmount(100000, 2),
				},
				Taxes: tax.Set{
					{Category: br.TaxCategoryICMS, Percent: num.NewPercentage(18, 2)},
					{Category: br.TaxCategoryPIS, Percent: num.NewPercentage(165, 4)},
					{Category: br.TaxCategoryCOFINS, Percent: num.NewPercentage(76, 3)},
					{Category: br.TaxCategoryCBS, Percent: num.NewPercentage(9, 3)},
					{Category: br.TaxCategoryIBS, Percent: num.NewPercentage(1, 3)},
				},
			},
		},
	}
	require.NoError(t, inv.Calculate())

	tests := []struct {
		cat    cbc.Code
		base   string
		amount string
	}{
		{br.TaxCategoryICMS, "1000.00", "180.00"},
		{br.TaxCategoryPIS, "820.00", "13.53"},
		{br.TaxCategoryCOFINS, "820.00", "62.32"},
		{br.TaxCategoryCBS, "744.15", "6.70"},
		{br.TaxCategoryIBS, "744.15", "0.74"},
	}
	for _, test := range tests {
		ct := inv.Totals.Taxes.Category(test.cat)
		require.NotNil(t, ct, test.cat)
		assert.Equal(t, test.base, ct.Rates[0].Base.String(), test.cat)
		assert.Equal(t, test.amount, ct.Amount.String(), test.cat)
	}
	assert.Equal(t, "0.00", inv.Totals.Tax.String())
}
