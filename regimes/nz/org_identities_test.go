package nz_test

import (
	"testing"

	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/norm"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/regimes/nz"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIdentityTypeDefinitions(t *testing.T) {
	assert.Equal(t, "NZBN", string(nz.IdentityTypeNZBN))

	r := tax.RegimeDefFor("NZ")
	require.NotNil(t, r)
	require.Len(t, r.Identities, 1)
	assert.Equal(t, nz.IdentityTypeNZBN, r.Identities[0].Code)
}

func TestNormalizeNZBNIdentity(t *testing.T) {
	tests := []struct {
		name string
		code cbc.Code
		want cbc.Code
	}{
		{name: "spaces", code: "942 904 153 5004", want: "9429041535004"},
		{name: "dots and dashes", code: "9429.0415-35004", want: "9429041535004"},
		{name: "country prefix", code: "nz 9429041535004", want: "9429041535004"},
		{name: "already clean", code: "9429041535004", want: "9429041535004"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id := &org.Identity{Type: nz.IdentityTypeNZBN, Code: tt.code}
			norm.Normalize(id, tax.RegimeContext("NZ"))
			assert.Equal(t, tt.want, id.Code)
		})
	}

	t.Run("on a foreign regime", func(t *testing.T) {
		id := &org.Identity{Type: nz.IdentityTypeNZBN, Code: "942 904 153 5004"}
		norm.Normalize(id, tax.RegimeContext("AU"))
		assert.Equal(t, cbc.Code("9429041535004"), id.Code)
	})

	t.Run("other identity types untouched", func(t *testing.T) {
		id := &org.Identity{Type: "OTHER", Code: "NZ 942"}
		norm.Normalize(id, tax.RegimeContext("NZ"))
		assert.Equal(t, cbc.Code("NZ 942"), id.Code)
	})
}

func TestValidateNZBNIdentity(t *testing.T) {
	tests := []struct {
		name string
		code cbc.Code
		err  string
	}{
		{name: "valid", code: "9429041535004"},
		{name: "valid 2", code: "9429037565121"},
		{name: "valid check digit 0", code: "9429000000000"},
		{name: "wrong check digit", code: "9429041535005", err: "[GOBL-NZ-ORG-IDENTITY-02]"},
		{name: "foreign GS1 prefix", code: "9300000000002", err: "[GOBL-NZ-ORG-IDENTITY-01]"},
		{name: "too short", code: "942904153500", err: "[GOBL-NZ-ORG-IDENTITY-01]"},
		{name: "too long", code: "94290415350040", err: "[GOBL-NZ-ORG-IDENTITY-01]"},
		{name: "letters", code: "94290415A5004", err: "[GOBL-NZ-ORG-IDENTITY-01]"},
		{name: "empty", code: "", err: "[GOBL-ORG-IDENTITY-01]"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id := &org.Identity{Type: nz.IdentityTypeNZBN, Code: tt.code}
			err := rules.Validate(id, tax.RegimeContext("NZ"))
			if tt.err == "" {
				assert.NoError(t, err)
				return
			}
			assert.ErrorContains(t, err, tt.err)
		})
	}

	t.Run("malformed code fails both rules", func(t *testing.T) {
		id := &org.Identity{Type: nz.IdentityTypeNZBN, Code: "1234"}
		err := rules.Validate(id, tax.RegimeContext("NZ"))
		assert.ErrorContains(t, err, "[GOBL-NZ-ORG-IDENTITY-01]")
		assert.ErrorContains(t, err, "[GOBL-NZ-ORG-IDENTITY-02]")
	})

	t.Run("short code does not panic", func(t *testing.T) {
		id := &org.Identity{Type: nz.IdentityTypeNZBN, Code: "94"}
		assert.NotPanics(t, func() {
			err := rules.Validate(id, tax.RegimeContext("NZ"))
			assert.ErrorContains(t, err, "[GOBL-NZ-ORG-IDENTITY-02]")
		})
	})

	t.Run("nil", func(t *testing.T) {
		var id *org.Identity
		assert.NoError(t, rules.Validate(id, tax.RegimeContext("NZ")))
	})
}

func TestValidateNZBNIdentityCrossRegime(t *testing.T) {
	t.Run("invalid on a foreign regime", func(t *testing.T) {
		id := &org.Identity{Type: nz.IdentityTypeNZBN, Code: "9429041535005"}
		err := rules.Validate(id, tax.RegimeContext("AU"))
		assert.ErrorContains(t, err, "[GOBL-NZ-ORG-IDENTITY-02]")
	})

	t.Run("valid on a foreign regime", func(t *testing.T) {
		id := &org.Identity{Type: nz.IdentityTypeNZBN, Code: "9429041535004"}
		assert.NoError(t, rules.Validate(id, tax.RegimeContext("AU")))
	})

	t.Run("invalid without a regime", func(t *testing.T) {
		id := &org.Identity{Type: nz.IdentityTypeNZBN, Code: "942904153500"}
		assert.ErrorContains(t, rules.Validate(id), "[GOBL-NZ-ORG-IDENTITY-01]")
	})
}
