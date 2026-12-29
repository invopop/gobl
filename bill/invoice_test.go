package bill_test

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/LastPossum/kamino"
	_ "github.com/invopop/gobl" // load regions
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/l10n"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/pay"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/tax"
	"github.com/invopop/jsonschema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInvoiceRegimeCurrency(t *testing.T) {
	lines := []*bill.Line{
		{
			Quantity: num.MakeAmount(1, 0),
			Item: &org.Item{
				Name:  "Test Item",
				Price: num.NewAmount(10, 0),
			},
			Taxes: tax.Set{
				{
					Category: "VAT",
					Rate:     tax.RateGeneral,
				},
			},
		},
	}
	i := baseInvoice(t, lines...)

	require.NoError(t, i.Calculate())

	assert.Equal(t, currency.EUR, i.Currency, "should set currency automatically")
	assert.Equal(t, "10.00", i.Lines[0].Item.Price.String(), "should update price precision")
	i.Lines[0].Item.Price = num.NewAmount(10000, 3)
	require.NoError(t, i.Calculate())
	assert.Equal(t, "10.000", i.Lines[0].Item.Price.String(), "should not update price precision")
}

func TestInvoiceRegimeCurrencyCLP(t *testing.T) {
	lines := []*bill.Line{
		{
			Quantity: num.MakeAmount(1, 0),
			Item: &org.Item{
				Name:  "Test Item",
				Price: num.NewAmount(10, 0),
			},
		},
	}
	i := baseInvoice(t, lines...)
	i.Currency = currency.CLP
	i.ExchangeRates = []*currency.ExchangeRate{
		{
			From:   currency.EUR,
			To:     currency.CLP,
			Amount: num.MakeAmount(100629, 2),
		},
	}
	require.NoError(t, i.Calculate())
	assert.Equal(t, currency.CLP, i.Currency, "should honor currency")
	assert.Equal(t, "10", i.Lines[0].Item.Price.String(), "should not update price precision")
}

func TestInvoiceInvalidCurrency(t *testing.T) {
	lines := []*bill.Line{
		{
			Quantity: num.MakeAmount(1, 0),
			Item: &org.Item{
				Name:  "Test Item",
				Price: num.NewAmount(10, 0),
			},
		},
	}
	i := baseInvoice(t, lines...)
	i.Currency = "MX"
	require.NoError(t, i.Calculate())
	assert.Equal(t, currency.EUR, i.Currency, "should correct currency")
}

func TestInvoiceRegimeCurrencyWithDiscounts(t *testing.T) {
	lines := []*bill.Line{
		{
			Quantity: num.MakeAmount(1, 0),
			Item: &org.Item{
				Name:  "Test Item",
				Price: num.NewAmount(10, 0),
			},
		},
	}
	i := baseInvoice(t, lines...)
	i.Lines[0].Discounts = []*bill.LineDiscount{
		{
			Reason: "Testing",
			Amount: num.MakeAmount(10, 0),
		},
	}
	i.Lines[0].Charges = []*bill.LineCharge{
		{
			Reason: "Testing",
			Amount: num.MakeAmount(20, 0),
		},
	}
	require.NoError(t, i.Calculate())

	assert.Equal(t, "10.00", i.Lines[0].Discounts[0].Amount.String(), "should update discount precision")
	assert.Equal(t, "20.00", i.Lines[0].Charges[0].Amount.String(), "should update charges precision")
}

func TestInvoiceCurrencyValidation(t *testing.T) {
	lines := []*bill.Line{
		{
			Quantity: num.MakeAmount(1, 0),
			Item: &org.Item{
				Name:  "Test Item",
				Price: num.NewAmount(10, 0),
			},
		},
	}
	inv := baseInvoice(t, lines...)
	inv.Currency = currency.USD

	// Calculate no longer enforces the regime's currency; that is now handled
	// by addon-level rules via currency.CanConvertTo.
	assert.NoError(t, inv.Calculate())

	inv.ExchangeRates = []*currency.ExchangeRate{
		{
			From:   currency.USD,
			To:     currency.EUR,
			Amount: num.MakeAmount(875967, 6),
		},
	}
	assert.NoError(t, inv.Calculate())
}

func TestInvoiceAutoSetIssueDate(t *testing.T) {
	lines := []*bill.Line{
		{
			Quantity: num.MakeAmount(1, 0),
			Item: &org.Item{
				Name:  "Test Item",
				Price: num.NewAmount(10, 0),
			},
		},
	}
	i := baseInvoice(t, lines...)
	i.IssueDate = cal.Date{} // zero

	require.NoError(t, i.Calculate())

	loc, err := time.LoadLocation("Europe/Madrid")
	require.NoError(t, err)
	dn := cal.TodayIn(loc)
	assert.Equal(t, dn.String(), i.IssueDate.String(), "should set issue date to today")
}

func TestInvoiceNoTax(t *testing.T) {
	lines := []*bill.Line{
		{
			Quantity: num.MakeAmount(1, 0),
			Item: &org.Item{
				Name:  "Test Item",
				Price: num.NewAmount(10, 0),
			},
		},
	}
	i := baseInvoice(t, lines...)
	require.NoError(t, i.Calculate())
	assert.Nil(t, i.Totals.Taxes, "should remove empty taxes object")
}

func TestRemoveIncludedTax(t *testing.T) {
	lines := []*bill.Line{
		{
			Quantity: num.MakeAmount(1, 0),
			Item: &org.Item{
				Name:  "Test Item",
				Price: num.NewAmount(100000, 2),
			},
			Taxes: tax.Set{
				{
					Category: "VAT",
					Percent:  num.NewPercentage(21, 2),
				},
			},
			Discounts: []*bill.LineDiscount{
				{
					Reason:  "Testing",
					Percent: num.NewPercentage(10, 2),
				},
			},
		},
	}
	i := baseInvoice(t, lines...)

	require.NoError(t, i.Calculate())

	i2, err := kamino.Clone(i)
	require.NoError(t, err)
	require.NoError(t, i2.RemoveIncludedTaxes())

	assert.Equal(t, "1000.00", i.Lines[0].Item.Price.String())

	assert.Empty(t, i2.Tax.PricesInclude)
	l0 := i2.Lines[0]
	assert.Equal(t, "826.4463", l0.Item.Price.String())
	assert.Equal(t, "826.4463", l0.Sum.String())
	assert.Equal(t, "826.4463", l0.Sum.String())
	assert.Equal(t, "82.6446", l0.Discounts[0].Amount.String())
	assert.Equal(t, "743.8017", l0.Total.String())

	assert.Equal(t, "743.80", i2.Totals.Sum.String())
	assert.Equal(t, i.Totals.Total.String(), i2.Totals.Total.String())
	assert.Equal(t, i.Totals.Tax.String(), i2.Totals.Tax.String())
	assert.Equal(t, i.Totals.Payable.String(), i2.Totals.Payable.String())
}

