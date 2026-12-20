package acc_test

import (
	"strings"
	"testing"

	"github.com/invopop/gobl/acc"
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/org"
	_ "github.com/invopop/gobl/regimes"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/schema"
	"github.com/invopop/gobl/tax"
	"github.com/invopop/gobl/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestShortSchemas(t *testing.T) {
	tests := map[string]any{
		acc.ShortSchemaChart:    acc.Chart{},
		acc.ShortSchemaCoding:   acc.Coding{},
		acc.ShortSchemaJournal:  acc.Journal{},
		acc.ShortSchemaLedger:   acc.Ledger{},
		acc.ShortSchemaTaxTable: acc.TaxTable{},
	}
	for short, obj := range tests {
		id := schema.Lookup(obj)
		assert.True(t, strings.HasSuffix(id.String(), "/"+short), "schema ID %s", id)
	}
}

func testChart() *acc.Chart {
	return &acc.Chart{
		Regime: tax.WithRegime("ES"),
		Code:   "PGC-2008",
		Name:   "Plan General de Contabilidad",
		Accounts: []*acc.Account{
			{Code: "43", Name: "Clientes", Type: acc.AccountTypeAsset},
			{Code: "430", Name: "Clientes", Type: acc.AccountTypeAsset, Role: acc.AccountRoleReceivables, Parent: "43"},
			{Code: "472", Name: "H.P. IVA soportado", Type: acc.AccountTypeAsset, Role: acc.AccountRoleInputTax},
			{Code: "472001", Name: "IVA soportado, bienes de inversión", Type: acc.AccountTypeAsset,
				Role: acc.AccountRoleInputTax, Taxes: []cbc.Code{"P-VAT21-CAP"}},
			{Code: "62", Name: "Servicios exteriores", Type: acc.AccountTypeExpense},
			{Code: "629", Name: "Otros servicios", Type: acc.AccountTypeExpense, Parent: "62"},
			{Code: "6290", Name: "Old services", Type: acc.AccountTypeExpense, Inactive: true},
			{Code: "700", Name: "Ventas de mercaderías", Type: acc.AccountTypeIncome},
		},
	}
}

func TestChart(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		c := testChart()
		require.NoError(t, c.Calculate())
		assert.NoError(t, rules.Validate(c))
	})
	t.Run("assignable", func(t *testing.T) {
		c := testChart()
		assert.True(t, c.Assignable("629", acc.PurchaseAccountTypes...))
		assert.False(t, c.Assignable("629", acc.SaleAccountTypes...), "an expense")
		assert.True(t, c.Assignable("700"))
		assert.False(t, c.Assignable("62"), "groups others")
		assert.False(t, c.Assignable("430"), "has a role")
		assert.False(t, c.Assignable("6290"), "inactive")
		assert.False(t, c.Assignable("999"), "missing")
	})
	t.Run("required", func(t *testing.T) {
		err := rules.Validate(&acc.Chart{Accounts: []*acc.Account{{}}})
		for _, code := range []string{"CHART-01", "CHART-02", "ACCOUNT-01", "ACCOUNT-02", "ACCOUNT-03"} {
			assert.ErrorContains(t, err, "GOBL-ACC-"+code)
		}
	})
	t.Run("unique codes", func(t *testing.T) {
		c := testChart()
		c.Accounts = append(c.Accounts, &acc.Account{Code: "700", Name: "Again", Type: acc.AccountTypeIncome})
		assert.ErrorContains(t, rules.Validate(c), "GOBL-ACC-CHART-04")
	})
	t.Run("parents", func(t *testing.T) {
		c := testChart()
		c.Accounts[5].Parent = "61"
		assert.ErrorContains(t, rules.Validate(c), "GOBL-ACC-CHART-05")
		c.Accounts[5].Parent = "629"
		assert.ErrorContains(t, rules.Validate(c), "GOBL-ACC-CHART-05", "its own parent")
	})
	t.Run("types and roles", func(t *testing.T) {
		c := testChart()
		c.Accounts[0].Type = "other"
		c.Accounts[1].Role = "other"
		c.Accounts[2].Type = acc.AccountTypeLiability
		err := rules.Validate(c)
		assert.ErrorContains(t, err, "GOBL-ACC-ACCOUNT-04")
		assert.ErrorContains(t, err, "GOBL-ACC-ACCOUNT-05")
		assert.ErrorContains(t, err, "GOBL-ACC-ACCOUNT-06")
	})
	t.Run("taxes need a tax role", func(t *testing.T) {
		c := testChart()
		c.Accounts[7].Taxes = []cbc.Code{"S-VAT21"}
		assert.ErrorContains(t, rules.Validate(c), "GOBL-ACC-ACCOUNT-07")
	})
}

