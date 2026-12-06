package acc

import (
	"encoding/json"

	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/norm"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/pkg/here"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/gobl/uuid"
	"github.com/invopop/jsonschema"
)

// Ledger describes the books a business keeps: the party they're for, the
// currency they're kept in, the charts of accounts and tax codes they use,
// and their fiscal years. Codings link to the ledger they're for by its UUID
// or code, and the ledger's party says which side of a coded document the
// coding is for: a sale when the party is the supplier, a purchase when it's
// the customer.
type Ledger struct {
	uuid.Identify

	// Code used to identify the ledger, such as "PROVIDE-ONE".
	Code cbc.Code `json:"code" jsonschema:"title=Code"`
	// Name of the ledger, when it isn't the party's.
	Name string `json:"name,omitempty" jsonschema:"title=Name"`
	// Party whose books the ledger holds. Its tax ID matches it to the
	// supplier or customer of the documents coded in the ledger.
	Party *org.Party `json:"party" jsonschema:"title=Party"`
	// Currency the books are kept in.
	Currency currency.Code `json:"currency" jsonschema:"title=Currency"`
	// Chart of accounts the ledger uses. Empty means none yet.
	Chart *Ref `json:"chart,omitempty" jsonschema:"title=Chart"`
	// Tax chart the ledger uses. Empty means none yet.
	TaxChart *Ref `json:"tax_chart,omitempty" jsonschema:"title=Tax Chart"`
	// Fiscal years of the ledger, in order, each with a start and end date.
	FiscalYears []*cal.Period `json:"fiscal_years,omitempty" jsonschema:"title=Fiscal Years"`

	// Additional semi-structured information about the ledger.
	Meta cbc.Meta `json:"meta,omitempty" jsonschema:"title=Meta"`
}

// Calculate normalizes the ledger.
func (l *Ledger) Calculate() error {
	norm.Normalize(l)
	return nil
}

// FiscalYearOn provides the ledger's fiscal year that includes the date, or
// nil.
func (l *Ledger) FiscalYearOn(date cal.Date) *cal.Period {
	if l == nil {
		return nil
	}
	for _, fy := range l.FiscalYears {
		if fy == nil || fy.Start == nil || fy.End == nil {
			continue
		}
		if !date.Before(fy.Start.Date) && !date.After(fy.End.Date) {
			return fy
		}
	}
	return nil
}

func ledgerRules() *rules.Set {
	return rules.For(new(Ledger),
		rules.Field("code",
			rules.Assert("01", "ledger code is required", is.Present),
		),
		rules.Field("party",
			rules.Assert("02", "ledger party is required", is.Present),
			rules.Field("tax_id",
				rules.Assert("03", "ledger party tax ID is required", is.Present),
				rules.Field("code",
					rules.Assert("04", "ledger party tax ID code is required", is.Present),
				),
			),
		),
		rules.Field("currency",
			rules.Assert("05", "ledger currency is required", is.Present),
		),
		rules.Field("fiscal_years",
			rules.Each(
				rules.Field("start",
					rules.Assert("06", "ledger fiscal year start is required", is.Present),
				),
				rules.Field("end",
					rules.Assert("07", "ledger fiscal year end is required", is.Present),
				),
			),
			rules.Assert("08", "ledger fiscal years must be in order and not overlap",
				is.Func("ordered", fiscalYearsOrdered),
			),
		),
	)
}

func fiscalYearsOrdered(val any) bool {
	years, ok := val.([]*cal.Period)
	if !ok {
		return true
	}
	var prev *cal.Period
	for _, fy := range years {
		if fy == nil || fy.Start == nil || fy.End == nil {
			continue
		}
		if prev != nil && !fy.Start.After(prev.End.Date) {
			return false
		}
		prev = fy
	}
	return true
}

// JSONSchemaExtend adds examples to the JSON Schema.
func (Ledger) JSONSchemaExtend(s *jsonschema.Schema) {
	exs := here.Bytes(`
		[
			{
				"code": "PROVIDE-ONE",
				"party": { "name": "Provide One S.L.", "tax_id": { "country": "ES", "code": "B98602642" } },
				"currency": "EUR",
				"chart": { "uuid": "019ae0c4-6a52-7000-9a0e-2d0f6b4a1c01", "code": "PGC-2008" },
				"tax_chart": { "uuid": "019ae0c4-6a52-7000-9a0e-2d0f6b4a1c06", "code": "ES-VAT" },
				"fiscal_years": [
					{ "label": "2026", "start": "2026-01-01", "end": "2026-12-31" }
				]
			}
		]`)
	if err := json.Unmarshal(exs, &s.Examples); err != nil {
		panic(err)
	}
}
