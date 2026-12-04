// Package rel provides documents that describe the relationships between
// parties and items: how two parties trade with each other, and what a
// supplier offers.
package rel

import (
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/schema"
)

// Short schema IDs of the package's documents.
const (
	ShortSchemaOffering = "rel/offering"
	ShortSchemaPartner  = "rel/partner"
)

func init() {
	schema.Register(schema.GOBL.Add("rel"),
		Offering{},
		Partner{},
	)
	rules.Register(
		"rel",
		rules.GOBL.Add("REL"),
		offeringRules(),
		partnerRules(),
	)
}
