package bill

import (
	"fmt"

	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/i18n"
	"github.com/invopop/gobl/norm"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/pkg/here"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/gobl/schema"
	"github.com/invopop/gobl/tax"
	"github.com/invopop/gobl/uuid"
	"github.com/invopop/jsonschema"
)

// Delivery document types.
const (
	DeliveryTypeAdvice  cbc.Key = "advice"
	DeliveryTypeNote    cbc.Key = "note"
	DeliveryTypeWaybill cbc.Key = "waybill"
	DeliveryTypeReceipt cbc.Key = "receipt"
	DeliveryTypeOther   cbc.Key = "other"
)

// DeliveryTypes provides the list of supported delivery documents in GOBL.
var DeliveryTypes = []*cbc.Definition{
	{
		Key: DeliveryTypeAdvice,
		Name: i18n.String{
			i18n.EN: "Delivery Advice",
		},
		Desc: i18n.String{
			i18n.EN: here.Doc(`
				A delivery or despatch advice document send by the supplier to indicate how
				an order is to be delivered.
			`),
		},
	},
	{
		Key: DeliveryTypeNote,
		Name: i18n.String{
			i18n.EN: "Delivery Note",
		},
		Desc: i18n.String{
			i18n.EN: here.Doc(`
				A delivery note is a document accompanying a shipment of goods that lists the
				items included in the shipment.
			`),
		},
	},
	{
		Key: DeliveryTypeWaybill,
		Name: i18n.String{
			i18n.EN: "Waybill",
		},
		Desc: i18n.String{
			i18n.EN: here.Doc(`
				A waybill is a document issued by a carrier giving details and instructions
				relating to the shipment of a consignment of goods.
			`),
		},
	},
	{
		Key: DeliveryTypeReceipt,
		Name: i18n.String{
			i18n.EN: "Delivery Receipt",
		},
		Desc: i18n.String{
			i18n.EN: here.Doc(`
				A delivery receipt is a document that is signed by the person who receives
				goods to confirm that they have been received.
			`),
		},
	},
	{
		Key: DeliveryTypeOther,
		Name: i18n.String{
			i18n.EN: "Other",
		},
		Desc: i18n.String{
			i18n.EN: here.Doc(`
				Any other type of delivery that does not fit into the standard categories and implies
				that any scenarios defined in tax regimes or addons will not be applied.

				This is useful for being able to create deliveries with custom types in extensions,
				but is not recommended for general use.
			`),
		},
	},
}

var isValidDeliveryType = cbc.InKeyDefs(DeliveryTypes)

