package acc

import (
	"encoding/json"

	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/i18n"
	"github.com/invopop/gobl/norm"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/pkg/here"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/gobl/uuid"
	"github.com/invopop/jsonschema"
)

// Journal types, for why an entry was made.
const (
	JournalTypeTransaction cbc.Key = "transaction"
	JournalTypeAdjustment  cbc.Key = "adjustment"
	JournalTypeCorrection  cbc.Key = "correction"
	JournalTypeOpening     cbc.Key = "opening"
	JournalTypeClosing     cbc.Key = "closing"
)

// JournalTypes describes the types a journal may have.
var JournalTypes = []*cbc.Definition{
	{
		Key:  JournalTypeTransaction,
		Name: i18n.String{i18n.EN: "Transaction"},
		Desc: i18n.String{i18n.EN: "Records a business event, such as a sale, a purchase, a payment or payroll, usually posted from an invoice or payment."},
	},
	{
		Key:  JournalTypeAdjustment,
		Name: i18n.String{i18n.EN: "Adjustment"},
		Desc: i18n.String{i18n.EN: "Allocates amounts to a period without a business event, such as accruals, deferrals, depreciation and provisions."},
	},
	{
		Key:  JournalTypeCorrection,
		Name: i18n.String{i18n.EN: "Correction"},
		Desc: i18n.String{i18n.EN: "Fixes an earlier entry that was wrong, such as one in a period already closed."},
	},
	{
		Key:  JournalTypeOpening,
		Name: i18n.String{i18n.EN: "Opening"},
		Desc: i18n.String{i18n.EN: "Brings forward balances at the start of the ledger's period."},
	},
	{
		Key:  JournalTypeClosing,
		Name: i18n.String{i18n.EN: "Closing"},
		Desc: i18n.String{i18n.EN: "Clears the income and expense accounts into equity at the end of the ledger's period."},
	},
}

// Journal is a single, balanced entry in a ledger: the amounts debited and
// credited to its accounts on a date, which must add up to the same total.
//
// A journal is either posted from an invoice or a payment, which it links, or
// entered by hand, for entries that no document records, such as accruals,
// depreciation, payroll and opening balances. Its type says why it was made.
type Journal struct {
	uuid.Identify

	// Ledger the entry is posted to. Its chart provides the accounts, and its
	// currency is the currency of the amounts.
	Ledger *Ref `json:"ledger" jsonschema:"title=Ledger"`
	// Type of entry, which says why it was made. Defaults to "transaction".
	Type cbc.Key `json:"type" jsonschema:"title=Type" jsonschema_extras:"calculated=true"`
	// Series the entry's code belongs to, such as the ledger's numbering of
	// its entries.
	Series cbc.Code `json:"series,omitempty" jsonschema:"title=Series"`
	// Code that identifies the entry in the ledger, such as its number. May
	// be left empty while the entry is drafted, but is required to sign it.
	Code cbc.Code `json:"code,omitempty" jsonschema:"title=Code"`
	// Date the entry is posted on. It must fall in the ledger's period.
	Date cal.Date `json:"date" jsonschema:"title=Date"`
	// Description of the entry.
	Description string `json:"description,omitempty" jsonschema:"title=Description"`

	// Invoice the entry is posted from. Like the payment, it's linked by its
	// UUID; the series, code and issue date are for people to read.
	Invoice *org.DocumentRef `json:"invoice,omitempty" jsonschema:"title=Invoice"`
	// Payment the entry is posted from.
	Payment *org.DocumentRef `json:"payment,omitempty" jsonschema:"title=Payment"`

	// Lines of the entry, each debiting or crediting one account.
	Lines []*JournalLine `json:"lines" jsonschema:"title=Lines"`

	// Additional semi-structured information about the entry.
	Meta cbc.Meta `json:"meta,omitempty" jsonschema:"title=Meta"`
}

// JournalLine debits or credits a single account of the ledger's chart.
type JournalLine struct {
	// Index of the line in the entry.
	Index int `json:"i" jsonschema:"title=Index"`
	// Code of the account in the ledger's chart of accounts.
	Account cbc.Code `json:"account" jsonschema:"title=Account"`
	// Amount debited, in the ledger's currency.
	Debit *num.Amount `json:"debit,omitempty" jsonschema:"title=Debit"`
	// Amount credited, in the ledger's currency.
	Credit *num.Amount `json:"credit,omitempty" jsonschema:"title=Credit"`
	// Amount in another currency, usually the source document's, that the
	// debit or credit was converted from.
	Foreign *currency.Amount `json:"foreign,omitempty" jsonschema:"title=Foreign Amount"`
	// Codes the amount is analysed by, one for each of the ledger's dimensions,
	// such as its cost center or project.
	Dimensions cbc.CodeMap `json:"dimensions,omitempty" jsonschema:"title=Dimensions"`
	// Codes from the ledger's tax table that the line's amount comes from or
	// is the base of.
	Taxes []cbc.Code `json:"taxes,omitempty" jsonschema:"title=Taxes"`
	// Party the line is owed by or to, for accounts kept per customer or
	// supplier, such as receivables and payables.
	Party *org.Party `json:"party,omitempty" jsonschema:"title=Party"`
	// Description of the line.
	Description string `json:"description,omitempty" jsonschema:"title=Description"`
	// Additional semi-structured information about the line, such as the ID
	// another system knows it by.
	Meta cbc.Meta `json:"meta,omitempty" jsonschema:"title=Meta"`
}

// CanSign says whether the entry is ready to be signed: it needs a code.
func (j *Journal) CanSign() bool {
	return j != nil && !j.Code.IsEmpty()
}

// Calculate normalizes the journal, and sets its type to a transaction when
// it has none.
func (j *Journal) Calculate() error {
	norm.Normalize(j)
	if j.Type == cbc.KeyEmpty {
		j.Type = JournalTypeTransaction
	}
	return nil
}

