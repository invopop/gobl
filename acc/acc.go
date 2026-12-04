// Package acc provides documents that describe the decisions a business makes
// to keep its books: the accounts it keeps, and how the documents it issues
// and receives are assigned to them.
package acc

import (
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/schema"
)

// Short schema IDs of the package's documents.
const (
	ShortSchemaChart  = "acc/chart"
	ShortSchemaCoding = "acc/coding"
)

func init() {
	schema.Register(schema.GOBL.Add("acc"),
		Account{},
		Assignment{},
		Chart{},
		Coding{},
		Line{},
	)
	rules.Register(
		"acc",
		rules.GOBL.Add("ACC"),
		accountRules(),
		assignmentRules(),
		chartRules(),
		codingRules(),
		lineRules(),
	)
}
