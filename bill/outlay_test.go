package bill_test

import (
	"encoding/json"
	"testing"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/pay"
	"github.com/invopop/gobl/rules"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func invoiceWithOutlays(t *testing.T) *bill.Invoice {
	t.Helper()
	inv := baseInvoiceWithLines(t)
	inv.Tax.PricesInclude = ""
	inv.Outlays = []*bill.Outlay{
		{
			Description: "Notary fees",
			Amount:      num.MakeAmount(12050, 2),
		},
		{
			Description: "Registry fees",
			Amount:      num.MakeAmount(30, 0),
		},
	}
	return inv
}

func TestOutlayCalculate(t *testing.T) {
	t.Run("added to payable, not taxed", func(t *testing.T) {
		inv := invoiceWithOutlays(t)
		require.NoError(t, inv.Calculate())
		assert.Equal(t, "1000.00", inv.Totals.Total.String())
		assert.Equal(t, "210.00", inv.Totals.Tax.String())
		assert.Equal(t, "1210.00", inv.Totals.TotalWithTax.String())
		assert.Equal(t, "150.50", inv.Totals.Outlays.String())
		assert.Equal(t, "1360.50", inv.Totals.Payable.String())
		assert.Equal(t, "30.00", inv.Outlays[1].Amount.String())
		require.NoError(t, rules.Validate(inv))
	})
	t.Run("reaches amount due and due dates", func(t *testing.T) {
		inv := invoiceWithOutlays(t)
		inv.Payment = &bill.PaymentDetails{
			Advances: []*pay.Record{
				{Description: "Deposit", Amount: num.MakeAmount(36050, 2)},
			},
			Terms: &pay.Terms{
				DueDates: []*pay.DueDate{
					{Date: cal.NewDate(2022, 7, 13), Percent: num.NewPercentage(100, 2)},
				},
			},
		}
		require.NoError(t, inv.Calculate())
		assert.Equal(t, "1360.50", inv.Totals.Payable.String())
		assert.Equal(t, "1000.00", inv.Totals.Due.String())
		assert.Equal(t, "1000.00", inv.Payment.Terms.DueDates[0].Amount.String())
	})
	t.Run("recalculating does not accumulate", func(t *testing.T) {
		inv := invoiceWithOutlays(t)
		require.NoError(t, inv.Calculate())
		require.NoError(t, inv.Calculate())
		assert.Equal(t, "150.50", inv.Totals.Outlays.String())
		assert.Equal(t, "1360.50", inv.Totals.Payable.String())
	})
	t.Run("removing included taxes keeps outlays", func(t *testing.T) {
		inv := invoiceWithOutlays(t)
		inv.Tax.PricesInclude = "VAT"
		require.NoError(t, inv.Calculate())
		payable := inv.Totals.Payable
		require.NoError(t, inv.RemoveIncludedTaxes())
		assert.Equal(t, "150.50", inv.Totals.Outlays.String())
		assert.Equal(t, payable.String(), inv.Totals.Payable.String())
	})
	t.Run("no outlays", func(t *testing.T) {
		inv := baseInvoiceWithLines(t)
		require.NoError(t, inv.Calculate())
		assert.Nil(t, inv.Totals.Outlays)
	})
}

func TestOutlayValidation(t *testing.T) {
	inv := invoiceWithOutlays(t)
	inv.Outlays[0].Description = ""
	inv.Outlays[1].Amount = num.MakeAmount(0, 2)
	require.NoError(t, inv.Calculate())
	err := rules.Validate(inv)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "[GOBL-BILL-OUTLAY-01] ($.outlays[0].description) description is required")
	assert.Contains(t, err.Error(), "[GOBL-BILL-OUTLAY-02] ($.outlays[1].amount) amount is required")
}

func TestOutlayUnmarshalJSON(t *testing.T) {
	t.Run("legacy fields", func(t *testing.T) {
		data := `{"i":1,"date":"2022-06-01","code":"N-1","series":"A","desc":"Notary fees","supplier":{"name":"Notary"},"amount":"120.50"}`
		o := new(bill.Outlay)
		require.NoError(t, json.Unmarshal([]byte(data), o))
		assert.Equal(t, "Notary fees", o.Description)
		assert.Equal(t, "120.50", o.Amount.String())
		out, err := json.Marshal(o)
		require.NoError(t, err)
		assert.JSONEq(t, `{"description":"Notary fees","amount":"120.50"}`, string(out))
	})
	t.Run("description wins over desc", func(t *testing.T) {
		data := `{"description":"Registry fees","desc":"Old","amount":"30.00"}`
		o := new(bill.Outlay)
		require.NoError(t, json.Unmarshal([]byte(data), o))
		assert.Equal(t, "Registry fees", o.Description)
	})
}

func TestOutlayInvert(t *testing.T) {
	inv := invoiceWithOutlays(t)
	require.NoError(t, inv.Calculate())
	require.NoError(t, inv.Invert())
	assert.Equal(t, "-120.50", inv.Outlays[0].Amount.String())
	assert.Equal(t, "-150.50", inv.Totals.Outlays.String())
	assert.Equal(t, "-1360.50", inv.Totals.Payable.String())
}

func TestOutlayConvertInto(t *testing.T) {
	inv := invoiceWithOutlays(t)
	inv.ExchangeRates = []*currency.ExchangeRate{
		{From: currency.EUR, To: currency.USD, Amount: num.MakeAmount(112, 2)},
	}
	require.NoError(t, inv.Calculate())
	i2, err := inv.ConvertInto(currency.USD)
	require.NoError(t, err)
	assert.Equal(t, "134.96", i2.Outlays[0].Amount.String())
	assert.Equal(t, "168.56", i2.Totals.Outlays.String())
	assert.Equal(t, "120.50", inv.Outlays[0].Amount.String(), "original untouched")
}
