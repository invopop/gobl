package fr_test

import (
	"testing"

	"github.com/invopop/gobl/cbc"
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
		{"intermediate Réunion", tax.RateIntermediate, fr.RegionReunion, "10%"},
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

	t.Run("unknown region", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		combo := inv.Lines[0].Taxes[0]
		combo.Ext = combo.Ext.Set(fr.ExtKeyRegion, "GF")
		require.NoError(t, inv.Calculate())
		assert.ErrorContains(t, rules.Validate(inv), "[GOBL-FR-TAX-COMBO-01]")
	})
}
