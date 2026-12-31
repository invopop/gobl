package tax

import (
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/l10n"
	"github.com/invopop/gobl/num"
)

// TotalCalculator defines the base structure with the available
// data for calculating tax totals from TaxableLines.
type TotalCalculator struct {
	Country  l10n.TaxCountryCode
	Rounding cbc.Key
	Currency currency.Code
	Date     cal.Date
	Lines    []TaxableLine
	Includes cbc.Code // Tax included in price

	zero num.Amount
}

// TaxableLine defines what we expect from a line in order to subsequently calculate
// the taxes that need to be added or retained.
type TaxableLine interface {
	GetTaxes() Set
	GetTotal() num.Amount
}

// BaseInverter may be implemented by taxable lines that subtract from the
// tax bases, such as discounts, so that the bases set in their tax combos are
// subtracted too.
type BaseInverter interface {
	InvertsTaxBase() bool
}

// Calculate the totals according to the rounding rule, either using the
// currency's precision for every step, or maintaining precision until
// the final sums.
func (tc *TotalCalculator) Calculate(t *Total) error {
	tc.zero = tc.Currency.Def().Zero()

	// reset
	t.Categories = make([]*CategoryTotal, 0)
	t.Sum = tc.zero
	t.Retained = nil

	// get simplified list of lines
	taxLines := mapTaxLines(tc.Lines)
	if err := tc.prepareCombos(taxLines); err != nil {
		return err
	}

	switch tc.Rounding {
	case RoundingRuleCurrency:
		return tc.calculateCurrencyTotals(t, taxLines)
	case RoundingRuleLine:
		return tc.calculateLineTotals(t, taxLines)
	}
	return tc.calculatePreciseTotals(t, taxLines)
}

// prepareCombos ensures the tax combos of every line have been calculated
// using the country and date.
func (tc *TotalCalculator) prepareCombos(taxLines []*taxLine) error {
	for _, tl := range taxLines {
		for _, combo := range tl.taxes {
			if err := combo.calculate(tc.Country, tc.Date); err != nil {
				return err
			}
		}
	}
	return nil
}

// checkIncludedCombo ensures the combo's category can be used for
// taxes included in prices.
func (tc *TotalCalculator) checkIncludedCombo(c *Combo) error {
	if c.retained {
		return ErrInvalidPricesInclude.WithMessage("cannot include retained category '%s'", tc.Includes.String())
	}
	if c.informative {
		return ErrInvalidPricesInclude.WithMessage("cannot include informative category '%s'", tc.Includes.String())
	}
	if c.Base != nil || c.baseDef != nil {
		return ErrInvalidPricesInclude.WithMessage("cannot include category '%s' with a base", tc.Includes.String())
	}
	return nil
}

// taxLine is used to replace
type taxLine struct {
	total  num.Amount
	taxes  Set
	invert bool
	round  bool // bases rounded to the total's precision
}

// base provides the combo's own base when set, or otherwise the line total
// minus the amounts of the taxes its category subtracts, except the included
// category already removed from the total. A combo's own base keeps at least
// the line total's precision, or is rounded to it on rounded lines.
func (tl *taxLine) base(c *Combo, inc cbc.Code) num.Amount {
	if c.Base == nil {
		b := tl.total
		for _, o := range tl.taxes {
			if o.Percent != nil && o.Category != inc && c.baseDef.subtracts(o) {
				b = b.Subtract(o.Percent.Of(tl.base(o, inc)).Rescale(tl.total.Exp()))
			}
		}
		return b
	}
	b := c.Base.RescaleUp(tl.total.Exp())
	if tl.round {
		b = c.Base.Rescale(tl.total.Exp())
	}
	if tl.invert {
		b = b.Invert()
	}
	return b
}

func mapTaxLines(lines []TaxableLine) []*taxLine {
	tls := make([]*taxLine, len(lines))
	for i, v := range lines {
		tls[i] = &taxLine{
			total: v.GetTotal(),
			taxes: v.GetTaxes(),
		}
		if ti, ok := v.(BaseInverter); ok {
			tls[i].invert = ti.InvertsTaxBase()
		}
	}
	return tls
}
