package acc_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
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

// TestExamplesAgree checks that each country's codings and journals only use
// accounts, tax codes and dimensions its ledger provides, and fall in the
// ledger's period.
func TestExamplesAgree(t *testing.T) {
	for _, country := range []string{"fr", "gb"} {
		t.Run(country, func(t *testing.T) {
			ledger := new(acc.Ledger)
			chart := new(acc.Chart)
			table := new(acc.TaxTable)
			loadExample(t, "ledger-"+country, ledger)
			loadExample(t, "chart-"+country, chart)
			loadExample(t, "tax-table-"+country, table)
			centers := new(acc.Dimension)
			loadExample(t, "dimension-"+country, centers)
			cd := ledger.DimensionFor(acc.DimensionKeyCostCenter)
			require.NotNil(t, cd)
			assert.True(t, refTo(cd.Values, centers.UUID, centers.Code), "ledger links the cost centers")
			checkDimensions := func(name string, dims cbc.CodeMap) {
				for key, code := range dims {
					assert.Equal(t, acc.DimensionKeyCostCenter, key, "%s dimension", name)
					assert.NotNil(t, centers.ValueFor(code), "%s cost center %s", name, code)
				}
			}
			assert.True(t, refTo(ledger.Chart, chart.UUID, chart.Code), "ledger links the chart")
			assert.True(t, refTo(ledger.Taxes, table.UUID, table.Code), "ledger links the tax table")

			for _, name := range []string{"coding-sale-invoice-", "coding-purchase-invoice-"} {
				c := new(acc.Coding)
				loadExample(t, name+country, c)
				assert.True(t, refTo(c.Ledger, ledger.UUID, ledger.Code), "%s links the ledger", name)
				assert.True(t, ledger.Covers(*c.Invoice.IssueDate), "%s invoice is in the ledger's period", name)
				for _, l := range c.Lines {
					assert.True(t, chart.Assignable(l.Account), "%s account %s", name, l.Account)
					checkDimensions(name, l.Dimensions)
					for _, code := range l.Taxes {
						assert.NotNil(t, table.RowFor(code), "%s tax code %s", name, code)
					}
				}
			}

			journals, err := filepath.Glob(filepath.Join("examples", "out", "journal-*-"+country+".json"))
			require.NoError(t, err)
			for _, path := range journals {
				name := strings.TrimSuffix(filepath.Base(path), ".json")
				j := new(acc.Journal)
				loadExample(t, name, j)
				assert.True(t, refTo(j.Ledger, ledger.UUID, ledger.Code), "%s links the ledger", name)
				assert.True(t, ledger.Covers(j.Date), "%s is in the ledger's period", name)
				assert.True(t, j.Balanced(), "%s balances", name)
				for _, l := range j.Lines {
					assert.True(t, chart.Postable(l.Account), "%s account %s", name, l.Account)
					checkDimensions(name, l.Dimensions)
					for _, code := range l.Taxes {
						assert.NotNil(t, table.RowFor(code), "%s tax code %s", name, code)
					}
					if l.Foreign != nil {
						assert.NotEqual(t, ledger.Currency, l.Foreign.Currency, "%s foreign currency", name)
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
