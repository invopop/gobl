package bill_test

import (
	"encoding/json"
	"testing"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/l10n"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// numberedInvoice provides a minimal invoice issued under the given regime.
func numberedInvoice(t *testing.T, country l10n.TaxCountryCode, sep cbc.Separator) *bill.Invoice {
	t.Helper()
	return &bill.Invoice{
		Regime:    tax.WithRegime(country),
		Series:    "INV",
		Separator: sep,
		Code:      "001",
		IssueDate: cal.MakeDate(2026, 12, 30),
		Supplier:  &org.Party{Name: "Test Supplier"},
		Lines: []*bill.Line{
			{
				Quantity: num.MakeAmount(1, 0),
				Item:     &org.Item{Name: "Test Item", Price: num.NewAmount(10000, 2)},
			},
		},
	}
}

const separatorNotAccepted = "separator is not accepted by the tax regime or addons"

// assertSeparator checks whether validation accepts the document's separator.
func assertSeparator(t *testing.T, doc any, rule string, accepted bool) {
	t.Helper()
	err := rules.Validate(doc)
	if !accepted {
		assert.ErrorContains(t, err, rule)
		assert.ErrorContains(t, err, separatorNotAccepted)
	} else if err != nil {
		assert.NotContains(t, err.Error(), rule)
	}
}

func TestInvoiceNumber(t *testing.T) {
	tests := []struct {
		name    string
		country l10n.TaxCountryCode
		sep     cbc.Separator
		want    cbc.Separator // separator after calculating
		number  string        // empty when the separator is rejected
	}{
		// Regimes that leave the choice to the issuer.
		{"free without separator", "ES", "", "", "INV-001"},
		{"free dash", "ES", "dash", "dash", "INV-001"},
		{"free slash", "ES", "slash", "slash", "INV/001"},
		{"free dot", "ES", "dot", "dot", "INV.001"},
		{"free underscore", "ES", "underscore", "underscore", "INV_001"},
		{"free space", "ES", "space", "space", "INV 001"},
		{"free none", "ES", "none", "none", "INV001"},
		{"free slash character", "ES", "/", "slash", "INV/001"},
		{"free space character", "ES", " ", "space", "INV 001"},
		// Portugal always joins with a slash.
		{"PT without separator", "PT", "", "", "INV/001"},
		{"PT slash", "PT", "slash", "slash", "INV/001"},
		{"PT dash is rejected", "PT", "dash", "dash", ""},
		{"PT space character is rejected", "PT", " ", "space", ""},
		// Colombia always joins with nothing.
		{"CO without separator", "CO", "", "", "INV001"},
		{"CO none", "CO", "none", "none", "INV001"},
		{"CO dash is rejected", "CO", "-", "dash", ""},
		// India accepts dash, slash and none, and uses a dash otherwise.
		{"IN without separator", "IN", "", "", "INV-001"},
		{"IN slash", "IN", "slash", "slash", "INV/001"},
		{"IN none", "IN", "none", "none", "INV001"},
		{"IN dot is rejected", "IN", "dot", "dot", ""},
		{"IN underscore is rejected", "IN", "_", "underscore", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inv := numberedInvoice(t, tt.country, tt.sep)
			require.NoError(t, inv.Calculate())
			assert.Equal(t, tt.want, inv.Separator)
			assertSeparator(t, inv, "GOBL-BILL-INVOICE-12", tt.number != "")
			if tt.number != "" {
				assert.Equal(t, tt.number, inv.Number().String())
			}
		})
	}

	t.Run("no series", func(t *testing.T) {
		inv := numberedInvoice(t, "PT", "")
		inv.Series = ""
		require.NoError(t, inv.Calculate())
		assert.Equal(t, "001", inv.Number().String())
	})
	t.Run("rejected separator is not written", func(t *testing.T) {
		// A document that has not been validated still gets a number its
		// regime accepts.
		inv := numberedInvoice(t, "PT", "dash")
		assert.Equal(t, "INV/001", inv.Number().String())
	})
	t.Run("unknown separator", func(t *testing.T) {
		inv := numberedInvoice(t, "ES", "#")
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		assert.ErrorContains(t, err, "GOBL-CBC-SEPARATOR-01")
		assert.NotContains(t, err.Error(), "GOBL-BILL-INVOICE-12")
		assert.Equal(t, "INV-001", inv.Number().String())
	})
	t.Run("nil invoice", func(t *testing.T) {
		var inv *bill.Invoice
		assert.Equal(t, cbc.CodeEmpty, inv.Number())
		assert.Equal(t, cbc.CodeEmpty, inv.RefNumber(&org.DocumentRef{Code: "1"}))
	})
}

func TestInvoiceSeparatorAddon(t *testing.T) {
	// A format's rules are declared by its addon, which decides for the
	// documents that use it in place of the regime.
	key := cbc.Key("test-separator-v1")
	tax.RegisterAddonDef(&tax.AddonDef{
		Key:        key,
		Separators: []cbc.Separator{cbc.SeparatorSlash, cbc.SeparatorDash, cbc.SeparatorNone},
	})

	tests := []struct {
		name    string
		country l10n.TaxCountryCode
		sep     cbc.Separator
		number  string // empty when the separator is rejected
	}{
		{"default", "ES", "", "INV/001"},
		{"accepted", "ES", "none", "INV001"},
		{"rejected", "ES", "space", ""},
		{"in place of the regime", "CO", "", "INV/001"},
		{"accepted in place of the regime", "CO", "dash", "INV-001"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inv := numberedInvoice(t, tt.country, tt.sep)
			inv.SetAddons(key)
			require.NoError(t, inv.Calculate())
			assert.Equal(t, tt.sep, inv.Separator)
			assertSeparator(t, inv, "GOBL-BILL-INVOICE-12", tt.number != "")
			if tt.number != "" {
				assert.Equal(t, tt.number, inv.Number().String())
			}
		})
	}
}