func TestRemoveIncludedTax2(t *testing.T) {
	i := &bill.Invoice{
		Code: "123TEST",
		Tax: &bill.Tax{
			PricesInclude: tax.CategoryVAT,
		},
		Supplier: &org.Party{
			TaxID: &tax.Identity{
				Country: "ES",
				Code:    "B98602642",
			},
		},
		Customer: &org.Party{
			TaxID: &tax.Identity{
				Country: "ES",
				Code:    "54387763P",
			},
		},
		IssueDate: cal.MakeDate(2022, 6, 13),
		Lines: []*bill.Line{
			{
				Quantity: num.MakeAmount(1, 0),
				Item: &org.Item{
					Name:  "Item",
					Price: num.NewAmount(4320, 2),
				},
				Taxes: tax.Set{
					{
						Category: "VAT",
						Percent:  num.NewPercentage(6, 2),
					},
				},
			},
			{
				Quantity: num.MakeAmount(1, 0),
				Item: &org.Item{
					Name:  "Item 2",
					Price: num.NewAmount(259, 2),
				},
			},
			{
				Quantity: num.MakeAmount(1, 0),
				Item: &org.Item{
					Name:  "Item 3",
					Price: num.NewAmount(300, 2),
				},
			},
		},
	}

	require.NoError(t, i.Calculate())

	i2, err := kamino.Clone(i)
	require.NoError(t, err)
	require.NoError(t, i2.RemoveIncludedTaxes())

	l0 := i2.Lines[0]
	assert.Equal(t, "40.7547", l0.Item.Price.String())
	assert.Equal(t, "40.7547", l0.Total.String())

	assert.Equal(t, "46.34", i2.Totals.Sum.String())
	assert.Equal(t, i.Totals.Total.String(), i2.Totals.Total.String())
	assert.Equal(t, i.Totals.Tax.String(), i2.Totals.Tax.String())
	assert.Equal(t, i.Totals.Payable.String(), i2.Totals.Payable.String())
}

func TestRemoveIncludedTax3(t *testing.T) {
	i := &bill.Invoice{
		Code: "123TEST",
		Tax: &bill.Tax{
			PricesInclude: tax.CategoryVAT,
		},
		Supplier: &org.Party{
			TaxID: &tax.Identity{
				Country: "ES",
				Code:    "B98602642",
			},
		},
		Customer: &org.Party{
			TaxID: &tax.Identity{
				Country: "ES",
				Code:    "54387763P",
			},
		},
		IssueDate: cal.MakeDate(2022, 6, 13),
		Lines: []*bill.Line{
			{
				Quantity: num.MakeAmount(1, 0),
				Item: &org.Item{
					Name:  "Item",
					Price: num.NewAmount(23666, 2),
				},
				Taxes: tax.Set{
					{
						Category: "VAT",
						Percent:  num.NewPercentage(6, 2),
					},
				},
			},
			{
				Quantity: num.MakeAmount(2, 0),
				Item: &org.Item{
					Name:  "Item 2",
					Price: num.NewAmount(23667, 2),
				},
				Taxes: tax.Set{
					{
						Category: "VAT",
						Percent:  num.NewPercentage(6, 2),
					},
				},
			},
			{
				Quantity: num.MakeAmount(12, 0),
				Item: &org.Item{
					Name:  "Item 3",
					Price: num.NewAmount(1000, 2),
				},
				Taxes: tax.Set{
					{
						Category: "VAT",
						Percent:  num.NewPercentage(13, 2),
					},
				},
			},
			{
				Quantity: num.MakeAmount(18, 0),
				Item: &org.Item{
					Name:  "Local tax",
					Price: num.NewAmount(150, 2),
				},
			},
		},
	}

	require.NoError(t, i.Calculate())

	i2, err := kamino.Clone(i)
	require.NoError(t, err)
	require.NoError(t, i2.RemoveIncludedTaxes())

	assert.Equal(t, "223.2642", i2.Lines[0].Total.String())
	assert.Equal(t, "106.1952", i2.Lines[2].Total.String())

	/*
		data, _ := json.Marshal(i.Lines)
		t.Logf("LINES: %v", string(data))
		data, _ = json.Marshal(i.Totals)
		t.Logf("TOTALS: %v", string(data))
		data, _ = json.Marshal(i2.Lines)
		t.Logf("Lines: %v", string(data))
		data, _ = json.Marshal(i2.Totals)
		t.Logf("TOTALS: %v", string(data))
	*/

	assert.Equal(t, "803.01", i2.Totals.Sum.String())
	assert.Equal(t, i.Totals.Total.String(), i2.Totals.Total.String())
	assert.Equal(t, i.Totals.Tax.String(), i2.Totals.Tax.String())
	assert.Equal(t, i.Totals.Payable.String(), i2.Totals.Payable.String())
}

func TestRemoveIncludedTax4(t *testing.T) {
	i := &bill.Invoice{
		Code: "123TEST",
		Tax: &bill.Tax{
			PricesInclude: tax.CategoryVAT,
		},
		Supplier: &org.Party{
			TaxID: &tax.Identity{
				Country: "ES",
				Code:    "B98602642",
			},
		},
		Customer: &org.Party{
			TaxID: &tax.Identity{
				Country: "ES",
				Code:    "54387763P",
			},
		},
		IssueDate: cal.MakeDate(2022, 6, 13),
		Lines: []*bill.Line{
			{
				Quantity: num.MakeAmount(20, 0),
				Item: &org.Item{
					Name:  "Test Item",
					Price: num.NewAmount(400, 2),
				},
			},
			{Quantity: num.MakeAmount(1, 0), Item: &org.Item{Name: "X", Price: num.NewAmount(40365, 2)}, Taxes: tax.Set{{Category: "VAT", Percent: num.NewPercentage(6, 2)}}},
			{Quantity: num.MakeAmount(1, 0), Item: &org.Item{Name: "X", Price: num.NewAmount(40365, 2)}, Taxes: tax.Set{{Category: "VAT", Percent: num.NewPercentage(6, 2)}}},
			{Quantity: num.MakeAmount(1, 0), Item: &org.Item{Name: "X", Price: num.NewAmount(40365, 2)}, Taxes: tax.Set{{Category: "VAT", Percent: num.NewPercentage(6, 2)}}},
			{Quantity: num.MakeAmount(1, 0), Item: &org.Item{Name: "X", Price: num.NewAmount(40365, 2)}, Taxes: tax.Set{{Category: "VAT", Percent: num.NewPercentage(6, 2)}}},
			{Quantity: num.MakeAmount(1, 0), Item: &org.Item{Name: "X", Price: num.NewAmount(40365, 2)}, Taxes: tax.Set{{Category: "VAT", Percent: num.NewPercentage(6, 2)}}},
			{Quantity: num.MakeAmount(1, 0), Item: &org.Item{Name: "X", Price: num.NewAmount(40365, 2)}, Taxes: tax.Set{{Category: "VAT", Percent: num.NewPercentage(6, 2)}}},
			{Quantity: num.MakeAmount(1, 0), Item: &org.Item{Name: "X", Price: num.NewAmount(40365, 2)}, Taxes: tax.Set{{Category: "VAT", Percent: num.NewPercentage(6, 2)}}},
			{Quantity: num.MakeAmount(1, 0), Item: &org.Item{Name: "X", Price: num.NewAmount(40365, 2)}, Taxes: tax.Set{{Category: "VAT", Percent: num.NewPercentage(6, 2)}}},
			{Quantity: num.MakeAmount(1, 0), Item: &org.Item{Name: "X", Price: num.NewAmount(40365, 2)}, Taxes: tax.Set{{Category: "VAT", Percent: num.NewPercentage(6, 2)}}},
			{Quantity: num.MakeAmount(1, 0), Item: &org.Item{Name: "X", Price: num.NewAmount(40365, 2)}, Taxes: tax.Set{{Category: "VAT", Percent: num.NewPercentage(6, 2)}}},
			{Quantity: num.MakeAmount(1, 0), Item: &org.Item{Name: "X", Price: num.NewAmount(40365, 2)}, Taxes: tax.Set{{Category: "VAT", Percent: num.NewPercentage(6, 2)}}},
		},
	}

	require.NoError(t, i.Calculate())

	i2, err := kamino.Clone(i)
	require.NoError(t, err)
	require.NoError(t, i2.RemoveIncludedTaxes())

	data, _ := json.Marshal(i2.Lines)
	t.Logf("TOTALS: %v", string(data))
	assert.Equal(t, "4268.82", i2.Totals.Sum.String())
	assert.Equal(t, i.Totals.Total.String(), i2.Totals.Total.String())
	assert.Equal(t, i.Totals.Tax.String(), i2.Totals.Tax.String())
	assert.Equal(t, i.Totals.Payable.String(), i2.Totals.Payable.String())
}

