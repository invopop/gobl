package bill_test

import (
	"encoding/json"
	"testing"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/pay"
	"github.com/invopop/gobl/regimes/br"
	"github.com/invopop/gobl/regimes/es"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Note: many calculation tests are distributed throughout this package.

func TestCalculate(t *testing.T) {
	t.Run("with round-then-sum rounding rule", func(t *testing.T) {
		inv := baseInvoice(t, &bill.Line{
			Quantity: num.MakeAmount(1, 0),
			Item: &org.Item{
				Name:  "test item 1",
				Price: num.NewAmount(942, 2),
			},
			Taxes: tax.Set{
				{
					Category: tax.CategoryVAT,
					Percent:  num.NewPercentage(24, 2),
				},
			},
		}, &bill.Line{
			Quantity: num.MakeAmount(1, 0),
			Item: &org.Item{
				Name:  "test item 2",
				Price: num.NewAmount(942, 2),
			},
			Taxes: tax.Set{
				{
					Category: tax.CategoryVAT,
					Percent:  num.NewPercentage(13, 2),
				},
			},
		})
		inv.Tax.PricesInclude = ""
		inv.Tax.Rounding = tax.RoundingRuleCurrency
		require.NoError(t, inv.Calculate())
		assert.Equal(t, "3.48", inv.Totals.Tax.String())

		inv.Tax.Rounding = tax.RoundingRulePrecise
		require.NoError(t, inv.Calculate())
		assert.Equal(t, "3.49", inv.Totals.Tax.String())
	})
	t.Run("with line errors", func(t *testing.T) {
		inv := baseInvoice(t, &bill.Line{
			Quantity: num.MakeAmount(1, 0),
			Item: &org.Item{
				Name:     "test item 1",
				Currency: "USD",
				Price:    num.NewAmount(942, 2),
			},
		})
		require.ErrorContains(t, inv.Calculate(), "lines: 0: item: no exchange rate found from 'USD' to 'EUR'")
	})
	t.Run("with preceding docs and taxes", func(t *testing.T) {
		inv := baseInvoiceWithLines(t)
		inv.Preceding = []*org.DocumentRef{
			{
				Code:      "ABC",
				IssueDate: cal.NewDate(2022, 11, 6),
				Currency:  currency.EUR,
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
			},
		}
		require.NoError(t, inv.Calculate())
		assert.Equal(t, "2.10", inv.Preceding[0].Tax.Sum.String())
	})
	t.Run("with nil preceding", func(t *testing.T) {
		inv := baseInvoiceWithLines(t)
		inv.Preceding = []*org.DocumentRef{nil}
		require.NoError(t, inv.Calculate())
	})

	t.Run("respect midnight issue time", func(t *testing.T) {
		inv := baseInvoiceWithLines(t)
		inv.IssueDate = cal.MakeDate(2022, 11, 6)
		inv.IssueTime = cal.NewTime(0, 0, 0)
		require.NoError(t, inv.Calculate())
		assert.Equal(t, "2022-11-06", inv.IssueDate.String())
		assert.Equal(t, "00:00:00", inv.IssueTime.String())
	})

	t.Run("with retained taxes", func(t *testing.T) {
		inv := baseInvoice(t, &bill.Line{
			Quantity: num.MakeAmount(1, 0),
			Item: &org.Item{
				Name:  "test item 1",
				Price: num.NewAmount(942, 2),
			},
			Taxes: tax.Set{
				{
					Category: tax.CategoryVAT,
					Percent:  num.NewPercentage(21, 2),
				},
				{
					Category: es.TaxCategoryIRPF,
					Percent:  num.NewPercentage(15, 2),
				},
			},
		})
		inv.Tax.PricesInclude = ""
		require.NoError(t, inv.Calculate())
		assert.Equal(t, "1.98", inv.Totals.Tax.String())
		assert.Equal(t, "1.41", inv.Totals.RetainedTax.String())
		assert.Equal(t, "9.99", inv.Totals.Payable.String())
	})

	t.Run("with advances and rounding", func(t *testing.T) {
		inv := baseInvoice(t, &bill.Line{
			Quantity: num.MakeAmount(1, 0),
			Item: &org.Item{
				Name:  "test item 1",
				Price: num.NewAmount(90005, 3),
			},
		})
		inv.Tax.PricesInclude = ""
		inv.Payment = &bill.PaymentDetails{
			Advances: []*pay.Record{
				{
					Amount: num.MakeAmount(9001, 2),
				},
			},
		}
		require.NoError(t, inv.Calculate())
		data, _ := json.MarshalIndent(inv.Totals, "", "  ")
		t.Logf("TOTALS: %s", string(data))
		assert.Equal(t, "90.01", inv.Totals.Payable.String())
		assert.Equal(t, "0.00", inv.Totals.Due.String())
	})

	t.Run("with precision advances, calculated twice", func(t *testing.T) {
		inv := baseInvoice(t, &bill.Line{
			Quantity: num.MakeAmount(1, 0),
			Item: &org.Item{
				Name:  "test item 1",
				Price: num.NewAmount(90005, 3),
			},
		})
		inv.Tax.PricesInclude = ""
		inv.Payment = &bill.PaymentDetails{
			Advances: []*pay.Record{
				{
					Amount: num.MakeAmount(900050, 4),
				},
			},
		}
		require.NoError(t, inv.Calculate())
		data, _ := json.MarshalIndent(inv.Totals, "", "  ")
		t.Logf("TOTALS: %s", string(data))
		assert.Equal(t, "90.01", inv.Totals.Advances.String())
		require.NoError(t, inv.Calculate())
		assert.Equal(t, "90.01", inv.Totals.Advances.String())
		assert.Equal(t, "90.01", inv.Totals.Payable.String())
		assert.Equal(t, "0.00", inv.Totals.Due.String())
	})

	t.Run("with retained taxes and advances", func(t *testing.T) {
		inv := baseInvoice(t, &bill.Line{
			Quantity: num.MakeAmount(1, 0),
			Item: &org.Item{
				Name:  "test item 1",
				Price: num.NewAmount(10000, 2),
			},
			Taxes: tax.Set{
				{
					Category: tax.CategoryVAT,
					Percent:  num.NewPercentage(21, 2),
				},
				{
					Category: es.TaxCategoryIRPF,
					Percent:  num.NewPercentage(15, 2),
				},
			},
		})
		inv.Payment = &bill.PaymentDetails{
			Advances: []*pay.Record{
				{
					Description: "Half paid",
					Percent:     num.NewPercentage(50, 2),
				},
			},
		}
		inv.Tax.PricesInclude = ""
		require.NoError(t, inv.Calculate())
		assert.Equal(t, "21.00", inv.Totals.Tax.String())
		assert.Equal(t, "15.00", inv.Totals.RetainedTax.String())
		assert.Equal(t, "106.00", inv.Totals.Payable.String())
		assert.Equal(t, "53.00", inv.Totals.Due.String())
	})

	t.Run("with advances and due dates", func(t *testing.T) {
		inv := baseInvoice(t, &bill.Line{
			Quantity: num.MakeAmount(1, 0),
			Item: &org.Item{
				Name:  "test item 1",
				Price: num.NewAmount(10000, 2),
			},
		})
		inv.Tax.PricesInclude = ""
		inv.Payment = &bill.PaymentDetails{
			Advances: []*pay.Record{
				{
					Amount: num.MakeAmount(4000, 2),
				},
			},
			Terms: &pay.Terms{
				DueDates: []*pay.DueDate{
					{
						Date:    cal.NewDate(2024, 2, 1),
						Percent: num.NewPercentage(100, 2),
					},
				},
			},
		}
		require.NoError(t, inv.Calculate())
		assert.Equal(t, "100.00", inv.Totals.Payable.String())
		assert.Equal(t, "60.00", inv.Totals.Due.String())
		assert.Equal(t, "60.00", inv.Payment.Terms.DueDates[0].Amount.String())
	})

	t.Run("fully paid with due dates", func(t *testing.T) {
		inv := baseInvoice(t, &bill.Line{
			Quantity: num.MakeAmount(1, 0),
			Item: &org.Item{
				Name:  "test item 1",
				Price: num.NewAmount(10000, 2),
			},
		})
		inv.Tax.PricesInclude = ""
		inv.Payment = &bill.PaymentDetails{
			Advances: []*pay.Record{
				{
					Percent: num.NewPercentage(100, 2),
				},
			},
			Terms: &pay.Terms{
				DueDates: []*pay.DueDate{
					{
						Date:    cal.NewDate(2024, 2, 1),
						Percent: num.NewPercentage(100, 2),
					},
				},
			},
		}
		require.NoError(t, inv.Calculate())
		assert.Equal(t, "0.00", inv.Totals.Due.String())
		assert.Nil(t, inv.Payment.Terms.DueDates[0].Amount)
		assert.NoError(t, rules.Validate(inv.Payment))
	})

	t.Run("with advance from taxes", func(t *testing.T) {
		inv := baseInvoice(t,
			&bill.Line{
				Quantity: num.MakeAmount(1, 0),
				Item: &org.Item{
					Name:  "room",
					Price: num.NewAmount(10000, 2),
				},
				Taxes: tax.Set{
					{
						Category: tax.CategoryVAT,
						Percent:  num.NewPercentage(21, 2),
						Ext:      tax.ExtensionsOf(cbc.CodeMap{"es-tbai-product": "services"}),
					},
				},
			},
			&bill.Line{
				Quantity: num.MakeAmount(1, 0),
				Item: &org.Item{
					Name:  "minibar",
					Price: num.NewAmount(1000, 2),
				},
				Taxes: tax.Set{
					{
						Category: tax.CategoryVAT,
						Percent:  num.NewPercentage(21, 2),
					},
				},
			},
		)
		inv.Tax.PricesInclude = ""
		inv.Payment = &bill.PaymentDetails{
			Advances: []*pay.Record{
				{
					Waiver:      "vat-refund",
					Description: "VAT refund",
					Taxes: []*tax.Filter{
						{
							Category: tax.CategoryVAT,
							Ext:      tax.ExtensionsOf(cbc.CodeMap{"es-tbai-product": "services"}),
						},
					},
				},
			},
			Terms: &pay.Terms{
				DueDates: []*pay.DueDate{
					{
						Date:    cal.NewDate(2024, 2, 1),
						Percent: num.NewPercentage(100, 2),
					},
				},
			},
		}
		require.NoError(t, inv.Calculate())
		assert.Equal(t, "23.10", inv.Totals.Tax.String())
		assert.Equal(t, "133.10", inv.Totals.Payable.String())
		assert.Equal(t, "21.00", inv.Payment.Advances[0].Amount.String())
		assert.Equal(t, "21.00", inv.Totals.Advances.String())
		assert.Equal(t, "112.10", inv.Totals.Due.String())
		assert.Equal(t, "112.10", inv.Payment.Terms.DueDates[0].Amount.String())
	})

	t.Run("with multiple informative taxes", func(t *testing.T) {
		inv := baseInvoice(t,
			&bill.Line{
				Quantity: num.MakeAmount(1, 0),
				Item: &org.Item{
					Name:  "test item 1",
					Price: num.NewAmount(10000, 2),
				},
				Taxes: tax.Set{
					{
						Category: br.TaxCategoryISS,
						Percent:  num.NewPercentage(50, 3),
					},
				},
			},
			&bill.Line{
				Quantity: num.MakeAmount(1, 0),
				Item: &org.Item{
					Name:  "test item 2",
					Price: num.NewAmount(10000, 2),
				},
				Taxes: tax.Set{
					{
						Category: br.TaxCategoryISS,
						Percent:  num.NewPercentage(30, 3),
					},
				},
			},
		)
		inv.Supplier.TaxID.Country = "BR"
		inv.Tax.PricesInclude = ""
		require.NoError(t, inv.Calculate())
		assert.Equal(t, "0.00", inv.Totals.Tax.String())
		assert.Equal(t, "200.00", inv.Totals.TotalWithTax.String())
		assert.Equal(t, "200.00", inv.Totals.Payable.String())
		if iss := inv.Totals.Taxes.Category(br.TaxCategoryISS); assert.NotNil(t, iss) {
			assert.Equal(t, "8.00", iss.Amount.String())
			assert.Equal(t, "5.00", iss.Rates[0].Amount.String())
			assert.Equal(t, "100.00", iss.Rates[0].Base.String())
			assert.Equal(t, "3.00", iss.Rates[1].Amount.String())
			assert.Equal(t, "100.00", iss.Rates[1].Base.String())
			assert.True(t, iss.Informative)
		}
	})

	t.Run("with a margin scheme", func(t *testing.T) {
		inv := baseInvoice(t, marginLine(num.MakeAmount(100000, 2), tax.KeyMarginArt))
		inv.Tax = nil
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))

		assert.Equal(t, "21%", inv.Lines[0].Taxes[0].Percent.String())
		rt := inv.Totals.Taxes.Category(tax.CategoryVAT).Rates[0]
		assert.Equal(t, tax.KeyMarginArt, rt.Key)
		assert.Equal(t, "1000.00", rt.Base.String())
		assert.Equal(t, "21%", rt.Percent.String())
		assert.True(t, rt.NoAmount)
		assert.Equal(t, "0.00", rt.Amount.String())
		assert.Equal(t, "0.00", inv.Totals.Taxes.Sum.String())
		assert.Equal(t, "0.00", inv.Totals.Tax.String())
		assert.Equal(t, inv.Totals.Total.String(), inv.Totals.TotalWithTax.String())
		assert.Equal(t, "1000.00", inv.Totals.Payable.String())
	})

	t.Run("with a margin scheme in a preceding document's taxes", func(t *testing.T) {
		prev := baseInvoice(t, marginLine(num.MakeAmount(100000, 2), tax.KeyMarginArt))
		prev.Tax = nil
		require.NoError(t, prev.Calculate())
		data, err := json.Marshal(prev.Totals.Taxes)
		require.NoError(t, err)
		pt := new(tax.Total)
		require.NoError(t, json.Unmarshal(data, pt))

		inv := baseInvoiceWithLines(t)
		inv.Preceding = []*org.DocumentRef{
			{
				Code:      "ABC",
				IssueDate: cal.NewDate(2022, 11, 6),
				Tax:       pt,
			},
		}
		require.NoError(t, inv.Calculate())
		rt := inv.Preceding[0].Tax.Category(tax.CategoryVAT).Rates[0]
		assert.Equal(t, "21%", rt.Percent.String())
		assert.Equal(t, "0.00", rt.Amount.String())
		assert.Equal(t, "0.00", inv.Preceding[0].Tax.Sum.String())
	})
}

