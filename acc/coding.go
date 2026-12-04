package acc

import (
	"encoding/json"

	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/norm"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/pkg/here"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/gobl/uuid"
	"github.com/invopop/jsonschema"
)

// Coding records how a business, the owner, assigns something to its books:
// the accounts, cost centers and tax codes of the lines of an invoice it
// issued or received, or those the lines take by default when they're for a
// party, an item, or a party's item.
//
// The subject of a coding is either an invoice, or a party, an item, or both
// together, as when a supplier's item, named as the supplier names it, takes
// an account of its own.
type Coding struct {
	uuid.Identify

	// Party whose books the coding is for.
	Owner *org.Party `json:"owner" jsonschema:"title=Owner"`

	// Invoice whose lines are coded.
	Invoice *org.DocumentRef `json:"invoice,omitempty" jsonschema:"title=Invoice"`
	// Party whose documents' lines are coded by default.
	Party *org.Party `json:"party,omitempty" jsonschema:"title=Party"`
	// Item whose lines are coded by default. With a party, the item as that
	// party names it.
	Item *org.Item `json:"item,omitempty" jsonschema:"title=Item"`

	// Default coding of the lines the owner sells with the subject, when it's
	// a party or item.
	Sale *Assignment `json:"sale,omitempty" jsonschema:"title=Sale"`
	// Default coding of the lines the owner buys with the subject, when it's a
	// party or item.
	Purchase *Assignment `json:"purchase,omitempty" jsonschema:"title=Purchase"`
	// Coding of each of the invoice's lines.
	Lines []*Line `json:"lines,omitempty" jsonschema:"title=Lines"`

	// Additional semi-structured information about the coding.
	Meta cbc.Meta `json:"meta,omitempty" jsonschema:"title=Meta"`
}

// Assignment is what a line is assigned to in the owner's books.
type Assignment struct {
	// Code of the account in the owner's chart of accounts.
	Account cbc.Code `json:"account,omitempty" jsonschema:"title=Account"`
	// Code of the cost center.
	CostCenter cbc.Code `json:"cost_center,omitempty" jsonschema:"title=Cost Center"`
	// Codes from the owner's tax chart, one for each tax category.
	Taxes []cbc.Code `json:"taxes,omitempty" jsonschema:"title=Taxes"`
}

// Line is the coding of a single line of an invoice.
type Line struct {
	// Index of the invoice's line.
	Index int `json:"i" jsonschema:"title=Index"`
	// Code of the account in the owner's chart of accounts.
	Account cbc.Code `json:"account,omitempty" jsonschema:"title=Account"`
	// Code of the cost center.
	CostCenter cbc.Code `json:"cost_center,omitempty" jsonschema:"title=Cost Center"`
	// Codes from the owner's tax chart, one for each tax category.
	Taxes []cbc.Code `json:"taxes,omitempty" jsonschema:"title=Taxes"`
}

// Calculate normalizes the coding.
func (c *Coding) Calculate() error {
	norm.Normalize(c)
	return nil
}

// LineFor provides the coding of the invoice's line with the index, or nil.
func (c *Coding) LineFor(index int) *Line {
	if c == nil {
		return nil
	}
	for _, l := range c.Lines {
		if l != nil && l.Index == index {
			return l
		}
	}
	return nil
}

func codingRules() *rules.Set {
	return rules.For(new(Coding),
		rules.Field("owner",
			rules.Assert("01", "coding owner is required", is.Present),
		),
		rules.Assert("02", "coding requires an invoice, party, or item",
			is.Expr(`Invoice != nil || Party != nil || Item != nil`),
		),
		rules.When(is.Expr(`Invoice != nil`),
			rules.Field("party",
				rules.Assert("03", "coding of an invoice must not have a party", is.Nil),
			),
			rules.Field("item",
				rules.Assert("04", "coding of an invoice must not have an item", is.Nil),
			),
			rules.Field("sale",
				rules.Assert("05", "coding of an invoice must not have sale defaults", is.Nil),
			),
			rules.Field("purchase",
				rules.Assert("06", "coding of an invoice must not have purchase defaults", is.Nil),
			),
			rules.Field("lines",
				rules.Assert("07", "coding of an invoice requires lines", is.Present),
			),
		),
		rules.When(is.Expr(`Invoice == nil`),
			rules.Field("lines",
				rules.Assert("08", "coding of a party or item must not have lines", is.Empty),
			),
			rules.Assert("09", "coding of a party or item requires sale or purchase defaults",
				is.Expr(`Sale != nil || Purchase != nil`),
			),
		),
		rules.Field("lines",
			rules.Assert("10", "coding lines must be unique", is.Func("unique indexes", linesUnique)),
		),
	)
}

func assignmentRules() *rules.Set {
	return rules.For(new(Assignment),
		rules.Assert("01", "assignment requires an account, cost center, or taxes",
			is.Func("assigns something", assignmentPresent),
		),
	)
}

func lineRules() *rules.Set {
	return rules.For(new(Line),
		rules.Field("i",
			rules.Assert("01", "coding line index must be positive", is.Present, is.Min(1)),
		),
		rules.Assert("02", "coding line requires an account, cost center, or taxes",
			is.Func("assigns something", linePresent),
		),
	)
}

func assignmentPresent(val any) bool {
	a, ok := val.(*Assignment)
	return !ok || a == nil || a.Account != cbc.CodeEmpty || a.CostCenter != cbc.CodeEmpty || len(a.Taxes) > 0
}

func linePresent(val any) bool {
	l, ok := val.(*Line)
	return !ok || l == nil || l.Account != cbc.CodeEmpty || l.CostCenter != cbc.CodeEmpty || len(l.Taxes) > 0
}

func linesUnique(val any) bool {
	lines, ok := val.([]*Line)
	if !ok {
		return true
	}
	seen := make(map[int]bool, len(lines))
	for _, l := range lines {
		if l == nil {
			continue
		}
		if seen[l.Index] {
			return false
		}
		seen[l.Index] = true
	}
	return true
}

// JSONSchemaExtend adds examples to the JSON Schema.
func (Coding) JSONSchemaExtend(s *jsonschema.Schema) {
	exs := here.Bytes(`
		[
			{
				"owner": { "name": "Provide One S.L.", "tax_id": { "country": "ES", "code": "B98602642" } },
				"invoice": {
					"uuid": "0190fd2e-c8bb-7000-8f28-6aa3a5cf0e5c",
					"series": "F1",
					"code": "1012",
					"issue_date": "2026-11-20"
				},
				"lines": [
					{ "i": 1, "account": "629", "taxes": ["P-VAT21"] },
					{ "i": 2, "account": "629", "cost_center": "MKT", "taxes": ["P-VAT21-ND"] }
				]
			},
			{
				"owner": { "name": "Provide One S.L.", "tax_id": { "country": "ES", "code": "B98602642" } },
				"party": { "name": "Paper Supplies S.A.", "tax_id": { "country": "ES", "code": "A28017895" } },
				"purchase": { "account": "602" }
			}
		]`)
	if err := json.Unmarshal(exs, &s.Examples); err != nil {
		panic(err)
	}
}