func TestRemoveIncludedTax5(t *testing.T) {
	lines := []*bill.Line{
		{
			Quantity: num.MakeAmount(32, 0),
			Item: &org.Item{
				Name:  "Test Item",
				Price: num.NewAmount(4375, 2),
			},
			Taxes: tax.Set{
				{
					Category: "VAT",
					Percent:  num.NewPercentage(6, 2),
				},
			},
		},
	}
	i := baseInvoice(t, lines...)
	require.NoError(t, i.Calculate())

	i2, err := kamino.Clone(i)
	require.NoError(t, err)
	require.NoError(t, i2.RemoveIncludedTaxes())

	assert.Empty(t, i2.Tax.PricesInclude)
	l0 := i2.Lines[0]
	assert.Equal(t, "41.2736", l0.Item.Price.String())

	/*
		data, _ := json.Marshal(i.Lines)
		t.Logf("LINES: %v", string(data))
		data, _ = json.Marshal(i.Totals)
		t.Logf("TOTALS: %v", string(data))
		data, _ = json.Marshal(i2.Lines)
		t.Logf("Lines: %v", string(data))
		data, _ = json.Marshal(i2.Totals)
		t.Logf("TOTALS: %v", string(data))
	*/

	assert.Equal(t, "1320.76", i2.Totals.Sum.String())
	// in this case the total is different, but that's acceptable as long
	// as the payable total is the same
	//assert.Equal(t, i.Totals.Total.String(), i2.Totals.Total.String())
	assert.Equal(t, i.Totals.Tax.String(), i2.Totals.Tax.String())
	assert.Equal(t, i.Totals.Payable.String(), i2.Totals.Payable.String())
}

func TestRemoveIncludedTax6WithDiscount(t *testing.T) {
	lines := []*bill.Line{
		{
			Quantity: num.MakeAmount(1, 0),
			Item: &org.Item{
				Name:  "Test Item",
				Price: num.NewAmount(9338, 2),
			},
			Discounts: []*bill.LineDiscount{
				{
					Percent: num.NewPercentage(40009, 5),
				},
			},
			Taxes: tax.Set{
				{
					Category: "VAT",
					Percent:  num.NewPercentage(23, 2),
				},
			},
		},
	}
	i := baseInvoice(t, lines...)
	require.NoError(t, i.Calculate())

	assert.Equal(t, "56.02", i.Totals.Sum.String())
	assert.Equal(t, i.Totals.Sum.String(), i.Totals.Payable.String())

	/*
		data, _ := json.Marshal(i.Lines)
		t.Logf("LINES: %v", string(data))
		data, _ = json.Marshal(i.Totals)
		t.Logf("TOTALS: %v", string(data))
	*/

	i2, err := kamino.Clone(i)
	require.NoError(t, err)
	require.NoError(t, i2.RemoveIncludedTaxes())

	assert.Empty(t, i2.Tax.PricesInclude)
	l0 := i2.Lines[0]
	assert.Equal(t, "75.9187", l0.Item.Price.String())

	/*
		data, _ = json.Marshal(i2.Lines)
		t.Logf("Lines: %v", string(data))
		data, _ = json.Marshal(i2.Totals)
		t.Logf("TOTALS: %v", string(data))
	*/

	assert.Equal(t, "45.54", i2.Totals.Sum.String())
	assert.Equal(t, i.Totals.Total.String(), i2.Totals.Total.String())
	assert.Equal(t, i.Totals.Tax.String(), i2.Totals.Tax.String())
	assert.Equal(t, i.Totals.Payable.String(), i2.Totals.Payable.String())
}

func TestRemoveIncludedTax7(t *testing.T) {
	lines := []*bill.Line{
		{
			Quantity: num.MakeAmount(10, 0),
			Item: &org.Item{
				Name:  "Test Item",
				Price: num.NewAmount(2900, 2),
			},
			Taxes: tax.Set{
				{
					Category: "VAT",
					Percent:  num.NewPercentage(6, 2),
				},
			},
		},
	}
	i := baseInvoice(t, lines...)
	i.Payment = &bill.PaymentDetails{
		Advances: []*pay.Record{
			{
				Amount: num.MakeAmount(29000, 2),
			},
		},
	}
	require.NoError(t, i.Calculate())

	assert.Equal(t, "290.00", i.Totals.Sum.String())
	assert.Equal(t, i.Totals.Sum.String(), i.Totals.Payable.String())

	i2, err := kamino.Clone(i)
	require.NoError(t, err)
	require.NoError(t, i2.RemoveIncludedTaxes())

	assert.Empty(t, i2.Tax.PricesInclude)
	l0 := i2.Lines[0]
	assert.Equal(t, "27.3585", l0.Item.Price.String())

	assert.Equal(t, "273.59", i2.Totals.Sum.String())
	assert.Equal(t, "273.59", i2.Totals.Total.String(), "slightly different from original")
	assert.Equal(t, i.Totals.Tax.String(), i2.Totals.Tax.String())
	assert.Equal(t, i.Totals.Payable.String(), i2.Totals.Payable.String())
	assert.Equal(t, i.Totals.Due.String(), i2.Totals.Due.String())
}

func TestRemoveIncludedTaxQuantity(t *testing.T) {
	i := &bill.Invoice{
		Code: "123TEST",
		Tax: &bill.Tax{
			PricesInclude: tax.CategoryVAT,
		},
		Supplier: &org.Party{
			TaxID: &tax.Identity{
				Country: "ES",
				Code:    "B98602642",
			},
		},
		Customer: &org.Party{
			TaxID: &tax.Identity{
				Country: "ES",
				Code:    "54387763P",
			},
		},
		IssueDate: cal.MakeDate(2022, 6, 13),
		Lines: []*bill.Line{
			{
				Quantity: num.MakeAmount(100, 0),
				Item: &org.Item{
					Name:  "Test Item",
					Price: num.NewAmount(1000, 2),
				},
				Taxes: tax.Set{
					{
						Category: "VAT",
						Percent:  num.NewPercentage(21, 2),
					},
				},
				Discounts: []*bill.LineDiscount{
					{
						Reason:  "Testing",
						Percent: num.NewPercentage(10, 2),
					},
				},
			},
		},
	}

	require.NoError(t, i.Calculate())

	i2, err := kamino.Clone(i)
	require.NoError(t, err)
	require.NoError(t, i2.RemoveIncludedTaxes())

	assert.Empty(t, i2.Tax.PricesInclude)
	l0 := i2.Lines[0]
	assert.Equal(t, "8.2645", l0.Item.Price.String())
	assert.Equal(t, "826.4500", l0.Sum.String())
	assert.Equal(t, "82.6450", l0.Discounts[0].Amount.String())
	assert.Equal(t, "743.8050", l0.Total.String())
	assert.Equal(t, "10.00", i.Lines[0].Item.Price.String())

	/*
		data, _ := json.Marshal(i.Lines)
		t.Logf("LINES: %v", string(data))
		data, _ = json.Marshal(i.Totals)
		t.Logf("TOTALS: %v", string(data))
		data, _ = json.Marshal(i2.Lines)
		t.Logf("Lines: %v", string(data))
		data, _ = json.Marshal(i2.Totals)
		t.Logf("TOTALS: %v", string(data))
	*/

	// Total changes slightly
	//assert.Equal(t, i.Totals.Total.String(), i2.Totals.Total.String())
	assert.Equal(t, "743.81", i2.Totals.Total.String())
	assert.Equal(t, i.Totals.Tax.String(), i2.Totals.Tax.String())
	assert.Equal(t, i.Totals.Payable.String(), i2.Totals.Payable.String())
}

