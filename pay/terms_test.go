package pay_test

import (
	"encoding/json"
	"testing"

	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/norm"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/pay"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/tax"
	"github.com/invopop/jsonschema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTermsValidation(t *testing.T) {
	tm := new(pay.Terms)
	tm.Key = cbc.Key("foo")
	err := rules.Validate(tm)
	assert.Error(t, err, "expected validation error")

	tm.Key = cbc.Key("due_date")
	err = rules.Validate(tm)
	assert.Error(t, err, "expected validation error")
	assert.Contains(t, err.Error(), "key must be valid")

	tm.Key = pay.TermKeyAdvanced
	err = rules.Validate(tm)
	assert.NoError(t, err)

	tm.Key = ""
	err = rules.Validate(tm)
	assert.NoError(t, err)

	t.Run("with due dates and missing amount", func(t *testing.T) {
		tm := new(pay.Terms)
		tm.Key = pay.TermKeyDueDate
		tm.DueDates = []*pay.DueDate{
			{
				Date: cal.NewDate(2021, 11, 10),
			},
		}
		err := rules.Validate(tm)
		assert.NoError(t, err)
	})

	t.Run("with due dates and zero amount", func(t *testing.T) {
		tm := new(pay.Terms)
		tm.Key = pay.TermKeyDueDate
		tm.DueDates = []*pay.DueDate{
			{
				Date:   cal.NewDate(2021, 11, 10),
				Amount: num.NewAmount(0, 2),
			},
		}
		err := rules.Validate(tm)
		assert.ErrorContains(t, err, "amount must not be zero")
	})
}

func TestTermsUNTDID4279(t *testing.T) {
	t.Run("existing", func(t *testing.T) {
		tm := new(pay.Terms)
		tm.Key = pay.TermKeyEndOfMonth
		assert.Equal(t, "2", tm.UNTDID4279().String())
	})
	t.Run("non-existing", func(t *testing.T) {
		tm := new(pay.Terms)
		tm.Key = cbc.Key("non-existing")
		assert.Equal(t, cbc.CodeEmpty, tm.UNTDID4279())
	})
}

func TestTermsNormalize(t *testing.T) {
	t.Run("basic", func(t *testing.T) {
		pt := &pay.Terms{
			Key: pay.TermKeyUndefined,
			Ext: tax.ExtensionsOf(cbc.CodeMap{
				"random": "",
			}),
		}
		norm.Normalize(pt)
		assert.True(t, pt.Ext.IsZero())
		assert.Equal(t, "undefined", pt.Key.String())
	})
	t.Run("nil", func(t *testing.T) {
		var pt *pay.Terms
		assert.NotPanics(t, func() {
			norm.Normalize(pt)
		})
	})
	t.Run("detail to notes", func(t *testing.T) {
		pt := &pay.Terms{
			Notes: "These are the terms details.",
		}
		norm.Normalize(pt)
		assert.Equal(t, "These are the terms details.", pt.Notes)
	})
	t.Run("keep notes", func(t *testing.T) {
		pt := &pay.Terms{
			Notes: "Existing notes.",
		}
		norm.Normalize(pt)
		assert.Equal(t, "Existing notes.", pt.Notes)
	})
}

func TestTermsUnmarshalJSON(t *testing.T) {
	t.Run("unmarshal detail to notes", func(t *testing.T) {
		jsonData := []byte(`{"key":"instant","detail":"These are the payment details"}`)
		var terms pay.Terms
		err := json.Unmarshal(jsonData, &terms)
		require.NoError(t, err)
		assert.Equal(t, "These are the payment details", terms.Notes)
		assert.Equal(t, pay.TermKeyInstant, terms.Key)
	})

	t.Run("unmarshal with notes takes precedence", func(t *testing.T) {
		jsonData := []byte(`{"key":"instant","detail":"Detail text","notes":"Notes text"}`)
		var terms pay.Terms
		err := json.Unmarshal(jsonData, &terms)
		require.NoError(t, err)
		assert.Equal(t, "Notes text. Detail text", terms.Notes)
		assert.Equal(t, pay.TermKeyInstant, terms.Key)
	})

	t.Run("unmarshal without detail or notes", func(t *testing.T) {
		jsonData := []byte(`{"key":"instant"}`)
		var terms pay.Terms
		err := json.Unmarshal(jsonData, &terms)
		require.NoError(t, err)
		assert.Empty(t, terms.Notes)
		assert.Equal(t, pay.TermKeyInstant, terms.Key)
	})

	t.Run("unmarshal with only notes", func(t *testing.T) {
		jsonData := []byte(`{"key":"instant","notes":"Just notes"}`)
		var terms pay.Terms
		err := json.Unmarshal(jsonData, &terms)
		require.NoError(t, err)
		assert.Equal(t, "Just notes", terms.Notes)
		assert.Equal(t, pay.TermKeyInstant, terms.Key)
	})
}

