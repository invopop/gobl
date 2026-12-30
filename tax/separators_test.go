package tax_test

import (
	"testing"

	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
)

func TestSeparators(t *testing.T) {
	slashOnly := &tax.RegimeDef{Separators: []cbc.Separator{cbc.SeparatorSlash}}
	some := &tax.RegimeDef{Separators: []cbc.Separator{cbc.SeparatorDash, cbc.SeparatorSlash, cbc.SeparatorNone}}

	t.Run("nothing declared", func(t *testing.T) {
		assert.Equal(t, cbc.Separators(), tax.Separators(nil))
		assert.Equal(t, cbc.Separators(), tax.Separators(&tax.RegimeDef{}, &tax.AddonDef{}, nil))
	})
	t.Run("regime limits the list", func(t *testing.T) {
		assert.Equal(t, []cbc.Separator{cbc.SeparatorSlash}, tax.Separators(slashOnly))
	})
	t.Run("addon prefers another default", func(t *testing.T) {
		ad := &tax.AddonDef{Separators: []cbc.Separator{cbc.SeparatorSlash, cbc.SeparatorDash}}
		assert.Equal(t, []cbc.Separator{cbc.SeparatorSlash, cbc.SeparatorDash}, tax.Separators(some, ad))
	})
	t.Run("addon alone", func(t *testing.T) {
		ad := &tax.AddonDef{Separators: []cbc.Separator{cbc.SeparatorNone}}
		assert.Equal(t, []cbc.Separator{cbc.SeparatorNone}, tax.Separators(nil, ad))
	})
	t.Run("addons narrow in turn", func(t *testing.T) {
		a1 := &tax.AddonDef{Separators: []cbc.Separator{cbc.SeparatorDash, cbc.SeparatorSlash, cbc.SeparatorDot}}
		a2 := &tax.AddonDef{Separators: []cbc.Separator{cbc.SeparatorDot, cbc.SeparatorSlash}}
		assert.Equal(t, []cbc.Separator{cbc.SeparatorDot, cbc.SeparatorSlash}, tax.Separators(nil, a1, a2))
	})
	t.Run("conflicting addon is ignored", func(t *testing.T) {
		ad := &tax.AddonDef{Separators: []cbc.Separator{cbc.SeparatorDash}}
		assert.Equal(t, []cbc.Separator{cbc.SeparatorSlash}, tax.Separators(slashOnly, ad))
	})
	t.Run("repeated entries count once", func(t *testing.T) {
		r := &tax.RegimeDef{Separators: []cbc.Separator{cbc.SeparatorDot, cbc.SeparatorDot}}
		assert.Equal(t, []cbc.Separator{cbc.SeparatorDot}, tax.Separators(r))
	})
}

func TestSeparatorFor(t *testing.T) {
	some := &tax.RegimeDef{Separators: []cbc.Separator{cbc.SeparatorDash, cbc.SeparatorSlash, cbc.SeparatorNone}}

	assert.Equal(t, cbc.SeparatorDash, tax.SeparatorFor(cbc.SeparatorEmpty, nil), "dash when nothing is set")
	assert.Equal(t, cbc.SeparatorSpace, tax.SeparatorFor(cbc.SeparatorSpace, nil), "free choice")
	assert.Equal(t, cbc.SeparatorSlash, tax.SeparatorFor(cbc.SeparatorSlash, some), "accepted")
	assert.Equal(t, cbc.SeparatorDash, tax.SeparatorFor(cbc.SeparatorSpace, some), "replaced")
	assert.Equal(t, cbc.SeparatorDash, tax.SeparatorFor("#", some), "unknown")
}