func TestInvoiceSeparatorJSON(t *testing.T) {
	t.Run("between series and code", func(t *testing.T) {
		inv := numberedInvoice(t, "ES", "/")
		require.NoError(t, inv.Calculate())
		data, err := json.Marshal(inv)
		require.NoError(t, err)
		assert.Contains(t, string(data), `"series":"INV","separator":"slash","code":"001"`)
	})
	t.Run("omitted when empty", func(t *testing.T) {
		inv := numberedInvoice(t, "PT", "")
		require.NoError(t, inv.Calculate())
		data, err := json.Marshal(inv)
		require.NoError(t, err)
		assert.NotContains(t, string(data), `"separator"`)
	})
	t.Run("space survives parsing", func(t *testing.T) {
		inv := new(bill.Invoice)
		require.NoError(t, json.Unmarshal([]byte(`{"$regime":"ES","series":"INV","separator":" ","code":"001","supplier":{"name":"Test"}}`), inv))
		require.NoError(t, inv.Calculate())
		assert.Equal(t, cbc.SeparatorSpace, inv.Separator)
	})
}

func TestInvoiceRefNumber(t *testing.T) {
	ref := &org.DocumentRef{Series: "SETT", Code: "1041282"}

	t.Run("as the regime requires", func(t *testing.T) {
		inv := numberedInvoice(t, "CO", "")
		assert.Equal(t, "SETT1041282", inv.RefNumber(ref).String())
	})
	t.Run("as the invoice chooses", func(t *testing.T) {
		inv := numberedInvoice(t, "ES", "dot")
		assert.Equal(t, "SETT.1041282", inv.RefNumber(ref).String())
	})
	t.Run("no series", func(t *testing.T) {
		inv := numberedInvoice(t, "ES", "dot")
		assert.Equal(t, "7", inv.RefNumber(&org.DocumentRef{Code: "7"}).String())
	})
	t.Run("nil reference", func(t *testing.T) {
		inv := numberedInvoice(t, "ES", "")
		assert.Equal(t, cbc.CodeEmpty, inv.RefNumber(nil))
	})
}

func TestOtherDocumentNumbers(t *testing.T) {
	ref := &org.DocumentRef{Series: "REF", Code: "9"}

	t.Run("order", func(t *testing.T) {
		ord := baseOrderWithLines(t)
		ord.Regime = tax.WithRegime("PT")
		ord.Series, ord.Code, ord.Separator = "PO", "7", "dash"
		require.NoError(t, ord.Calculate())
		assertSeparator(t, ord, "GOBL-BILL-ORDER-07", false)
		ord.Separator = cbc.SeparatorSlash
		assertSeparator(t, ord, "GOBL-BILL-ORDER-07", true)
		assert.Equal(t, "PO/7", ord.Number().String())
		assert.Equal(t, "REF/9", ord.RefNumber(ref).String())
		var none *bill.Order
		assert.Equal(t, cbc.CodeEmpty, none.Number())
		assert.Equal(t, cbc.CodeEmpty, none.RefNumber(ref))
	})
	t.Run("delivery", func(t *testing.T) {
		dlv := baseDeliveryWithLines(t)
		dlv.Regime = tax.WithRegime("PT")
		dlv.Series, dlv.Code, dlv.Separator = "DN", "7", "dash"
		require.NoError(t, dlv.Calculate())
		assertSeparator(t, dlv, "GOBL-BILL-DELIVERY-06", false)
		dlv.Separator = cbc.SeparatorSlash
		assertSeparator(t, dlv, "GOBL-BILL-DELIVERY-06", true)
		assert.Equal(t, "DN/7", dlv.Number().String())
		assert.Equal(t, "REF/9", dlv.RefNumber(ref).String())
		var none *bill.Delivery
		assert.Equal(t, cbc.CodeEmpty, none.Number())
		assert.Equal(t, cbc.CodeEmpty, none.RefNumber(ref))
	})
	t.Run("payment", func(t *testing.T) {
		pmt := testPaymentMinimal(t)
		pmt.Regime = tax.WithRegime("PT")
		pmt.Series, pmt.Code, pmt.Separator = "RG", "7", "dash"
		require.NoError(t, pmt.Calculate())
		assertSeparator(t, pmt, "GOBL-BILL-PAYMENT-12", false)
		pmt.Separator = cbc.SeparatorSlash
		assertSeparator(t, pmt, "GOBL-BILL-PAYMENT-12", true)
		assert.Equal(t, "RG/7", pmt.Number().String())
		assert.Equal(t, "REF/9", pmt.RefNumber(ref).String())
		var none *bill.Payment
		assert.Equal(t, cbc.CodeEmpty, none.Number())
		assert.Equal(t, cbc.CodeEmpty, none.RefNumber(ref))
	})
}
