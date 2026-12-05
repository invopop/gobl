// Package acc provides documents that describe the decisions a business makes
// to keep its books: the ledger it keeps them in, the accounts it uses, and how the documents it issues
// and receives are assigned to them.
package acc

import (
	"github.com/invopop/gobl/norm"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/schema"
)

// Short schema IDs of the package's documents.
const (
	ShortSchemaChart  = "acc/chart"
	ShortSchemaCoding = "acc/coding"
	ShortSchemaLedger = "acc/ledger"
)

func init() {
	norm.Register(
		norm.For(normalizeRef),
	)
	schema.Register(schema.GOBL.Add("acc"),
		Account{},
		Chart{},
		Coding{},
		Ledger{},
		Line{},
		Ref{},
	)
	rules.Register(
		"acc",
		rules.GOBL.Add("ACC"),
		accountRules(),
		chartRules(),
		codingRules(),
		ledgerRules(),
		lineRules(),
		refRules(),
	)
}