func TestRemoveIncludedTaxDeep(t *testing.T) {
	i := &bill.Invoice{
		Code: "123TEST",
		Tax: &bill.Tax{
			PricesInclude: tax.CategoryVAT,
		},
		Supplier: &org.Party{
			TaxID: &tax.Identity{
				Country: "ES",
				Code:    "B98602642",
			},
		},
		Customer: &org.Party{
			TaxID: &tax.Identity{
				Country: "ES",
				Code:    "54387763P",
			},
		},
		IssueDate: cal.MakeDate(2022, 6, 13),
		Lines: []*bill.Line{
			{
				Quantity: num.MakeAmount(364, 0),
				Item: &org.Item{
					Name:  "Test Item",
					Price: num.NewAmount(5178, 2),
				},
				Taxes: tax.Set{
					{
						Category: "VAT",
						Percent:  num.NewPercentage(6, 2),
					},
				},
			},
			{
				Quantity: num.MakeAmount(1, 0),
				Item: &org.Item{
					Name:  "Test Item 2",
					Price: num.NewAmount(5208, 2),
				},
				Taxes: tax.Set{
					{
						Category: "VAT",
						Percent:  num.NewPercentage(6, 2),
					},
				},
			},
		},
	}

	require.NoError(t, i.Calculate())

	i2, err := kamino.Clone(i)
	require.NoError(t, err)
	require.NoError(t, i2.RemoveIncludedTaxes())

	assert.Empty(t, i2.Tax.PricesInclude)
	l0 := i2.Lines[0]
	assert.Equal(t, "48.8491", l0.Item.Price.String())
	assert.Equal(t, "17781.0724", l0.Sum.String())
	l1 := i2.Lines[1]
	assert.Equal(t, "49.1321", l1.Item.Price.String())
	assert.Equal(t, "49.1321", l1.Sum.String())

	/*
		data, _ := json.Marshal(i.Lines)
		t.Logf("LINES: %v", string(data))
		data, _ = json.Marshal(i.Totals)
		t.Logf("TOTALS: %v", string(data))
		data, _ = json.Marshal(i2.Lines)
		t.Logf("Lines: %v", string(data))
		data, _ = json.Marshal(i2.Totals)
		t.Logf("TOTALS: %v", string(data))
	*/

	assert.Equal(t, "1069.81", i.Totals.Tax.String())
	assert.Equal(t, "17830.19", i.Totals.Total.String())
	assert.Equal(t, "17830.20", i2.Totals.Total.String())
	assert.Equal(t, "-0.02", i2.Totals.Rounding.String())
	assert.Equal(t, i.Totals.Tax.String(), i2.Totals.Tax.String())
	assert.Equal(t, i.Totals.Payable.String(), i2.Totals.Payable.String())
}

func TestRemoveIncludedTaxDeep2(t *testing.T) {
	i := &bill.Invoice{
		Code: "123TEST",
		Tax: &bill.Tax{
			PricesInclude: tax.CategoryVAT,
		},
		Supplier: &org.Party{
			TaxID: &tax.Identity{
				Country: "ES",
				Code:    "B98602642",
			},
		},
		Customer: &org.Party{
			TaxID: &tax.Identity{
				Country: "ES",
				Code:    "54387763P",
			},
		},
		IssueDate: cal.MakeDate(2022, 6, 13),
		Lines: []*bill.Line{
			{
				Quantity: num.MakeAmount(99999, 3),
				Item: &org.Item{
					Name:  "Test Item",
					Price: num.NewAmount(5178, 2),
				},
				Taxes: tax.Set{
					{
						Category: "VAT",
						Percent:  num.NewPercentage(6, 2),
					},
				},
			},
		},
	}

	require.NoError(t, i.Calculate())

	i2, err := kamino.Clone(i)
	require.NoError(t, err)
	require.NoError(t, i2.RemoveIncludedTaxes())

	//data, _ := json.MarshalIndent(i2, "", "  ")
	//t.Log(string(data))

	assert.Empty(t, i2.Tax.PricesInclude)
	l0 := i2.Lines[0]
	assert.Equal(t, "48.8491", l0.Item.Price.String())
	assert.Equal(t, "4884.8612", l0.Sum.String())

	assert.Equal(t, "4884.86", i2.Totals.Total.String())
	assert.Equal(t, i.Totals.Total.String(), i2.Totals.Total.String())
	assert.Equal(t, i.Totals.Tax.String(), i2.Totals.Tax.String())
	assert.Equal(t, i.Totals.Payable.String(), i2.Totals.Payable.String())
}

func TestRemoveIncludedTaxItemListPrice(t *testing.T) {
	inv := baseInvoice(t,
		&bill.Line{
			Quantity: num.MakeAmount(7, 0),
			Item: &org.Item{
				Name:     "Item",
				List:     num.NewAmount(1234, 2),
				Discount: num.NewAmount(17, 2),
				Per:      num.NewAmount(2, 0),
			},
			Taxes: tax.Set{{Category: tax.CategoryVAT, Rate: tax.RateGeneral}},
		},
		&bill.Line{
			Quantity: num.MakeAmount(1, 0),
			Item:     &org.Item{Name: "Group"},
			Breakdown: []*bill.SubLine{
				{
					Quantity: num.MakeAmount(3, 0),
					Item: &org.Item{
						Name:     "Part",
						List:     num.NewAmount(777, 2),
						Discount: num.NewAmount(55, 2),
					},
				},
			},
			Taxes: tax.Set{{Category: tax.CategoryVAT, Rate: tax.RateGeneral}},
		},
	)
	inv.Tax = &bill.Tax{PricesInclude: tax.CategoryVAT}
	require.NoError(t, inv.Calculate())
	payable := inv.Totals.Payable

	require.NoError(t, inv.RemoveIncludedTaxes())
	item := inv.Lines[0].Item
	assert.Nil(t, item.List)
	assert.Nil(t, item.Discount)
	assert.Equal(t, "2", item.Per.String())
	sub := inv.Lines[1].Breakdown[0].Item
	assert.Nil(t, sub.List)
	assert.Nil(t, sub.Discount)
	assert.Equal(t, payable.String(), inv.Totals.Payable.String())

	// Prices remain unchanged when calculated again
	price := item.Price.String()
	subPrice := sub.Price.String()
	require.NoError(t, inv.Calculate())
	assert.Equal(t, price, item.Price.String())
	assert.Equal(t, subPrice, sub.Price.String())
	assert.Equal(t, payable.String(), inv.Totals.Payable.String())
}