// Delivery document used to describe the delivery of goods or potentially also services.
type Delivery struct {
	tax.Regime
	tax.Addons
	tax.Tags
	uuid.Identify

	// Type of delivery document.
	Type cbc.Key `json:"type" jsonschema:"title=Type" jsonschema_extras:"calculated=true"`
	// Identifies groups of deliveries by date, business area, project, type, customer, a
	// combination of any, or other company specific data. When the output format has no
	// separate field for the series, it is joined to the code using the `separator`.
	Series cbc.Code `json:"series,omitempty" jsonschema:"title=Series"`
	// How the series and code are joined when they need to be written as a single
	// number: `dash`, `slash`, `dot`, `underscore`, `space`, or `none`. The character
	// itself may be given instead and will be replaced with its name. Tax regimes and
	// addons that limit how a number is written replace a separator they do not accept
	// with the one they use. When empty, their default is used, or a dash if they have
	// none.
	Separator cbc.Separator `json:"separator,omitempty" jsonschema:"title=Separator"`
	// Sequential identifier that uniquely identifies the delivery. May be left empty
	// initially, but is **required** to **sign** the document.
	Code cbc.Code `json:"code,omitempty" jsonschema:"title=Code"`
	// When the delivery document is to be issued.
	IssueDate cal.Date `json:"issue_date" jsonschema:"title=Issue Date" jsonschema_extras:"calculated=true"`
	// Optional time of day when the delivery was issued. Some regions and formats may
	// require this field; otherwise it can be left nil.
	IssueTime *cal.Time `json:"issue_time,omitempty" jsonschema:"title=Issue Time" jsonschema_extras:"calculated=true"`
	// When the taxes of the delivery become accountable. Defaults to the issue date.
	ValueDate *cal.Date `json:"value_date,omitempty" jsonschema:"title=Value Date"`
	// Currency for all delivery totals.
	Currency currency.Code `json:"currency,omitempty" jsonschema:"title=Currency" jsonschema_extras:"calculated=true"`
	// Exchange rates to be used when converting the document's monetary values into other currencies.
	ExchangeRates []*currency.ExchangeRate `json:"exchange_rates,omitempty" jsonschema:"title=Exchange Rates"`

	// Ordering details for the delivery, including links to other documents.
	Ordering *Ordering `json:"ordering,omitempty" jsonschema:"title=Ordering"`
	// Key information regarding previous delivery documents that this one will either
	// extend or replace.
	Preceding []*org.DocumentRef `json:"preceding,omitempty" jsonschema:"title=Preceding Details"`

	// Codes or IDs that may be used to identify and track the delivery.
	Tracking *Tracking `json:"tracking,omitempty" jsonschema:"title=Tracking"`
	// Date when the goods are expected to be despatched.
	DespatchDate *cal.Date `json:"despatch_date,omitempty" jsonschema:"title=Despatch Date"`
	// Date when the goods are expected to be received.
	ReceiveDate *cal.Date `json:"receive_date,omitempty" jsonschema:"title=Receive Date"`

	// Special tax configuration for calculating totals.
	Tax *Tax `json:"tax,omitempty" jsonschema:"title=Tax"`

	// The entity supplying the goods or services and usually responsible for paying taxes.
	Supplier *org.Party `json:"supplier" jsonschema:"title=Supplier"`
	// Legal entity receiving the goods or services, may be nil in certain circumstances such as simplified invoices.
	Customer *org.Party `json:"customer,omitempty" jsonschema:"title=Customer"`
	// The party who will despatch the goods defined in the invoice.
	Despatcher *org.Party `json:"despatcher,omitempty" jsonschema:"title=Despatcher"`
	// The party who will receive delivery of the goods defined in the invoice.
	Receiver *org.Party `json:"receiver,omitempty" jsonschema:"title=Receiver"`
	// The courier responsible for delivering the goods.
	Courier *org.Party `json:"courier,omitempty" jsonschema:"title=Courier"`

	// List of lines representing each of the items to be delivered.
	Lines []*Line `json:"lines,omitempty" jsonschema:"title=Lines"`
	// Discounts or allowances applied to the delivery totals.
	Discounts []*Discount `json:"discounts,omitempty" jsonschema:"title=Discounts"`
	// Charges or surcharges applied to the delivery totals.
	Charges []*Charge `json:"charges,omitempty" jsonschema:"title=Charges"`

	// Summary of all the delivery totals, including taxes (calculated).
	Totals *Totals `json:"totals,omitempty" jsonschema:"title=Totals" jsonschema_extras:"calculated=true"`

	// Unstructured information that is relevant to the delivery, such as correction or additional
	// legal details.
	Notes []*org.Note `json:"notes,omitempty" jsonschema:"title=Notes"`

	// Additional complementary objects that add relevant information to the delivery.
	Complements []*schema.Object `json:"complements,omitempty" jsonschema:"title=Complements"`

	// Additional semi-structured data that doesn't fit into the body of the delivery.
	Meta cbc.Meta `json:"meta,omitempty" jsonschema:"title=Meta"`

	// Supporting documents that are not included in the main document. Do not use for
	// alternative versions of the PDF; use "links" inside the envelope headers instead.
	Attachments []*org.Attachment `json:"attachments,omitempty" jsonschema:"title=Attachments"`
}

// Tracking stores tracking information about a delivery.
type Tracking struct {
	// Code used to track the delivery.
	Code cbc.Code `json:"code,omitempty" jsonschema:"title=Code"`
	// URL to access more tracking details.
	Website *org.Website `json:"website,omitempty" jsonschema:"title=Website"`
}

// CanSign returns a boolean indicating whether the delivery is ready to be signed
// or not.
func (dlv *Delivery) CanSign() bool {
	return !dlv.Code.IsEmpty()
}

// Number provides the series and code of the delivery joined into a single number
// with its separator, as the tax regime and addons accept it. Use it whenever an
// output has no separate field for the series, so that every output shows the same
// number.
func (dlv *Delivery) Number() cbc.Code {
	if dlv == nil {
		return cbc.CodeEmpty
	}
	return separatorFor(dlv).Join(dlv.Series, dlv.Code)
}

