package acc

import (
	"encoding/json"

	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/norm"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/pkg/here"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/gobl/uuid"
	"github.com/invopop/jsonschema"
)

// Coding records how one of the documents a business issued or received was
// assigned to its books, its ledger: the accounts, dimensions and tax
// codes the amounts of its lines, charges and discounts go to.
//
// The ledger's party is either the document's supplier or its customer, which
// says whether the coding is for a sale or a purchase. Two parties that both
// keep their books in the same place each have their own ledger, and so their
// own coding of the documents between them. A document has one coding in each
// ledger.
//
// The document is an invoice, a payment, an order or a delivery, each in its
// own property so that the kind of document is always clear. Orders and
// deliveries aren't booked themselves, but coding them lets the invoices that
// follow take the same coding.
//
// A coding stands on its own: each of its lines has the amount it codes, in
// the document's currency and without tax, and its total adds them up to the
// document's total without tax. Discounts are coded with negative amounts.
// How lines are attributed to the document is up to whoever makes the
// coding: a line may refer to a line, charge or discount of the document
// with ref, several may share a ref to split it between accounts or
// the codes of a dimension, such as two departments, and lines without one code the document as a whole,
// as a coding slip on a paper invoice does. A coding covers the whole
// document, even while some amounts have no account yet: that its amounts
// add up to the document's is for whoever registers it with the document to
// check.
type Coding struct {
	uuid.Identify

	// Ledger the coding is for. Its charts provide the accounts and tax codes.
	Ledger *Ref `json:"ledger" jsonschema:"title=Ledger"`

	// Series the coding's code belongs to, such as the ledger's register of
	// the invoices it receives.
	Series cbc.Code `json:"series,omitempty" jsonschema:"title=Series"`
	// Code that identifies the coding in the ledger, usually a sequential
	// number, for people to refer to it by. May be left empty while the
	// coding is drafted, but is required to sign it.
	Code cbc.Code `json:"code,omitempty" jsonschema:"title=Code"`

	// Invoice that is coded. Like the payment, order or delivery, it's linked
	// by its UUID; the series, code and issue date are for people to read.
	Invoice *org.DocumentRef `json:"invoice,omitempty" jsonschema:"title=Invoice"`
	// Payment that is coded.
	Payment *org.DocumentRef `json:"payment,omitempty" jsonschema:"title=Payment"`
	// Order that is coded.
	Order *org.DocumentRef `json:"order,omitempty" jsonschema:"title=Order"`
	// Delivery that is coded.
	Delivery *org.DocumentRef `json:"delivery,omitempty" jsonschema:"title=Delivery"`

	// Currency of the amounts, the document's.
	Currency currency.Code `json:"currency" jsonschema:"title=Currency"`

	// Lines that code the document's amounts.
	Lines []*Line `json:"lines,omitempty" jsonschema:"title=Lines"`

	// Totals of the amounts coded (calculated).
	Totals *CodingTotals `json:"totals,omitempty" jsonschema:"title=Totals" jsonschema_extras:"calculated=true"`

	// Additional semi-structured information about the coding.
	Meta cbc.Meta `json:"meta,omitempty" jsonschema:"title=Meta"`
}

// Line codes an amount of the document: all or part of one of its lines,
// charges or discounts, a group of them, or the document as a whole. A line
// with no account is an amount still to be assigned one.
type Line struct {
	// Index of the line in the coding (calculated).
	Index int `json:"i" jsonschema:"title=Index" jsonschema_extras:"calculated=true"`
	// Ref of the part of the document the line codes, such as one of its
	// lines, charges or discounts, in whatever form the coding's maker uses.
	// Several lines may have the same ref, each coding part of it.
	Ref cbc.Code `json:"ref,omitempty" jsonschema:"title=Reference"`
	// Description of what the line codes, for people to read, such as the
	// name of the item, or of the group of lines, it stands for.
	Description string `json:"description,omitempty" jsonschema:"title=Description"`
	// Amount coded, in the document's currency and without tax: negative for
	// discounts. It may have more decimal places than the currency, as
	// amounts taken from prices that include tax do.
	Amount num.Amount `json:"amount" jsonschema:"title=Amount"`
	// Code of the account in the ledger's chart of accounts.
	Account cbc.Code `json:"account,omitempty" jsonschema:"title=Account"`
	// Codes the amount is analysed by, one for each of the ledger's dimensions,
	// such as its cost center or project. An amount shared between two codes
	// of the same dimension is split into a line for each.
	Dimensions cbc.CodeMap `json:"dimensions,omitempty" jsonschema:"title=Dimensions"`
	// Codes from the ledger's tax table, one for each tax category.
	Taxes []cbc.Code `json:"taxes,omitempty" jsonschema:"title=Taxes"`
	// Period the amount is for, usually that of the document's line, so that
	// income or expenses can be deferred over it. Empty means the amount
	// isn't spread.
	Period *cal.Period `json:"period,omitempty" jsonschema:"title=Period"`
	// Additional semi-structured information about the line, such as the ID
	// another system knows it by. What amounts are reported by belongs in
	// the dimensions.
	Meta cbc.Meta `json:"meta,omitempty" jsonschema:"title=Meta"`
}

