package bill_test

import (
	"testing"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/norm"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
)

func TestRefValidation(t *testing.T) {
	dr := new(bill.Ref)
	dr.Code = "FOO"
	dr.IssueDate = cal.NewDate(2022, 11, 6)
	assert.NoError(t, rules.Validate(dr))
}

func TestRefNormalize(t *testing.T) {
	t.Run("basic", func(t *testing.T) {

		dr := &bill.Ref{
			Code: " Foo ",
			Ext: tax.ExtensionsOf(cbc.CodeMap{
				"fooo": "",
			}),
		}
		norm.Normalize(dr)
		assert.Equal(t, "Foo", dr.Code.String())
		assert.True(t, dr.Ext.IsZero())
	})
	t.Run("nil", func(t *testing.T) {
		var dr *bill.Ref
		assert.NotPanics(t, func() {
			norm.Normalize(dr)
		})
	})

}

func TestRefCalculate(t *testing.T) {
	t.Run("basic", func(t *testing.T) {
		dr := &bill.Ref{
			IssueDate: cal.NewDate(2022, 11, 6),
		}
		assert.NotPanics(t, func() {
			dr.Calculate(currency.EUR, tax.RoundingRulePrecise)
		})
	})
	t.Run("with tax", func(t *testing.T) {
		dr := &bill.Ref{
			Code: "FOO",
			Tax: &tax.Total{
				Categories: []*tax.CategoryTotal{
					{
						Code: tax.CategoryVAT,
						Rates: []*tax.RateTotal{
							{
								Base:    num.MakeAmount(1000, 2),
								Percent: num.NewPercentage(21, 2),
							},
						},
					},
				},
			},
		}
		assert.NotPanics(t, func() {
			dr.Calculate(currency.EUR, tax.RoundingRulePrecise)
		})
		assert.Equal(t, "2.10", dr.Tax.Sum.String())
	})
}