// RefNumber provides the series and code of a document the delivery refers to, such
// as a preceding document, joined into a single number. The reference's own
// separator is used when it has one, and that of the delivery when it does not.
func (dlv *Delivery) RefNumber(ref *org.DocumentRef) cbc.Code {
	if dlv == nil {
		return cbc.CodeEmpty
	}
	return refNumber(dlv, ref)
}

func normalizeDelivery(dlv *Delivery) {
	if dlv.Type == cbc.KeyEmpty {
		dlv.Type = DeliveryTypeAdvice
	}
	normalizeSeparator(dlv, &dlv.Separator)
}

func deliveryRules() *rules.Set {
	return rules.For(new(Delivery),
		rules.Field("type",
			rules.Assert("01", "type is required", is.Present),
			rules.Assert("02", "type is not valid", isValidDeliveryType),
		),
		rules.Field("issue_date",
			rules.Assert("03", "issue date is required", is.Present),
		),
		rules.Field("supplier",
			rules.Assert("04", "supplier is required", is.Present),
		),
		rules.Field("lines",
			rules.Assert("05", "lines are required", is.Present),
		),
		separatorRule("06"),
	)
}

// Calculate performs all the normalizations and calculations required for the delivery
// totals and taxes. If the original delivery only includes partial calculations, this
// will figure out what's missing.
func (dlv *Delivery) Calculate() error {
	// Try to set Regime if not already prepared from the supplier's tax ID
	if dlv.Regime.IsEmpty() {
		dlv.SetRegime(partyTaxCountry(dlv.Supplier))
	}
	norm.Normalize(dlv)

	supportedTags := dlv.supportedTags()
	for _, tag := range dlv.Tags.List {
		if !tag.In(supportedTags...) {
			return fmt.Errorf("$tags: '%s' undefined", tag)
		}
	}

	return calculate(dlv)
}

func (dlv *Delivery) supportedTags() []cbc.Key {
	// Deliveries have no default tags of their own; supported tags are
	// contributed by the active regime and addons.
	var ts *tax.TagSet
	if r := dlv.RegimeDef(); r != nil {
		ts = ts.Merge(tax.TagSetForSchema(r.Tags, ShortSchemaDelivery))
	}
	for _, a := range dlv.AddonDefs() {
		ts = ts.Merge(tax.TagSetForSchema(a.Tags, ShortSchemaDelivery))
	}
	return ts.Keys()
}

// ConvertInto will use the defined exchange rates in the delivery to convert all the prices
// into the given currency.
//
// The intent of this method is help convert the delivery amounts when the destination is
// unable or unwilling to handle the current currency. This is typically the case
// with tax related reports or declarations.
//
// The method will return a new delivery with all the amounts converted into the given
// currency or an error if the conversion is not possible.
//
// Conversion is done by first exchanging the lowest common amounts to the destination
// currency, then recalculating the totals.
func (dlv *Delivery) ConvertInto(cur currency.Code) (*Delivery, error) {
	// Calculate ensures that all the totals and amounts have been prepared
	// so we can make assumptions about the data that will be available,
	// including the original currency!
	if err := dlv.Calculate(); err != nil {
		return nil, err
	}

	if dlv.Currency == cur {
		return dlv, nil
	}
	ex := currency.MatchExchangeRate(dlv.ExchangeRates, dlv.Currency, cur)
	if ex == nil {
		return nil, fmt.Errorf("no exchange rate defined for '%v' to '%v'", dlv.Currency, cur)
	}

	d2 := *dlv
	d2.Totals = nil
	d2.Lines = convertLinesInto(ex, dlv.Lines)
	d2.Discounts = convertDiscountsInto(ex, dlv.Discounts)
	d2.Charges = convertChargesInto(ex, dlv.Charges)
	d2.Currency = cur

	if err := d2.Calculate(); err != nil {
		return nil, err
	}

	return &d2, nil
}

/** Calculation Interface Methods **/

// GetCurrency provides the documents current currency code.
func (dlv *Delivery) GetCurrency() currency.Code {
	return dlv.Currency
}