// CodingTotals add up the amounts a coding codes.
type CodingTotals struct {
	// Total coded, rounded to the currency as a document's totals are: the
	// document's total without tax.
	Total num.Amount `json:"total" jsonschema:"title=Total"`
}

// CanSign says whether the coding is ready to be signed: it needs a code.
func (c *Coding) CanSign() bool {
	return c != nil && !c.Code.IsEmpty()
}

// Calculate normalizes the coding, numbers its lines and adds up its total.
func (c *Coding) Calculate() error {
	norm.Normalize(c)
	n := 0
	for _, l := range c.Lines {
		if l != nil {
			n++
			l.Index = n
		}
	}
	c.calculateTotals()
	return nil
}

// calculateTotals adds up the amounts with as many decimal places as the
// most precise of them, and rounds the total to the currency's, so that it
// matches the document's.
func (c *Coding) calculateTotals() {
	var exp uint32
	d := c.Currency.Def()
	if d != nil {
		exp = d.Subunits
	}
	for _, l := range c.Lines {
		if l != nil && l.Amount.Exp() > exp {
			exp = l.Amount.Exp()
		}
	}
	total := num.MakeAmount(0, exp)
	for _, l := range c.Lines {
		if l != nil {
			total = total.Add(l.Amount)
		}
	}
	if d != nil {
		total = d.Rescale(total)
	}
	c.Totals = &CodingTotals{Total: total}
}

// LinesFor provides the lines with the ref, none when there are none.
func (c *Coding) LinesFor(ref cbc.Code) []*Line {
	if c == nil {
		return nil
	}
	var out []*Line
	for _, l := range c.Lines {
		if l != nil && l.Ref == ref {
			out = append(out, l)
		}
	}
	return out
}

func codingRules() *rules.Set {
	return rules.For(new(Coding),
		rules.Field("ledger",
			rules.Assert("01", "coding ledger is required", is.Present),
		),
		rules.Assert("02", "coding requires one invoice, payment, order or delivery",
			is.Func("one document", codingOneDocument),
		),
		rules.Assert("09", "coding document requires a UUID",
			is.Func("document UUID", codingDocumentUUID),
		),
		rules.Field("lines",
			rules.Assert("03", "coding requires lines", is.Present),
		),
		rules.Field("currency",
			rules.Assert("10", "coding currency is required", is.Present),
		),
	)
}

func lineRules() *rules.Set {
	return rules.For(new(Line),
		rules.Field("i",
			rules.Assert("01", "coding line index must be positive", is.Present, is.Min(1)),
		),
		rules.Field("dimensions",
			rules.AssertIfPresent("02", "coding line dimensions require a code", is.Func("codes present", dimensionCodesPresent)),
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

// JSONSchemaExtend adds examples to the JSON Schema.
func (Coding) JSONSchemaExtend(s *jsonschema.Schema) {
	exs := here.Bytes(`
		[
			{
				"ledger": { "code": "PROVIDE-ONE-2026" },
				"series": "R2026",
				"code": "000123",
				"invoice": {
					"uuid": "0190fd2e-c8bb-7000-8f28-6aa3a5cf0e5c",
					"series": "F1",
					"code": "1012",
					"issue_date": "2026-11-20"
				},
				"currency": "EUR",
				"lines": [
					{ "i": 1, "ref": "L1", "description": "Office chairs", "amount": "800.00", "account": "629", "taxes": ["P-VAT21"] },
					{ "i": 2, "ref": "L2", "description": "Launch campaign", "amount": "300.00", "account": "629", "dimensions": { "cost-center": "MKT" }, "taxes": ["P-VAT21-ND"] },
					{ "i": 3, "ref": "L2", "description": "Launch campaign", "amount": "200.00", "account": "629", "dimensions": { "cost-center": "OPS", "project": "LAUNCH" }, "taxes": ["P-VAT21-ND"] },
					{ "i": 4, "ref": "C1", "description": "Delivery", "amount": "25.00", "account": "624", "taxes": ["P-VAT21"] },
					{ "i": 5, "ref": "D1", "description": "Loyalty discount", "amount": "-50.00", "account": "629", "taxes": ["P-VAT21"] }
				],
				"totals": { "total": "1275.00" }
			}
		]`)
	if err := json.Unmarshal(exs, &s.Examples); err != nil {
		panic(err)
	}
}
