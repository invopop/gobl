package hr_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Menu prices in Croatian bars include both VAT and the consumption tax
// (PP), and both apply to the same base: a drink at 30.00 with 25% VAT and
// 3% PP has a base of 30.00 / 1.28 = 23.44.

type menuItem struct {
	name  string
	qty   string
	price string
	taxes string
}

const (
	drinkTaxes = `[{"cat":"VAT","rate":"general"},{"cat":"PP","percent":"3%"}]`
	foodTaxes  = `[{"cat":"VAT","rate":"reduced"}]`
)

func receipt(t *testing.T, pricesInclude, rounding string, items ...menuItem) *bill.Invoice {
	t.Helper()
	lines := make([]string, len(items))
	for i, it := range items {
		lines[i] = fmt.Sprintf(`{"quantity":%q,"item":{"name":%q,"price":%q},"taxes":%s}`,
			it.qty, it.name, it.price, it.taxes)
	}
	tx := fmt.Sprintf(`"prices_include":%s`, pricesInclude)
	if rounding != "" {
		tx += fmt.Sprintf(`,"rounding":%q`, rounding)
	}
	data := fmt.Sprintf(`{
		"$regime": "HR",
		"series": "1-P1-1",
		"code": "1",
		"issue_date": "2025-07-03",
		"currency": "EUR",
		"tax": {%s},
		"supplier": {"name": "Bar", "tax_id": {"country": "HR", "code": "12345678903"}},
		"lines": [%s]
	}`, tx, strings.Join(lines, ","))
	inv := new(bill.Invoice)
	require.NoError(t, json.Unmarshal([]byte(data), inv))
	require.NoError(t, inv.Calculate())
	return inv
}

func rateTotal(t *testing.T, inv *bill.Invoice, cat string, percent string) *tax.RateTotal {
	t.Helper()
	ct := inv.Totals.Taxes.Category(tax.CategoryVAT)
	if cat != "VAT" {
		ct = inv.Totals.Taxes.Category("PP")
	}
	require.NotNil(t, ct, cat)
	for _, rt := range ct.Rates {
		if rt.Percent != nil && rt.Percent.String() == percent {
			return rt
		}
	}
	require.FailNow(t, "rate not found", "%s %s", cat, percent)
	return nil
}

// The receipt from a bar, Jul 3, 2025: drinks and a table setting with VAT
// and PP, and food with reduced VAT. The receipt shows VAT 25% 3.48 and
// PP 0.42 on a base of 13.90, VAT 13% 4.05 on 31.15, and a total of 53.00.
var barReceipt = []menuItem{
	{"Somersby", "1", "4.20", drinkTaxes},
	{"Točeno pivo", "1", "4.60", drinkTaxes},
	{"Bijelo vino 0,4 l", "1", "8.00", drinkTaxes},
	{"Postava stola", "2", "0.50", drinkTaxes},
	{"BBQ burger", "1", "12.90", foodTaxes},
	{"Pašteta", "1", "6.10", foodTaxes},
	{"Kruh s lukom", "1", "4.20", foodTaxes},
	{"Pizza", "1", "12.00", foodTaxes},
}

// The calculation for several included taxes is tested in the tax and bill
// packages. This is the end-to-end example: a real receipt from a Croatian
// bar, at its menu prices.
func TestPricesIncludeVATAndPP(t *testing.T) {
	for _, rounding := range []string{"", "currency"} {
		t.Run("bar receipt, rounding "+rounding, func(t *testing.T) {
			inv := receipt(t, `["VAT","PP"]`, rounding, barReceipt...)
			assert.Equal(t, "3.48", rateTotal(t, inv, "VAT", "25.0%").Amount.String())
			assert.Equal(t, "0.42", rateTotal(t, inv, "PP", "3%").Amount.String())
			vat13 := rateTotal(t, inv, "VAT", "13.0%")
			assert.Equal(t, "4.05", vat13.Amount.String())
			assert.Equal(t, "31.15", vat13.Base.String())
			assert.Equal(t, "53.00", inv.Totals.Payable.String())
		})
	}
}
