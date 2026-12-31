package tax

import (
	"github.com/invopop/gobl/num"
)

// calculateLineTotals performs all calculations using the currency's
// precision, rounding each line's tax amounts before adding them to the
// sums, so that the totals are always the sum of the amounts of each line.
func (tc *TotalCalculator) calculateLineTotals(t *Total, taxLines []*taxLine) error {
	// round all the line totals and bases to the currency's precision
	for _, tl := range taxLines {
		tl.total = tl.total.Rescale(tc.zero.Exp())
		tl.round = true
	}

	if err := tc.extractLineIncludedTaxes(t, taxLines); err != nil {
		return err
	}

	// Go through each line and add the base and amounts of each tax,
	// rounded to the currency's precision.
	for _, tl := range taxLines {
		for _, c := range tl.taxes {
			if c.Category == tc.Includes && c.Percent != nil {
				// already accumulated during extraction
				continue
			}
			rt := t.rateTotalFor(c, tc.zero)
			b := tl.base(c, tc.Includes)
			rt.Base = rt.Base.Add(b)
			if c.Percent == nil {
				continue // exempt, nothing else to do
			}
			rt.Amount = rt.Amount.Add(c.Percent.Of(b).Rescale(tc.zero.Exp()))
			if rt.Surcharge != nil {
				rt.Surcharge.Amount = rt.Surcharge.Amount.Add(rt.Surcharge.Percent.Of(b).Rescale(tc.zero.Exp()))
			}
		}
	}

	t.calculateLineFinalSums(tc.zero)
	return nil
}

// extractLineIncludedTaxes removes the included tax from each line's total,
// rounded to the currency's precision, adding the resulting base, amount and
// surcharge to the rate's totals.
func (tc *TotalCalculator) extractLineIncludedTaxes(t *Total, taxLines []*taxLine) error {
	if tc.Includes.IsEmpty() {
		return nil
	}
	for _, tl := range taxLines {
		c := tl.taxes.Get(tc.Includes)
		if c == nil {
			continue
		}
		if err := tc.checkIncludedCombo(c); err != nil {
			return err
		}
		if c.Percent == nil {
			// no taxes, skip
			continue
		}
		// four extra decimal places avoid double-rounding errors, as
		// with the currency rounding rule
		tax := c.Percent.From(tl.total.Upscale(4)).Rescale(tc.zero.Exp())
		tl.total = tl.total.Subtract(tax)
		rt := t.rateTotalFor(c, tc.zero)
		rt.Base = rt.Base.Add(tl.total)
		rt.Amount = rt.Amount.Add(tax)
		if rt.Surcharge != nil {
			rt.Surcharge.Amount = rt.Surcharge.Amount.Add(rt.Surcharge.Percent.Of(tl.total).Rescale(tc.zero.Exp()))
		}
	}
	return nil
}

// calculateLineFinalSums provides the final category and document sums from
// the tax amounts already added up from each line.
func (t *Total) calculateLineFinalSums(zero num.Amount) {
	t.Sum = zero
	t.Retained = nil
	for _, ct := range t.Categories {
		ct.Amount = zero
		ct.Surcharge = nil
		for _, rt := range ct.Rates {
			ct.Amount = ct.Amount.Add(rt.Amount)
			if rt.Surcharge != nil {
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
