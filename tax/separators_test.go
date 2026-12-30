package tax_test

import (
	"testing"

	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
)

func TestSeparators(t *testing.T) {
	regime := &tax.RegimeDef{Separators: []cbc.Separator{cbc.SeparatorDash, cbc.SeparatorSlash, cbc.SeparatorNone}}
	addon := &tax.AddonDef{Separators: []cbc.Separator{cbc.SeparatorSlash, cbc.SeparatorDot}}
	other := &tax.AddonDef{Separators: []cbc.Separator{cbc.SeparatorNone}}

	t.Run("nothing declared", func(t *testing.T) {
		assert.Equal(t, cbc.Separators(), tax.Separators(nil))
		assert.Equal(t, cbc.Separators(), tax.Separators(&tax.RegimeDef{}, &tax.AddonDef{}, nil))
	})
	t.Run("regime", func(t *testing.T) {
		assert.Equal(t, regime.Separators, tax.Separators(regime))
		assert.Equal(t, regime.Separators, tax.Separators(regime, &tax.AddonDef{}))
	})
	t.Run("addon in place of the regime", func(t *testing.T) {
		assert.Equal(t, addon.Separators, tax.Separators(regime, addon))
		assert.Equal(t, addon.Separators, tax.Separators(nil, addon))
	})
	t.Run("last addon to declare", func(t *testing.T) {
		assert.Equal(t, other.Separators, tax.Separators(regime, addon, other))
		assert.Equal(t, addon.Separators, tax.Separators(regime, addon, &tax.AddonDef{}))
	})
}

func TestSeparatorFor(t *testing.T) {
	regime := &tax.RegimeDef{Separators: []cbc.Separator{cbc.SeparatorDash, cbc.SeparatorSlash, cbc.SeparatorNone}}

	assert.Equal(t, cbc.SeparatorDash, tax.SeparatorFor("", nil), "dash when nothing is set")
	assert.Equal(t, cbc.SeparatorSpace, tax.SeparatorFor(cbc.SeparatorSpace, nil), "free choice")
	assert.Equal(t, cbc.SeparatorSlash, tax.SeparatorFor(cbc.SeparatorSlash, regime), "accepted")
	assert.Equal(t, cbc.SeparatorDash, tax.SeparatorFor(cbc.SeparatorSpace, regime), "replaced")
	assert.Equal(t, cbc.SeparatorDash, tax.SeparatorFor("#", regime), "unknown")
}
