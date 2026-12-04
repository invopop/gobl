package en16931_test

import (
	"testing"

	"github.com/invopop/gobl/addons/eu/en16931"
	"github.com/invopop/gobl/catalogues/cef"
	"github.com/invopop/gobl/catalogues/untdid"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/norm"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/regimes/es"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTaxComboNormalization(t *testing.T) {
	t.Run("standard VAT rate", func(t *testing.T) {
		p := num.MakePercentage(19, 2)
		c := &tax.Combo{
			Category: tax.CategoryVAT,
			Key:      tax.KeyStandard,
			Percent:  &p,
		}
		norm.Normalize(c, tax.AddonContext(en16931.V2017))
		assert.Equal(t, "S", c.Ext.Get(untdid.ExtKeyTaxCategory).String())
		assert.Equal(t, "19%", c.Percent.String())
	})

	t.Run("unkown rate", func(t *testing.T) {
		c := &tax.Combo{
			Category: tax.CategoryVAT,
			Key:      cbc.Key("unknown"),
			Percent:  num.NewPercentage(19, 2),
		}
		norm.Normalize(c, tax.AddonContext(en16931.V2017))
		assert.True(t, c.Ext.IsZero())
	})
	t.Run("IGIC", func(t *testing.T) {
		c := &tax.Combo{
			Category: es.TaxCategoryIGIC,
			Percent:  num.NewPercentage(7, 2),
		}
		norm.Normalize(c, tax.AddonContext(en16931.V2017))
		assert.Equal(t, "L", c.Ext.Get(untdid.ExtKeyTaxCategory).String())
		assert.Equal(t, "7%", c.Percent.String())
	})

	t.Run("IPSI", func(t *testing.T) {
		c := &tax.Combo{
			Category: es.TaxCategoryIPSI,
			Percent:  num.NewPercentage(7, 2),
		}
		norm.Normalize(c, tax.AddonContext(en16931.V2017))
		assert.Equal(t, "M", c.Ext.Get(untdid.ExtKeyTaxCategory).String())
		assert.Equal(t, "7%", c.Percent.String())
	})
	t.Run("exempt", func(t *testing.T) {
		c := &tax.Combo{
			Category: tax.CategoryVAT,
			Key:      tax.KeyExempt,
		}
		norm.Normalize(c, tax.AddonContext(en16931.V2017))
		assert.Equal(t, "E", c.Ext.Get(untdid.ExtKeyTaxCategory).String())
	})
	t.Run("missing rate, without percent", func(t *testing.T) {
		c := &tax.Combo{
			Category: tax.CategoryVAT,
		}
		norm.Normalize(c, tax.AddonContext(en16931.V2017))
		// this will raise validation error later
		assert.Equal(t, "S", c.Ext.Get(untdid.ExtKeyTaxCategory).String())
	})

	t.Run("missing rate, with percent", func(t *testing.T) {
		c := &tax.Combo{
			Category: tax.CategoryVAT,
			Percent:  num.NewPercentage(19, 3),
		}
		norm.Normalize(c, tax.AddonContext(en16931.V2017))
		assert.Equal(t, "S", c.Ext.Get(untdid.ExtKeyTaxCategory).String())
	})

	t.Run("missing rate, with zero percent", func(t *testing.T) {
		c := &tax.Combo{
			Category: tax.CategoryVAT,
			Key:      tax.KeyZero,
			Percent:  num.NewPercentage(0, 3),
		}
		norm.Normalize(c, tax.AddonContext(en16931.V2017))
		assert.Equal(t, "Z", c.Ext.Get(untdid.ExtKeyTaxCategory).String())
	})

	t.Run("margin schemes", func(t *testing.T) {
		tests := []struct {
			key   cbc.Key
			vatex cbc.Code
		}{
			{tax.KeyMarginTravel, "VATEX-EU-D"},
			{tax.KeyMarginSecondHand, "VATEX-EU-F"},
			{tax.KeyMarginArt, "VATEX-EU-I"},
			{tax.KeyMarginAntiques, "VATEX-EU-J"},
		}
		for _, ts := range tests {
			t.Run(ts.key.String(), func(t *testing.T) {
				c := &tax.Combo{
					Category: tax.CategoryVAT,
					Key:      ts.key,
					Percent:  num.NewPercentage(0, 2),
				}
				norm.Normalize(c, tax.AddonContext(en16931.V2017))
				assert.Equal(t, ts.key, c.Key)
				assert.Equal(t, "E", c.Ext.Get(untdid.ExtKeyTaxCategory).String())
				assert.Equal(t, ts.vatex, c.Ext.Get(cef.ExtKeyVATEX))
				assert.Equal(t, "0%", c.Percent.String())
			})
		}
	})

	t.Run("exempt with a margin scheme VATEX code stays exempt", func(t *testing.T) {
		c := &tax.Combo{
			Category: tax.CategoryVAT,
			Key:      tax.KeyExempt,
			Ext: tax.ExtensionsOf(cbc.CodeMap{
				cef.ExtKeyVATEX: "VATEX-EU-F",
			}),
		}
		norm.Normalize(c, tax.AddonContext(en16931.V2017))
		assert.Equal(t, tax.KeyExempt, c.Key)
		assert.Equal(t, "E", c.Ext.Get(untdid.ExtKeyTaxCategory).String())
		assert.Equal(t, "VATEX-EU-F", c.Ext.Get(cef.ExtKeyVATEX).String())
		assert.NoError(t, rules.Validate(c, tax.AddonContext(en16931.V2017)))
	})

	t.Run("margin scheme replaces another VATEX code", func(t *testing.T) {
		c := &tax.Combo{
			Category: tax.CategoryVAT,
			Key:      tax.KeyMarginArt,
			Percent:  num.NewPercentage(0, 2),
			Ext: tax.ExtensionsOf(cbc.CodeMap{
				untdid.ExtKeyTaxCategory: "S",
				cef.ExtKeyVATEX:          "VATEX-EU-F",
			}),
		}
		norm.Normalize(c, tax.AddonContext(en16931.V2017))
		assert.Equal(t, "E", c.Ext.Get(untdid.ExtKeyTaxCategory).String())
		assert.Equal(t, "VATEX-EU-I", c.Ext.Get(cef.ExtKeyVATEX).String())
	})

	t.Run("national margin scheme", func(t *testing.T) {
		c := &tax.Combo{
			Category: tax.CategoryVAT,
			Key:      tax.KeyMargin,
			Percent:  num.NewPercentage(0, 2),
		}
		norm.Normalize(c, tax.AddonContext(en16931.V2017))
		assert.False(t, c.Ext.Has(untdid.ExtKeyTaxCategory))
		assert.False(t, c.Ext.Has(cef.ExtKeyVATEX))
	})

	t.Run("sales tax", func(t *testing.T) {
		c := &tax.Combo{
			Category: tax.CategoryGST,
			Percent:  num.NewPercentage(19, 2),
		}
		norm.Normalize(c, tax.AddonContext(en16931.V2017))
		assert.Equal(t, "O", c.Ext.Get(untdid.ExtKeyTaxCategory).String())
		assert.Equal(t, "19%", c.Percent.String())
	})
}

func TestTaxComboValidation(t *testing.T) {
	t.Run("standard VAT rate", func(t *testing.T) {
		c := &tax.Combo{
			Category: tax.CategoryVAT,
			Key:      tax.KeyStandard,
			Percent:  num.NewPercentage(19, 2),
		}
		norm.Normalize(c, tax.AddonContext(en16931.V2017))
		err := rules.Validate(c, tax.AddonContext(en16931.V2017))
		assert.NoError(t, err)
		assert.Equal(t, "S", c.Ext.Get(untdid.ExtKeyTaxCategory).String())
		assert.Equal(t, "19%", c.Percent.String())
	})

	t.Run("exempt with vatex code", func(t *testing.T) {
		c := &tax.Combo{
			Category: tax.CategoryVAT,
			Key:      tax.KeyExempt,
			Ext: tax.ExtensionsOf(cbc.CodeMap{
				"cef-vatex": "VATEX-EU-132",
			}),
		}
		norm.Normalize(c, tax.AddonContext(en16931.V2017))
		assert.NoError(t, rules.Validate(c, tax.AddonContext(en16931.V2017)))
	})

	t.Run("exempt without vatex", func(t *testing.T) {
		// BR-E-10 is no longer enforced at the combo level (the invoice-level
		// exemption-note rule covers the remaining requirement), so an exempt
		// combo without a VATEX extension must validate.
		c := &tax.Combo{
			Category: tax.CategoryVAT,
			Key:      tax.KeyExempt,
		}
		norm.Normalize(c, tax.AddonContext(en16931.V2017))
		assert.NoError(t, rules.Validate(c, tax.AddonContext(en16931.V2017)))
	})

	t.Run("off-list country vatex code is accepted", func(t *testing.T) {
		c := &tax.Combo{
			Category: tax.CategoryVAT,
			Key:      tax.KeyExempt,
			Ext: tax.ExtensionsOf(cbc.CodeMap{
				"cef-vatex": "VATEX-FR-CGI261-1",
			}),
		}
		norm.Normalize(c, tax.AddonContext(en16931.V2017))
		err := rules.Validate(c, tax.AddonContext(en16931.V2017))
		assert.NoError(t, err)
	})

	t.Run("french CTC extended vatex code is accepted", func(t *testing.T) {
		c := &tax.Combo{
			Category: tax.CategoryVAT,
			Key:      tax.KeyExempt,
			Ext: tax.ExtensionsOf(cbc.CodeMap{
				"cef-vatex": "VATEX-FR-CGI275",
			}),
		}
		norm.Normalize(c, tax.AddonContext(en16931.V2017))
		err := rules.Validate(c, tax.AddonContext(en16931.V2017))
		assert.NoError(t, err)
	})

	t.Run("reverse charge without vatex", func(t *testing.T) {
		c := &tax.Combo{
			Category: tax.CategoryVAT,
			Key:      tax.KeyReverseCharge,
		}
		norm.Normalize(c, tax.AddonContext(en16931.V2017))
		err := rules.Validate(c, tax.AddonContext(en16931.V2017))
		assert.NoError(t, err)
		assert.Equal(t, "AE", c.Ext.Get(untdid.ExtKeyTaxCategory).String())
		assert.Nil(t, c.Percent)
	})

	t.Run("intra-community", func(t *testing.T) {
		c := &tax.Combo{
			Category: tax.CategoryVAT,
			Key:      tax.KeyIntraCommunity,
		}
		norm.Normalize(c, tax.AddonContext(en16931.V2017))
		err := rules.Validate(c, tax.AddonContext(en16931.V2017))
		assert.NoError(t, err)
		assert.Equal(t, "K", c.Ext.Get(untdid.ExtKeyTaxCategory).String())
		assert.Nil(t, c.Percent)
	})

	t.Run("export", func(t *testing.T) {
		c := &tax.Combo{
			Category: tax.CategoryVAT,
			Key:      tax.KeyExport,
		}
		norm.Normalize(c, tax.AddonContext(en16931.V2017))
		err := rules.Validate(c, tax.AddonContext(en16931.V2017))
		assert.NoError(t, err)
		assert.Equal(t, "G", c.Ext.Get(untdid.ExtKeyTaxCategory).String())
		assert.Nil(t, c.Percent)
	})
	t.Run("outside-scope", func(t *testing.T) {
		c := &tax.Combo{
			Category: tax.CategoryVAT,
			Key:      tax.KeyOutsideScope,
		}
		norm.Normalize(c, tax.AddonContext(en16931.V2017))
		err := rules.Validate(c, tax.AddonContext(en16931.V2017))
		assert.NoError(t, err)
		assert.Equal(t, "O", c.Ext.Get(untdid.ExtKeyTaxCategory).String())
		assert.Nil(t, c.Percent)
	})

	t.Run("VAT and IPSI mismatch", func(t *testing.T) {
		c := &tax.Combo{
			Category: tax.CategoryVAT,
			Percent:  num.NewPercentage(7, 2),
			Ext: tax.ExtensionsOf(cbc.CodeMap{
				untdid.ExtKeyTaxCategory: en16931.TaxCategoryIGIC,
			}),
		}
		norm.Normalize(c, tax.AddonContext(en16931.V2017))
		err := rules.Validate(c, tax.AddonContext(en16931.V2017))
		assert.NoError(t, err)
		assert.Equal(t, "S", c.Ext.Get(untdid.ExtKeyTaxCategory).String())
	})

	t.Run("zero with vatex code", func(t *testing.T) {
		c := &tax.Combo{
			Category: tax.CategoryVAT,
			Key:      tax.KeyZero,
			Ext: tax.ExtensionsOf(cbc.CodeMap{
				"cef-vatex": "VATEX-EU-132",
			}),
		}
		norm.Normalize(c, tax.AddonContext(en16931.V2017))
		err := rules.Validate(c, tax.AddonContext(en16931.V2017))
		assert.ErrorContains(t, err, "VATEX extension must not be set")
	})

	t.Run("standard with vatex code", func(t *testing.T) {
		c := &tax.Combo{
			Category: tax.CategoryVAT,
			Key:      tax.KeyStandard,
			Percent:  num.NewPercentage(19, 2),
			Ext: tax.ExtensionsOf(cbc.CodeMap{
				"cef-vatex": "VATEX-EU-132",
			}),
		}
		norm.Normalize(c, tax.AddonContext(en16931.V2017))
		err := rules.Validate(c, tax.AddonContext(en16931.V2017))
		assert.ErrorContains(t, err, "VATEX extension must not be set")
	})

	t.Run("nil", func(t *testing.T) {
		var tc *tax.Combo
		err := rules.Validate(tc, tax.AddonContext(en16931.V2017))
		assert.NoError(t, err)
	})

	t.Run("missing rate", func(t *testing.T) {
		c := &tax.Combo{
			Category: tax.CategoryVAT,
			Percent:  num.NewPercentage(19, 2),
		}
		norm.Normalize(c, tax.AddonContext(en16931.V2017))
		c.Ext = tax.Extensions{} // override
		err := rules.Validate(c, tax.AddonContext(en16931.V2017))
		assert.ErrorContains(t, err, "tax category extension is required")
	})

	t.Run("margin scheme at 0%", func(t *testing.T) {
		for _, k := range []cbc.Key{tax.KeyMarginTravel, tax.KeyMarginSecondHand, tax.KeyMarginArt, tax.KeyMarginAntiques} {
			t.Run(k.String(), func(t *testing.T) {
				c := &tax.Combo{
					Category: tax.CategoryVAT,
					Key:      k,
					Percent:  num.NewPercentage(0, 2),
				}
				ctx := []rules.WithContext{tax.RegimeContext("DE"), tax.AddonContext(en16931.V2017)}
				norm.Normalize(c, tax.AddonContext(en16931.V2017))
				assert.NoError(t, rules.Validate(c, ctx...))
			})
		}
	})

	t.Run("margin scheme with a percent", func(t *testing.T) {
		c := &tax.Combo{
			Category: tax.CategoryVAT,
			Key:      tax.KeyMarginSecondHand,
			Percent:  num.NewPercentage(19, 2),
		}
		norm.Normalize(c, tax.AddonContext(en16931.V2017))
		faults := rules.Validate(c, tax.AddonContext(en16931.V2017))
		require.Error(t, faults)
		assert.True(t, faults.HasCode("GOBL-EU-EN16931-TAX-COMBO-09"))
		assert.ErrorContains(t, faults, "margin scheme VAT percent must be 0% under EN 16931-1:2017")
	})

	t.Run("IGIC margin scheme", func(t *testing.T) {
		c := &tax.Combo{
			Category: es.TaxCategoryIGIC,
			Key:      tax.KeyMarginSecondHand,
			Percent:  num.NewPercentage(7, 2),
		}
		norm.Normalize(c, tax.AddonContext(en16931.V2017))
		faults := rules.Validate(c, tax.AddonContext(en16931.V2017))
		require.Error(t, faults)
		assert.True(t, faults.HasCode("GOBL-EU-EN16931-TAX-COMBO-10"))
	})

	t.Run("IGIC standard", func(t *testing.T) {
		c := &tax.Combo{
			Category: es.TaxCategoryIGIC,
			Key:      tax.KeyStandard,
			Percent:  num.NewPercentage(7, 2),
		}
		norm.Normalize(c, tax.AddonContext(en16931.V2017))
		assert.NoError(t, rules.Validate(c, tax.AddonContext(en16931.V2017)))
	})

	t.Run("national margin scheme", func(t *testing.T) {
		c := &tax.Combo{
			Category: tax.CategoryVAT,
			Key:      tax.KeyMargin,
			Percent:  num.NewPercentage(19, 2),
		}
		norm.Normalize(c, tax.AddonContext(en16931.V2017))
		faults := rules.Validate(c, tax.AddonContext(en16931.V2017))
		require.Error(t, faults)
		assert.True(t, faults.HasCode("GOBL-EU-EN16931-TAX-COMBO-08"))
		assert.ErrorContains(t, faults, "VAT key 'margin' is not supported by EN 16931-1:2017")
	})
}
