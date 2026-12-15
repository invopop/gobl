package au_test

import (
	"testing"

	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/norm"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/regimes/au"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIdentityTypeDefinitions(t *testing.T) {
	assert.Equal(t, "ABN", string(au.IdentityTypeABN))

	r := tax.RegimeDefFor("AU")
	require.NotNil(t, r)
	require.Len(t, r.Identities, 1)
	assert.Equal(t, au.IdentityTypeABN, r.Identities[0].Code)
}

func TestNormalizeABNIdentity(t *testing.T) {
	tests := []struct {
		name string
		code cbc.Code
		want cbc.Code
	}{
		{name: "spaces", code: "51 824 753 556", want: "51824753556"},
		{name: "dots and dashes", code: "51.824-753.556", want: "51824753556"},
		{name: "country prefix", code: "au 51 824 753 556", want: "51824753556"},
		{name: "already clean", code: "51824753556", want: "51824753556"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id := &org.Identity{Type: au.IdentityTypeABN, Code: tt.code}
			norm.Normalize(id, tax.RegimeContext("AU"))
			assert.Equal(t, tt.want, id.Code)
		})
	}

	t.Run("on a foreign regime", func(t *testing.T) {
		id := &org.Identity{Type: au.IdentityTypeABN, Code: "51 824 753 556"}
		norm.Normalize(id, tax.RegimeContext("NZ"))
		assert.Equal(t, cbc.Code("51824753556"), id.Code)
	})

	t.Run("other identity types untouched", func(t *testing.T) {
		id := &org.Identity{Type: "OTHER", Code: "AU 51 824"}
		norm.Normalize(id, tax.RegimeContext("AU"))
		assert.Equal(t, cbc.Code("AU 51 824"), id.Code)
	})
}

func TestValidateABNIdentity(t *testing.T) {
	tests := []struct {
		name string
		code cbc.Code
		err  string
	}{
		{name: "valid", code: "51824753556"},
		{name: "valid 2", code: "53004085616"},
		{name: "wrong check digits", code: "51824753557", err: "[GOBL-AU-ORG-IDENTITY-02]"},
		{name: "too short", code: "5182475355", err: "[GOBL-AU-ORG-IDENTITY-01]"},
		{name: "too long", code: "518247535560", err: "[GOBL-AU-ORG-IDENTITY-01]"},
		{name: "letters", code: "51824A53556", err: "[GOBL-AU-ORG-IDENTITY-01]"},
		{name: "empty", code: "", err: "[GOBL-ORG-IDENTITY-01]"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id := &org.Identity{Type: au.IdentityTypeABN, Code: tt.code}
			err := rules.Validate(id, tax.RegimeContext("AU"))
			if tt.err == "" {
				assert.NoError(t, err)
				return
			}
			assert.ErrorContains(t, err, tt.err)
		})
	}

	t.Run("malformed code fails both rules", func(t *testing.T) {
		id := &org.Identity{Type: au.IdentityTypeABN, Code: "1234"}
		err := rules.Validate(id, tax.RegimeContext("AU"))
		assert.ErrorContains(t, err, "[GOBL-AU-ORG-IDENTITY-01]")
		assert.ErrorContains(t, err, "[GOBL-AU-ORG-IDENTITY-02]")
	})

	t.Run("nil", func(t *testing.T) {
		var id *org.Identity
		assert.NoError(t, rules.Validate(id, tax.RegimeContext("AU")))
	})
}

func TestValidateABNIdentityCrossRegime(t *testing.T) {
	t.Run("invalid on a foreign regime", func(t *testing.T) {
		id := &org.Identity{Type: au.IdentityTypeABN, Code: "51824753557"}
		err := rules.Validate(id, tax.RegimeContext("NZ"))
		assert.ErrorContains(t, err, "[GOBL-AU-ORG-IDENTITY-02]")
	})

	t.Run("valid on a foreign regime", func(t *testing.T) {
		id := &org.Identity{Type: au.IdentityTypeABN, Code: "51824753556"}
		assert.NoError(t, rules.Validate(id, tax.RegimeContext("NZ")))
	})

	t.Run("invalid without a regime", func(t *testing.T) {
		id := &org.Identity{Type: au.IdentityTypeABN, Code: "5182475355"}
		assert.ErrorContains(t, rules.Validate(id), "[GOBL-AU-ORG-IDENTITY-01]")
	})
}
