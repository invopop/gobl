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

func testDimension() *acc.Dimension {
	return &acc.Dimension{
		Code: "DEPARTMENTS",
		Name: "Departments",
		Values: []*acc.DimensionValue{
			{Code: "200", Name: "Sales"},
			{Code: "240", Name: "Enterprise", Parent: "200"},
			{Code: "249", Name: "Renewals", Parent: "240", Inactive: true},
		},
	}
}

func TestDimension(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		d := testDimension()
		require.NoError(t, d.Calculate())
		assert.NoError(t, rules.Validate(d))
		assert.Equal(t, "Enterprise", d.ValueFor("240").Name)
		assert.Nil(t, d.ValueFor("999"))
	})
	t.Run("required", func(t *testing.T) {
		err := rules.Validate(&acc.Dimension{})
		for _, code := range []string{"01", "02", "03"} {
			assert.ErrorContains(t, err, "GOBL-ACC-DIMENSION-"+code)
		}
		err = rules.Validate(&acc.Dimension{Values: []*acc.DimensionValue{{}}})
		for _, code := range []string{"01", "02"} {
			assert.ErrorContains(t, err, "GOBL-ACC-DIMENSIONVALUE-"+code)
		}
	})
	t.Run("unique codes", func(t *testing.T) {
		d := testDimension()
		d.Values = append(d.Values, nil, &acc.DimensionValue{Code: "200", Name: "Again"})
		assert.ErrorContains(t, rules.Validate(d), "GOBL-ACC-DIMENSION-04")
	})
	t.Run("parents", func(t *testing.T) {
		d := testDimension()
		d.Values[1].Parent = "100"
		assert.ErrorContains(t, rules.Validate(d), "GOBL-ACC-DIMENSION-05")
		d.Values[1].Parent = "240"
		assert.ErrorContains(t, rules.Validate(d), "GOBL-ACC-DIMENSION-05", "its own parent")
	})
}

func TestLedgerDimensions(t *testing.T) {
	l := &acc.Ledger{
		Code:     "PROVIDE-ONE-2026",
		Party:    owner(),
		Currency: "EUR",
		Dimensions: []*acc.LedgerDimension{
			{Key: acc.DimensionKeyCostCenter, Name: "Department", Values: &acc.Ref{Code: "DEPARTMENTS"}},
			{Key: "sales-type"},
		},
	}
	assert.NoError(t, rules.Validate(l), "any key may be used, with values or without")
	assert.Equal(t, "Department", l.DimensionFor(acc.DimensionKeyCostCenter).Name)
	assert.Nil(t, l.DimensionFor(acc.DimensionKeyProject))

	l.Dimensions = append(l.Dimensions, nil, &acc.LedgerDimension{Key: "sales-type"})
	assert.ErrorContains(t, rules.Validate(l), "GOBL-ACC-LEDGER-06")
	l.Dimensions = []*acc.LedgerDimension{{Name: "Department"}}
	assert.ErrorContains(t, rules.Validate(l), "GOBL-ACC-LEDGERDIMENSION-01")
	l.Dimensions = []*acc.LedgerDimension{{Key: "class", Values: &acc.Ref{}}}
	assert.ErrorContains(t, rules.Validate(l), "GOBL-ACC-REF-01")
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