func owner() *org.Party {
	return &org.Party{Name: "Provide One S.L.", TaxID: &tax.Identity{Country: "ES", Code: "B98602642"}}
}

func ledger() *acc.Ref {
	return &acc.Ref{Code: "PROVIDE-ONE-2026"}
}

const docUUID = "0190fd2e-c8bb-7000-8f28-6aa3a5cf0e5c"

// amt is an amount for a coding line.
func amt(s string) num.Amount {
	return *amount(s)
}

func TestCoding(t *testing.T) {
	t.Run("invoice", func(t *testing.T) {
		c := &acc.Coding{
			Ledger:   ledger(),
			Invoice:  &org.DocumentRef{Identify: uuid.Identify{UUID: docUUID}, Series: "F1", Code: "1012"},
			Currency: "EUR",
			Lines: []*acc.Line{
				{Ref: 1, Amount: amt("800"), Account: "629", Taxes: []cbc.Code{"P-VAT21"}},
				{Ref: 2, Amount: amt("300"), CostCenter: "MKT"},
				{Ref: 2, Amount: amt("200"), CostCenter: "OPS", Project: "LAUNCH"},
			},
			Charges:   []*acc.Line{{Ref: 1, Amount: amt("25"), Account: "624"}},
			Discounts: []*acc.Line{{Ref: 1, Amount: amt("10.5"), Account: "706"}},
		}
		require.NoError(t, c.Calculate())
		assert.NoError(t, rules.Validate(c))
		assert.Equal(t, []int{1, 2, 3}, []int{c.Lines[0].Index, c.Lines[1].Index, c.Lines[2].Index})
		assert.Equal(t, 1, c.Charges[0].Index)
		assert.Equal(t, "1300.00", c.Totals.Sum.String())
		assert.Equal(t, "25.00", c.Totals.Charge.String())
		assert.Equal(t, "10.50", c.Totals.Discount.String())
		assert.Equal(t, "1314.50", c.Totals.Total.String())
		require.Len(t, c.LinesFor(2), 2)
		assert.Equal(t, "LAUNCH", c.LinesFor(2)[1].Project.String())
		assert.Empty(t, c.LinesFor(3))
		assert.Equal(t, "624", c.ChargesFor(1)[0].Account.String())
		assert.Equal(t, "706", c.DiscountsFor(1)[0].Account.String())
		assert.Empty(t, c.DiscountsFor(2))
		assert.False(t, c.Whole())
	})
	t.Run("precise amounts", func(t *testing.T) {
		c := &acc.Coding{
			Ledger:   ledger(),
			Invoice:  &org.DocumentRef{Identify: uuid.Identify{UUID: docUUID}, Code: "1012"},
			Currency: "EUR",
			Lines: []*acc.Line{
				{Ref: 1, Amount: amt("8.2645"), Account: "629"},
				{Ref: 2, Amount: amt("1"), Account: "629"},
			},
		}
		require.NoError(t, c.Calculate())
		assert.Equal(t, "8.2645", c.Lines[0].Amount.String(), "amounts keep their decimal places")
		assert.Equal(t, "9.26", c.Totals.Total.String(), "totals are rounded to the currency")
		assert.Nil(t, c.Totals.Charge)
		assert.Nil(t, c.Totals.Discount)
	})
	t.Run("whole document", func(t *testing.T) {
		c := &acc.Coding{
			Ledger:   ledger(),
			Invoice:  &org.DocumentRef{Identify: uuid.Identify{UUID: docUUID}, Code: "1012"},
			Currency: "EUR",
			Lines: []*acc.Line{
				{Amount: amt("1000"), Account: "629", Taxes: []cbc.Code{"P-VAT21"}},
				{Amount: amt("325"), Account: "624", Taxes: []cbc.Code{"P-VAT21"}},
			},
		}
		require.NoError(t, c.Calculate())
		assert.NoError(t, rules.Validate(c))
		assert.True(t, c.Whole())
		assert.Equal(t, "1325.00", c.Totals.Total.String())

		c.Charges = []*acc.Line{{Ref: 1, Amount: amt("25"), Account: "624"}}
		assert.ErrorContains(t, rules.Validate(c), "GOBL-ACC-CODING-05")
		c.Charges = nil
		c.Lines = append(c.Lines, &acc.Line{Ref: 1, Amount: amt("1"), Account: "629"})
		assert.ErrorContains(t, rules.Validate(c), "GOBL-ACC-CODING-04")
	})
	t.Run("payment", func(t *testing.T) {
		c := &acc.Coding{
			Ledger:   ledger(),
			Payment:  &org.DocumentRef{Identify: uuid.Identify{UUID: docUUID}, Code: "P-0007"},
			Currency: "EUR",
			Lines:    []*acc.Line{{Index: 1, Ref: 1, Amount: amt("100"), Account: "572"}},
		}
		assert.NoError(t, rules.Validate(c))
		c.Charges = []*acc.Line{{Index: 1, Ref: 1, Account: "626"}}
		c.Discounts = []*acc.Line{{Index: 1, Ref: 1, Account: "626"}}
		err := rules.Validate(c)
		assert.ErrorContains(t, err, "GOBL-ACC-CODING-07")
		assert.ErrorContains(t, err, "GOBL-ACC-CODING-08")
	})
	t.Run("requires ledger, document, currency and lines", func(t *testing.T) {
		err := rules.Validate(&acc.Coding{})
		for _, code := range []string{"01", "02", "03", "10"} {
			assert.ErrorContains(t, err, "GOBL-ACC-CODING-"+code)
		}
	})
	t.Run("ledger reference", func(t *testing.T) {
		err := rules.Validate(&acc.Coding{
			Ledger:   &acc.Ref{},
			Invoice:  &org.DocumentRef{Identify: uuid.Identify{UUID: docUUID}, Code: "1012"},
			Currency: "EUR",
			Lines:    []*acc.Line{{Index: 1, Ref: 1, Account: "602"}},
		})
		assert.ErrorContains(t, err, "GOBL-ACC-REF-01")
	})
	t.Run("document UUID", func(t *testing.T) {
		err := rules.Validate(&acc.Coding{
			Ledger:   ledger(),
			Invoice:  &org.DocumentRef{Series: "F1", Code: "1012"},
			Currency: "EUR",
			Lines:    []*acc.Line{{Index: 1, Ref: 1, Account: "602"}},
		})
		assert.ErrorContains(t, err, "GOBL-ACC-CODING-09")
	})
	t.Run("only one document", func(t *testing.T) {
		err := rules.Validate(&acc.Coding{
			Ledger:   ledger(),
			Invoice:  &org.DocumentRef{Identify: uuid.Identify{UUID: docUUID}, Code: "1012"},
			Order:    &org.DocumentRef{Identify: uuid.Identify{UUID: docUUID}, Code: "PO-3"},
			Currency: "EUR",
			Lines:    []*acc.Line{{Index: 1, Ref: 1, Account: "602"}},
		})
		assert.ErrorContains(t, err, "GOBL-ACC-CODING-02")
	})
	t.Run("lines", func(t *testing.T) {
		noRef := []*acc.Line{{Index: 1, Account: "629"}}
		err := rules.Validate(&acc.Coding{
			Ledger:    ledger(),
			Delivery:  &org.DocumentRef{Identify: uuid.Identify{UUID: docUUID}, Code: "D-12"},
			Currency:  "EUR",
			Lines:     []*acc.Line{{Index: 0, Ref: 1, Account: "629"}, {Index: 2, Ref: 2}, {Index: 3, Ref: -1, Account: "629"}},
			Charges:   noRef,
			Discounts: noRef,
		})
		for _, code := range []string{"06", "11"} {
			assert.ErrorContains(t, err, "GOBL-ACC-CODING-"+code)
		}
		for _, code := range []string{"01", "03"} {
			assert.ErrorContains(t, err, "GOBL-ACC-LINE-"+code)
		}
	})
	t.Run("same ref twice", func(t *testing.T) {
		c := &acc.Coding{
			Ledger:   ledger(),
			Invoice:  &org.DocumentRef{Identify: uuid.Identify{UUID: docUUID}, Code: "1012"},
			Currency: "EUR",
			Lines:    []*acc.Line{{Ref: 1, Amount: amt("1"), Account: "629"}, {Ref: 1, Amount: amt("2"), Account: "629"}},
		}
		require.NoError(t, c.Calculate())
		assert.NoError(t, rules.Validate(c), "a split line")
	})
}

