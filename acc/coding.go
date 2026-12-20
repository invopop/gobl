package acc

import (
	"encoding/json"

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
// assigned to its books, its ledger: the accounts, cost centers, projects and
// tax codes the amounts of its lines, charges and discounts go to.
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
// the document's currency and without tax, and its totals add them up. A line
// refers to the document's line, charge or discount it codes with ref, and
// several may refer to the same one to split it, between accounts, cost
// centers or projects. Lines without a ref code the document as a whole, as a
// coding slip on a paper invoice does; then every line is without one, and
// there are no charges or discounts. A coding covers the whole document,
// even while some amounts have no account yet: that its amounts add up to
// the document's is for whoever registers it with the document to check.
type Coding struct {
	uuid.Identify

	// Ledger the coding is for. Its charts provide the accounts and tax codes.
	Ledger *Ref `json:"ledger" jsonschema:"title=Ledger"`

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

	// Coding of the document's lines, or of the whole document.
	Lines []*Line `json:"lines,omitempty" jsonschema:"title=Lines"`
	// Coding of the document's charges. Payments have none.
	Charges []*Line `json:"charges,omitempty" jsonschema:"title=Charges"`
	// Coding of the document's discounts. Payments have none.
	Discounts []*Line `json:"discounts,omitempty" jsonschema:"title=Discounts"`

	// Totals of the amounts coded (calculated).
	Totals *CodingTotals `json:"totals,omitempty" jsonschema:"title=Totals" jsonschema_extras:"calculated=true"`

	// Additional semi-structured information about the coding.
	Meta cbc.Meta `json:"meta,omitempty" jsonschema:"title=Meta"`
}

// Line codes an amount of the document: all or part of one of its lines,
// charges or discounts, or of the document as a whole. A line with no
// account is an amount still to be assigned one.
type Line struct {
	// Index of the line in the coding (calculated).
	Index int `json:"i" jsonschema:"title=Index" jsonschema_extras:"calculated=true"`
	// Ref is the index of the document's line, charge or discount that is
	// coded, as "i" gives it in the document. Several lines may have the same
	// ref, each coding part of it. Empty codes the document as a whole.
	Ref int `json:"ref,omitempty" jsonschema:"title=Reference"`
	// Amount coded, in the document's currency and without tax. It has the
	// sign the document gives it, and may have more decimal places than the
	// currency, as amounts taken from prices that include tax do.
	Amount num.Amount `json:"amount" jsonschema:"title=Amount"`
	// Code of the account in the ledger's chart of accounts.
	Account cbc.Code `json:"account,omitempty" jsonschema:"title=Account"`
	// Code of the cost center.
	CostCenter cbc.Code `json:"cost_center,omitempty" jsonschema:"title=Cost Center"`
	// Code of the project.
	Project cbc.Code `json:"project,omitempty" jsonschema:"title=Project"`
	// Codes from the ledger's tax table, one for each tax category.
	Taxes []cbc.Code `json:"taxes,omitempty" jsonschema:"title=Taxes"`
}

// CodingTotals add up the amounts a coding codes, as the document's totals
// do before tax, rounded to the currency as they are.
type CodingTotals struct {
	// Sum of the lines' amounts.
	Sum num.Amount `json:"sum" jsonschema:"title=Sum"`
	// Sum of the discounts' amounts.
	Discount *num.Amount `json:"discount,omitempty" jsonschema:"title=Discount"`
	// Sum of the charges' amounts.
	Charge *num.Amount `json:"charge,omitempty" jsonschema:"title=Charge"`
	// Total coded: the sum, less the discounts and with the charges, which
	// is the document's total without tax.
	Total num.Amount `json:"total" jsonschema:"title=Total"`
}

// Calculate normalizes the coding, numbers its lines, charges and discounts,
// and adds up its totals.
func (c *Coding) Calculate() error {
	norm.Normalize(c)
	for _, lines := range [][]*Line{c.Lines, c.Charges, c.Discounts} {
		n := 0
		for _, l := range lines {
			if l != nil {
				n++
				l.Index = n
			}
		}
	}
	c.calculateTotals()
	return nil
}

// calculateTotals adds up the amounts with as many decimal places as the
// most precise of them, and rounds the totals to the currency's, as a
// document's totals are, so that they match the document's.
func (c *Coding) calculateTotals() {
	var exp uint32
	d := c.Currency.Def()
	if d != nil {
		exp = d.Subunits
	}
	for _, lines := range [][]*Line{c.Lines, c.Charges, c.Discounts} {
		for _, l := range lines {
			if l != nil && l.Amount.Exp() > exp {
				exp = l.Amount.Exp()
			}
		}
	}
	round := func(a num.Amount) num.Amount {
		if d == nil {
			return a
		}
		return d.Rescale(a)
	}
	sum := func(lines []*Line) num.Amount {
		total := num.MakeAmount(0, exp)
		for _, l := range lines {
			if l != nil {
				total = total.Add(l.Amount)
			}
		}
		return total
	}
	s := sum(c.Lines)
	total := s
	t := new(CodingTotals)
	if len(c.Discounts) > 0 {
		ds := sum(c.Discounts)
		total = total.Subtract(ds)
		ds = round(ds)
		t.Discount = &ds
	}
	if len(c.Charges) > 0 {
		ch := sum(c.Charges)
		total = total.Add(ch)
		ch = round(ch)
		t.Charge = &ch
	}
	t.Sum, t.Total = round(s), round(total)
	c.Totals = t
}

// LinesFor provides the coding of the document's line with the index: the
// lines that refer to it, none when it isn't coded.
func (c *Coding) LinesFor(index int) []*Line {
	if c == nil {
		return nil
	}
	return linesFor(c.Lines, index)
}

// ChargesFor provides the coding of the document's charge with the index.
func (c *Coding) ChargesFor(index int) []*Line {
	if c == nil {
		return nil
	}
	return linesFor(c.Charges, index)
}

// DiscountsFor provides the coding of the document's discount with the
// index.
func (c *Coding) DiscountsFor(index int) []*Line {
	if c == nil {
		return nil
	}
	return linesFor(c.Discounts, index)
}

// Whole says whether the coding codes the document as a whole, with lines
// that refer to none of the document's.
func (c *Coding) Whole() bool {
	if c == nil {
		return false
	}
	for _, l := range c.Lines {
		if l != nil {
			return l.Ref == 0
		}
	}
	return false
}

func linesFor(lines []*Line, index int) []*Line {
	var out []*Line
	for _, l := range lines {
		if l != nil && l.Ref == index {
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
		rules.Assert("03", "coding requires lines, charges or discounts",
			is.Func("codes something", codingPresent),
		),
		rules.Field("currency",
			rules.Assert("10", "coding currency is required", is.Present),
		),
		rules.Field("lines",
			rules.Assert("04", "coding lines must all refer to a line of the document, or none",
				is.Func("refs all or none", refsAllOrNone),
			),
		),
		rules.Assert("05", "coding of the whole document must not have charges or discounts",
			is.Func("whole document alone", wholeAlone),
		),
		rules.Field("charges",
			rules.Assert("06", "coding charges must refer to a charge of the document",
				is.Func("refs present", refsPresent),
			),
		),
		rules.Field("discounts",
			rules.Assert("11", "coding discounts must refer to a discount of the document",
				is.Func("refs present", refsPresent),
			),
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
		rules.Field("ref",
			rules.Assert("03", "coding line ref must not be negative", is.Min(0)),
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

func refsAllOrNone(val any) bool {
	lines, ok := val.([]*Line)
	if !ok {
		return true
	}
	with, without := false, false
	for _, l := range lines {
		if l == nil {
			continue
		}
		if l.Ref == 0 {
			without = true
		} else {
			with = true
		}
	}
	return !with || !without
}

func wholeAlone(val any) bool {
	c, ok := val.(*Coding)
	return !ok || c == nil || !c.Whole() || len(c.Charges) == 0 && len(c.Discounts) == 0
}

func refsPresent(val any) bool {
	lines, ok := val.([]*Line)
	if !ok {
		return true
	}
	for _, l := range lines {
		if l != nil && l.Ref == 0 {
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
				"invoice": {
					"uuid": "0190fd2e-c8bb-7000-8f28-6aa3a5cf0e5c",
					"series": "F1",
					"code": "1012",
					"issue_date": "2026-11-20"
				},
				"currency": "EUR",
				"lines": [
					{ "i": 1, "ref": 1, "amount": "800.00", "account": "629", "taxes": ["P-VAT21"] },
					{ "i": 2, "ref": 2, "amount": "300.00", "account": "629", "cost_center": "MKT", "taxes": ["P-VAT21-ND"] },
					{ "i": 3, "ref": 2, "amount": "200.00", "account": "629", "cost_center": "OPS", "project": "LAUNCH", "taxes": ["P-VAT21-ND"] }
				],
				"charges": [
					{ "i": 1, "ref": 1, "amount": "25.00", "account": "624", "taxes": ["P-VAT21"] }
				],
				"totals": { "sum": "1300.00", "charge": "25.00", "total": "1325.00" }
			}
		]`)
	if err := json.Unmarshal(exs, &s.Examples); err != nil {
		panic(err)
	}
}