func TestRemoveIncludedTaxUncalculatedLines(t *testing.T) {
	t.Run("list price only", func(t *testing.T) {
		inv := baseInvoice(t, &bill.Line{
			Quantity: num.MakeAmount(1, 0),
			Item:     &org.Item{Name: "Item", List: num.NewAmount(1210, 2)},
			Taxes:    tax.Set{{Category: tax.CategoryVAT, Percent: num.NewPercentage(21, 2)}},
		})
		inv.Tax = &bill.Tax{PricesInclude: tax.CategoryVAT}
		inv.Totals = &bill.Totals{Sum: num.MakeAmount(1210, 2)}
		require.NoError(t, inv.RemoveIncludedTaxes())
		assert.Nil(t, inv.Lines[0].Item.List)
		assert.Equal(t, "10.0000", inv.Lines[0].Item.Price.String())
		assert.Equal(t, "12.10", inv.Totals.Payable.String())
	})
	t.Run("list price only with line total", func(t *testing.T) {
		inv := baseInvoice(t, &bill.Line{
			Quantity: num.MakeAmount(1, 0),
			Item:     &org.Item{Name: "Item", List: num.NewAmount(1210, 2)},
			Total:    num.NewAmount(1210, 2),
			Taxes:    tax.Set{{Category: tax.CategoryVAT, Percent: num.NewPercentage(21, 2)}},
		})
		inv.Tax = &bill.Tax{PricesInclude: tax.CategoryVAT}
		inv.Currency = currency.EUR
		inv.Totals = &bill.Totals{Sum: num.MakeAmount(1210, 2), Payable: num.MakeAmount(1210, 2)}
		require.NoError(t, inv.RemoveIncludedTaxes())
		assert.Nil(t, inv.Lines[0].Item.List)
		assert.Equal(t, "10.0000", inv.Lines[0].Item.Price.String())
		assert.Equal(t, "10.00", inv.Totals.Sum.String())
		assert.Equal(t, "12.10", inv.Totals.Payable.String())
	})
	t.Run("list price only in breakdown with line total", func(t *testing.T) {
		inv := baseInvoice(t, &bill.Line{
			Quantity: num.MakeAmount(1, 0),
			Item:     &org.Item{Name: "Group"},
			Breakdown: []*bill.SubLine{
				{
					Quantity: num.MakeAmount(1, 0),
					Item:     &org.Item{Name: "Part", List: num.NewAmount(1210, 2)},
				},
			},
			Total: num.NewAmount(1210, 2),
			Taxes: tax.Set{{Category: tax.CategoryVAT, Percent: num.NewPercentage(21, 2)}},
		})
		inv.Tax = &bill.Tax{PricesInclude: tax.CategoryVAT}
		inv.Currency = currency.EUR
		inv.Totals = &bill.Totals{Sum: num.MakeAmount(1210, 2), Payable: num.MakeAmount(1210, 2)}
		require.NoError(t, inv.RemoveIncludedTaxes())
		sub := inv.Lines[0].Breakdown[0].Item
		assert.Nil(t, sub.List)
		assert.Equal(t, "10.0000", sub.Price.String())
		assert.Equal(t, "10.0000", inv.Lines[0].Item.Price.String())
		assert.Equal(t, "12.10", inv.Totals.Payable.String())
	})
	t.Run("no price", func(t *testing.T) {
		inv := baseInvoice(t, &bill.Line{
			Quantity: num.MakeAmount(1, 0),
			Item:     &org.Item{Name: "Item"},
			Breakdown: []*bill.SubLine{
				{Quantity: num.MakeAmount(1, 0), Item: &org.Item{Name: "Part"}},
			},
			Taxes: tax.Set{{Category: tax.CategoryVAT, Percent: num.NewPercentage(21, 2)}},
		})
		inv.Tax = &bill.Tax{PricesInclude: tax.CategoryVAT}
		inv.Totals = &bill.Totals{Sum: num.MakeAmount(1210, 2)}
		require.NotPanics(t, func() {
			require.NoError(t, inv.RemoveIncludedTaxes())
		})
		assert.Nil(t, inv.Lines[0].Item.Price)
	})
}

func TestCalculateTotalsWithFractions(t *testing.T) {
	i := &bill.Invoice{
		Code: "123TEST",
		Supplier: &org.Party{
			TaxID: &tax.Identity{
				Country: "ES",
				Code:    "B98602642",
			},
		},
		Customer: &org.Party{
			TaxID: &tax.Identity{
				Country: "ES",
				Code:    "54387763P",
			},
		},
		IssueDate: cal.MakeDate(2022, 6, 13),
		Lines: []*bill.Line{
			{
				Quantity: num.MakeAmount(2010, 2),
				Item: &org.Item{
					Name:  "Test Item",
					Price: num.NewAmount(305, 2),
				},
				Taxes: tax.Set{
					{
						Category: "VAT",
						Percent:  num.NewPercentage(230, 3),
					},
				},
			},
			{
				Quantity: num.MakeAmount(2010, 2),
				Item: &org.Item{
					Name:  "Test Item 2",
					Price: num.NewAmount(305, 2),
				},
				Taxes: tax.Set{
					{
						Category: "VAT",
						Percent:  num.NewPercentage(230, 3),
					},
				},
			},
		},
	}

	require.NoError(t, i.Calculate())

	//data, _ := json.MarshalIndent(i, "", "  ")
	//t.Log(string(data))

	l0 := i.Lines[0]
	assert.Equal(t, "3.05", l0.Item.Price.String())
	assert.Equal(t, "61.31", l0.Sum.String())
	assert.Equal(t, "122.61", i.Totals.Total.String())
}

func TestApplyCustomerRates(t *testing.T) {
	t.Run("missing customer", func(t *testing.T) {
		lines := []*bill.Line{
			{
				Quantity: num.MakeAmount(1, 0),
				Item: &org.Item{
					Name:  "Test Item",
					Price: num.NewAmount(100000, 2),
				},
				Taxes: tax.Set{
					{
						Category: "VAT",
						Percent:  num.NewPercentage(21, 2),
					},
				},
			},
		}
		inv := baseInvoice(t, lines...)
		inv.SetTags(tax.TagCustomerRates)
		inv.Customer = nil
		require.NoError(t, inv.Calculate())
		assert.Empty(t, inv.Lines[0].Taxes[0].Country)
	})
	t.Run("missing customer tax ID", func(t *testing.T) {
		lines := []*bill.Line{
			{
				Quantity: num.MakeAmount(1, 0),
				Item: &org.Item{
					Name:  "Test Item",
					Price: num.NewAmount(100000, 2),
				},
				Taxes: tax.Set{
					{
						Category: "VAT",
						Percent:  num.NewPercentage(21, 2),
					},
				},
			},
		}
		inv := baseInvoice(t, lines...)
		inv.SetTags(tax.TagCustomerRates)
		inv.Customer.TaxID = nil
		require.NoError(t, inv.Calculate())
		assert.Empty(t, inv.Lines[0].Taxes[0].Country)
	})
	t.Run("regular customer rates", func(t *testing.T) {
		lines := []*bill.Line{
			{
				Quantity: num.MakeAmount(1, 0),
				Item: &org.Item{
					Name:  "Test Item",
					Price: num.NewAmount(100000, 2),
				},
				Taxes: tax.Set{
					{
						Category: "VAT",
						Percent:  num.NewPercentage(21, 2),
					},
				},
			},
		}
		inv := baseInvoice(t, lines...)
		inv.SetTags(tax.TagCustomerRates)
		inv.Customer.TaxID.Country = "PT"
		inv.Discounts = []*bill.Discount{
			{
				Reason:  "Testing",
				Percent: num.NewPercentage(10, 2),
				Taxes: tax.Set{
					{
						Category: "VAT",
						Percent:  num.NewPercentage(21, 2),
					},
				},
			},
		}
		inv.Charges = []*bill.Charge{
			{
				Reason:  "Testing",
				Percent: num.NewPercentage(5, 2),
				Taxes: tax.Set{
					{
						Category: "VAT",
						Percent:  num.NewPercentage(21, 2),
					},
				},
			},
		}

		require.NoError(t, inv.Calculate())
		assert.Equal(t, "PT", inv.Lines[0].Taxes[0].Country.String())
		assert.Equal(t, "PT", inv.Discounts[0].Taxes[0].Country.String())
		assert.Equal(t, "PT", inv.Charges[0].Taxes[0].Country.String())
	})
}

