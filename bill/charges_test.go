package bill

import (
	"testing"

	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestChargeValidation(t *testing.T) {
	t.Run("basic", func(t *testing.T) {
		c := &Charge{
			Amount: num.MakeAmount(100, 2),
		}
		err := rules.Validate(c)
		require.Nil(t, err)
	})
	t.Run("base with percent", func(t *testing.T) {
		c := &Charge{
			Base:   num.NewAmount(1000, 2),
			Amount: num.MakeAmount(100, 2),
		}
		err := rules.Validate(c)
		require.NotNil(t, err)
		assert.ErrorContains(t, err, "percent is required when base is set")
	})
	t.Run("informative with taxes", func(t *testing.T) {
		c := &Charge{
			Key:         ChargeKeyStampDuty,
			Informative: true,
			Amount:      num.MakeAmount(200, 2),
			Taxes: tax.Set{
				{Category: tax.CategoryVAT, Percent: num.NewPercentage(21, 2)},
			},
		}
		err := rules.Validate(c)
		require.NotNil(t, err)
		assert.ErrorContains(t, err, "($.taxes) cannot be set on an informative charge")
	})
	t.Run("informative without taxes", func(t *testing.T) {
		c := &Charge{
			Key:         ChargeKeyStampDuty,
			Informative: true,
			Amount:      num.MakeAmount(200, 2),
		}
		require.NoError(t, rules.Validate(c))
	})
}

func TestChargeTotals(t *testing.T) {
	t.Run("base line", func(t *testing.T) {
		ls := []*Charge{
			{
				Reason: "First Charge",
				Amount: num.MakeAmount(100, 0),
			},
			{
				Reason:  "Second discount",
				Percent: num.NewPercentage(20, 2),
			},
			{
				Reason:  "Third discount",
				Base:    num.NewAmount(20000, 2),
				Percent: num.NewPercentage(20, 2),
			},
		}
		base := num.MakeAmount(30000, 2)
		calculateCharges(ls, currency.EUR, base, tax.RoundingRulePrecise)
		sum := calculateChargeSum(ls, currency.EUR)
		require.NotNil(t, sum)
		assert.Equal(t, 1, ls[0].Index)
		assert.Nil(t, ls[0].Base)
		assert.Equal(t, 2, ls[1].Index)
		assert.Equal(t, "200.0000", sum.String())
		assert.Equal(t, "100.00", ls[0].Amount.String())
		assert.Nil(t, ls[1].Base)
		assert.Equal(t, "20%", ls[1].Percent.String())
		assert.Equal(t, "60.00", ls[1].Amount.String())
		assert.Equal(t, "200.00", ls[2].Base.String())
		assert.Equal(t, "40.0000", ls[2].Amount.String())
		roundCharges(ls, currency.EUR, tax.RoundingRuleCurrency)
		assert.Equal(t, "40.00", ls[2].Amount.String())

		ls = []*Charge{}
		calculateCharges(ls, currency.EUR, base, tax.RoundingRulePrecise)
		sum = calculateChargeSum(ls, currency.EUR)
		assert.Nil(t, sum)
	})

	t.Run("with precision", func(t *testing.T) {
		ls := []*Charge{
			{
				Reason: "First Charge",
				Amount: num.MakeAmount(50, 0),
			},
			{
				Reason:  "Second discount",
				Percent: num.NewPercentage(20, 2),
			},
		}
		base := num.MakeAmount(30844212, 6)
		calculateCharges(ls, currency.EUR, base, tax.RoundingRulePrecise)
		sum := calculateChargeSum(ls, currency.EUR)
		require.NotNil(t, sum)
		assert.Equal(t, "50.00", ls[0].Amount.String())
		assert.Equal(t, "6.168842", ls[1].Amount.String())
		assert.Equal(t, "56.168842", sum.String())
		roundCharges(ls, currency.EUR, tax.RoundingRuleCurrency)
		assert.Equal(t, "6.17", ls[1].Amount.String())
	})

	t.Run("with precision, round-then-sum", func(t *testing.T) {
		ls := []*Charge{
			{
				Reason: "First Charge",
				Amount: num.MakeAmount(50, 0),
			},
			{
				Reason:  "Second discount",
				Percent: num.NewPercentage(20, 2),
			},
		}
		base := num.MakeAmount(30844212, 6)
		calculateCharges(ls, currency.EUR, base, tax.RoundingRuleCurrency)
		sum := calculateChargeSum(ls, currency.EUR)
		require.NotNil(t, sum)
		assert.Equal(t, "50.00", ls[0].Amount.String())
		assert.Equal(t, "6.17", ls[1].Amount.String())
		assert.Equal(t, "56.17", sum.String())
		roundCharges(ls, currency.EUR, tax.RoundingRuleCurrency)
		assert.Equal(t, "6.17", ls[1].Amount.String()) // no change
	})

	t.Run("with fixed base", func(t *testing.T) {
		ls := []*Charge{
			{
				Reason:  "Charge",
				Base:    num.NewAmount(5012, 2),
				Percent: num.NewPercentage(20, 2),
			},
		}
		base := num.MakeAmount(30844212, 6)
		calculateCharges(ls, currency.EUR, base, tax.RoundingRulePrecise)
		sum := calculateChargeSum(ls, currency.EUR)
		require.NotNil(t, sum)
		assert.Equal(t, "10.0240", ls[0].Amount.String())
		assert.Equal(t, "10.0240", sum.String())
		roundCharges(ls, currency.EUR, tax.RoundingRuleCurrency)
		assert.Equal(t, "10.02", ls[0].Amount.String())
	})

	t.Run("with fixed amount", func(t *testing.T) {
		ls := []*Charge{
			{
				Reason: "Charge",
				Amount: num.MakeAmount(501762, 4),
			},
		}
		base := num.MakeAmount(30844212, 6)
		calculateCharges(ls, currency.EUR, base, tax.RoundingRulePrecise)
		sum := calculateChargeSum(ls, currency.EUR)
		require.NotNil(t, sum)
		assert.Equal(t, "50.1762", ls[0].Amount.String())
		assert.Equal(t, "50.1762", sum.String())
		roundCharges(ls, currency.EUR, tax.RoundingRuleCurrency)
		assert.Equal(t, "50.18", ls[0].Amount.String())
	})

	t.Run("with fixed base high precision", func(t *testing.T) {
		ls := []*Charge{
			{
				Reason:  "Charge",
				Base:    num.NewAmount(501234, 4),
				Percent: num.NewPercentage(20, 2),
			},
		}
		base := num.MakeAmount(30844212, 6)
		calculateCharges(ls, currency.EUR, base, tax.RoundingRulePrecise)
		sum := calculateChargeSum(ls, currency.EUR)
		require.NotNil(t, sum)
		assert.Equal(t, "50.1234", ls[0].Base.String())
		assert.Equal(t, "10.0247", ls[0].Amount.String())
		assert.Equal(t, "10.0247", sum.String())
		roundCharges(ls, currency.EUR, tax.RoundingRuleCurrency)
		assert.Equal(t, "10.0247", ls[0].Amount.String())
	})

	t.Run("with fixed base high precision, round-then-sum", func(t *testing.T) {
		ls := []*Charge{
			{
				Reason:  "Charge",
				Base:    num.NewAmount(501234, 4),
				Percent: num.NewPercentage(20, 2),
			},
		}
		base := num.MakeAmount(30844212, 6)
		calculateCharges(ls, currency.EUR, base, tax.RoundingRuleCurrency)
		sum := calculateChargeSum(ls, currency.EUR)
		require.NotNil(t, sum)
		assert.Equal(t, "50.1234", ls[0].Base.String())
		assert.Equal(t, "10.02", ls[0].Amount.String())
		assert.Equal(t, "10.02", sum.String())
		roundCharges(ls, currency.EUR, tax.RoundingRuleCurrency)
		assert.Equal(t, "50.1234", ls[0].Base.String(), "should maintain original precision")
		assert.Equal(t, "10.02", ls[0].Amount.String())
	})

	t.Run("informative charges are excluded from the sum", func(t *testing.T) {
		ls := []*Charge{
			{
				Reason: "Delivery",
				Amount: num.MakeAmount(1000, 2),
			},
			{
				Key:         ChargeKeyStampDuty,
				Informative: true,
				Amount:      num.MakeAmount(200, 2),
			},
		}
		base := num.MakeAmount(10000, 2)
		calculateCharges(ls, currency.EUR, base, tax.RoundingRulePrecise)
		sum := calculateChargeSum(ls, currency.EUR)
		require.NotNil(t, sum)
		assert.Equal(t, "10.00", sum.String())
		assert.Equal(t, 2, ls[1].Index, "informative charges keep their index")
		assert.Equal(t, "2.00", ls[1].Amount.String(), "informative charge amount is still calculated")
	})

	t.Run("only informative charges", func(t *testing.T) {
		ls := []*Charge{
			{
				Key:         ChargeKeyStampDuty,
				Informative: true,
				Amount:      num.MakeAmount(200, 2),
			},
		}
		base := num.MakeAmount(10000, 2)
		calculateCharges(ls, currency.EUR, base, tax.RoundingRulePrecise)
		assert.Nil(t, calculateChargeSum(ls, currency.EUR), "no charge total when nothing is added")
	})

	t.Run("with zero percent charge and inconsistent amount", func(t *testing.T) {
		ls := []*Charge{
			{
				Reason:  "Zero percent charge",
				Percent: num.NewPercentage(0, 2),
				Amount:  num.MakeAmount(10, 2),
			},
		}
		base := num.MakeAmount(10000, 2)
		calculateCharges(ls, currency.EUR, base, tax.RoundingRulePrecise)
		sum := calculateChargeSum(ls, currency.EUR)
		require.NotNil(t, sum)
		assert.Equal(t, "0%", ls[0].Percent.String())
		assert.Equal(t, "0.00", ls[0].Amount.String())
		assert.Equal(t, "0.00", sum.String())
		roundCharges(ls, currency.EUR, tax.RoundingRuleCurrency)
		assert.Equal(t, "0.00", ls[0].Amount.String())
	})
}
