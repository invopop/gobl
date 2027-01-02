package acc_test

import (
	"testing"

	"github.com/invopop/gobl/acc"
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func amount(s string) *num.Amount {
	v, err := num.AmountFromString(s)
	if err != nil {
		panic(err)
	}
	return &v
}

func testJournal() *acc.Journal {
	return &acc.Journal{
		Ledger:      &acc.Ref{Code: "PROVIDE-ONE-2026"},
		Type:        acc.JournalTypeTransaction,
		Code:        "2026-00418",
		Date:        cal.MakeDate(2026, 11, 20),
		Description: "Marketing services",
		Invoice: &org.DocumentRef{
			Identify: uuid.Identify{UUID: uuid.MustParse("0190fd2e-c8bb-7000-8f28-6aa3a5cf0e5c")},
			Code:     "1012",
		},
		Lines: []*acc.JournalLine{
			{Index: 1, Account: "629", Debit: amount("1000.00"), Dimensions: cbc.CodeMap{"cost-center": "MKT"}},
			{Index: 2, Account: "472", Debit: amount("210.00"), Taxes: []cbc.Code{"P-VAT21"}},
			{Index: 3, Account: "400", Credit: amount("1210.00"), Party: &org.Party{Name: "Paper Supplies S.A."}},
		},
	}
}

func TestJournalValidation(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		j := testJournal()
		require.NoError(t, j.Calculate())
		assert.Equal(t, acc.JournalTypeTransaction, j.Type, "defaults to a transaction")
		assert.NoError(t, rules.Validate(j))
	})
	t.Run("calculate keeps the type", func(t *testing.T) {
		j := testJournal()
		j.Type = acc.JournalTypeCorrection
		require.NoError(t, j.Calculate())
		assert.Equal(t, acc.JournalTypeCorrection, j.Type)
	})
	t.Run("manual entry without a document", func(t *testing.T) {
		j := testJournal()
		j.Invoice = nil
		j.Type = acc.JournalTypeAdjustment
		assert.NoError(t, rules.Validate(j))
	})
	t.Run("posted from a payment", func(t *testing.T) {
		j := testJournal()
		j.Invoice = nil
		j.Payment = &org.DocumentRef{Identify: uuid.Identify{UUID: uuid.V7()}, Code: "P-0007"}
		assert.NoError(t, rules.Validate(j))
	})
	t.Run("foreign amounts", func(t *testing.T) {
		j := testJournal()
		j.Lines[0].Foreign = &currency.Amount{Currency: currency.USD, Value: num.MakeAmount(117000, 2)}
		assert.NoError(t, rules.Validate(j))
	})

	tests := []struct {
		name  string
		edit  func(*acc.Journal)
		fault string
	}{
		{"no ledger", func(j *acc.Journal) { j.Ledger = nil }, "GOBL-ACC-JOURNAL-01"},
		{"no type", func(j *acc.Journal) { j.Type = "" }, "GOBL-ACC-JOURNAL-02"},
		{"unknown type", func(j *acc.Journal) { j.Type = "accrual" }, "GOBL-ACC-JOURNAL-09"},
		{"no date", func(j *acc.Journal) { j.Date = cal.Date{} }, "GOBL-ACC-JOURNAL-03"},
		{"invoice and payment", func(j *acc.Journal) { j.Payment = &org.DocumentRef{Identify: uuid.Identify{UUID: uuid.V7()}} }, "GOBL-ACC-JOURNAL-04"},
		{"document without UUID", func(j *acc.Journal) { j.Invoice.UUID = uuid.Empty }, "GOBL-ACC-JOURNAL-05"},
		{"no lines", func(j *acc.Journal) { j.Lines = nil }, "GOBL-ACC-JOURNAL-06"},
		{"one line", func(j *acc.Journal) { j.Lines = []*acc.JournalLine{j.Lines[0], nil} }, "GOBL-ACC-JOURNAL-06"},
		{"repeated index", func(j *acc.Journal) { j.Lines[1].Index = 1 }, "GOBL-ACC-JOURNAL-07"},
		{"unbalanced", func(j *acc.Journal) { j.Lines[2].Credit = amount("1200.00") }, "GOBL-ACC-JOURNAL-08"},
		{"line without index", func(j *acc.Journal) { j.Lines[0].Index = 0 }, "GOBL-ACC-JOURNALLINE-01"},
		{"line without account", func(j *acc.Journal) { j.Lines[0].Account = "" }, "GOBL-ACC-JOURNALLINE-02"},
		{"line with debit and credit", func(j *acc.Journal) { j.Lines[0].Credit = amount("0.00") }, "GOBL-ACC-JOURNALLINE-03"},
		{"line without amount", func(j *acc.Journal) { j.Lines[0].Debit = nil }, "GOBL-ACC-JOURNALLINE-03"},
		{"negative debit", func(j *acc.Journal) {
			j.Lines[0].Debit = amount("-1000.00")
			j.Lines[2].Credit = amount("-790.00")
		}, "GOBL-ACC-JOURNALLINE-04"},
		{"zero credit", func(j *acc.Journal) {
			j.Lines[1].Debit, j.Lines[1].Credit = nil, amount("0")
			j.Lines[2].Credit = amount("1000.00")
		}, "GOBL-ACC-JOURNALLINE-05"},
		{"foreign without currency", func(j *acc.Journal) {
			j.Lines[0].Foreign = &currency.Amount{Value: num.MakeAmount(117000, 2)}
		}, "GOBL-ACC-JOURNALLINE-06"},
	}
	for _, ts := range tests {
		t.Run(ts.name, func(t *testing.T) {
			j := testJournal()
			ts.edit(j)
			err := rules.Validate(j)
			require.Error(t, err)
			assert.ErrorContains(t, err, ts.fault)
		})
	}
}

func TestJournalTotals(t *testing.T) {
	t.Run("mixed precision", func(t *testing.T) {
		j := &acc.Journal{Lines: []*acc.JournalLine{
			{Index: 1, Account: "A", Debit: amount("10")},
			{Index: 2, Account: "B", Debit: amount("0.125")},
			nil,
			{Index: 3, Account: "C", Credit: amount("10.125")},
		}}
		debit, credit := j.Totals()
		assert.Equal(t, "10.125", debit.String())
		assert.Equal(t, "10.125", credit.String())
		assert.True(t, j.Balanced())
	})
	t.Run("unbalanced by a fraction", func(t *testing.T) {
		j := &acc.Journal{Lines: []*acc.JournalLine{
			{Index: 1, Account: "A", Debit: amount("10.00")},
			{Index: 2, Account: "C", Credit: amount("10.001")},
		}}
		assert.False(t, j.Balanced())
	})
	t.Run("nil", func(t *testing.T) {
		var j *acc.Journal
		debit, credit := j.Totals()
		assert.True(t, debit.IsZero())
		assert.True(t, credit.IsZero())
		assert.True(t, j.Balanced())
	})
}