func TestInvoiceCalculate(t *testing.T) {
	i := &bill.Invoice{
		Code: "123TEST",
		Tax: &bill.Tax{
			PricesInclude: tax.CategoryVAT,
		},
		Supplier: &org.Party{
			TaxID: &tax.Identity{
				Country: "ES",
				Code:    "B98602642",
			},
		},
		Customer: &org.Party{
			TaxID: &tax.Identity{
				Country: "ES",
				Code:    "54387763P",
			},
		},
		IssueDate: cal.MakeDate(2022, 6, 13),
		Lines: []*bill.Line{
			{
				Quantity: num.MakeAmount(10, 0),
				Item: &org.Item{
					Name:  "Test Item",
					Price: num.NewAmount(10000, 2),
				},
				Taxes: tax.Set{
					{
						Category: "VAT",
						Rate:     "general",
					},
				},
				Discounts: []*bill.LineDiscount{
					{
						Reason:  "Testing",
						Percent: num.NewPercentage(10, 2),
					},
				},
				Charges: []*bill.LineCharge{
					{
						Reason:  "Testing Charge",
						Percent: num.NewPercentage(5, 2),
					},
				},
			},
		},
		Payment: &bill.PaymentDetails{
			Advances: []*pay.Record{
				{
					Description: "Test Advance",
					Percent:     num.NewPercentage(30, 2), // 30%
				},
			},
		},
	}

	require.NoError(t, i.Calculate())
	assert.Equal(t, i.Totals.Sum.String(), "950.00")
	assert.Equal(t, i.Totals.Total.String(), "785.12")
	assert.Equal(t, i.Totals.Tax.String(), "164.88")
	assert.Equal(t, i.Totals.TotalWithTax.String(), "950.00")
	assert.Equal(t, i.Payment.Advances[0].Amount.String(), "285.00")
	assert.Equal(t, i.Totals.Advances.String(), "285.00")
	assert.Equal(t, i.Totals.Payable.String(), "950.00")
	assert.Equal(t, i.Totals.Due.String(), "665.00")
	assert.False(t, i.Totals.Paid())
}

func TestCalculateInverted(t *testing.T) {
	i := &bill.Invoice{
		Code: "123TEST",
		Tax: &bill.Tax{
			PricesInclude: tax.CategoryVAT,
		},
		Supplier: &org.Party{
			TaxID: &tax.Identity{
				Country: "ES",
				Code:    "B98602642",
			},
		},
		Customer: &org.Party{
			TaxID: &tax.Identity{
				Country: "ES",
				Code:    "54387763P",
			},
		},
		IssueDate: cal.MakeDate(2022, 6, 13),
		Lines: []*bill.Line{
			{
				Quantity: num.MakeAmount(10, 0),
				Item: &org.Item{
					Name:  "Test Item",
					Price: num.NewAmount(10000, 2),
				},
				Taxes: tax.Set{
					{
						Category: "VAT",
						Rate:     "general",
					},
				},
				Discounts: []*bill.LineDiscount{
					{
						Reason: "Testing",
						Amount: num.MakeAmount(10000, 2),
					},
				},
				Charges: []*bill.LineCharge{
					{
						Reason: "Testing Charge",
						Amount: num.MakeAmount(5000, 2),
					},
				},
			},
		},
		Payment: &bill.PaymentDetails{
			Advances: []*pay.Record{
				{
					Description: "Test Advance",
					Amount:      num.MakeAmount(25000, 2),
				},
			},
		},
	}

	require.NoError(t, i.Calculate())
	assert.Equal(t, i.Totals.Sum.String(), "950.00")
	assert.Equal(t, i.Totals.Due.String(), "700.00")

	require.NoError(t, i.Invert())
	assert.Equal(t, i.Totals.Sum.String(), "-950.00")
	assert.Equal(t, i.Totals.Due.String(), "-700.00")
}

func TestInvertWithBypassTag(t *testing.T) {
	i := &bill.Invoice{}
	i.SetTags(tax.TagBypass)

	err := i.Invert()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "bypass")
}

func TestCalculateWithInformativeCharge(t *testing.T) {
	// An informative charge, such as a stamp duty the supplier absorbs,
	// is calculated and kept on the document but never reaches the totals.
	inv := baseInvoiceWithLines(t)
	require.NoError(t, inv.Calculate())
	total := inv.Totals.Total.String()
	payable := inv.Totals.Payable.String()
	taxTotal := inv.Totals.Tax.String()

	inv.Charges = []*bill.Charge{
		{
			Key:         bill.ChargeKeyStampDuty,
			Informative: true,
			Amount:      num.MakeAmount(200, 2),
		},
	}
	require.NoError(t, inv.Calculate())
	require.NoError(t, rules.Validate(inv))

	assert.Equal(t, 1, inv.Charges[0].Index)
	assert.Equal(t, "2.00", inv.Charges[0].Amount.String())
	assert.Nil(t, inv.Totals.Charge, "informative charges do not produce a charge total")
	assert.Equal(t, total, inv.Totals.Total.String())
	assert.Equal(t, taxTotal, inv.Totals.Tax.String())
	assert.Equal(t, payable, inv.Totals.Payable.String())

	// Mixed with a regular charge, only the regular one counts.
	inv.Charges = append(inv.Charges, &bill.Charge{
		Key:    bill.ChargeKeyDelivery,
		Amount: num.MakeAmount(1000, 2),
	})
	require.NoError(t, inv.Calculate())
	require.NotNil(t, inv.Totals.Charge)
	assert.Equal(t, "10.00", inv.Totals.Charge.String())
	assert.Equal(t, "2.00", inv.Charges[0].Amount.String())

	data, err := json.Marshal(inv.Charges[0])
	require.NoError(t, err)
	assert.Contains(t, string(data), `"informative":true`)
}

func TestInvertWithTopLevelChargesAndDiscounts(t *testing.T) {
	// Exercises the top-level Charges and Discounts inversion paths
	// in Invoice.Invert which the other tests don't cover.
	inv := baseInvoiceWithLines(t)
	inv.Discounts = []*bill.Discount{
		{
			Reason: "Top-level discount",
			Amount: num.MakeAmount(10000, 2),
		},
	}
	inv.Charges = []*bill.Charge{
		{
			Reason: "Top-level charge",
			Amount: num.MakeAmount(5000, 2),
		},
	}

	require.NoError(t, inv.Calculate())
	sumBefore := inv.Totals.Sum.String()
	require.NoError(t, inv.Invert())

	assert.Equal(t, "-"+sumBefore, inv.Totals.Sum.String(),
		"totals sum should be inverted")
	assert.Equal(t, "-100.00", inv.Discounts[0].Amount.String())
	assert.Equal(t, "-50.00", inv.Charges[0].Amount.String())
}

func TestInvertWithTaxBase(t *testing.T) {
	inv := baseInvoiceWithLines(t)
	inv.Tax = nil
	inv.Lines[0].Taxes[0].Base = num.NewAmount(80000, 2)

	require.NoError(t, inv.Calculate())
	assert.Equal(t, "168.00", inv.Totals.Tax.String())
	require.NoError(t, inv.Invert())

	assert.Equal(t, "-800.00", inv.Lines[0].Taxes[0].Base.String())
	assert.Equal(t, "-168.00", inv.Totals.Tax.String())
}

func TestCalculateWithDiscountTaxBase(t *testing.T) {
	inv := baseInvoiceWithLines(t)
	inv.Tax = nil
	inv.Lines[0].Taxes[0].Base = num.NewAmount(80000, 2)
	inv.Discounts = []*bill.Discount{
		{
			Reason: "Discount",
			Amount: num.MakeAmount(10000, 2),
			Taxes: tax.Set{
				{
					Category: "VAT",
					Rate:     "general",
					Base:     num.NewAmount(8000, 2),
				},
			},
		},
	}

	require.NoError(t, inv.Calculate())
	assert.Equal(t, "720.00", inv.Totals.Taxes.Categories[0].Rates[0].Base.String())
	assert.Equal(t, "151.20", inv.Totals.Tax.String())
}

