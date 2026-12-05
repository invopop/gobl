package acc

import (
	"encoding/json"

	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/i18n"
	"github.com/invopop/gobl/norm"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/pkg/here"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/gobl/uuid"
	"github.com/invopop/jsonschema"
)

// Sides of a coded document whose books a coding is for.
const (
	CodingSideSale     cbc.Key = "sale"
	CodingSidePurchase cbc.Key = "purchase"
)

// CodingSides describes the sides of a coded document whose books a coding
// may be for.
var CodingSides = []*cbc.Definition{
	{
		Key:  CodingSideSale,
		Name: i18n.String{i18n.EN: "Sale"},
		Desc: i18n.String{i18n.EN: "The coding is for the supplier's ledger."},
	},
	{
		Key:  CodingSidePurchase,
		Name: i18n.String{i18n.EN: "Purchase"},
		Desc: i18n.String{i18n.EN: "The coding is for the customer's ledger."},
	},
}

// Coding records how one of the documents a business issued or received was
// assigned to its books, its ledger: the accounts, cost centers and tax codes
// of each of the document's lines, charges and discounts.
//
// The coding doesn't name its ledger. Its side says whether it's for the
// document's supplier, for a sale, or its customer, for a purchase, and the
// ledger is that party's. Two parties that both keep their books in the same
// place each have their own coding of the documents between them.
//
// The document is an invoice, a payment, an order or a delivery, each in its
// own property so that the kind of document is always clear. Orders and
// deliveries aren't booked themselves, but coding them lets the invoices that
// follow take the same coding.
type Coding struct {
	uuid.Identify

	// Side of the document whose ledger the coding is for: "sale" for the
	// supplier's, "purchase" for the customer's. The ledger's charts provide
	// the accounts and tax codes.
	Side cbc.Key `json:"side" jsonschema:"title=Side"`

	// Invoice that is coded. Like the payment, order or delivery, it's linked
	// by its UUID; the series, code and issue date are for people to read.
	Invoice *org.DocumentRef `json:"invoice,omitempty" jsonschema:"title=Invoice"`
	// Payment that is coded.
	Payment *org.DocumentRef `json:"payment,omitempty" jsonschema:"title=Payment"`
	// Order that is coded.
	Order *org.DocumentRef `json:"order,omitempty" jsonschema:"title=Order"`
	// Delivery that is coded.
	Delivery *org.DocumentRef `json:"delivery,omitempty" jsonschema:"title=Delivery"`

	// Coding of the document's lines.
	Lines []*Line `json:"lines,omitempty" jsonschema:"title=Lines"`
	// Coding of the document's charges. Payments have none.
	Charges []*Line `json:"charges,omitempty" jsonschema:"title=Charges"`
	// Coding of the document's discounts. Payments have none.
	Discounts []*Line `json:"discounts,omitempty" jsonschema:"title=Discounts"`

	// Additional semi-structured information about the coding.
	Meta cbc.Meta `json:"meta,omitempty" jsonschema:"title=Meta"`
}

// Line is the coding of a single line, charge or discount of a document.
type Line struct {
	// Index of the document's line, charge or discount.
	Index int `json:"i" jsonschema:"title=Index"`
	// Code of the account in the ledger's chart of accounts.
	Account cbc.Code `json:"account,omitempty" jsonschema:"title=Account"`
	// Code of the cost center.
	CostCenter cbc.Code `json:"cost_center,omitempty" jsonschema:"title=Cost Center"`
	// Codes from the ledger's tax chart, one for each tax category.
	Taxes []cbc.Code `json:"taxes,omitempty" jsonschema:"title=Taxes"`
}

// Calculate normalizes the coding.
func (c *Coding) Calculate() error {
	norm.Normalize(c)
	return nil
}

// LineFor provides the coding of the document's line with the index, or nil.
func (c *Coding) LineFor(index int) *Line {
	if c == nil {
		return nil
	}
	return lineFor(c.Lines, index)
}

