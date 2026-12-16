package fr_test

import (
	"testing"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cbc"
	_ "github.com/invopop/gobl/regimes/es"
	"github.com/invopop/gobl/regimes/fr"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOverseasVATRates(t *testing.T) {
	tests := []struct {
		name    string
		rate    cbc.Key
		region  cbc.Code
		percent string
	}{
		{"general mainland", tax.RateGeneral, "", "20%"},
		{"general Guadeloupe", tax.RateGeneral, fr.RegionGuadeloupe, "8.5%"},
		{"general Martinique", tax.RateGeneral, fr.RegionMartinique, "8.5%"},
		{"general Réunion", tax.RateGeneral, fr.RegionReunion, "8.5%"},
		{"reduced mainland", tax.RateReduced, "", "5.5%"},
		{"reduced Guadeloupe", tax.RateReduced, fr.RegionGuadeloupe, "2.1%"},
		{"reduced Martinique", tax.RateReduced, fr.RegionMartinique, "2.1%"},
		{"reduced Réunion", tax.RateReduced, fr.RegionReunion, "2.1%"},
		{"intermediate mainland", tax.RateIntermediate, "", "10%"},
		{"intermediate Guadeloupe", tax.RateIntermediate, fr.RegionGuadeloupe, "2.1%"},
		{"intermediate Martinique", tax.RateIntermediate, fr.RegionMartinique, "2.1%"},
		{"intermediate Réunion", tax.RateIntermediate, fr.RegionReunion, "2.1%"},
		{"super-reduced Réunion", tax.RateSuperReduced, fr.RegionReunion, "2.1%"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inv := testInvoiceStandard(t)
			combo := inv.Lines[0].Taxes[0]
			combo.Rate = tt.rate
			if tt.region != "" {
				combo.Ext = combo.Ext.Set(fr.ExtKeyRegion, tt.region)
			}
			require.NoError(t, inv.Calculate())
			require.NoError(t, rules.Validate(inv))
			require.NotNil(t, combo.Percent)
			assert.Equal(t, tt.percent, combo.Percent.String())
		})
	}

	t.Run("French VAT on a foreign invoice", func(t *testing.T) {
		inv := testInvoiceForeign(t)
		combo := inv.Lines[0].Taxes[0]
		combo.Ext = combo.Ext.Set(fr.ExtKeyRegion, fr.RegionReunion)
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
		assert.Equal(t, "8.5%", combo.Percent.String())
	})

	t.Run("unknown region on a foreign invoice", func(t *testing.T) {
		inv := testInvoiceForeign(t)
		combo := inv.Lines[0].Taxes[0]
		combo.Ext = combo.Ext.Set(fr.ExtKeyRegion, "GF")
		require.NoError(t, inv.Calculate())
		assert.ErrorContains(t, rules.Validate(inv), "[GOBL-FR-TAX-COMBO-01]")
	})

	t.Run("unknown region on a French combo before calculation", func(t *testing.T) {
		combo := &tax.Combo{
			Category: tax.CategoryVAT,
			Country:  "FR",
			Rate:     tax.RateGeneral,
			Ext:      tax.ExtensionsOf(cbc.CodeMap{fr.ExtKeyRegion: "GF"}),
		}
		assert.ErrorContains(t, rules.Validate(combo), "[GOBL-FR-TAX-COMBO-01]")
	})

	t.Run("foreign combo on a French invoice", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		combo := inv.Lines[0].Taxes[0]
		combo.Country = "ES"
		combo.Ext = combo.Ext.Set(fr.ExtKeyRegion, "GF")
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
		assert.Equal(t, "21.0%", combo.Percent.String())
	})

	t.Run("unknown region", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		combo := inv.Lines[0].Taxes[0]
		combo.Ext = combo.Ext.Set(fr.ExtKeyRegion, "GF")
		require.NoError(t, inv.Calculate())
		assert.ErrorContains(t, rules.Validate(inv), "[GOBL-FR-TAX-COMBO-01]")
	})
}

func testInvoiceForeign(t *testing.T) *bill.Invoice {
	t.Helper()
	inv := testInvoiceStandard(t)
	inv.Supplier.TaxID = &tax.Identity{Country: "ES", Code: "B98602642"}
	inv.Lines[0].Taxes[0].Country = "FR"
	return inv
}
