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
// currency they're kept in, the chart of accounts, tax codes and dimensions
// they use, and the period they cover. A ledger usually covers a single fiscal year:
// when the year is closed, a new ledger is opened for the next one, possibly
// with different charts. Codings link to the ledger they're for by its UUID
// or code, and the ledger's party says which side of a coded document the
// coding is for: a sale when the party is the supplier, a purchase when it's
// the customer.
type Ledger struct {
	uuid.Identify

	// Code used to identify the ledger, such as "PROVIDE-ONE-2026".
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
	// Tax table the ledger uses. Empty means none yet.
	Taxes *Ref `json:"taxes,omitempty" jsonschema:"title=Taxes"`
	// Dimensions the ledger's lines are analysed by, beyond their accounts.
	Dimensions []*LedgerDimension `json:"dimensions,omitempty" jsonschema:"title=Dimensions"`
	// Period the ledger covers, usually a fiscal year. Documents coded in the
	// ledger must fall within it. Empty means the ledger isn't limited to a
	// period.
	Period *cal.Period `json:"period,omitempty" jsonschema:"title=Period"`

	// Additional semi-structured information about the ledger.
	Meta cbc.Meta `json:"meta,omitempty" jsonschema:"title=Meta"`
}

// LedgerDimension is a dimension the ledger uses: the key its lines have for
// it, and where its values are listed.
type LedgerDimension struct {
	// Key lines use for the dimension, such as "cost-center".
	Key cbc.Key `json:"key" jsonschema:"title=Key"`
	// Name the business gives the dimension, such as "Department".
	Name string `json:"name,omitempty" jsonschema:"title=Name"`
	// Dimension document that lists the values lines may use. Empty means
	// lines may use any code.
	Values *Ref `json:"values,omitempty" jsonschema:"title=Values"`
}

// Calculate normalizes the ledger.
func (l *Ledger) Calculate() error {
	norm.Normalize(l)
	return nil
}

// DimensionFor provides the ledger's dimension with the key, or nil.
func (l *Ledger) DimensionFor(key cbc.Key) *LedgerDimension {
	if l == nil {
		return nil
	}
	for _, d := range l.Dimensions {
		if d != nil && d.Key == key {
			return d
		}
	}
	return nil
}

// Covers is true when the date falls within the ledger's period, or the
// ledger has no period.
func (l *Ledger) Covers(date cal.Date) bool {
	if l == nil || l.Period == nil {
		return true
	}
	if l.Period.Start != nil && date.Before(l.Period.Start.Date) {
		return false
	}
	if l.Period.End != nil && date.After(l.Period.End.Date) {
		return false
	}
	return true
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
		rules.Field("dimensions",
			rules.AssertIfPresent("06", "ledger dimension keys must be unique", is.Func("unique keys", ledgerDimensionsUnique)),
		),
	)
}

func ledgerDimensionRules() *rules.Set {
	return rules.For(new(LedgerDimension),
		rules.Field("key",
			rules.Assert("01", "ledger dimension key is required", is.Present),
		),
	)
}

func ledgerDimensionsUnique(val any) bool {
	dims, ok := val.([]*LedgerDimension)
	if !ok {
		return true
	}
	seen := make(map[cbc.Key]bool, len(dims))
	for _, d := range dims {
		if d == nil {
			continue
		}
		if seen[d.Key] {
			return false
		}
		seen[d.Key] = true
	}
	return true
}

// JSONSchemaExtend suggests the keys of the dimensions most businesses use.
func (LedgerDimension) JSONSchemaExtend(s *jsonschema.Schema) {
	if prop, ok := s.Properties.Get("key"); ok {
		prop.AnyOf = append(keyDefsSchema(DimensionKeys), &jsonschema.Schema{
			Pattern: cbc.KeyPattern,
			Title:   "Other",
		})
	}
}

// JSONSchemaExtend adds examples to the JSON Schema.
func (Ledger) JSONSchemaExtend(s *jsonschema.Schema) {
	exs := here.Bytes(`
		[
			{
				"code": "PROVIDE-ONE-2026",
				"party": { "name": "Provide One S.L.", "tax_id": { "country": "ES", "code": "B98602642" } },
				"currency": "EUR",
				"chart": { "uuid": "019ae0c4-6a52-7000-9a0e-2d0f6b4a1c01", "code": "PGC-2008" },
				"taxes": { "uuid": "019ae0c4-6a52-7000-9a0e-2d0f6b4a1c06", "code": "ES-VAT" },
				"dimensions": [
					{ "key": "cost-center", "name": "Department", "values": { "code": "DEPARTMENTS" } },
					{ "key": "project" }
				],
				"period": { "label": "2026", "start": "2026-01-01", "end": "2026-12-31" }
			}
		]`)
	if err := json.Unmarshal(exs, &s.Examples); err != nil {
		panic(err)
	}
}