func marginLine(price num.Amount, key cbc.Key) *bill.Line {
	return &bill.Line{
		Quantity: num.MakeAmount(1, 0),
		Item: &org.Item{
			Name:  "Second-hand item",
			Price: &price,
		},
		Taxes: tax.Set{
			{
				Category: tax.CategoryVAT,
				Key:      key,
				Percent:  num.NewPercentage(21, 2),
			},
		},
	}
}

func TestRemoveIncludedTaxes(t *testing.T) {
	t.Run("no included tax", func(t *testing.T) {
		inv := baseInvoiceWithLines(t)
		inv.Tax = nil
		require.NoError(t, inv.Calculate())
		require.NoError(t, inv.RemoveIncludedTaxes())
	})

	t.Run("with currency rounding", func(t *testing.T) {
		inv := baseInvoiceWithLines(t)
		inv.Tax = &bill.Tax{
			PricesInclude: tax.CategoryVAT,
		}
		require.NoError(t, inv.Calculate())
		require.NoError(t, inv.RemoveIncludedTaxes())
		assert.Equal(t, "826.45", inv.Totals.Sum.String())
		assert.Equal(t, "173.55", inv.Totals.Tax.String())
		assert.Equal(t, "1000.00", inv.Totals.Payable.String())
	})

	t.Run("with currency rounding rule", func(t *testing.T) {
		lines := make([]*bill.Line, 12)
		for i := range lines {
			lines[i] = &bill.Line{
				Quantity: num.MakeAmount(1, 0),
				Item: &org.Item{
					Name:  "Room rate",
					Price: num.NewAmount(12500, 2),
				},
				Taxes: tax.Set{
					{
						Category: tax.CategoryVAT,
						Percent:  num.NewPercentage(6, 2),
					},
				},
			}
		}
		inv := baseInvoice(t, lines...)
		inv.Tax.Rounding = tax.RoundingRuleCurrency
		require.NoError(t, inv.Calculate())
		require.NoError(t, inv.RemoveIncludedTaxes())

		// The rounding rule was set on the document itself, so it is kept
		// and the amounts stay within the currency's precision. The tax no
		// longer matches the original exactly, and the difference is carried
		// in the totals' rounding amount.
		assert.Equal(t, tax.RoundingRuleCurrency, inv.Tax.Rounding)
		assert.Equal(t, "117.9245", inv.Lines[0].Item.Price.String())
		assert.Equal(t, "117.92", inv.Lines[0].Total.String())
		assert.Equal(t, "1415.04", inv.Totals.Sum.String())
		assert.Equal(t, "1415.04", inv.Totals.Total.String())
		assert.Equal(t, "84.90", inv.Totals.Tax.String())
		assert.Equal(t, "1499.94", inv.Totals.TotalWithTax.String())
		require.NotNil(t, inv.Totals.Rounding)
		assert.Equal(t, "0.06", inv.Totals.Rounding.String())
		assert.Equal(t, "1500.00", inv.Totals.Payable.String())
		rt := inv.Totals.Taxes.Categories[0].Rates[0]
		assert.Equal(t, "1415.04", rt.Base.String())
		assert.Equal(t, "84.90", rt.Amount.String())
	})

	t.Run("with currency rounding rule from the regime", func(t *testing.T) {
		lines := make([]*bill.Line, 12)
		for i := range lines {
			lines[i] = &bill.Line{
				Quantity: num.MakeAmount(1, 0),
				Item: &org.Item{
					Name:  "Room rate",
					Price: num.NewAmount(12500, 2),
				},
				Taxes: tax.Set{
					{
						Category: tax.CategoryVAT,
						Percent:  num.NewPercentage(6, 2),
					},
				},
			}
		}
		inv := baseInvoice(t, lines...)
		// Greece is the only regime that defaults to currency rounding.
		inv.Supplier.TaxID = &tax.Identity{Country: "EL", Code: "177472438"}
		inv.Customer = nil
		require.NoError(t, inv.Calculate())
		require.Equal(t, tax.RoundingRuleCurrency, inv.RegimeDef().GetRoundingRule(),
			"the fixture regime is expected to default to currency rounding")
		require.NoError(t, inv.RemoveIncludedTaxes())

		// The rule was only inherited from the regime, so it moves to precise
		// in order to maintain the original tax amounts.
		assert.Equal(t, tax.RoundingRulePrecise, inv.Tax.Rounding)
		assert.Equal(t, "117.9245", inv.Lines[0].Item.Price.String())
		assert.Equal(t, "1415.09", inv.Totals.Sum.String())
		assert.Equal(t, "1415.09", inv.Totals.Total.String())
		assert.Equal(t, "84.91", inv.Totals.Tax.String())
		assert.Equal(t, "1500.00", inv.Totals.TotalWithTax.String())
		assert.Equal(t, "1500.00", inv.Totals.Payable.String())
		assert.Nil(t, inv.Totals.Rounding, "no rounding adjustment needed")
		rt := inv.Totals.Taxes.Categories[0].Rates[0]
		assert.Equal(t, "1415.09", rt.Base.String())
		assert.Equal(t, "84.91", rt.Amount.String())
	})

	t.Run("with the tax bypass tag", func(t *testing.T) {
		inv := baseInvoiceWithLines(t)
		inv.SetTags(tax.TagBypass)
		require.NoError(t, inv.Calculate())

		require.NoError(t, inv.RemoveIncludedTaxes())
		assert.Equal(t, tax.CategoryVAT, inv.Tax.PricesInclude,
			"nothing should be removed")
	})

	t.Run("without any lines", func(t *testing.T) {
		inv := baseInvoice(t)
		require.NoError(t, inv.RemoveIncludedTaxes())
		assert.Nil(t, inv.Totals)
	})

	t.Run("that cannot be calculated", func(t *testing.T) {
		inv := baseInvoiceWithLines(t)
		inv.Supplier = nil
		assert.Error(t, inv.RemoveIncludedTaxes())
	})

	t.Run("maintains the amount payable with retained taxes", func(t *testing.T) {
		lines := make([]*bill.Line, 10)
		for i := range lines {
			lines[i] = &bill.Line{
				Quantity: num.MakeAmount(1, 0),
				Item: &org.Item{
					Name:  "Service",
					Price: num.NewAmount(193, 2),
				},
				Taxes: tax.Set{
					{
						Category: tax.CategoryVAT,
						Rate:     tax.RateGeneral,
					},
					{
						Category: es.TaxCategoryIRPF,
						Rate:     "pro",
					},
				},
			}
		}
		inv := baseInvoice(t, lines...)
		inv.Tax.Rounding = tax.RoundingRuleCurrency
		require.NoError(t, inv.Calculate())
		payable := inv.Totals.Payable

		require.NoError(t, inv.RemoveIncludedTaxes())

		assert.Equal(t, payable.String(), inv.Totals.Payable.String())
	})

	t.Run("maintains a rounding total provided externally", func(t *testing.T) {
		inv := baseInvoiceWithLines(t)
		rnd := num.MakeAmount(-5, 2)
		inv.Totals = &bill.Totals{Rounding: &rnd}
		require.NoError(t, inv.Calculate())
		payable := inv.Totals.Payable

		require.NoError(t, inv.RemoveIncludedTaxes())

		require.NotNil(t, inv.Totals.Rounding)
		assert.Equal(t, "-0.05", inv.Totals.Rounding.String())
		assert.Equal(t, payable.String(), inv.Totals.Payable.String())
	})

	t.Run("without having been calculated", func(t *testing.T) {
		inv := baseInvoiceWithLines(t)
		require.NoError(t, inv.RemoveIncludedTaxes())
		assert.Equal(t, "826.45", inv.Totals.Sum.String())
	})

	t.Run("with totals that hold only a rounding amount", func(t *testing.T) {
		inv := baseInvoiceWithLines(t)
		rnd := num.MakeAmount(-5, 2)
		inv.Totals = &bill.Totals{Rounding: &rnd}

		require.NoError(t, inv.RemoveIncludedTaxes())

		// Totals carrying nothing the calculator produces cannot be used to
		// maintain the amount payable: reading a zero from them would invent a
		// rounding amount the size of the invoice.
		assert.Equal(t, "826.45", inv.Totals.Sum.String())
		assert.Equal(t, "-0.05", inv.Totals.Rounding.String())
		assert.Equal(t, "999.95", inv.Totals.Payable.String())
	})

	t.Run("with totals that hold only an amount payable", func(t *testing.T) {
		inv := baseInvoiceWithLines(t)
		inv.Totals = &bill.Totals{Payable: num.MakeAmount(50000, 2)}

		require.NoError(t, inv.RemoveIncludedTaxes())

		// A payable that no line supports is not a baseline to preserve, and
		// keeping it would invent the difference as a rounding amount.
		assert.Equal(t, "826.45", inv.Totals.Sum.String())
		assert.Equal(t, "1000.00", inv.Totals.Payable.String())
		assert.Nil(t, inv.Totals.Rounding)
	})

	t.Run("from discounts", func(t *testing.T) {
		inv := baseInvoiceWithLines(t)
		inv.Discounts = []*bill.Discount{
			{
				Amount: num.MakeAmount(1000, 2),
				Reason: "testing",
				Taxes: tax.Set{
					{
						Category: tax.CategoryVAT,
						Rate:     "general",
					},
				},
			},
		}
		require.NoError(t, inv.Calculate())
		require.NoError(t, inv.RemoveIncludedTaxes())
		assert.Equal(t, "8.26", inv.Totals.Discount.String())
	})

	t.Run("from charges", func(t *testing.T) {
		inv := baseInvoiceWithLines(t)
		inv.Charges = []*bill.Charge{
			{
				Amount: num.MakeAmount(1000, 2),
				Reason: "testing",
				Taxes: tax.Set{
					{
						Category: tax.CategoryVAT,
						Rate:     "general",
					},
				},
			},
		}
		require.NoError(t, inv.Calculate())
		require.NoError(t, inv.RemoveIncludedTaxes())
		assert.Equal(t, "8.26", inv.Totals.Charge.String())
	})

	t.Run("keeps margin scheme prices", func(t *testing.T) {
		marginTaxes := func() tax.Set {
			return tax.Set{
				{
					Category: tax.CategoryVAT,
					Key:      tax.KeyMarginSecondHand,
					Percent:  num.NewPercentage(21, 2),
				},
			}
		}
		build := func() *bill.Invoice {
			inv := baseInvoice(t,
				marginLine(num.MakeAmount(12100, 2), tax.KeyMarginSecondHand),
				&bill.Line{
					Quantity: num.MakeAmount(1, 0),
					Item: &org.Item{
						Name:  "Repair service",
						Price: num.NewAmount(12100, 2),
					},
					Taxes: tax.Set{
						{
							Category: tax.CategoryVAT,
							Rate:     tax.RateGeneral,
						},
					},
				},
			)
			inv.Discounts = []*bill.Discount{
				{
					Reason: "loyalty",
					Amount: num.MakeAmount(1000, 2),
					Taxes:  marginTaxes(),
				},
			}
			inv.Charges = []*bill.Charge{
				{
					Key:    bill.ChargeKeyDelivery,
					Amount: num.MakeAmount(1000, 2),
					Taxes:  marginTaxes(),
				},
			}
			require.NoError(t, inv.Calculate())
			assert.Equal(t, "21.00", inv.Totals.Tax.String())
			assert.Equal(t, "242.00", inv.Totals.Payable.String())
			return inv
		}
		check := func(t *testing.T, inv *bill.Invoice) {
			t.Helper()
			require.NoError(t, inv.RemoveIncludedTaxes())
			assert.Equal(t, "121.00", inv.Lines[0].Item.Price.String())
			assert.Equal(t, "100.0000", inv.Lines[1].Item.Price.String())
			assert.Equal(t, "10.00", inv.Discounts[0].Amount.String())
			assert.Equal(t, "10.00", inv.Charges[0].Amount.String())
			assert.Equal(t, "221.00", inv.Totals.Sum.String())
			assert.Equal(t, "21.00", inv.Totals.Tax.String())
			assert.Equal(t, "242.00", inv.Totals.Payable.String())
			assert.Nil(t, inv.Totals.Rounding)
			rt := inv.Totals.Taxes.Category(tax.CategoryVAT).Rates[0]
			assert.Equal(t, "121.00", rt.Base.String())
			assert.Equal(t, "21%", rt.Percent.String())
			assert.Equal(t, "0.00", rt.Amount.String())
		}

		t.Run("after calculating", func(t *testing.T) {
			check(t, build())
		})

		t.Run("with the combo's own country", func(t *testing.T) {
			// The document's regime has no VAT, so the key definition
			// must come from the combo's country, as in the calculation.
			inv := baseInvoice(t, marginLine(num.MakeAmount(12100, 2), tax.KeyMarginSecondHand))
			inv.Supplier.TaxID = &tax.Identity{Country: "US"}
			inv.Lines[0].Taxes[0].Country = "DE"
			require.NoError(t, inv.Calculate())
			require.NoError(t, inv.RemoveIncludedTaxes())
			assert.Equal(t, "121.00", inv.Lines[0].Item.Price.String())
			assert.Equal(t, "121.00", inv.Totals.Payable.String())
			assert.Nil(t, inv.Totals.Rounding)
		})

		t.Run("after parsing without recalculating", func(t *testing.T) {
			// The combos of a parsed document were not prepared by a
			// calculation, so the key definition comes from the regime.
			data, err := json.Marshal(build())
			require.NoError(t, err)
			inv := new(bill.Invoice)
			require.NoError(t, json.Unmarshal(data, inv))
			check(t, inv)
		})
	})
}