func TestTermsCalculateDues(t *testing.T) {
	sum := num.MakeAmount(10000, 2)
	var terms *pay.Terms
	zero := num.MakeAmount(0, 2)
	terms.CalculateDues(zero, sum) // Should not panic
	terms = new(pay.Terms)
	terms.DueDates = []*pay.DueDate{
		{
			Date:    cal.NewDate(2021, 11, 10),
			Percent: num.NewPercentage(40, 2),
		},
		{
			Date:    cal.NewDate(2021, 12, 10),
			Percent: num.NewPercentage(60, 2),
		},
	}
	terms.CalculateDues(zero, sum)

	assert.Equal(t, num.NewAmount(4000, 2), terms.DueDates[0].Amount)
	assert.Equal(t, num.NewAmount(6000, 2), terms.DueDates[1].Amount)

	terms.DueDates = []*pay.DueDate{
		{
			Date:   cal.NewDate(2021, 11, 10),
			Amount: num.NewAmount(40, 0),
		},
	}
	terms.CalculateDues(zero, sum)
	assert.Equal(t, "40.00", terms.DueDates[0].Amount.String(), "should normalize amounts for currency")

	terms.DueDates = []*pay.DueDate{
		{
			Date: cal.NewDate(2021, 11, 10),
		},
	}
	terms.CalculateDues(zero, sum)
	assert.Nil(t, terms.DueDates[0].Amount, "should leave unset amounts unset")

	terms.DueDates = []*pay.DueDate{
		{
			Date:    cal.NewDate(2021, 11, 10),
			Percent: num.NewPercentage(100, 2),
			Amount:  num.NewAmount(100, 2),
		},
	}
	terms.CalculateDues(zero, zero)
	assert.Nil(t, terms.DueDates[0].Amount, "should remove percent amounts when nothing is due")
}

func TestTermsJSONSchemaExtend(t *testing.T) {
	schema := &jsonschema.Schema{
		Properties: jsonschema.NewProperties(),
	}
	schema.Properties.Set("key", &jsonschema.Schema{
		Type: "string",
	})
	terms := &pay.Terms{}
	terms.JSONSchemaExtend(schema)
	prop, ok := schema.Properties.Get("key")
	require.True(t, ok)
	assert.Len(t, prop.OneOf, 10)
	assert.Equal(t, cbc.Key("end-of-month"), prop.OneOf[0].Const)
}

func TestTermsDiscountsAndPenalties(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		tm := &pay.Terms{
			Key: pay.TermKeyDueDate,
			Discounts: []*pay.EarlyDiscount{
				{
					End:     cal.NewDate(2026, 12, 10),
					Percent: num.NewPercentage(2, 2),
				},
				{
					End:    cal.NewDate(2026, 12, 20),
					Amount: num.NewAmount(500, 2),
				},
			},
			Penalties: []*pay.LatePenalty{
				{
					Start:   cal.NewDate(2027, 1, 1),
					Percent: num.NewPercentage(8, 2),
					Amount:  num.NewAmount(4000, 2),
				},
			},
		}
		assert.NoError(t, rules.Validate(tm))
	})
	t.Run("missing discount end date", func(t *testing.T) {
		tm := &pay.Terms{
			Discounts: []*pay.EarlyDiscount{
				{Percent: num.NewPercentage(2, 2)},
			},
		}
		err := rules.Validate(tm)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "[GOBL-PAY-EARLYDISCOUNT-01] ($.discounts[0].end) end date is required")
	})
	t.Run("missing penalty start date", func(t *testing.T) {
		tm := &pay.Terms{
			Penalties: []*pay.LatePenalty{
				{Amount: num.NewAmount(4000, 2)},
			},
		}
		err := rules.Validate(tm)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "[GOBL-PAY-LATEPENALTY-01] ($.penalties[0].start) start date is required")
	})
	t.Run("json round trip", func(t *testing.T) {
		in := `{"key":"due-date","notes":"2% discount if paid within 10 days.","discounts":[{"end":"2026-12-10","percent":"2%"}],"penalties":[{"start":"2027-01-01","percent":"8%","amount":"40.00"}]}`
		tm := new(pay.Terms)
		require.NoError(t, json.Unmarshal([]byte(in), tm))
		assert.Equal(t, "2026-12-10", tm.Discounts[0].End.String())
		assert.Equal(t, "8%", tm.Penalties[0].Percent.String())
		out, err := json.Marshal(tm)
		require.NoError(t, err)
		assert.JSONEq(t, in, string(out))
	})
}
