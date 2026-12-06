// Package bill provides models for dealing with Billing and specifically invoicing.
package bill

import (
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/schema"
)

func init() {
	schema.Register(schema.GOBL.Add("bill"),
		// Primary schemas
		CorrectionOptions{},
		Delivery{},
		Invoice{},
		Order{},
		Payment{},
		Status{},
		// Sub-schemas - used by primaries
		Action{},
		Charge{},
		DeliveryDetails{},
		Discount{},
		Fault{},
		Line{},
		LineCharge{},
		LineDiscount{},
		Ordering{},
		PaymentDetails{},
		PaymentLine{},
		Reason{},
		Ref{},
		StatusLine{},
		Tax{},
		Totals{},
	)
	rules.Register(
		"bill",
		rules.GOBL.Add("BILL"),
		invoiceRules(),
		deliveryRules(),
		orderRules(),
		paymentRules(),
		lineRules(),
		refRules(),
		subLineRules(),
		lineDiscountRules(),
		lineChargeRules(),
		discountRules(),
		chargeRules(),
		paymentLineRules(),
		taxRules(),
		totalsRules(),
		statusRules(),
		statusLineRules(),
		reasonRules(),
		actionRules(),
		faultRules(),
	)
}

// Constants used to help identify document schemas
const (
	ShortSchemaOrder    = "bill/order"
	ShortSchemaDelivery = "bill/delivery"
	ShortSchemaInvoice  = "bill/invoice"
	ShortSchemaPayment  = "bill/payment"
	ShortSchemaStatus   = "bill/status"
)

// Short schema IDs of objects used inside documents
const (
	ShortSchemaAction            = "bill/action"
	ShortSchemaCharge            = "bill/charge"
	ShortSchemaCorrectionOptions = "bill/correction-options"
	ShortSchemaDeliveryDetails   = "bill/delivery-details"
	ShortSchemaDiscount          = "bill/discount"
	ShortSchemaLine              = "bill/line"
	ShortSchemaLineCharge        = "bill/line-charge"
	ShortSchemaLineDiscount      = "bill/line-discount"
	ShortSchemaPaymentLine       = "bill/payment-line"
	ShortSchemaReason            = "bill/reason"
	ShortSchemaRef               = "bill/ref"
	ShortSchemaStatusLine        = "bill/status-line"
	ShortSchemaTax               = "bill/tax"
)