func TestInvoiceEmpty(t *testing.T) {
	t.Run("clears lines, charges, discounts, totals", func(t *testing.T) {
		inv := baseInvoiceWithLines(t)
		inv.Discounts = []*bill.Discount{
			{Reason: "Test Discount", Amount: num.MakeAmount(1000, 2)},
		}
		inv.Charges = []*bill.Charge{
			{Reason: "Test Charge", Amount: num.MakeAmount(500, 2)},
		}
		inv.Payment = &bill.PaymentDetails{
			Advances: []*pay.Record{
				{Description: "Advance", Amount: num.MakeAmount(250, 2)},
			},
		}
		require.NoError(t, inv.Calculate())
		require.NotNil(t, inv.Totals)

		inv.Empty()

		assert.Empty(t, inv.Lines)
		assert.NotNil(t, inv.Lines, "should be empty slice, not nil")
		assert.Empty(t, inv.Charges)
		assert.Empty(t, inv.Discounts)
		assert.Nil(t, inv.Totals)
		assert.Empty(t, inv.Payment.Advances)
	})

	t.Run("safe with nil payment", func(t *testing.T) {
		inv := baseInvoiceWithLines(t)
		inv.Payment = nil
		assert.NotPanics(t, func() {
			inv.Empty()
		})
		assert.Empty(t, inv.Lines)
	})
}

func TestInvoiceUnmarshalJSON(t *testing.T) {
	t.Run("type mismatch returns error", func(t *testing.T) {
		// Malformed outer JSON fails in encoding/json before reaching the
		// method, but a well-formed object with a mistyped field propagates
		// through UnmarshalJSON's inner alias unmarshal.
		inv := new(bill.Invoice)
		err := json.Unmarshal([]byte(`{"code": 42}`), inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "cannot unmarshal number")
	})

	t.Run("populates regime from supplier", func(t *testing.T) {
		// The migration path in UnmarshalJSON sets the regime from the
		// supplier's tax identity when the raw JSON omits it.
		raw := `{
			"type": "standard",
			"code": "ABC",
			"issue_date": "2025-01-01",
			"supplier": {
				"name": "Supplier",
				"tax_id": {"country": "ES", "code": "B98602642"}
			}
		}`
		inv := new(bill.Invoice)
		require.NoError(t, json.Unmarshal([]byte(raw), inv))
		assert.Equal(t, "ES", inv.Regime.Country.String())
	})

	t.Run("does not re-enter itself", func(t *testing.T) {
		// A self-re-entering UnmarshalJSON ends in a fatal stack overflow,
		// which takes the test binary down rather than failing here.
		inv := new(bill.Invoice)
		assert.NotPanics(t, func() {
			_ = json.Unmarshal([]byte(`{"code": "ABC"}`), inv)
		})
	})

	t.Run("alias sheds decoding methods", func(t *testing.T) {
		// UnmarshalJSON delegates through a defined type to shed itself. An
		// embedded field carrying its own JSON or text decoding puts a
		// method back on that type, and decoding re-enters it.
		type alias bill.Invoice
		typ := reflect.TypeOf(new(alias))
		for _, method := range []string{"UnmarshalJSON", "UnmarshalJSONFrom", "UnmarshalText"} {
			_, ok := typ.MethodByName(method)
			assert.False(t, ok, "alias promotes %s from an embedded field", method)
		}
	})
}

func TestInvoiceForUnknownRegime(t *testing.T) {
	lines := []*bill.Line{
		{
			Quantity: num.MakeAmount(32, 0),
			Item: &org.Item{
				Name:  "Test Item",
				Price: num.NewAmount(4375, 2),
			},
			Taxes: tax.Set{
				{
					Category: "VAT",
					Percent:  num.NewPercentage(6, 2),
				},
			},
		},
	}
	inv := baseInvoice(t, lines...)

	// Set an undefined regime
	inv.Supplier.TaxID.Country = l10n.AD.Tax()
	assert.Nil(t, tax.RegimeDefFor(l10n.AD), "if Andorra is defined, change this to another country")

	assert.ErrorContains(t, inv.Calculate(), "currency: missing")
	inv.Currency = currency.USD
	require.NoError(t, inv.Calculate())
	require.NoError(t, rules.Validate(inv))
}

func TestInvoiceCanSign(t *testing.T) {
	t.Run("can sign with code", func(t *testing.T) {
		inv := baseInvoiceWithLines(t)
		inv.Code = "123TEST"
		require.NoError(t, inv.Calculate())
		assert.True(t, inv.CanSign())
	})

	t.Run("cannot sign without code", func(t *testing.T) {
		inv := baseInvoiceWithLines(t)
		inv.Code = ""
		require.NoError(t, inv.Calculate())
		assert.False(t, inv.CanSign())
	})

	t.Run("cannot sign with nil invoice", func(t *testing.T) {
		var inv *bill.Invoice
		assert.False(t, inv.CanSign())
	})
}

func TestNormalization(t *testing.T) {
	inv := baseInvoiceWithLines(t)
	inv.Series = " bar 2024 "
	inv.Code = " 123_Test "
	require.NoError(t, inv.Calculate())
	assert.Equal(t, cbc.Code("bar 2024"), inv.Series)
	assert.Equal(t, cbc.Code("123_Test"), inv.Code)
}

func TestValidation(t *testing.T) {
	t.Run("basic validation", func(t *testing.T) {
		inv := baseInvoiceWithLines(t)
		inv.Code = ""
		require.NoError(t, inv.Calculate())
		assert.NoError(t, rules.Validate(inv))
	})

	t.Run("supplier name", func(t *testing.T) {
		inv := baseInvoiceWithLines(t)
		inv.Supplier.Name = ""
		inv.Customer = nil // simplified
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		assert.ErrorContains(t, err, "supplier name is required")
	})

	t.Run("simplified", func(t *testing.T) {
		inv := baseInvoiceWithLines(t)
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
		assert.NotNil(t, inv.Customer)

		inv.SetTags(tax.TagSimplified)

		require.NoError(t, inv.Calculate())
		assert.NoError(t, rules.Validate(inv))
		assert.NotNil(t, inv.Customer) // just ignore simplified tag
	})

	t.Run("customer name and tax ID code", func(t *testing.T) {
		inv := baseInvoiceWithLines(t)
		inv.Supplier.TaxID = &tax.Identity{
			Country: "GB",
			Code:    "000472631",
		}
		inv.Customer.Name = ""
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		assert.ErrorContains(t, err, "customer name required when tax ID is set")

		inv.Customer.TaxID = nil
		require.NoError(t, inv.Calculate())
		err = rules.Validate(inv)
		assert.NoError(t, err)
	})

	t.Run("implied simplified without customer tax ID", func(t *testing.T) {
		inv := baseInvoiceWithLines(t)
		inv.Supplier.TaxID = &tax.Identity{
			Country: "GB",
			Code:    "000472631",
		}
		inv.Customer.TaxID = nil
		inv.Customer.Name = ""
		inv.Customer.Emails = append(inv.Customer.Emails, &org.Email{
			Address: "foo@example.com",
		})
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		assert.NoError(t, err)
	})

	t.Run("not simplified without customer name", func(t *testing.T) {
		inv := baseInvoiceWithLines(t)
		inv.Customer.Name = ""
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		assert.ErrorContains(t, err, "customer name required when tax ID is set")
	})

	t.Run("missing lines", func(t *testing.T) {
		inv := baseInvoice(t)
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		assert.ErrorContains(t, err, "lines are required without discounts or charges")
		assert.ErrorContains(t, err, "totals are required")
	})

	t.Run("missing line item prices", func(t *testing.T) {
		inv := baseInvoiceWithLines(t)
		inv.Lines[0].Item.Price = nil
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		assert.ErrorContains(t, err, "item price is required")
	})

	t.Run("tax point without value date", func(t *testing.T) {
		inv := baseInvoiceWithLines(t)
		inv.Tax.Point = tax.PointDelivery
		require.NoError(t, inv.Calculate())
		assert.NoError(t, rules.Validate(inv))
	})

	t.Run("tax point with value date rejected", func(t *testing.T) {
		inv := baseInvoiceWithLines(t)
		vd := cal.MakeDate(2022, 6, 20)
		inv.ValueDate = &vd
		inv.Tax.Point = tax.PointDelivery
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		assert.ErrorContains(t, err, "value date cannot be set when tax point is set")
	})

	t.Run("missing lines with charge", func(t *testing.T) {
		inv := baseInvoice(t)
		inv.Charges = []*bill.Charge{
			{
				Reason: "Testing",
				Amount: num.MakeAmount(1000, 2),
			},
		}
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		assert.NoError(t, err)
	})

	t.Run("with nil array entries", func(t *testing.T) {
		m := baseInvoiceWithLines(t)
		m.ExchangeRates = append(m.ExchangeRates, nil)
		m.Preceding = append(m.Preceding, nil)
		m.Lines = append(m.Lines, nil)
		m.Discounts = append(m.Discounts, nil)
		m.Charges = append(m.Charges, nil)
		m.Notes = append(m.Notes, nil)
		m.Complements = append(m.Complements, nil)
		m.Attachments = append(m.Attachments, nil)
		require.NoError(t, m.Calculate())
		assert.NoError(t, rules.Validate(m))
	})
}

