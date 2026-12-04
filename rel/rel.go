// Package rel provides documents that describe the relationships between
// parties and items: how a supplier sells to a customer, and what a
// supplier offers.
package rel

import (
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/schema"
)

// Short schema IDs of the package's documents.
const (
	ShortSchemaOffering    = "rel/offering"
	ShortSchemaPartnership = "rel/partnership"
)

func init() {
	schema.Register(schema.GOBL.Add("rel"),
		Offering{},
		Partnership{},
	)
	rules.Register(
		"rel",
		rules.GOBL.Add("REL"),
		offeringRules(),
		partnershipRules(),
	)
}
