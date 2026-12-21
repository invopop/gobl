package rel

import (
	"encoding/json"

	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/norm"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/pay"
	"github.com/invopop/gobl/pkg/here"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/gobl/uuid"
	"github.com/invopop/jsonschema"
)

// Partnership describes how a supplier sells to a customer: the codes each
// uses for the other, and the terms they trade on. It states facts both
// parties agree on, so it reads the same from either side.
//
// A partnership has a single direction, from the supplier to the customer, and
// never describes the reverse. Two parties that both buy from and sell to each
// other have two partnerships, with the supplier and customer swapped, as the
// codes they use and the terms they agree usually differ when they sell from
// when they buy.
type Partnership struct {
	uuid.Identify

	// Party that sells.
	Supplier *org.Party `json:"supplier" jsonschema:"title=Supplier"`
	// Party that buys.
	Customer *org.Party `json:"customer" jsonschema:"title=Customer"`

	// Code the supplier uses for the customer, such as a customer number.
	SupplierCode cbc.Code `json:"supplier_code,omitempty" jsonschema:"title=Supplier Code"`
	// Code the customer uses for the supplier, such as a supplier or vendor
	// number.
	CustomerCode cbc.Code `json:"customer_code,omitempty" jsonschema:"title=Customer Code"`

	// Currency the customer is invoiced in, when they agreed one.
	Currency currency.Code `json:"currency,omitempty" jsonschema:"title=Currency"`
	// Terms on which the customer pays the supplier.
	PaymentTerms *pay.Terms `json:"payment_terms,omitempty" jsonschema:"title=Payment Terms"`
	// Period in which the partnership holds. Empty means always.
	Period *cal.Period `json:"period,omitempty" jsonschema:"title=Period"`
	// Notes about the partnership.
	Notes []*org.Note `json:"notes,omitempty" jsonschema:"title=Notes"`

	// Additional semi-structured information about the partnership.
	Meta cbc.Meta `json:"meta,omitempty" jsonschema:"title=Meta"`
}

// Calculate normalizes the partnership.
func (p *Partnership) Calculate() error {
	norm.Normalize(p)
	return nil
}

func partnershipRules() *rules.Set {
	return rules.For(new(Partnership),
		rules.Field("supplier",
			rules.Assert("01", "partnership supplier is required", is.Present),
		),
		rules.Field("customer",
			rules.Assert("02", "partnership customer is required", is.Present),
		),
		rules.Assert("03", "partnership supplier and customer must be different parties",
			is.Func("different parties", partnershipPartiesDiffer),
		),
	)
}

// partnershipPartiesDiffer checks that the supplier and customer don't have
// the same tax ID, when both have one.
func partnershipPartiesDiffer(val any) bool {
	p, ok := val.(*Partnership)
	if !ok || p == nil || p.Supplier == nil || p.Customer == nil {
		return true
	}
	s, c := p.Supplier.TaxID, p.Customer.TaxID
	if s == nil || c == nil || s.Code == cbc.CodeEmpty || c.Code == cbc.CodeEmpty {
		return true
	}
	return s.Country != c.Country || s.Code != c.Code
}

// JSONSchemaExtend adds examples to the JSON Schema.
func (Partnership) JSONSchemaExtend(s *jsonschema.Schema) {
	exs := here.Bytes(`
		[
			{
				"supplier": { "name": "Paper Supplies S.A.", "tax_id": { "country": "ES", "code": "A28017895" } },
				"customer": { "name": "Provide One S.L.", "tax_id": { "country": "ES", "code": "B98602642" } },
				"supplier_code": "C-88213",
				"customer_code": "S-0042",
				"payment_terms": { "key": "end-of-month" }
			}
		]`)
	if err := json.Unmarshal(exs, &s.Examples); err != nil {
		panic(err)
	}
}