func TestLedger(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		l := &acc.Ledger{
			Code:     "PROVIDE-ONE-2026",
			Party:    owner(),
			Currency: "EUR",
			Chart:    &acc.Ref{UUID: "019ae0c4-6a52-7000-9a0e-2d0f6b4a1c01", Code: "PGC-2008"},
			Taxes:    &acc.Ref{UUID: "019ae0c4-6a52-7000-9a0e-2d0f6b4a1c06", Code: "ES-VAT"},
			Period:   &cal.Period{Start: cal.NewDate(2026, 1, 1), End: cal.NewDate(2026, 12, 31)},
		}
		require.NoError(t, l.Calculate())
		assert.NoError(t, rules.Validate(l))
		assert.True(t, l.Covers(cal.MakeDate(2026, 6, 30)))
		assert.True(t, l.Covers(cal.MakeDate(2026, 12, 31)))
		assert.False(t, l.Covers(cal.MakeDate(2025, 12, 31)))
		assert.False(t, l.Covers(cal.MakeDate(2027, 1, 1)))
		l.Period = &cal.Period{Start: cal.NewDate(2026, 1, 1)}
		assert.True(t, l.Covers(cal.MakeDate(2030, 1, 1)))
		l.Period = nil
		assert.True(t, l.Covers(cal.MakeDate(2025, 12, 31)))
	})
	t.Run("required", func(t *testing.T) {
		err := rules.Validate(&acc.Ledger{})
		for _, code := range []string{"01", "02", "05"} {
			assert.ErrorContains(t, err, "GOBL-ACC-LEDGER-"+code)
		}
	})
	t.Run("chart reference", func(t *testing.T) {
		l := &acc.Ledger{Code: "PROVIDE-ONE-2026", Party: owner(), Currency: "EUR", Chart: &acc.Ref{Code: "PGC-2008"}}
		assert.NoError(t, rules.Validate(l))
		l.Chart = &acc.Ref{UUID: "019ae0c4-6a52-7000-9a0e-2d0f6b4a1c01"}
		assert.NoError(t, rules.Validate(l))
		l.Chart = &acc.Ref{}
		assert.ErrorContains(t, rules.Validate(l), "GOBL-ACC-REF-01")
	})
	t.Run("party tax ID", func(t *testing.T) {
		err := rules.Validate(&acc.Ledger{Code: "X", Currency: "EUR", Party: &org.Party{Name: "No Tax ID"}})
		assert.ErrorContains(t, err, "GOBL-ACC-LEDGER-03")
	})
	t.Run("period", func(t *testing.T) {
		err := rules.Validate(&acc.Ledger{
			Code:     "PROVIDE-ONE-2026",
			Party:    owner(),
			Currency: "EUR",
			Period:   &cal.Period{Start: cal.NewDate(2026, 12, 31), End: cal.NewDate(2026, 1, 1)},
		})
		assert.ErrorContains(t, err, "GOBL-CAL-PERIOD-10")
	})
}