// ChargeFor provides the coding of the document's charge with the index, or
// nil.
func (c *Coding) ChargeFor(index int) *Line {
	if c == nil {
		return nil
	}
	return lineFor(c.Charges, index)
}

// DiscountFor provides the coding of the document's discount with the index,
// or nil.
func (c *Coding) DiscountFor(index int) *Line {
	if c == nil {
		return nil
	}
	return lineFor(c.Discounts, index)
}

func lineFor(lines []*Line, index int) *Line {
	for _, l := range lines {
		if l != nil && l.Index == index {
			return l
		}
	}
	return nil
}

func codingRules() *rules.Set {
	return rules.For(new(Coding),
		rules.Field("side",
			rules.Assert("01", "coding side is required", is.Present),
			rules.Assert("09", "coding side must be sale or purchase", cbc.InKeyDefs(CodingSides)),
		),
		rules.Assert("02", "coding requires one invoice, payment, order or delivery",
			is.Func("one document", codingOneDocument),
		),
		rules.Assert("10", "coding document requires a UUID",
			is.Func("document UUID", codingDocumentUUID),
		),
		rules.Assert("03", "coding requires lines, charges or discounts",
			is.Func("codes something", codingPresent),
		),
		rules.Field("lines",
			rules.Assert("04", "coding lines must be unique", is.Func("unique indexes", linesUnique)),
		),
		rules.Field("charges",
			rules.Assert("05", "coding charges must be unique", is.Func("unique indexes", linesUnique)),
		),
		rules.Field("discounts",
			rules.Assert("06", "coding discounts must be unique", is.Func("unique indexes", linesUnique)),
		),
		rules.When(is.Expr(`Payment != nil`),
			rules.Field("charges",
				rules.Assert("07", "coding of a payment must not have charges", is.Empty),
			),
			rules.Field("discounts",
				rules.Assert("08", "coding of a payment must not have discounts", is.Empty),
			),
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

func codingOneDocument(val any) bool {
	c, ok := val.(*Coding)
	if !ok || c == nil {
		return true
	}
	n := 0
	for _, d := range []*org.DocumentRef{c.Invoice, c.Payment, c.Order, c.Delivery} {
		if d != nil {
			n++
		}
	}
	return n == 1
}

func codingDocumentUUID(val any) bool {
	c, ok := val.(*Coding)
	if !ok || c == nil {
		return true
	}
	for _, d := range []*org.DocumentRef{c.Invoice, c.Payment, c.Order, c.Delivery} {
		if d != nil && d.UUID == uuid.Empty {
			return false
		}
	}
	return true
}

func codingPresent(val any) bool {
	c, ok := val.(*Coding)
	return !ok || c == nil || len(c.Lines) > 0 || len(c.Charges) > 0 || len(c.Discounts) > 0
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

// JSONSchemaExtend adds examples and the definitions of the sides to the
// JSON Schema.
func (Coding) JSONSchemaExtend(s *jsonschema.Schema) {
	if prop, ok := s.Properties.Get("side"); ok {
		prop.OneOf = keyDefsSchema(CodingSides)
	}
	exs := here.Bytes(`
		[
			{
				"side": "purchase",
				"invoice": {
					"uuid": "0190fd2e-c8bb-7000-8f28-6aa3a5cf0e5c",
					"series": "F1",
					"code": "1012",
					"issue_date": "2026-11-20"
				},
				"lines": [
					{ "i": 1, "account": "629", "taxes": ["P-VAT21"] },
					{ "i": 2, "account": "629", "cost_center": "MKT", "taxes": ["P-VAT21-ND"] }
				],
				"charges": [
					{ "i": 1, "account": "624", "taxes": ["P-VAT21"] }
				]
			}
		]`)
	if err := json.Unmarshal(exs, &s.Examples); err != nil {
		panic(err)
	}
}
