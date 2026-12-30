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

func TestInvoiceNumber(t *testing.T) {
	tests := []struct {
		name    string
		country l10n.TaxCountryCode
		sep     cbc.Separator
		want    cbc.Separator // separator after calculating
		number  string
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
		{"PT dash is replaced", "PT", "dash", "slash", "INV/001"},
		{"PT space character is replaced", "PT", " ", "slash", "INV/001"},
		// Colombia always joins with nothing.
		{"CO without separator", "CO", "", "", "INV001"},
		{"CO dash is replaced", "CO", "-", "none", "INV001"},
		// India accepts dash, slash and none, and uses a dash otherwise.
		{"IN without separator", "IN", "", "", "INV-001"},
		{"IN slash", "IN", "slash", "slash", "INV/001"},
		{"IN none", "IN", "none", "none", "INV001"},
		{"IN dot is replaced", "IN", "dot", "dash", "INV-001"},
		{"IN underscore is replaced", "IN", "_", "dash", "INV-001"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inv := numberedInvoice(t, tt.country, tt.sep)
			require.NoError(t, inv.Calculate())
			assert.Equal(t, tt.want, inv.Separator)
			assert.Equal(t, tt.number, inv.Number().String())
		})
	}

	t.Run("no series", func(t *testing.T) {
		inv := numberedInvoice(t, "PT", "")
		inv.Series = ""
		require.NoError(t, inv.Calculate())
		assert.Equal(t, "001", inv.Number().String())
	})
	t.Run("without calculating", func(t *testing.T) {
		// The number is right for the regime even on a document that still
		// carries a separator the regime does not accept.
		inv := numberedInvoice(t, "PT", "dash")
		assert.Equal(t, "INV/001", inv.Number().String())
	})
	t.Run("nil invoice", func(t *testing.T) {
		var inv *bill.Invoice
		assert.Equal(t, cbc.CodeEmpty, inv.Number())
		assert.Equal(t, cbc.CodeEmpty, inv.RefNumber(&org.DocumentRef{Code: "1"}))
	})
}

func TestInvoiceSeparatorAddon(t *testing.T) {
	// A format's rules are declared by its addon. The addon decides for the
	// documents that use it, within what the regime accepts.
	key := cbc.Key("test-separator-v1")
	tax.RegisterAddonDef(&tax.AddonDef{
		Key:        key,
		Separators: []cbc.Separator{cbc.SeparatorSlash, cbc.SeparatorDash, cbc.SeparatorNone},
	})

	t.Run("addon default", func(t *testing.T) {
		inv := numberedInvoice(t, "ES", "")
		inv.SetAddons(key)
		require.NoError(t, inv.Calculate())
		assert.Empty(t, inv.Separator)
		assert.Equal(t, "INV/001", inv.Number().String())
	})
	t.Run("addon accepts", func(t *testing.T) {
		inv := numberedInvoice(t, "ES", "none")
		inv.SetAddons(key)
		require.NoError(t, inv.Calculate())
		assert.Equal(t, cbc.SeparatorNone, inv.Separator)
		assert.Equal(t, "INV001", inv.Number().String())
	})
	t.Run("addon replaces", func(t *testing.T) {
		inv := numberedInvoice(t, "ES", "space")
		inv.SetAddons(key)
		require.NoError(t, inv.Calculate())
		assert.Equal(t, cbc.SeparatorSlash, inv.Separator)
		assert.Equal(t, "INV/001", inv.Number().String())
	})
	t.Run("addon within the regime", func(t *testing.T) {
		inv := numberedInvoice(t, "IN", "")
		inv.SetAddons(key)
		require.NoError(t, inv.Calculate())
		assert.Equal(t, "INV/001", inv.Number().String())
	})
	t.Run("regime wins a conflict", func(t *testing.T) {
		inv := numberedInvoice(t, "CO", "slash")
		inv.SetAddons(key)
		require.NoError(t, inv.Calculate())
		assert.Equal(t, cbc.SeparatorNone, inv.Separator)
		assert.Equal(t, "INV001", inv.Number().String())
	})
}