// GetExchangeRates provides the documents exchange rates that can be used for currency conversion.
func (dlv *Delivery) GetExchangeRates() []*currency.ExchangeRate {
	return dlv.ExchangeRates
}

func (dlv *Delivery) getIssueDate() cal.Date {
	return dlv.IssueDate
}
func (dlv *Delivery) getValueDate() *cal.Date {
	return dlv.ValueDate
}
func (dlv *Delivery) getTax() *Tax {
	return dlv.Tax
}
func (dlv *Delivery) getPreceding() []*org.DocumentRef {
	return dlv.Preceding
}
func (dlv *Delivery) getSeparator() cbc.Separator {
	return dlv.Separator
}
func (dlv *Delivery) getCustomer() *org.Party {
	return dlv.Customer
}
func (dlv *Delivery) getLines() []*Line {
	return dlv.Lines
}
func (dlv *Delivery) getDiscounts() []*Discount {
	return dlv.Discounts
}
func (dlv *Delivery) getCharges() []*Charge {
	return dlv.Charges
}
func (dlv *Delivery) getPaymentDetails() *PaymentDetails {
	return nil // no payment for deliveries
}
func (dlv *Delivery) getTotals() *Totals {
	return dlv.Totals
}
func (dlv *Delivery) getComplements() []*schema.Object {
	return dlv.Complements
}

func (dlv *Delivery) setIssueDate(d cal.Date) {
	dlv.IssueDate = d
}
func (dlv *Delivery) setCurrency(c currency.Code) {
	dlv.Currency = c
}
func (dlv *Delivery) setTax(tx *Tax) {
	dlv.Tax = tx
}
func (dlv *Delivery) setTotals(t *Totals) {
	dlv.Totals = t
}

// FromEndpoint returns the endpoint of the party most likely to be
// sending this delivery document. Despatch documents
// (advice / note / waybill) flow from the despatcher (or supplier
// when no explicit despatcher is set) to the receiver (or customer).
// A `receipt` flows the other way — from the party that received the
// goods back to the despatcher.
func (dlv *Delivery) FromEndpoint() *org.Endpoint {
	if dlv == nil {
		return nil
	}
	if dlv.Type == DeliveryTypeReceipt {
		return deliveryReceiverEndpoint(dlv)
	}
	return deliveryDespatcherEndpoint(dlv)
}

// ToEndpoint returns the endpoint of the party most likely to be
// receiving this delivery document. Inverse of FromEndpoint.
func (dlv *Delivery) ToEndpoint() *org.Endpoint {
	if dlv == nil {
		return nil
	}
	if dlv.Type == DeliveryTypeReceipt {
		return deliveryDespatcherEndpoint(dlv)
	}
	return deliveryReceiverEndpoint(dlv)
}

// deliveryDespatcherEndpoint prefers the explicit Despatcher party,
// falling back to the Supplier when no despatcher is set.
func deliveryDespatcherEndpoint(dlv *Delivery) *org.Endpoint {
	if ep := dlv.Despatcher.FirstEndpoint(); ep != nil {
		return ep
	}
	return dlv.Supplier.FirstEndpoint()
}

// deliveryReceiverEndpoint prefers the explicit Receiver party,
// falling back to the Customer when no receiver is set.
func deliveryReceiverEndpoint(dlv *Delivery) *org.Endpoint {
	if ep := dlv.Receiver.FirstEndpoint(); ep != nil {
		return ep
	}
	return dlv.Customer.FirstEndpoint()
}

/** ---- **/

// JSONSchemaExtend extends the schema with additional property details
func (dlv Delivery) JSONSchemaExtend(js *jsonschema.Schema) {
	props := js.Properties
	// Extend type list
	if its, ok := props.Get("type"); ok {
		its.OneOf = make([]*jsonschema.Schema, len(DeliveryTypes))
		for i, kd := range DeliveryTypes {
			its.OneOf[i] = &jsonschema.Schema{
				Const:       kd.Key.String(),
				Title:       kd.Name.String(),
				Description: kd.Desc.String(),
			}
		}
	}
	dlv.Tags.JSONSchemaExtendWithDefs(js, nil)
	// Recommendations
	js.Extras = map[string]any{
		schema.Recommended: []string{
			"$regime",
			"series",
			"code",
			"lines",
		},
	}
}
