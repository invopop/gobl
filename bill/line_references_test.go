package bill_test

import (
	"testing"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/rules"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLineReferencesAndDelivery(t *testing.T) {
	inv := baseInvoiceWithLines(t)
	inv.Ordering = &bill.Ordering{
		Purchases: []*org.DocumentRef{
			{Code: "PO-123"},
		},
	}
	l := inv.Lines[0]
	l.Ordering = &bill.LineOrdering{
		Sales: []*org.DocumentRef{
			{Code: "SO-12", Line: "1"},
		},
		Despatch: []*org.DocumentRef{
			{Code: "DA-55", Line: "2"},
			{Type: bill.DespatchTypeDeliveryNote, Code: "DN-77", Line: "4"},
		},
		Receiving: []*org.DocumentRef{
			{Code: "RA-9", Line: "5"},
		},
	}
	l.Delivery = &bill.DeliveryDetails{
		Receiver: &org.Party{
			Name: "Warehouse 3",
			Addresses: []*org.Address{
				{Locality: "Madrid", Country: "ES"},
			},
		},
		Date: cal.NewDate(2022, 6, 10),
	}
	l.Preceding = []*org.DocumentRef{
		{
			Type:      bill.InvoiceTypeStandard,
			Code:      "TEST-00100",
			IssueDate: cal.NewDate(2022, 5, 13),
			Line:      "3",
		},
	}
	require.NoError(t, inv.Calculate())
	require.NoError(t, rules.Validate(inv))
	assert.Equal(t, "2", l.Ordering.Despatch[0].Line.String())
	assert.Equal(t, bill.DespatchTypeDeliveryNote, l.Ordering.Despatch[1].Type)
	assert.Equal(t, "Warehouse 3", l.Delivery.Receiver.Name)
	assert.Equal(t, "TEST-00100", l.Preceding[0].Code.String())

	t.Run("reference without code", func(t *testing.T) {
		l.Ordering.Despatch[0].Code = ""
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "($.lines[0].ordering.despatch[0].code) document reference code is required")
	})
}
