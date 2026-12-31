package tax_test

import (
	"testing"
	"time"

	_ "github.com/invopop/gobl/regimes"

	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/i18n"
	"github.com/invopop/gobl/l10n"
	"github.com/invopop/gobl/regimes/es"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRegimeTimeLocation(t *testing.T) {
	r := new(tax.RegimeDef)
	r.TimeZone = "Europe/Amsterdam"
	loc, err := time.LoadLocation("Europe/Amsterdam")
	require.NoError(t, err)

	assert.Equal(t, loc, r.TimeLocation())

	r.TimeZone = "INVALID"
	loc = r.TimeLocation()
	assert.Equal(t, loc, time.UTC)
}

func TestRegimeGetCurrency(t *testing.T) {
	t.Run("with", func(t *testing.T) {
		r := new(tax.RegimeDef)
		r.Currency = currency.EUR
		assert.Equal(t, currency.EUR, r.GetCurrency())
	})
	t.Run("without", func(t *testing.T) {
		r := new(tax.RegimeDef)
		assert.Empty(t, r.GetCurrency())
	})
	t.Run("nil", func(t *testing.T) {
		var r *tax.RegimeDef
		assert.Empty(t, r.GetCurrency())
	})
	t.Run("currency def", func(t *testing.T) {
		r := new(tax.RegimeDef)
		r.Currency = currency.EUR
		assert.Equal(t, r.CurrencyDef().Name, "Euro")
	})
}

func TestRegimeDefScenarioSet(t *testing.T) {
	t.Run("with scenario", func(t *testing.T) {
		r := es.New()
		ss := r.ScenarioSet("bill/invoice")
		assert.NotNil(t, ss)
	})
	t.Run("without scenario", func(t *testing.T) {
		r := es.New()
		ss := r.ScenarioSet("unknown")
		assert.Nil(t, ss)
	})
}

func TestRegimeDefGetCountry(t *testing.T) {
	t.Run("nil", func(t *testing.T) {
		var r *tax.RegimeDef
		assert.Empty(t, r.GetCountry())
	})
	t.Run("with", func(t *testing.T) {
		r := new(tax.RegimeDef)
		r.Country = "DE"
		assert.Equal(t, l10n.DE.Tax(), r.GetCountry())
	})
}

func TestRegimeGetRoundingRule(t *testing.T) {
	t.Run("with", func(t *testing.T) {
		r := new(tax.RegimeDef)
		r.CalculatorRoundingRule = tax.RoundingRuleCurrency
		assert.Equal(t, tax.RoundingRuleCurrency, r.GetRoundingRule())
	})
	t.Run("without", func(t *testing.T) {
		r := new(tax.RegimeDef)
		assert.Equal(t, tax.RoundingRulePrecise, r.GetRoundingRule())
	})
	t.Run("nil", func(t *testing.T) {
		var r *tax.RegimeDef
		assert.Equal(t, tax.RoundingRulePrecise, r.GetRoundingRule())
	})
}

func TestRegimeDefCategoryDef(t *testing.T) {
	t.Run("nil regime for known category", func(t *testing.T) {
		var r *tax.RegimeDef
		cd := r.CategoryDef(tax.CategoryVAT)
		assert.NotNil(t, cd)
		assert.Equal(t, tax.CategoryVAT, cd.Code)
	})
	t.Run("nil regime for unknown category", func(t *testing.T) {
		var r *tax.RegimeDef
		cd := r.CategoryDef(cbc.Code("UNKNOWN"))
		assert.Nil(t, cd)
	})
}

func TestRegimeDefBaseCycles(t *testing.T) {
	regime := func(cats ...*tax.CategoryDef) *tax.RegimeDef {
		return &tax.RegimeDef{
			Country:    "ES",
			Name:       i18n.NewString("Test"),
			TimeZone:   "Europe/Madrid",
			Categories: cats,
		}
	}
	cat := func(code cbc.Code, base *tax.BaseDef) *tax.CategoryDef {
		return &tax.CategoryDef{
			Code:  code,
			Name:  i18n.NewString(code.String()),
			Title: i18n.NewString(code.String()),
			Base:  base,
		}
	}
	subtract := func(codes ...cbc.Code) *tax.BaseDef {
		bd := new(tax.BaseDef)
		for _, c := range codes {
			bd.Subtract = append(bd.Subtract, &tax.Filter{Category: c})
		}
		return bd
	}

	msg := "category bases cannot subtract their own category, directly or through others"
	t.Run("valid", func(t *testing.T) {
		r := regime(cat("A", nil), cat("B", subtract("A")))
		assert.NoError(t, rules.Validate(r))
	})
	t.Run("valid chain", func(t *testing.T) {
		r := regime(cat("A", nil), cat("B", subtract("A")), cat("C", subtract("A", "B")))
		assert.NoError(t, rules.Validate(r))
	})
	t.Run("subtracting itself", func(t *testing.T) {
		r := regime(cat("A", subtract("A")))
		assert.ErrorContains(t, rules.Validate(r), msg)
	})
	t.Run("subtracting itself through others", func(t *testing.T) {
		r := regime(cat("A", subtract("C")), cat("B", subtract("A")), cat("C", subtract("B")))
		assert.ErrorContains(t, rules.Validate(r), msg)
	})
}