func TestInvoiceSeparatorRules(t *testing.T) {
	const (
		notAccepted = "GOBL-BILL-INVOICE-12"
		notValid    = "GOBL-CBC-SEPARATOR-01"
	)

	t.Run("accepted after calculating", func(t *testing.T) {
		inv := numberedInvoice(t, "PT", "dash")
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		if err != nil {
			assert.NotContains(t, err.Error(), notAccepted)
			assert.NotContains(t, err.Error(), notValid)
		}
	})
	t.Run("rejected when not calculated", func(t *testing.T) {
		inv := numberedInvoice(t, "PT", "dash")
		err := rules.Validate(inv)
		assert.ErrorContains(t, err, notAccepted)
		assert.ErrorContains(t, err, "separator is not accepted by the tax regime or addons")
	})
	t.Run("free regime accepts any", func(t *testing.T) {
		inv := numberedInvoice(t, "ES", "space")
		err := rules.Validate(inv)
		if err != nil {
			assert.NotContains(t, err.Error(), notAccepted)
		}
	})
	t.Run("unknown separator", func(t *testing.T) {
		inv := numberedInvoice(t, "ES", "#")
		require.NoError(t, inv.Calculate())
		assert.Equal(t, cbc.Separator("#"), inv.Separator, "left for validation to report")
		err := rules.Validate(inv)
		assert.ErrorContains(t, err, notValid)
		assert.NotContains(t, err.Error(), notAccepted)
		assert.Equal(t, "INV-001", inv.Number().String())
	})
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
	t.Run("as the invoice is joined", func(t *testing.T) {
		inv := numberedInvoice(t, "CO", "")
		ref := &org.DocumentRef{Series: "SETT", Code: "1041282"}
		assert.Equal(t, "SETT1041282", inv.RefNumber(ref).String())
	})
	t.Run("with its own separator", func(t *testing.T) {
		inv := numberedInvoice(t, "ES", "")
		ref := &org.DocumentRef{Series: "INV", Separator: "slash", Code: "001"}
		assert.Equal(t, "INV/001", inv.RefNumber(ref).String())
	})
	t.Run("free regime default", func(t *testing.T) {
		inv := numberedInvoice(t, "ES", "dot")
		ref := &org.DocumentRef{Series: "INV", Code: "001"}
		assert.Equal(t, "INV.001", inv.RefNumber(ref).String())
	})
	t.Run("character is normalized", func(t *testing.T) {
		inv := numberedInvoice(t, "ES", "")
		inv.Preceding = []*org.DocumentRef{{Series: "INV", Separator: "/", Code: "001"}}
		require.NoError(t, inv.Calculate())
		assert.Equal(t, cbc.SeparatorSlash, inv.Preceding[0].Separator)
		assert.Equal(t, "INV/001", inv.RefNumber(inv.Preceding[0]).String())
	})
	t.Run("nil reference", func(t *testing.T) {
		inv := numberedInvoice(t, "ES", "")
		assert.Equal(t, cbc.CodeEmpty, inv.RefNumber(nil))
	})
}

func TestInvoiceCorrectCopiesSeparator(t *testing.T) {
	inv := testInvoiceESForCorrection(t)
	inv.Separator = "slash"
	require.NoError(t, inv.Calculate())
	original := inv.Number()

	require.NoError(t, inv.Correct(bill.Credit, bill.WithExtension("es-facturae-correction", "01")))
	require.Len(t, inv.Preceding, 1)
	assert.Equal(t, cbc.SeparatorSlash, inv.Preceding[0].Separator)
	assert.Equal(t, original, inv.RefNumber(inv.Preceding[0]))
	assert.Equal(t, cbc.SeparatorSlash, inv.Separator, "the correction keeps the separator")
}

func TestOtherDocumentNumbers(t *testing.T) {
	ref := &org.DocumentRef{Series: "REF", Code: "9"}

	t.Run("order", func(t *testing.T) {
		ord := baseOrderWithLines(t)
		ord.Regime = tax.WithRegime("PT")
		ord.Series, ord.Code, ord.Separator = "PO", "7", "dash"
		assert.ErrorContains(t, rules.Validate(ord), "GOBL-BILL-ORDER-07")
		require.NoError(t, ord.Calculate())
		assert.Equal(t, cbc.SeparatorSlash, ord.Separator)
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
		assert.ErrorContains(t, rules.Validate(dlv), "GOBL-BILL-DELIVERY-06")
		require.NoError(t, dlv.Calculate())
		assert.Equal(t, cbc.SeparatorSlash, dlv.Separator)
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
		assert.ErrorContains(t, rules.Validate(pmt), "GOBL-BILL-PAYMENT-12")
		require.NoError(t, pmt.Calculate())
		assert.Equal(t, cbc.SeparatorSlash, pmt.Separator)
		assert.Equal(t, "RG/7", pmt.Number().String())
		assert.Equal(t, "REF/9", pmt.RefNumber(ref).String())
		var none *bill.Payment
		assert.Equal(t, cbc.CodeEmpty, none.Number())
		assert.Equal(t, cbc.CodeEmpty, none.RefNumber(ref))
	})
}
