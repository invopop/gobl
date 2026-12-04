package rel_test

import (
	"strings"
	"testing"

	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/pay"
	_ "github.com/invopop/gobl/regimes"
	"github.com/invopop/gobl/rel"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/schema"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestShortSchemas(t *testing.T) {
	tests := map[string]any{
		rel.ShortSchemaOffering: rel.Offering{},
		rel.ShortSchemaPartner:  rel.Partner{},
	}
	for short, obj := range tests {
		id := schema.Lookup(obj)
		assert.True(t, strings.HasSuffix(id.String(), "/"+short), "schema ID %s", id)
	}
}

func owner() *org.Party {
	return &org.Party{Name: "Provide One S.L.", TaxID: &tax.Identity{Country: "ES", Code: "B98602642"}}
}

func supplier() *org.Party {
	return &org.Party{Name: "Paper Supplies S.A.", TaxID: &tax.Identity{Country: "ES", Code: "A28017895"}}
}

func TestPartner(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		p := &rel.Partner{
			Owner:        owner(),
			Party:        supplier(),
			Roles:        []cbc.Key{rel.PartnerRoleSupplier, rel.PartnerRoleCustomer},
			Code:         "S-0042",
			Ref:          "C-88213",
			Currency:     "EUR",
			PaymentTerms: &pay.Terms{Key: pay.TermKeyEndOfMonth},
		}
		require.NoError(t, p.Calculate())
		assert.NoError(t, rules.Validate(p))
		assert.True(t, p.HasRole(rel.PartnerRoleSupplier))
		assert.Equal(t, "ESA28017895", p.Party.TaxID.String(), "the parties are normalized")
	})
	t.Run("required", func(t *testing.T) {
		err := rules.Validate(&rel.Partner{})
		for _, code := range []string{"01", "02", "03"} {
			assert.ErrorContains(t, err, "GOBL-REL-PARTNER-"+code)
		}
	})
	t.Run("roles", func(t *testing.T) {
		err := rules.Validate(&rel.Partner{
			Owner: owner(),
			Party: supplier(),
			Roles: []cbc.Key{rel.PartnerRoleSupplier, rel.PartnerRoleSupplier, "friend"},
		})
		assert.ErrorContains(t, err, "GOBL-REL-PARTNER-04")
		assert.ErrorContains(t, err, "GOBL-REL-PARTNER-05")
	})
}

func TestOffering(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		price := num.MakeAmount(400, 2)
		o := &rel.Offering{
			Supplier:     supplier(),
			Customer:     owner(),
			Item:         &org.Item{Ref: "PA-4", Name: "Paper A4, 80g", Price: &price},
			CustomerItem: &org.Item{Ref: "PAPER", Name: "Office paper"},
			MinQuantity:  num.NewAmount(10, 0),
		}
		require.NoError(t, o.Calculate())
		assert.NoError(t, rules.Validate(o))
	})
	t.Run("required", func(t *testing.T) {
		err := rules.Validate(&rel.Offering{})
		assert.ErrorContains(t, err, "GOBL-REL-OFFERING-01")
		assert.ErrorContains(t, err, "GOBL-REL-OFFERING-02")
	})
	t.Run("customer item needs a customer", func(t *testing.T) {
		err := rules.Validate(&rel.Offering{
			Supplier:     supplier(),
			Item:         &org.Item{Name: "Paper"},
			CustomerItem: &org.Item{Name: "Office paper"},
			MinQuantity:  num.NewAmount(0, 0),
		})
		assert.ErrorContains(t, err, "GOBL-REL-OFFERING-03")
		assert.ErrorContains(t, err, "GOBL-REL-OFFERING-04")
	})
}
