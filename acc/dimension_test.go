package acc_test

import (
	"testing"

	"github.com/invopop/gobl/acc"
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testLedger(dims ...*acc.Dimension) *acc.Ledger {
	return &acc.Ledger{Code: "PROVIDE-ONE-2026", Party: owner(), Currency: "EUR", Dimensions: dims}
}

func testDimension() *acc.Dimension {
	return &acc.Dimension{
		Key:  acc.DimensionKeyCostCenter,
		Name: "Department",
		Values: []*acc.DimensionValue{
			{Code: "200", Name: "Sales"},
			{Code: "240", Name: "Enterprise", Parent: "200"},
			{Code: "249", Name: "Renewals", Parent: "240", Inactive: true},
		},
	}
}

func TestLedgerDimensions(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		l := testLedger(testDimension(), &acc.Dimension{Key: "sales-type"})
		require.NoError(t, l.Calculate())
		assert.NoError(t, rules.Validate(l), "any key may be used, with values or without")
		d := l.DimensionFor(acc.DimensionKeyCostCenter)
		assert.Equal(t, "Department", d.Name)
		assert.Equal(t, "Enterprise", d.ValueFor("240").Name)
		assert.Nil(t, d.ValueFor("999"))
		assert.Nil(t, l.DimensionFor(acc.DimensionKeyProject))
	})
	t.Run("required", func(t *testing.T) {
		err := rules.Validate(testLedger(&acc.Dimension{Values: []*acc.DimensionValue{{}}}))
		for _, code := range []string{"DIMENSION-01", "DIMENSIONVALUE-01", "DIMENSIONVALUE-02"} {
			assert.ErrorContains(t, err, "GOBL-ACC-"+code)
		}
	})
	t.Run("unique keys", func(t *testing.T) {
		l := testLedger(testDimension(), nil, testDimension())
		assert.ErrorContains(t, rules.Validate(l), "GOBL-ACC-LEDGER-06")
	})
	t.Run("unique codes", func(t *testing.T) {
		d := testDimension()
		d.Values = append(d.Values, nil, &acc.DimensionValue{Code: "200", Name: "Again"})
		assert.ErrorContains(t, rules.Validate(testLedger(d)), "GOBL-ACC-DIMENSION-02")
	})
	t.Run("parents", func(t *testing.T) {
		d := testDimension()
		d.Values[1].Parent = "100"
		assert.ErrorContains(t, rules.Validate(testLedger(d)), "GOBL-ACC-DIMENSION-03")
		d.Values[1].Parent = "240"
		assert.ErrorContains(t, rules.Validate(testLedger(d)), "GOBL-ACC-DIMENSION-03", "its own parent")
	})
}

func TestLineDimensions(t *testing.T) {
	coding := func(l *acc.Line) *acc.Coding {
		l.Index, l.Ref, l.Amount = 1, "L1", amt("100")
		return &acc.Coding{
			Ledger:   ledger(),
			Invoice:  &org.DocumentRef{Identify: uuid.Identify{UUID: docUUID}, Code: "1012"},
			Currency: "EUR",
			Lines:    []*acc.Line{l},
		}
	}
	t.Run("several dimensions", func(t *testing.T) {
		c := coding(&acc.Line{
			Dimensions: cbc.CodeMap{"cost-center": "249", "class": "MI-101", "location": "311"},
			Period:     &cal.Period{Start: cal.NewDate(2026, 1, 1), End: cal.NewDate(2027, 12, 31)},
			Meta:       cbc.Meta{"netsuite-line": "4"},
		})
		require.NoError(t, c.Calculate())
		assert.NoError(t, rules.Validate(c))
	})
	t.Run("without a code", func(t *testing.T) {
		c := coding(&acc.Line{Dimensions: cbc.CodeMap{"class": ""}})
		assert.ErrorContains(t, rules.Validate(c), "GOBL-ACC-LINE-02")
	})
	t.Run("invalid key", func(t *testing.T) {
		c := coding(&acc.Line{Dimensions: cbc.CodeMap{"Cost Center": "249"}})
		assert.Error(t, rules.Validate(c))
	})
	t.Run("invalid period", func(t *testing.T) {
		c := coding(&acc.Line{Period: &cal.Period{Start: cal.NewDate(2026, 12, 31), End: cal.NewDate(2026, 1, 1)}})
		assert.ErrorContains(t, rules.Validate(c), "GOBL-CAL-PERIOD-10")
	})
	t.Run("journal line", func(t *testing.T) {
		l := &acc.JournalLine{Index: 1, Account: "629", Debit: amount("10"), Dimensions: cbc.CodeMap{"class": "MI-101"}}
		assert.NoError(t, rules.Validate(l))
		l.Dimensions["class"] = ""
		assert.ErrorContains(t, rules.Validate(l), "GOBL-ACC-JOURNALLINE-07")
	})
}