func TestRemoveIncludedTaxesRecalculate(t *testing.T) {
	vat16 := func() tax.Set {
		return tax.Set{
			{
				Category: tax.CategoryVAT,
				Percent:  num.NewPercentage(16, 2),
			},
		}
	}
	line := func(price num.Amount) *bill.Line {
		return &bill.Line{
			Quantity: num.MakeAmount(1, 0),
			Item: &org.Item{
				Name:  "Test Item",
				Price: &price,
			},
			Taxes: vat16(),
		}
	}
	assertIdempotent := func(t *testing.T, inv *bill.Invoice, payable string) {
		t.Helper()
		require.NoError(t, inv.Calculate())
		require.NoError(t, inv.RemoveIncludedTaxes())
		first := *inv.Totals
		assert.Equal(t, payable, first.TotalWithTax.String())
		assert.Equal(t, payable, first.Payable.String())

		require.NoError(t, inv.Calculate())
		assert.Equal(t, first.Sum.String(), inv.Totals.Sum.String())
		assert.Equal(t, first.Total.String(), inv.Totals.Total.String())
		assert.Equal(t, first.Tax.String(), inv.Totals.Tax.String())
		assert.Equal(t, first.TotalWithTax.String(), inv.Totals.TotalWithTax.String())
		assert.Equal(t, first.Payable.String(), inv.Totals.Payable.String())
		assert.Equal(t, first.Rounding, inv.Totals.Rounding)
		assert.Equal(t, payable, inv.Totals.Payable.String())
	}

	t.Run("with a document discount", func(t *testing.T) {
		inv := baseInvoice(t, line(num.MakeAmount(8000, 2)))
		inv.Discounts = []*bill.Discount{
			{
				Reason: "deduction",
				Amount: num.MakeAmount(8000, 2),
				Taxes:  vat16(),
			},
		}
		assertIdempotent(t, inv, "0.00")
		assert.Equal(t, "68.9655", inv.Discounts[0].Amount.String())
	})

	t.Run("with a document charge", func(t *testing.T) {
		inv := baseInvoice(t, line(num.MakeAmount(8000, 2)))
		inv.Charges = []*bill.Charge{
			{
				Key:    bill.ChargeKeyHandling,
				Amount: num.MakeAmount(8000, 2),
				Taxes:  vat16(),
			},
		}
		assertIdempotent(t, inv, "160.00")
		assert.Equal(t, "68.9655", inv.Charges[0].Amount.String())
	})
}

