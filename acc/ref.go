package acc

import (
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/gobl/uuid"
)

// Ref links to another accounting document, such as the chart of accounts or
// tax chart a ledger uses. The property that holds it says what kind of
// document it links to.
//
// The UUID is what makes the link: it identifies the document across all of
// its versions, so the link always follows the latest. The code and name are
// only there for people to read, and may be out of date.
type Ref struct {
	// UUID of the linked document.
	UUID uuid.UUID `json:"uuid" jsonschema:"title=UUID"`
	// Code of the linked document, for people to read.
	Code cbc.Code `json:"code,omitempty" jsonschema:"title=Code"`
	// Name of the linked document, for people to read.
	Name string `json:"name,omitempty" jsonschema:"title=Name"`
}

func normalizeRef(r *Ref) {
	uuid.Normalize(&r.UUID)
	r.Name = cbc.NormalizeString(r.Name)
}

func refRules() *rules.Set {
	return rules.For(new(Ref),
		rules.Field("uuid",
			rules.Assert("01", "reference UUID is required", is.Present),
		),
	)
}