func TestNilReceivers(t *testing.T) {
	var chart *acc.Chart
	assert.Nil(t, chart.AccountFor("629"))
	var coding *acc.Coding
	assert.Nil(t, coding.LinesFor(1))
	assert.Nil(t, coding.ChargesFor(1))
	assert.Nil(t, coding.DiscountsFor(1))
	assert.False(t, coding.Whole())
	var table *acc.TaxTable
	assert.Nil(t, table.RowFor("S-VAT21"))
	var ledger *acc.Ledger
	assert.True(t, ledger.Covers(cal.MakeDate(2026, 1, 1)))
}

func TestCodingDocuments(t *testing.T) {
	ref := func(code cbc.Code) *org.DocumentRef {
		return &org.DocumentRef{Identify: uuid.Identify{UUID: docUUID}, Code: code}
	}
	lines := []*acc.Line{{Index: 1, Ref: 1, Account: "700", Taxes: []cbc.Code{"S-VAT21"}}}
	t.Run("order", func(t *testing.T) {
		c := &acc.Coding{Ledger: ledger(), Currency: "EUR", Order: ref("PO-3"), Lines: lines}
		assert.NoError(t, rules.Validate(c))
	})
	t.Run("delivery with charges and discounts", func(t *testing.T) {
		c := &acc.Coding{
			Ledger:    ledger(),
			Delivery:  ref("D-12"),
			Currency:  "EUR",
			Charges:   []*acc.Line{{Index: 1, Ref: 1, Account: "759"}},
			Discounts: []*acc.Line{{Index: 1, Ref: 1, Account: "706"}},
		}
		assert.NoError(t, rules.Validate(c), "charges or discounts alone are enough")
		assert.Nil(t, c.LinesFor(1))
		assert.Nil(t, c.ChargesFor(2))
	})
	t.Run("payment without a UUID", func(t *testing.T) {
		err := rules.Validate(&acc.Coding{Ledger: ledger(), Currency: "EUR", Payment: &org.DocumentRef{Code: "P-1"}, Lines: lines})
		assert.ErrorContains(t, err, "GOBL-ACC-CODING-09")
	})
	t.Run("no document", func(t *testing.T) {
		err := rules.Validate(&acc.Coding{Ledger: ledger(), Currency: "EUR", Lines: lines})
		assert.ErrorContains(t, err, "GOBL-ACC-CODING-02")
		assert.NotContains(t, err.Error(), "GOBL-ACC-CODING-09")
	})
	t.Run("all documents", func(t *testing.T) {
		err := rules.Validate(&acc.Coding{
			Ledger:   ledger(),
			Currency: "EUR",
			Invoice:  ref("1012"),
			Payment:  ref("P-1"),
			Order:    ref("PO-3"),
			Delivery: ref("D-12"),
			Lines:    lines,
		})
		assert.ErrorContains(t, err, "GOBL-ACC-CODING-02")
	})
	t.Run("nil lines are skipped", func(t *testing.T) {
		c := &acc.Coding{Ledger: ledger(), Currency: "EUR", Invoice: ref("1012"), Lines: []*acc.Line{nil, {Index: 1, Ref: 1, Account: "700"}}}
		assert.NoError(t, rules.Validate(c))
		assert.Equal(t, "700", c.LinesFor(1)[0].Account.String())
	})
	t.Run("line with an amount only", func(t *testing.T) {
		c := &acc.Coding{Ledger: ledger(), Currency: "EUR", Invoice: ref("1012"), Lines: []*acc.Line{{Index: 1, Ref: 1, Amount: amt("10")}}}
		assert.NoError(t, rules.Validate(c), "still to be assigned an account")
	})
	t.Run("line with taxes only", func(t *testing.T) {
		c := &acc.Coding{Ledger: ledger(), Currency: "EUR", Invoice: ref("1012"), Lines: []*acc.Line{{Index: 1, Ref: 1, Taxes: []cbc.Code{"P-VAT21"}}}}
		assert.NoError(t, rules.Validate(c))
	})
}

