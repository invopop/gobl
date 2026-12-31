package br_test

import (
	"testing"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/regimes/br"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLineRounding(t *testing.T) {
	assert.Equal(t, tax.RoundingRuleLine, tax.RegimeDefFor("BR").GetRoundingRule())

	inv := &bill.Invoice{
		Currency:  "BRL",
		IssueDate: cal.MakeDate(2026, 6, 15),
		Series:    "1",
		Code:      "123",
		Supplier: &org.Party{
			Name:  "Fornecedor Ltda",
			TaxID: &tax.Identity{Country: "BR", Code: "55263640000186"},
		},
	}
	for range 3 {
		inv.Lines = append(inv.Lines, &bill.Line{
			Quantity: num.MakeAmount(1, 0),
			Item: &org.Item{
				Name:  "Produto",
				Price: num.NewAmount(1001, 2),
			},
			Taxes: tax.Set{
				{Category: br.TaxCategoryICMS, Percent: num.NewPercentage(18, 2)},
			},
		})
	}
	require.NoError(t, inv.Calculate())

	ct := inv.Totals.Taxes.Category(br.TaxCategoryICMS)
	require.NotNil(t, ct)
	assert.Equal(t, "30.03", ct.Rates[0].Base.String())
	assert.Equal(t, "5.40", ct.Rates[0].Amount.String(), "sum of the line amounts, not 5.41")
}
