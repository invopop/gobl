package tax

import (
	"slices"

	"github.com/invopop/gobl/num"
)

// calculateCurrencyTotals performs all calculations using the currency's
// precision, rounding each line's amounts before adding them to the sums,
// so that the results can always be recalculated from the data presented.
func (tc *TotalCalculator) calculateCurrencyTotals(t *Total, taxLines []*taxLine) error {
	// round all the line totals to the currency's precision
	for _, tl := range taxLines {
		tl.total = tl.total.Rescale(tc.zero.Exp())
	}

	tc.extractIncludedTaxes(t, taxLines)

	// Go through each line and add the total to the base of each tax,
	// rounded to the currency's precision.
	for _, tl := range taxLines {
		for _, c := range tl.taxes {
			rt := t.rateTotalFor(c, tc.zero)
			rt.Base = rt.Base.Add(tl.total)
		}
	}

	t.calculateCurrencyFinalSums(tc.zero, true)
	return nil
}

// includedGroup accumulates the tax-inclusive totals of the lines that share
// the same combination of included taxes.
type includedGroup struct {
	rates []*RateTotal
	taxes []num.Amount // running tax amount for each rate
	total num.Amount   // running tax-inclusive total
}

// extractIncludedTaxes removes the included taxes from each line's total.
// The taxes are calculated over the accumulated sum of the tax-inclusive
// totals of the lines with the same included taxes, with each line assuming
// the increment, so that the resulting bases and tax amounts will always add
// up to the sum of the original totals.
func (tc *TotalCalculator) extractIncludedTaxes(t *Total, taxLines []*taxLine) {
	var groups []*includedGroup
	for _, tl := range taxLines {
		percent := tl.taxes.IncludedPercent()
		if percent == nil {
			continue
		}
		var rates []*RateTotal
		for _, c := range tl.taxes {
			if c.isIncluded() {
				rates = append(rates, t.rateTotalFor(c, tc.zero))
			}
		}

		var g *includedGroup
		for _, g2 := range groups {
			if slices.Equal(g2.rates, rates) {
				g = g2
				break
			}
		}
		if g == nil {
			g = &includedGroup{
				rates: rates,
				taxes: make([]num.Amount, len(rates)),
				total: tc.zero,
			}
			for i := range g.taxes {
				g.taxes[i] = tc.zero
			}
			groups = append(groups, g)
		}

		// use four extra decimal places of precision to avoid double-rounding
		// errors close to the currency's rounding boundaries
		g.total = g.total.Add(tl.total)
		total := g.total.Upscale(4)
		for i, rt := range rates {
			tax := rt.Percent.Of(total).Divide(percent.Factor()).Rescale(tc.zero.Exp())
			inc := tax.Subtract(g.taxes[i])
			g.taxes[i] = tax
			rt.Amount = rt.Amount.Add(inc)
			tl.total = tl.total.Subtract(inc)
		}
	}
}

// calculateCurrencyFinalSums provides the final category and document sums
// from the accumulated bases at the currency's precision, optionally
// keeping the amounts of included taxes already extracted from the
// tax-inclusive totals.
func (t *Total) calculateCurrencyFinalSums(zero num.Amount, keepIncluded bool) {
	t.Sum = zero
	t.Retained = nil
	for _, ct := range t.Categories {
		ct.Amount = zero
		ct.Surcharge = nil
		for _, rt := range ct.Rates {
			if rt.Percent == nil {
				rt.Amount = zero
				continue // exempt, nothing else to do
			}
			if !keepIncluded || !rt.Included {
				rt.Amount = rt.Percent.Of(rt.Base)
			}
			ct.Amount = ct.Amount.Add(rt.Amount)
			if rt.Surcharge != nil {
				rt.Surcharge.Amount = rt.Surcharge.Percent.Of(rt.Base)
				s := zero
				if ct.Surcharge != nil {
					s = *ct.Surcharge
				}
				s = s.Add(rt.Surcharge.Amount)
				ct.Surcharge = &s
			}
		}

		if ct.Informative {
			// Informative taxes don't affect Sum or Retained
			continue
		}
		a := ct.Amount
		if ct.Surcharge != nil {
			a = a.Add(*ct.Surcharge)
		}
		if ct.Retained {
			r := zero
			if t.Retained != nil {
				r = *t.Retained
			}
			r = r.Add(a)
			t.Retained = &r
		} else {
			t.Sum = t.Sum.Add(a)
		}
	}
}
