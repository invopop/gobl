package rel

import (
	"encoding/json"
	"slices"

	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/i18n"
	"github.com/invopop/gobl/norm"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/pay"
	"github.com/invopop/gobl/pkg/here"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/gobl/uuid"
	"github.com/invopop/jsonschema"
)

// Roles a partner may have for the owner.
const (
	PartnerRoleCustomer cbc.Key = "customer"
	PartnerRoleSupplier cbc.Key = "supplier"
)

// PartnerRoles describes the roles a partner may have.
var PartnerRoles = []*cbc.Definition{
	{
		Key:  PartnerRoleCustomer,
		Name: i18n.String{i18n.EN: "Customer"},
		Desc: i18n.String{i18n.EN: "The owner sells to the party."},
	},
	{
		Key:  PartnerRoleSupplier,
		Name: i18n.String{i18n.EN: "Supplier"},
		Desc: i18n.String{i18n.EN: "The owner buys from the party."},
	},
}

// Partner describes a commercial relationship between two parties, from the
// point of view of one of them, the owner: whether the other party is its
// customer, its supplier, or both, how each refers to the other, and the
// terms they trade on. Two parties that trade with each other each have
// their own partner document.
type Partner struct {
	uuid.Identify

	// Party whose relationship it is.
	Owner *org.Party `json:"owner" jsonschema:"title=Owner"`
	// Party the owner trades with.
	Party *org.Party `json:"party" jsonschema:"title=Party"`
	// Roles the party has for the owner.
	Roles []cbc.Key `json:"roles" jsonschema:"title=Roles"`

	// Code the owner uses for the party, such as a customer or supplier number.
	Code cbc.Code `json:"code,omitempty" jsonschema:"title=Code"`
	// Code the party uses for the owner, such as the account number a supplier
	// gave it.
	Ref cbc.Code `json:"ref,omitempty" jsonschema:"title=Reference"`

	// Currency the parties trade in, when they agreed one.
	Currency currency.Code `json:"currency,omitempty" jsonschema:"title=Currency"`
	// Payment terms the parties agreed.
	PaymentTerms *pay.Terms `json:"payment_terms,omitempty" jsonschema:"title=Payment Terms"`
	// Period in which the relationship holds. Empty means always.
	Period *cal.Period `json:"period,omitempty" jsonschema:"title=Period"`
	// Notes about the relationship.
	Notes []*org.Note `json:"notes,omitempty" jsonschema:"title=Notes"`

	// Additional semi-structured information about the relationship.
	Meta cbc.Meta `json:"meta,omitempty" jsonschema:"title=Meta"`
}

// Calculate normalizes the partner.
func (p *Partner) Calculate() error {
	norm.Normalize(p)
	return nil
}

// HasRole reports whether the party has the role for the owner.
func (p *Partner) HasRole(role cbc.Key) bool {
	return p != nil && slices.Contains(p.Roles, role)
}

func partnerRules() *rules.Set {
	return rules.For(new(Partner),
		rules.Field("owner",
			rules.Assert("01", "partner owner is required", is.Present),
		),
		rules.Field("party",
			rules.Assert("02", "partner party is required", is.Present),
		),
		rules.Field("roles",
			rules.Assert("03", "partner roles are required", is.Present),
			rules.Assert("04", "partner roles must be unique", is.Func("unique roles", keysUnique)),
			rules.Each(
				rules.Assert("05", "partner role must be valid", cbc.InKeyDefs(PartnerRoles)),
			),
		),
	)
}

func keysUnique(val any) bool {
	keys, ok := val.([]cbc.Key)
	if !ok {
		return true
	}
	seen := make(map[cbc.Key]bool, len(keys))
	for _, k := range keys {
		if seen[k] {
			return false
		}
		seen[k] = true
	}
	return true
}

// JSONSchemaExtend adds examples and the definitions of the roles to the
// JSON Schema.
func (Partner) JSONSchemaExtend(s *jsonschema.Schema) {
	if prop, ok := s.Properties.Get("roles"); ok && prop.Items != nil {
		prop.Items.OneOf = make([]*jsonschema.Schema, len(PartnerRoles))
		for i, d := range PartnerRoles {
			prop.Items.OneOf[i] = &jsonschema.Schema{
				Const:       d.Key.String(),
				Title:       d.Name.String(),
				Description: d.Desc.String(),
			}
		}
	}
	exs := here.Bytes(`
		[
			{
				"owner": { "name": "Provide One S.L.", "tax_id": { "country": "ES", "code": "B98602642" } },
				"party": { "name": "Paper Supplies S.A.", "tax_id": { "country": "ES", "code": "A28017895" } },
				"roles": ["supplier"],
				"code": "S-0042",
				"ref": "C-88213",
				"payment_terms": { "key": "end-of-month" }
			}
		]`)
	if err := json.Unmarshal(exs, &s.Examples); err != nil {
		panic(err)
	}
}
