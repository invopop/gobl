package bill_test

import (
	"encoding/json"
	"testing"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/l10n"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func includedInvoice(regime l10n.TaxCountryCode, rounding cbc.Key, lines ...*bill.Line) *bill.Invoice {
	return &bill.Invoice{
		Regime:    tax.WithRegime(regime),
		IssueDate: cal.MakeDate(2026, 6, 1),
		Tax:       &bill.Tax{Rounding: rounding},
		Lines:     lines,
	}
}

func includedLine(price int64, taxes ...*tax.Combo) *bill.Line {
	return &bill.Line{
		Quantity: num.MakeAmount(1, 0),
		Item:     &org.Item{Name: "Test", Price: num.NewAmount(price, 2)},
		Taxes:    taxes,
	}
}

func includedCombo(cat cbc.Code, percent int64, included bool) *tax.Combo {
	return &tax.Combo{Category: cat, Percent: num.NewPercentage(percent, 3), Included: included}
}

func TestInvoiceIncludedTaxes(t *testing.T) {
	for _, rr := range []cbc.Key{tax.RoundingRulePrecise, tax.RoundingRuleCurrency} {
		t.Run(rr.String(), func(t *testing.T) {
			t.Run("multiple categories", func(t *testing.T) {
				inv := includedInvoice("IN", rr,
					includedLine(11800, includedCombo("CGST", 90, true), includedCombo("SGST", 90, true)),
				)
				require.NoError(t, inv.Calculate())
				assert.Equal(t, "118.00", inv.Totals.Sum.String())
				assert.Equal(t, "18.00", inv.Totals.TaxIncluded.String())
				assert.Equal(t, "100.00", inv.Totals.Total.String())
				assert.Equal(t, "118.00", inv.Totals.Payable.String())

				require.NoError(t, inv.RemoveIncludedTaxes())
				assert.Equal(t, "100.0000", inv.Lines[0].Item.Price.String())
				assert.False(t, inv.Lines[0].Taxes[0].Included)
				assert.False(t, inv.Lines[0].Taxes[1].Included)
				assert.Nil(t, inv.Totals.TaxIncluded)
				assert.Nil(t, inv.Totals.Rounding)
				assert.Equal(t, "118.00", inv.Totals.Payable.String())
			})

			t.Run("partially included", func(t *testing.T) {
				inv := includedInvoice("IN", rr,
					includedLine(10900, includedCombo("CGST", 90, true), includedCombo("SGST", 90, false)),
				)
				require.NoError(t, inv.Calculate())
				assert.Equal(t, "9.00", inv.Totals.TaxIncluded.String())
				assert.Equal(t, "100.00", inv.Totals.Total.String())
				assert.Equal(t, "118.00", inv.Totals.Payable.String())
			})

			t.Run("mixed lines are grouped apart", func(t *testing.T) {
				inv := includedInvoice("ES", rr,
					includedLine(12100, includedCombo("VAT", 210, true)),
					includedLine(20000, includedCombo("VAT", 210, false)),
				)
				require.NoError(t, inv.Calculate())
				rates := inv.Totals.Taxes.Category(tax.CategoryVAT).Rates
				require.Len(t, rates, 2)
				assert.True(t, rates[0].Included)
				assert.Equal(t, "100.00", rates[0].Base.String())
				assert.Equal(t, "21.00", rates[0].Amount.String())
				assert.False(t, rates[1].Included)
				assert.Equal(t, "200.00", rates[1].Base.String())
				assert.Equal(t, "42.00", rates[1].Amount.String())
				assert.Equal(t, "21.00", inv.Totals.TaxIncluded.String())
				assert.Equal(t, "300.00", inv.Totals.Total.String())
				assert.Equal(t, "363.00", inv.Totals.Payable.String())

				require.NoError(t, inv.RemoveIncludedTaxes())
				rates = inv.Totals.Taxes.Category(tax.CategoryVAT).Rates
				require.Len(t, rates, 1)
				assert.Equal(t, "300.00", rates[0].Base.String())
				assert.Equal(t, "363.00", inv.Totals.Payable.String())
			})

			t.Run("exempt has nothing to include", func(t *testing.T) {
				inv := includedInvoice("ES", rr,
					includedLine(10000, &tax.Combo{Category: tax.CategoryVAT, Key: tax.KeyExempt, Included: true}),
				)
				require.NoError(t, inv.Calculate())
				assert.False(t, inv.Totals.Taxes.Categories[0].Rates[0].Included)
				assert.Nil(t, inv.Totals.TaxIncluded)
				assert.Equal(t, "100.00", inv.Totals.Payable.String())
			})

			t.Run("retained", func(t *testing.T) {
				inv := includedInvoice("ES", rr, includedLine(10000, includedCombo("IRPF", 150, true)))
				assert.ErrorIs(t, inv.Calculate(), tax.ErrInvalidPricesInclude)
			})
		})
	}

	t.Run("without tax object", func(t *testing.T) {
		inv := includedInvoice("PT", "", includedLine(12300, includedCombo("VAT", 230, true)))
		inv.Tax = nil
		require.NoError(t, inv.RemoveIncludedTaxes())
		assert.Equal(t, "100.0000", inv.Lines[0].Item.Price.String())
		assert.Equal(t, "123.00", inv.Totals.Payable.String())
	})

	t.Run("prices include marks taxes", func(t *testing.T) {
		inv := includedInvoice("ES", "", includedLine(12100, includedCombo("VAT", 210, false)))
		inv.Tax.PricesInclude = tax.CategoryVAT
		require.NoError(t, inv.Calculate())
		assert.True(t, inv.Lines[0].Taxes[0].Included)
		assert.Equal(t, tax.CategoryVAT, inv.Tax.PricesInclude)
		first, err := json.Marshal(inv)
		require.NoError(t, err)
		require.NoError(t, inv.Calculate())
		second, err := json.Marshal(inv)
		require.NoError(t, err)
		assert.JSONEq(t, string(first), string(second))

		// documents calculated before the flag was available
		inv.Lines[0].Taxes[0].Included = false
		require.NoError(t, inv.RemoveIncludedTaxes())
		assert.Empty(t, inv.Tax.PricesInclude)
		assert.Equal(t, "100.0000", inv.Lines[0].Item.Price.String())
		assert.Equal(t, "121.00", inv.Totals.Payable.String())
	})
}

// Currency rounding must always add up to the original prices, whatever the
// combination of included taxes.
func TestInvoiceIncludedTaxesCurrencyAddsUp(t *testing.T) {
	var lines []*bill.Line
	want := num.MakeAmount(0, 2)
	for i := int64(0); i < 300; i++ {
		price := 101 + i*37
		cgst, sgst := includedCombo("CGST", 90, true), includedCombo("SGST", 90, true)
		switch i % 3 {
		case 1:
			cgst, sgst = includedCombo("CGST", 25, true), includedCombo("SGST", 25, true)
		case 2:
			// shares the CGST rate with the first combination
			sgst = includedCombo("SGST", 25, true)
		}
		lines = append(lines, includedLine(price, cgst, sgst))
		want = want.Add(num.MakeAmount(price, 2))

		inv := includedInvoice("IN", tax.RoundingRuleCurrency, lines...)
		require.NoError(t, inv.Calculate())
		require.Equal(t, want.String(), inv.Totals.Payable.String())
		for _, ct := range inv.Totals.Taxes.Categories {
			base := num.MakeAmount(0, 2)
			for _, rt := range ct.Rates {
				base = base.Add(rt.Base)
			}
			require.Equal(t, inv.Totals.Total.String(), base.String())
		}
	}
}
