package cbc_test

import (
	"testing"

	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/rules"
	"github.com/stretchr/testify/assert"
)

func TestSeparators(t *testing.T) {
	assert.Equal(t, []cbc.Separator{
		cbc.SeparatorDash,
		cbc.SeparatorSlash,
		cbc.SeparatorDot,
		cbc.SeparatorUnderscore,
		cbc.SeparatorSpace,
		cbc.SeparatorNone,
	}, cbc.Separators())
}

func TestSeparatorJoin(t *testing.T) {
	tests := []struct {
		sep  cbc.Separator
		want string
	}{
		{cbc.SeparatorDash, "INV-001"},
		{cbc.SeparatorSlash, "INV/001"},
		{cbc.SeparatorDot, "INV.001"},
		{cbc.SeparatorUnderscore, "INV_001"},
		{cbc.SeparatorSpace, "INV 001"},
		{cbc.SeparatorNone, "INV001"},
		{"", "INV-001"},
		{"unknown", "INV-001"},
	}
	for _, tt := range tests {
		t.Run(string(tt.sep), func(t *testing.T) {
			assert.Equal(t, tt.want, tt.sep.Join("INV", "001").String())
		})
	}

	t.Run("no series", func(t *testing.T) {
		assert.Equal(t, "001", cbc.SeparatorSlash.Join("", "001").String())
	})
	t.Run("no code", func(t *testing.T) {
		assert.Equal(t, "INV", cbc.SeparatorSlash.Join("INV", "").String())
	})
}

func TestSeparatorNormalize(t *testing.T) {
	tests := []struct {
		in   cbc.Separator
		want cbc.Separator
	}{
		{"-", cbc.SeparatorDash},
		{"/", cbc.SeparatorSlash},
		{".", cbc.SeparatorDot},
		{"_", cbc.SeparatorUnderscore},
		{" ", cbc.SeparatorSpace},
		{"slash", cbc.SeparatorSlash},
		{"Slash", cbc.SeparatorSlash},
		{" none ", cbc.SeparatorNone},
		{"", ""},
		{"#", "#"},
		{"hyphen", "hyphen"},
	}
	for _, tt := range tests {
		t.Run(string(tt.in), func(t *testing.T) {
			assert.Equal(t, tt.want, tt.in.Normalize())
		})
	}
}

func TestSeparatorIsValid(t *testing.T) {
	assert.True(t, cbc.SeparatorNone.IsValid())
	assert.False(t, cbc.Separator("").IsValid())
	assert.False(t, cbc.Separator("/").IsValid())
}

func TestSeparatorRules(t *testing.T) {
	for _, s := range cbc.Separators() {
		assert.NoError(t, rules.Validate(s), string(s))
	}
	assert.NoError(t, rules.Validate(cbc.Separator("")))

	err := rules.Validate(cbc.Separator("/"))
	assert.ErrorContains(t, err, "GOBL-CBC-SEPARATOR-01")
	assert.ErrorContains(t, err, "separator must be one of dash, slash, dot, underscore, space or none")
}

func TestSeparatorJSONSchema(t *testing.T) {
	js := cbc.Separator("").JSONSchema()
	assert.Equal(t, "string", js.Type)
	assert.Equal(t, []any{
		"dash", "-", "slash", "/", "dot", ".", "underscore", "_", "space", " ", "none",
	}, js.Enum)
}
