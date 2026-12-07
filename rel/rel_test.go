package rel_test

import (
	"strings"
	"testing"

	"github.com/invopop/gobl/cal"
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
		rel.ShortSchemaOffering:    rel.Offering{},
		rel.ShortSchemaPartnership: rel.Partnership{},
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

func TestPartnership(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		p := &rel.Partnership{
			Supplier:     supplier(),
			Customer:     owner(),
			SupplierCode: "C-88213",
			CustomerCode: "S-0042",
			Currency:     "EUR",
			PaymentTerms: &pay.Terms{Key: pay.TermKeyEndOfMonth},
		}
		require.NoError(t, p.Calculate())
		assert.NoError(t, rules.Validate(p))
		assert.Equal(t, "ESA28017895", p.Supplier.TaxID.String(), "the parties are normalized")
	})
	t.Run("required", func(t *testing.T) {
		err := rules.Validate(&rel.Partnership{})
		for _, code := range []string{"01", "02"} {
			assert.ErrorContains(t, err, "GOBL-REL-PARTNERSHIP-"+code)
		}
	})
	t.Run("same party", func(t *testing.T) {
		err := rules.Validate(&rel.Partnership{Supplier: owner(), Customer: owner()})
		assert.ErrorContains(t, err, "GOBL-REL-PARTNERSHIP-03")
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

func TestPartnershipParties(t *testing.T) {
	t.Run("parties without tax IDs", func(t *testing.T) {
		p := &rel.Partnership{Supplier: &org.Party{Name: "A"}, Customer: &org.Party{Name: "A"}}
		assert.NoError(t, rules.Validate(p), "only tax IDs tell parties apart")
	})
	t.Run("tax ID without code", func(t *testing.T) {
		p := &rel.Partnership{
			Supplier: &org.Party{Name: "A", TaxID: &tax.Identity{Country: "ES"}},
			Customer: &org.Party{Name: "B", TaxID: &tax.Identity{Country: "ES"}},
		}
		assert.NoError(t, rules.Validate(p))
	})
	t.Run("same code in another country", func(t *testing.T) {
		p := &rel.Partnership{
			Supplier: &org.Party{Name: "A", TaxID: &tax.Identity{Country: "ES", Code: "B98602642"}},
			Customer: &org.Party{Name: "B", TaxID: &tax.Identity{Country: "PT", Code: "B98602642"}},
		}
		assert.NotContains(t, errString(rules.Validate(p)), "GOBL-REL-PARTNERSHIP-03")
	})
	t.Run("period and notes", func(t *testing.T) {
		p := &rel.Partnership{
			Supplier: supplier(),
			Customer: owner(),
			Period:   &cal.Period{Start: cal.NewDate(2026, 1, 1)},
			Notes:    []*org.Note{{Text: "Deliveries on Tuesdays only."}},
		}
		require.NoError(t, p.Calculate())
		assert.NoError(t, rules.Validate(p))
		p.Period = &cal.Period{Start: cal.NewDate(2026, 12, 31), End: cal.NewDate(2026, 1, 1)}
		assert.ErrorContains(t, rules.Validate(p), "GOBL-CAL-PERIOD-10")
	})
}

func TestOfferingToAnyone(t *testing.T) {
	price := num.MakeAmount(1250, 2)
	o := &rel.Offering{
		Supplier: supplier(),
		Item:     &org.Item{Ref: "TONER-K", Name: "Black toner", Price: &price},
		Period:   &cal.Period{Start: cal.NewDate(2026, 1, 1), End: cal.NewDate(2026, 6, 30)},
	}
	require.NoError(t, o.Calculate())
	assert.NoError(t, rules.Validate(o), "an offering without a customer is for anyone")
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