// Totals provides the sums of the entry's debits and credits.
func (j *Journal) Totals() (debit, credit num.Amount) {
	if j == nil {
		return num.AmountZero, num.AmountZero
	}
	var exp uint32
	for _, l := range j.Lines {
		if l == nil {
			continue
		}
		for _, a := range []*num.Amount{l.Debit, l.Credit} {
			if a != nil && a.Exp() > exp {
				exp = a.Exp()
			}
		}
	}
	debit, credit = num.MakeAmount(0, exp), num.MakeAmount(0, exp)
	for _, l := range j.Lines {
		if l == nil {
			continue
		}
		if l.Debit != nil {
			debit = debit.Add(l.Debit.Rescale(exp))
		}
		if l.Credit != nil {
			credit = credit.Add(l.Credit.Rescale(exp))
		}
	}
	return debit, credit
}

// Balanced is true when the entry's debits and credits add up to the same
// total.
func (j *Journal) Balanced() bool {
	debit, credit := j.Totals()
	return debit.Equals(credit)
}

func journalRules() *rules.Set {
	return rules.For(new(Journal),
		rules.Field("ledger",
			rules.Assert("01", "journal ledger is required", is.Present),
		),
		rules.Field("type",
			rules.Assert("02", "journal type is required", is.Present),
			rules.AssertIfPresent("09", "journal type must be valid", cbc.InKeyDefs(JournalTypes)),
		),
		rules.Field("date",
			rules.Assert("03", "journal date is required", cal.DateNotZero()),
		),
		rules.Assert("04", "journal may be posted from one invoice or payment at most",
			is.Func("one document", journalOneDocument),
		),
		rules.Assert("05", "journal document requires a UUID",
			is.Func("document UUID", journalDocumentUUID),
		),
		rules.Field("lines",
			rules.Assert("06", "journal requires at least two lines", is.Present, is.Func("two lines", journalLinesMin)),
			rules.Assert("07", "journal lines must be unique", is.Func("unique indexes", journalLinesUnique)),
		),
		rules.Assert("08", "journal debits and credits must balance",
			is.Func("balanced", journalBalanced),
		),
	)
}

func journalLineRules() *rules.Set {
	return rules.For(new(JournalLine),
		rules.Field("i",
			rules.Assert("01", "journal line index must be positive", is.Present, is.Min(1)),
		),
		rules.Field("account",
			rules.Assert("02", "journal line account is required", is.Present),
		),
		rules.Assert("03", "journal line requires either a debit or a credit",
			is.Func("debit or credit", journalLineDebitOrCredit),
		),
		rules.Field("debit",
			rules.AssertIfPresent("04", "journal line debit must be positive", is.Func("positive", amountPositive)),
		),
		rules.Field("credit",
			rules.AssertIfPresent("05", "journal line credit must be positive", is.Func("positive", amountPositive)),
		),
		rules.Field("foreign",
			rules.Field("currency",
				rules.Assert("06", "journal line foreign currency is required", is.Present),
			),
		),
		rules.Field("dimensions",
			rules.AssertIfPresent("07", "journal line dimensions require a code", is.Func("codes present", dimensionCodesPresent)),
		),
	)
}

func journalOneDocument(val any) bool {
	j, ok := val.(*Journal)
	return !ok || j == nil || j.Invoice == nil || j.Payment == nil
}

func journalDocumentUUID(val any) bool {
	j, ok := val.(*Journal)
	if !ok || j == nil {
		return true
	}
	for _, d := range []*org.DocumentRef{j.Invoice, j.Payment} {
		if d != nil && d.UUID == uuid.Empty {
			return false
		}
	}
	return true
}

func journalLinesMin(val any) bool {
	lines, ok := val.([]*JournalLine)
	if !ok {
		return true
	}
	n := 0
	for _, l := range lines {
		if l != nil {
			n++
		}
	}
	return n >= 2
}

func journalLinesUnique(val any) bool {
	lines, ok := val.([]*JournalLine)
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

func journalBalanced(val any) bool {
	j, ok := val.(*Journal)
	return !ok || j == nil || j.Balanced()
}

func journalLineDebitOrCredit(val any) bool {
	l, ok := val.(*JournalLine)
	return !ok || l == nil || (l.Debit == nil) != (l.Credit == nil)
}

func amountPositive(val any) bool {
	a, ok := val.(*num.Amount)
	return !ok || a == nil || a.IsPositive()
}

// JSONSchemaExtend adds the journal types and examples to the JSON Schema.
func (Journal) JSONSchemaExtend(s *jsonschema.Schema) {
	extendKeys(s, "type", JournalTypes)
	exs := here.Bytes(`
		[
			{
				"ledger": { "code": "PROVIDE-ONE-2026" },
				"code": "2026-00418",
				"date": "2026-11-20",
				"description": "Marketing services, Paper Supplies S.A. F1-1012",
				"invoice": {
					"uuid": "0190fd2e-c8bb-7000-8f28-6aa3a5cf0e5c",
					"series": "F1",
					"code": "1012",
					"issue_date": "2026-11-20"
				},
				"lines": [
					{ "i": 1, "account": "629", "debit": "1000.00", "dimensions": { "cost-center": "MKT" } },
					{ "i": 2, "account": "472", "debit": "210.00", "taxes": ["P-VAT21"] },
					{
						"i": 3,
						"account": "400",
						"credit": "1210.00",
						"party": { "name": "Paper Supplies S.A.", "tax_id": { "country": "ES", "code": "A28017895" } }
					}
				]
			}
		]`)
	if err := json.Unmarshal(exs, &s.Examples); err != nil {
		panic(err)
	}
}
