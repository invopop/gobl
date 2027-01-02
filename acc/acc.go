// Package acc provides documents that describe the decisions a business makes
// to keep its books: the ledger it keeps them in, the accounts and tax codes it uses, and how the documents it issues
// and receives are assigned to them, and the entries posted to it.
package acc

import (
	"github.com/invopop/gobl/norm"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/schema"
)

// Short schema IDs of the package's documents.
const (
	ShortSchemaChart     = "acc/chart"
	ShortSchemaCoding    = "acc/coding"
	ShortSchemaDimension = "acc/dimension"
	ShortSchemaJournal   = "acc/journal"
	ShortSchemaLedger    = "acc/ledger"
	ShortSchemaTaxTable  = "acc/tax-table"
)

func init() {
	norm.Register(
		norm.For(normalizeRef),
	)
	schema.Register(schema.GOBL.Add("acc"),
		Account{},
		Chart{},
		Coding{},
		Dimension{},
		DimensionValue{},
		Journal{},
		JournalLine{},
		Ledger{},
		LedgerDimension{},
		Line{},
		Ref{},
		TaxRow{},
		TaxTable{},
	)
	rules.Register(
		"acc",
		rules.GOBL.Add("ACC"),
		accountRules(),
		chartRules(),
		codingRules(),
		dimensionRules(),
		dimensionValueRules(),
		journalRules(),
		journalLineRules(),
		ledgerRules(),
		ledgerDimensionRules(),
		lineRules(),
		refRules(),
		taxRowRules(),
		taxTableRules(),
	)
}