func TestRef(t *testing.T) {
	coding := func(r *acc.Ref) *acc.Coding {
		return &acc.Coding{
			Ledger:   r,
			Invoice:  &org.DocumentRef{Identify: uuid.Identify{UUID: docUUID}, Code: "1012"},
			Currency: "EUR",
			Lines:    []*acc.Line{{Index: 1, Ref: 1, Account: "700"}},
		}
	}
	t.Run("by code", func(t *testing.T) {
		assert.NoError(t, rules.Validate(coding(&acc.Ref{Code: "PROVIDE-ONE-2026"})))
	})
	t.Run("by UUID", func(t *testing.T) {
		assert.NoError(t, rules.Validate(coding(&acc.Ref{UUID: "019ae0c4-6a52-7000-9a0e-2d0f6b4a1c05"})))
	})
	t.Run("by both", func(t *testing.T) {
		r := &acc.Ref{UUID: "019ae0c4-6a52-7000-9a0e-2d0f6b4a1c05", Code: "PROVIDE-ONE-2026"}
		assert.NoError(t, rules.Validate(coding(r)))
	})
	t.Run("zero UUID", func(t *testing.T) {
		c := coding(&acc.Ref{UUID: "00000000-0000-0000-0000-000000000000"})
		require.NoError(t, c.Calculate())
		assert.Empty(t, c.Ledger.UUID, "a zero UUID is removed")
		assert.ErrorContains(t, rules.Validate(c), "GOBL-ACC-REF-01")
	})
	t.Run("empty", func(t *testing.T) {
		assert.ErrorContains(t, rules.Validate(coding(&acc.Ref{})), "GOBL-ACC-REF-01")
	})
}

