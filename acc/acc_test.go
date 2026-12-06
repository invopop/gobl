package acc_test

import (
	"strings"
	"testing"

	"github.com/invopop/gobl/acc"
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/cbc"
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
		acc.ShortSchemaChart:  acc.Chart{},
		acc.ShortSchemaCoding: acc.Coding{},
		acc.ShortSchemaLedger: acc.Ledger{},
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
	return &acc.Ref{Code: "PROVIDE-ONE"}
}

const docUUID = "0190fd2e-c8bb-7000-8f28-6aa3a5cf0e5c"

func TestCoding(t *testing.T) {
	t.Run("invoice", func(t *testing.T) {
		c := &acc.Coding{
			Ledger:  ledger(),
			Invoice: &org.DocumentRef{Identify: uuid.Identify{UUID: docUUID}, Series: "F1", Code: "1012"},
			Lines: []*acc.Line{
				{Index: 1, Account: "629", Taxes: []cbc.Code{"P-VAT21"}},
				{Index: 2, CostCenter: "MKT"},
			},
			Charges:   []*acc.Line{{Index: 1, Account: "624"}},
			Discounts: []*acc.Line{{Index: 1, Account: "706"}},
		}
		require.NoError(t, c.Calculate())
		assert.NoError(t, rules.Validate(c))
		assert.Equal(t, "MKT", c.LineFor(2).CostCenter.String())
		assert.Nil(t, c.LineFor(3))
		assert.Equal(t, "624", c.ChargeFor(1).Account.String())
		assert.Equal(t, "706", c.DiscountFor(1).Account.String())
		assert.Nil(t, c.DiscountFor(2))
	})
	t.Run("payment", func(t *testing.T) {
		c := &acc.Coding{
			Ledger:  ledger(),
			Payment: &org.DocumentRef{Identify: uuid.Identify{UUID: docUUID}, Code: "P-0007"},
			Lines:   []*acc.Line{{Index: 1, Account: "572"}},
		}
		assert.NoError(t, rules.Validate(c))
		c.Charges = []*acc.Line{{Index: 1, Account: "626"}}
		c.Discounts = []*acc.Line{{Index: 1, Account: "626"}}
		err := rules.Validate(c)
		assert.ErrorContains(t, err, "GOBL-ACC-CODING-07")
		assert.ErrorContains(t, err, "GOBL-ACC-CODING-08")
	})
	t.Run("requires ledger, document and lines", func(t *testing.T) {
		err := rules.Validate(&acc.Coding{})
		for _, code := range []string{"01", "02", "03"} {
			assert.ErrorContains(t, err, "GOBL-ACC-CODING-"+code)
		}
	})
	t.Run("ledger reference", func(t *testing.T) {
		err := rules.Validate(&acc.Coding{
			Ledger:  &acc.Ref{},
			Invoice: &org.DocumentRef{Identify: uuid.Identify{UUID: docUUID}, Code: "1012"},
			Lines:   []*acc.Line{{Index: 1, Account: "602"}},
		})
		assert.ErrorContains(t, err, "GOBL-ACC-REF-01")
	})
	t.Run("document UUID", func(t *testing.T) {
		err := rules.Validate(&acc.Coding{
			Ledger:  ledger(),
			Invoice: &org.DocumentRef{Series: "F1", Code: "1012"},
			Lines:   []*acc.Line{{Index: 1, Account: "602"}},
		})
		assert.ErrorContains(t, err, "GOBL-ACC-CODING-09")
	})
	t.Run("only one document", func(t *testing.T) {
		err := rules.Validate(&acc.Coding{
			Ledger:  ledger(),
			Invoice: &org.DocumentRef{Identify: uuid.Identify{UUID: docUUID}, Code: "1012"},
			Order:   &org.DocumentRef{Identify: uuid.Identify{UUID: docUUID}, Code: "PO-3"},
			Lines:   []*acc.Line{{Index: 1, Account: "602"}},
		})
		assert.ErrorContains(t, err, "GOBL-ACC-CODING-02")
	})
	t.Run("lines", func(t *testing.T) {
		dup := []*acc.Line{{Index: 1, Account: "629"}, {Index: 1, Account: "629"}}
		err := rules.Validate(&acc.Coding{
			Ledger:    ledger(),
			Delivery:  &org.DocumentRef{Identify: uuid.Identify{UUID: docUUID}, Code: "D-12"},
			Lines:     []*acc.Line{{Index: 0, Account: "629"}, {Index: 2}, {Index: 2, Account: "629"}},
			Charges:   dup,
			Discounts: dup,
		})
		for _, code := range []string{"04", "05", "06"} {
			assert.ErrorContains(t, err, "GOBL-ACC-CODING-"+code)
		}
		assert.ErrorContains(t, err, "GOBL-ACC-LINE-01")
		assert.ErrorContains(t, err, "GOBL-ACC-LINE-02")
	})
}

func TestLedger(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		l := &acc.Ledger{
			Code:     "PROVIDE-ONE",
			Party:    owner(),
			Currency: "EUR",
			Chart:    &acc.Ref{UUID: "019ae0c4-6a52-7000-9a0e-2d0f6b4a1c01", Code: "PGC-2008"},
			TaxChart: &acc.Ref{UUID: "019ae0c4-6a52-7000-9a0e-2d0f6b4a1c06", Code: "ES-VAT"},
			FiscalYears: []*cal.Period{
				{Start: cal.NewDate(2025, 1, 1), End: cal.NewDate(2025, 12, 31)},
				{Start: cal.NewDate(2026, 1, 1), End: cal.NewDate(2026, 12, 31)},
			},
		}
		require.NoError(t, l.Calculate())
		assert.NoError(t, rules.Validate(l))
		assert.Equal(t, l.FiscalYears[1], l.FiscalYearOn(cal.MakeDate(2026, 6, 30)))
		assert.Equal(t, l.FiscalYears[0], l.FiscalYearOn(cal.MakeDate(2025, 12, 31)))
		assert.Nil(t, l.FiscalYearOn(cal.MakeDate(2027, 1, 1)))
	})
	t.Run("required", func(t *testing.T) {
		err := rules.Validate(&acc.Ledger{})
		for _, code := range []string{"01", "02", "05"} {
			assert.ErrorContains(t, err, "GOBL-ACC-LEDGER-"+code)
		}
	})
	t.Run("chart reference", func(t *testing.T) {
		l := &acc.Ledger{Code: "PROVIDE-ONE", Party: owner(), Currency: "EUR", Chart: &acc.Ref{Code: "PGC-2008"}}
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
	t.Run("fiscal years", func(t *testing.T) {
		err := rules.Validate(&acc.Ledger{
			Party:    owner(),
			Currency: "EUR",
			FiscalYears: []*cal.Period{
				{Start: cal.NewDate(2026, 1, 1), End: cal.NewDate(2026, 12, 31)},
				{Start: cal.NewDate(2026, 6, 1), End: cal.NewDate(2027, 5, 31)},
				{Start: cal.NewDate(2028, 1, 1)},
			},
		})
		assert.ErrorContains(t, err, "GOBL-ACC-LEDGER-07")
		assert.ErrorContains(t, err, "GOBL-ACC-LEDGER-08")
	})
}
