package rel

import (
	"encoding/json"

	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/norm"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/pkg/here"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/gobl/uuid"
	"github.com/invopop/jsonschema"
)

// Offering describes an item a supplier offers, as the supplier names and
// prices it: to one customer, or to anyone when no customer is given. With a
// customer, it may also say which of the customer's own items it is.
//
// A supplier's reference for an item only means something for that supplier,
// so offerings are how one is matched to the lines of the supplier's
// documents.
type Offering struct {
	uuid.Identify

	// Party that offers the item.
	Supplier *org.Party `json:"supplier" jsonschema:"title=Supplier"`
	// Party the item is offered to. Empty means anyone.
	Customer *org.Party `json:"customer,omitempty" jsonschema:"title=Customer"`
	// Item as the supplier offers it: its reference, identities, name, price
	// and unit.
	Item *org.Item `json:"item" jsonschema:"title=Item"`
	// The customer's own item the offering is for.
	CustomerItem *org.Item `json:"customer_item,omitempty" jsonschema:"title=Customer Item"`
	// Smallest quantity the item is offered in.
	MinQuantity *num.Amount `json:"min_quantity,omitempty" jsonschema:"title=Minimum Quantity"`
	// Period in which the offering holds. Empty means always.
	Period *cal.Period `json:"period,omitempty" jsonschema:"title=Period"`

	// Additional semi-structured information about the offering.
	Meta cbc.Meta `json:"meta,omitempty" jsonschema:"title=Meta"`
}

// Calculate normalizes the offering.
func (o *Offering) Calculate() error {
	norm.Normalize(o)
	return nil
}

func offeringRules() *rules.Set {
	return rules.For(new(Offering),
		rules.Field("supplier",
			rules.Assert("01", "offering supplier is required", is.Present),
		),
		rules.Field("item",
			rules.Assert("02", "offering item is required", is.Present),
		),
		rules.When(is.Expr(`CustomerItem != nil`),
			rules.Field("customer",
				rules.Assert("03", "offering with a customer item requires a customer", is.Present),
			),
		),
		rules.Field("min_quantity",
			rules.AssertIfPresent("04", "offering minimum quantity must be positive", num.Positive),
		),
	)
}

// JSONSchemaExtend adds examples to the JSON Schema.
func (Offering) JSONSchemaExtend(s *jsonschema.Schema) {
	exs := here.Bytes(`
		[
			{
				"supplier": { "name": "Paper Supplies S.A.", "tax_id": { "country": "ES", "code": "A28017895" } },
				"customer": { "name": "Provide One S.L.", "tax_id": { "country": "ES", "code": "B98602642" } },
				"item": { "ref": "PA-4", "name": "Paper A4, 80g", "price": "4.00", "unit": "item" },
				"customer_item": { "ref": "PAPER", "name": "Office paper" },
				"min_quantity": "10"
			}
		]`)
	if err := json.Unmarshal(exs, &s.Examples); err != nil {
		panic(err)
	}
}