func TestInvoiceTagsValidation(t *testing.T) {
	inv := baseInvoiceWithLines(t)
	inv.SetTags("reverse-charge")
	assert.NoError(t, inv.Calculate())

	inv.SetTags("invalid-tag")
	err := inv.Calculate()
	assert.ErrorContains(t, err, "'invalid-tag' undefined")
}

func TestInvoiceBypassTag(t *testing.T) {
	inv := baseInvoiceWithLines(t)
	assert.NoError(t, inv.Calculate())

	assert.Equal(t, "100.00", inv.Lines[0].Item.Price.String())
	assert.Equal(t, "1000.00", inv.Totals.Sum.String())

	inv.SetTags(tax.TagBypass)
	inv.Lines[0].Item.Price = num.NewAmount(10002, 2)
	require.NoError(t, inv.Calculate())

	assert.Equal(t, "100.02", inv.Lines[0].Item.Price.String())
	assert.Equal(t, "1000.00", inv.Totals.Sum.String())
}

func baseInvoiceWithLines(t *testing.T) *bill.Invoice {
	inv := baseInvoice(t,
		&bill.Line{
			Quantity: num.MakeAmount(10, 0),
			Item: &org.Item{
				Name:  "Test Item",
				Price: num.NewAmount(10000, 2),
			},
			Taxes: tax.Set{
				{
					Category: "VAT",
					Rate:     "general",
				},
			},
		},
	)
	return inv
}

func baseInvoice(t *testing.T, lines ...*bill.Line) *bill.Invoice {
	t.Helper()
	i := &bill.Invoice{
		Series:    "TEST",
		Code:      "00123",
		IssueDate: cal.MakeDate(2022, 6, 13),
		Tax: &bill.Tax{
			PricesInclude: tax.CategoryVAT,
		},
		Supplier: &org.Party{
			Name: "Test Supplier",
			TaxID: &tax.Identity{
				Country: "ES",
				Code:    "B98602642",
			},
		},
		Customer: &org.Party{
			Name: "Test Customer",
			TaxID: &tax.Identity{
				Country: "ES",
				Code:    "54387763P",
			},
		},
		Lines: lines,
	}
	return i
}

func TestInvoiceFromToEndpoint(t *testing.T) {
	t.Run("supplier→customer by default", func(t *testing.T) {
		inv := &bill.Invoice{
			Supplier: &org.Party{
				Endpoints: []*org.Endpoint{{URI: "gobl:supplier.example"}},
			},
			Customer: &org.Party{
				Endpoints: []*org.Endpoint{{URI: "gobl:customer.example"}},
			},
		}
		require.NotNil(t, inv.FromEndpoint())
		require.NotNil(t, inv.ToEndpoint())
		assert.Equal(t, "gobl:supplier.example", inv.FromEndpoint().URI.String())
		assert.Equal(t, "gobl:customer.example", inv.ToEndpoint().URI.String())
	})

	t.Run("self-billed inverts the direction", func(t *testing.T) {
		inv := &bill.Invoice{
			Supplier: &org.Party{
				Endpoints: []*org.Endpoint{{URI: "gobl:supplier.example"}},
			},
			Customer: &org.Party{
				Endpoints: []*org.Endpoint{{URI: "gobl:customer.example"}},
			},
		}
		inv.Tags.List = []cbc.Key{tax.TagSelfBilled}
		assert.Equal(t, "gobl:customer.example", inv.FromEndpoint().URI.String())
		assert.Equal(t, "gobl:supplier.example", inv.ToEndpoint().URI.String())
	})

	t.Run("missing party returns nil", func(t *testing.T) {
		inv := &bill.Invoice{
			Supplier: &org.Party{
				Endpoints: []*org.Endpoint{{URI: "gobl:supplier.example"}},
			},
		}
		assert.NotNil(t, inv.FromEndpoint())
		assert.Nil(t, inv.ToEndpoint(), "no customer means no destination endpoint")
	})

	t.Run("party without endpoints returns nil", func(t *testing.T) {
		inv := &bill.Invoice{
			Supplier: &org.Party{Name: "S"},
			Customer: &org.Party{Name: "C"},
		}
		assert.Nil(t, inv.FromEndpoint())
		assert.Nil(t, inv.ToEndpoint())
	})

	t.Run("nil invoice is a no-op", func(t *testing.T) {
		var inv *bill.Invoice
		assert.Nil(t, inv.FromEndpoint())
		assert.Nil(t, inv.ToEndpoint())
	})
}

func TestInvoiceJSONSchemaExtend(t *testing.T) {
	eg := `{
		"properties": {
			"$regime": {
				"$ref": "https://gobl.org/draft-0/tax/regime-code",
				"title": "Tax Regime"
			},
			"$addons": {
				"items": {
            		"$ref": "https://gobl.org/draft-0/tax/addon-list",
					"title": "Addons",
					"description": "Addons defines a list of keys used to identify tax addons that apply special\nnormalization, scenarios, and validation rules to a document."
				}
			},
			"uuid": {
				"type": "string",
				"format": "uuid",
				"title": "UUID",
				"description": "Universally Unique Identifier."
			},
			"type": {
				"$ref": "https://gobl.org/draft-0/cbc/key",
				"title": "Type",
		        "description": "Type of invoice document subject to the requirements of the local tax regime.",
        		"calculated": true
			}
		}
	}`
	js := new(jsonschema.Schema)
	require.NoError(t, json.Unmarshal([]byte(eg), js))

	inv := bill.Invoice{}
	inv.JSONSchemaExtend(js)

	assert.Equal(t, js.Properties.Len(), 4) // from this example

	t.Run("types", func(t *testing.T) {
		prop, ok := js.Properties.Get("type")
		require.True(t, ok)
		assert.Greater(t, len(prop.OneOf), 1)
		it := bill.InvoiceTypes[0]
		assert.Equal(t, it.Key.String(), prop.OneOf[0].Const)
	})

}