func TestLedgerCovers(t *testing.T) {
	l := &acc.Ledger{Period: &cal.Period{End: cal.NewDate(2026, 6, 30)}}
	assert.True(t, l.Covers(cal.MakeDate(2020, 1, 1)), "no start means from always")
	assert.True(t, l.Covers(cal.MakeDate(2026, 6, 30)))
	assert.False(t, l.Covers(cal.MakeDate(2026, 7, 1)))
}

func TestChartNilAccounts(t *testing.T) {
	c := testChart()
	c.Accounts = append(c.Accounts, nil)
	assert.NoError(t, rules.Validate(c))
	assert.Nil(t, c.AccountFor("999"))
}

func TestChartPostable(t *testing.T) {
	c := testChart()
	assert.True(t, c.Postable("430"), "control accounts may be posted to")
	assert.False(t, c.Assignable("430"), "but not assigned")
	assert.True(t, c.Postable("629"))
	assert.False(t, c.Postable("43"), "groups")
	assert.False(t, c.Postable("6290"), "inactive")
	assert.False(t, c.Postable("999"), "unknown")
	var nilChart *acc.Chart
	assert.False(t, nilChart.Postable("629"))
}

func TestAccountRolesForClosing(t *testing.T) {
	t.Run("retained earnings on equity", func(t *testing.T) {
		c := testChart()
		c.Accounts = append(c.Accounts, &acc.Account{Code: "120", Name: "Remanente", Type: acc.AccountTypeEquity, Role: acc.AccountRoleRetainedEarnings})
		assert.NoError(t, rules.Validate(c))
		assert.True(t, c.Postable("120"))
		assert.False(t, c.Assignable("120"))
	})
	t.Run("retained earnings on income", func(t *testing.T) {
		c := testChart()
		c.Accounts = append(c.Accounts, &acc.Account{Code: "120", Name: "Remanente", Type: acc.AccountTypeIncome, Role: acc.AccountRoleRetainedEarnings})
		assert.ErrorContains(t, rules.Validate(c), "GOBL-ACC-ACCOUNT-06")
	})
	t.Run("suspense on an asset or a liability", func(t *testing.T) {
		for _, typ := range []cbc.Key{acc.AccountTypeAsset, acc.AccountTypeLiability} {
			c := testChart()
			c.Accounts = append(c.Accounts, &acc.Account{Code: "555", Name: "Partidas pendientes", Type: typ, Role: acc.AccountRoleSuspense})
			assert.NoError(t, rules.Validate(c), typ)
		}
	})
	t.Run("suspense on an expense", func(t *testing.T) {
		c := testChart()
		c.Accounts = append(c.Accounts, &acc.Account{Code: "555", Name: "Partidas pendientes", Type: acc.AccountTypeExpense, Role: acc.AccountRoleSuspense})
		assert.ErrorContains(t, rules.Validate(c), "GOBL-ACC-ACCOUNT-06")
	})
	t.Run("suspense may not take taxes", func(t *testing.T) {
		c := testChart()
		c.Accounts = append(c.Accounts, &acc.Account{Code: "555", Name: "Partidas pendientes", Type: acc.AccountTypeAsset, Role: acc.AccountRoleSuspense, Taxes: []cbc.Code{"P-VAT21"}})
		assert.ErrorContains(t, rules.Validate(c), "GOBL-ACC-ACCOUNT-07")
	})
}
