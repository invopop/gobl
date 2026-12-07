package acc_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/invopop/gobl/acc"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// loadExample reads the document of a converted example.
func loadExample(t *testing.T, name string, doc any) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("examples", "out", name+".json"))
	require.NoError(t, err)
	env := struct {
		Doc json.RawMessage `json:"doc"`
	}{}
	require.NoError(t, json.Unmarshal(data, &env))
	require.NoError(t, json.Unmarshal(env.Doc, doc))
}

// TestExamplesAgree checks that each country's codings only use accounts and
// tax codes its ledger's chart and tax table provide.
func TestExamplesAgree(t *testing.T) {
	for _, country := range []string{"fr", "gb"} {
		t.Run(country, func(t *testing.T) {
			ledger := new(acc.Ledger)
			chart := new(acc.Chart)
			table := new(acc.TaxTable)
			loadExample(t, "ledger-"+country, ledger)
			loadExample(t, "chart-"+country, chart)
			loadExample(t, "tax-table-"+country, table)
			assert.True(t, refTo(ledger.Chart, chart.UUID, chart.Code), "ledger links the chart")
			assert.True(t, refTo(ledger.Taxes, table.UUID, table.Code), "ledger links the tax table")

			for _, name := range []string{"coding-sale-invoice-", "coding-purchase-invoice-"} {
				c := new(acc.Coding)
				loadExample(t, name+country, c)
				assert.True(t, refTo(c.Ledger, ledger.UUID, ledger.Code), "%s links the ledger", name)
				assert.True(t, ledger.Covers(*c.Invoice.IssueDate), "%s invoice is in the ledger's period", name)
				for _, lines := range [][]*acc.Line{c.Lines, c.Charges, c.Discounts} {
					for _, l := range lines {
						assert.True(t, chart.Assignable(l.Account), "%s account %s", name, l.Account)
						for _, code := range l.Taxes {
							assert.NotNil(t, table.RowFor(code), "%s tax code %s", name, code)
						}
					}
				}
			}
		})
	}
}

// refTo reports whether the ref links the document with the UUID or code.
func refTo(r *acc.Ref, id uuid.UUID, code cbc.Code) bool {
	if r == nil {
		return false
	}
	return (r.UUID != uuid.Empty && r.UUID == id) || (r.Code != cbc.CodeEmpty && r.Code == code)
}
