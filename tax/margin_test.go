package tax_test

import (
	"testing"

	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"

	_ "github.com/invopop/gobl/regimes/es"
)

func TestComboHasAmount(t *testing.T) {
	p := num.MakePercentage(21, 2)
	assert.True(t, (&tax.Combo{Category: tax.CategoryVAT, Key: tax.KeyStandard, Percent: &p}).HasAmount())
	assert.False(t, (&tax.Combo{Category: tax.CategoryVAT, Key: tax.KeyMarginArt, Percent: &p}).HasAmount())
	assert.False(t, (&tax.Combo{Category: tax.CategoryVAT, Key: tax.KeyExempt}).HasAmount())
	var c *tax.Combo
	assert.False(t, c.HasAmount())
}

func TestMarginKeysUseStandardRates(t *testing.T) {
	cd := tax.RegimeDefFor("ES").CategoryDef(tax.CategoryVAT)
	for _, k := range []cbc.Key{tax.KeyMargin, tax.KeyMarginTravel, tax.KeyMarginSecondHand, tax.KeyMarginArt, tax.KeyMarginAntiques} {
		kd := cd.KeyDef(k)
		if assert.NotNil(t, kd, k) {
			assert.True(t, kd.NoAmount, k)
			assert.False(t, kd.NoPercent, k)
		}
		assert.Equal(t, cd.RateDef(tax.KeyStandard, tax.RateGeneral), cd.RateDef(k, tax.RateGeneral), k)
	}
	assert.Nil(t, cd.RateDef(tax.KeyExempt, tax.RateGeneral), "other keys unchanged")
}