func TestCalculatePricesIncludeCurrencyRounding(t *testing.T) {
	t.Run("multiple lines", func(t *testing.T) {
		lines := make([]*bill.Line, 12)
		for i := range lines {
			lines[i] = &bill.Line{
				Quantity: num.MakeAmount(1, 0),
				Item: &org.Item{
					Name:  "Room rate",
					Price: num.NewAmount(12500, 2),
				},
				Taxes: tax.Set{
					{
						Category: tax.CategoryVAT,
						Percent:  num.NewPercentage(6, 2),
					},
				},
			}
		}
		inv := baseInvoice(t, lines...)
		inv.Tax.Rounding = tax.RoundingRuleCurrency
		require.NoError(t, inv.Calculate())

		assert.Equal(t, "1500.00", inv.Totals.Sum.String())
		assert.Equal(t, "84.91", inv.Totals.TaxIncluded.String())
		assert.Equal(t, "1415.09", inv.Totals.Total.String())
		assert.Equal(t, "84.91", inv.Totals.Tax.String())
		assert.Equal(t, "1500.00", inv.Totals.TotalWithTax.String())
		assert.Equal(t, "1500.00", inv.Totals.Payable.String())
		rt := inv.Totals.Taxes.Categories[0].Rates[0]
		assert.Equal(t, "1415.09", rt.Base.String())
		assert.Equal(t, "84.91", rt.Amount.String())
	})

	t.Run("with retained taxes", func(t *testing.T) {
		lines := make([]*bill.Line, 10)
		for i := range lines {
			lines[i] = &bill.Line{
				Quantity: num.MakeAmount(1, 0),
				Item: &org.Item{
					Name:  "Service",
					Price: num.NewAmount(193, 2),
				},
				Taxes: tax.Set{
					{
						Category: tax.CategoryVAT,
						Rate:     tax.RateGeneral,
					},
					{
						Category: es.TaxCategoryIRPF,
						Rate:     "pro",
					},
				},
			}
		}
		inv := baseInvoice(t, lines...)
		inv.Tax.Rounding = tax.RoundingRuleCurrency
		require.NoError(t, inv.Calculate())

		assert.Equal(t, "19.30", inv.Totals.Sum.String())
		assert.Equal(t, "3.35", inv.Totals.TaxIncluded.String())
		assert.Equal(t, "15.95", inv.Totals.Total.String())
		assert.Equal(t, "19.30", inv.Totals.TotalWithTax.String())
		assert.Equal(t, "2.39", inv.Totals.RetainedTax.String())
		assert.Equal(t, "16.91", inv.Totals.Payable.String())
		vat := inv.Totals.Taxes.Categories[0].Rates[0]
		irpf := inv.Totals.Taxes.Categories[1].Rates[0]
		assert.Equal(t, "15.95", vat.Base.String())
		assert.Equal(t, "3.35", vat.Amount.String())
		assert.Equal(t, "15.95", irpf.Base.String())
	})

	t.Run("multiple lines with retained taxes", func(t *testing.T) {
		lines := make([]*bill.Line, 12)
		for i := range lines {
			lines[i] = &bill.Line{
				Quantity: num.MakeAmount(1, 0),
				Item: &org.Item{
					Name:  "Professional services",
					Price: num.NewAmount(12500, 2),
				},
				Taxes: tax.Set{
					{
						Category: tax.CategoryVAT,
						Rate:     tax.RateGeneral,
					},
					{
						Category: es.TaxCategoryIRPF,
						Rate:     "pro",
					},
				},
			}
		}
		inv := baseInvoice(t, lines...)
		inv.Tax.Rounding = tax.RoundingRuleCurrency
		require.NoError(t, inv.Calculate())

		assert.Equal(t, "1500.00", inv.Totals.Sum.String())
		assert.Equal(t, "260.33", inv.Totals.TaxIncluded.String())
		assert.Equal(t, "1239.67", inv.Totals.Total.String())
		assert.Equal(t, "1500.00", inv.Totals.TotalWithTax.String())
		assert.Equal(t, "185.95", inv.Totals.RetainedTax.String())
		assert.Equal(t, "1314.05", inv.Totals.Payable.String())
		vat := inv.Totals.Taxes.Categories[0].Rates[0]
		irpf := inv.Totals.Taxes.Categories[1].Rates[0]
		assert.Equal(t, "1239.67", vat.Base.String())
		assert.Equal(t, "260.33", vat.Amount.String())
		assert.Equal(t, "1239.67", irpf.Base.String())
	})
}
