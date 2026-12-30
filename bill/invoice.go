package bill

import (
	"encoding/json"
	"fmt"

	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/norm"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/gobl/schema"
	"github.com/invopop/gobl/tax"
	"github.com/invopop/gobl/uuid"
	"github.com/invopop/jsonschema"
)

// Invoice represents a payment claim for goods or services supplied under
// conditions agreed between the supplier and the customer. In most cases
// the resulting document describes the actual financial commitment of goods
// or services ordered from the supplier.
type Invoice struct {
	tax.Regime
	tax.Addons
	tax.Tags
	uuid.Identify

	// Type of invoice document. May be restricted by local tax regime requirements.
	Type cbc.Key `json:"type" jsonschema:"title=Type" jsonschema_extras:"calculated=true"`
	// Identifies groups of invoices by date, business area, project, type of document,
	// customer type, a combination of any, or other company specific data. When the output
	// format has no separate field for the series, it is joined to the code using the
	// `separator`.
	Series cbc.Code `json:"series,omitempty" jsonschema:"title=Series"`
	// How the series and code are joined when they need to be written as a single
	// number: `dash`, `slash`, `dot`, `underscore`, `space`, or `none`. The character
	// itself may be given instead and will be replaced with its name. Tax regimes and
	// addons that limit how a number is written replace a separator they do not accept
	// with the one they use. When empty, their default is used, or a dash if they have
	// none.
	Separator cbc.Separator `json:"separator,omitempty" jsonschema:"title=Separator"`
	// Sequential identifier that uniquely identifies the invoice. May be left empty
	// initially, but is **required** to **sign** the invoice.
	Code cbc.Code `json:"code,omitempty" jsonschema:"title=Code"`
	// Date when the invoice was created and issued. Today's date is used if none is set.
	// There are often legal restrictions on how far back or in the future an invoice can be
	// issued.
	IssueDate cal.Date `json:"issue_date" jsonschema:"title=Issue Date" jsonschema_extras:"calculated=true"`
	// Optional time of day when the invoice was issued. Some regions and formats may
	// require this field; otherwise it can be left nil.
	IssueTime *cal.Time `json:"issue_time,omitempty" jsonschema:"title=Issue Time" jsonschema_extras:"calculated=true"`
	// Date when the operation defined by the invoice became effective.
	OperationDate *cal.Date `json:"op_date,omitempty" jsonschema:"title=Operation Date"`
	// When the taxes of the document become accountable. Defaults to the issue date.
	ValueDate *cal.Date `json:"value_date,omitempty" jsonschema:"title=Value Date"`
	// Currency for all invoice amounts and totals, unless explicitly stated otherwise.
	Currency currency.Code `json:"currency" jsonschema:"title=Currency" jsonschema_extras:"calculated=true"`
	// Exchange rates to be used when converting the document's monetary values into other currencies.
	ExchangeRates []*currency.ExchangeRate `json:"exchange_rates,omitempty" jsonschema:"title=Exchange Rates"`

	// Document references for previous invoices that this document replaces or extends.
	Preceding []*org.DocumentRef `json:"preceding,omitempty" jsonschema:"title=Preceding Details"`

	// Special billing tax configuration options.
	Tax *Tax `json:"tax,omitempty" jsonschema:"title=Tax"`

	// The entity supplying the goods or services and usually responsible for paying taxes.
	Supplier *org.Party `json:"supplier" jsonschema:"title=Supplier"`
	// Legal entity receiving the goods or services, may be nil in certain circumstances
	// such as simplified invoices.
	Customer *org.Party `json:"customer,omitempty" jsonschema:"title=Customer"`

	// List of invoice lines representing each of the items sold to the customer.
	Lines []*Line `json:"lines,omitempty" jsonschema:"title=Lines"`
	// Discounts or allowances applied to the complete invoice
	Discounts []*Discount `json:"discounts,omitempty" jsonschema:"title=Discounts"`
	// Charges or surcharges applied to the complete invoice
	Charges []*Charge `json:"charges,omitempty" jsonschema:"title=Charges"`

	// Ordering details including document references and buyer or seller parties.
	Ordering *Ordering `json:"ordering,omitempty" jsonschema:"title=Ordering Details"`
	// Information on when, how, and to whom the invoice should be paid.
	Payment *PaymentDetails `json:"payment,omitempty" jsonschema:"title=Payment Details"`
	// Specific details on delivery of the goods referenced in the invoice.
	Delivery *DeliveryDetails `json:"delivery,omitempty" jsonschema:"title=Delivery Details"`

	// Summary of all the invoice totals, including taxes (calculated).
	Totals *Totals `json:"totals" jsonschema:"title=Totals" jsonschema_extras:"calculated=true"`

	// Unstructured information that is relevant to the invoice, such as correction or additional
	// legal details.
	Notes []*org.Note `json:"notes,omitempty" jsonschema:"title=Notes"`

	// Additional complementary objects that add relevant information to the invoice.
	Complements []*schema.Object `json:"complements,omitempty" jsonschema:"title=Complements"`

	// Additional semi-structured data that doesn't fit into the body of the invoice.
	Meta cbc.Meta `json:"meta,omitempty" jsonschema:"title=Meta"`

	// Supporting documents that are not included in the main document. Do not use for
	// alternative versions of the PDF; use "links" inside the envelope headers instead.
	Attachments []*org.Attachment `json:"attachments,omitempty" jsonschema:"title=Attachments"`
}

// CanSign returns a boolean indicating whether the invoice is ready to be signed
// or not.
func (inv *Invoice) CanSign() bool {
	return inv != nil && !inv.Code.IsEmpty()
}

// Number provides the series and code of the invoice joined into a single number
// with its separator, as the tax regime and addons accept it. Use it whenever an
// output has no separate field for the series, so that every output shows the same
// number.
func (inv *Invoice) Number() cbc.Code {
	if inv == nil {
		return cbc.CodeEmpty
	}
	return separatorFor(inv).Join(inv.Series, inv.Code)
}

// RefNumber provides the series and code of a document the invoice refers to, such
// as a preceding document, joined into a single number. The reference's own
// separator is used when it has one, and that of the invoice when it does not.
func (inv *Invoice) RefNumber(ref *org.DocumentRef) cbc.Code {
	if inv == nil {
		return cbc.CodeEmpty
	}
	return refNumber(inv, ref)
}

func normalizeInvoice(inv *Invoice) {
	if inv.Type == cbc.KeyEmpty {
		inv.Type = InvoiceTypeStandard
	}
	normalizeSeparator(inv, &inv.Separator)
}

func invoiceRules() *rules.Set {
	return rules.For(new(Invoice),
		rules.Field("type",
			rules.Assert("01", "invoice type is required", is.Present),
			rules.Assert("02", "invoice type is not valid", isValidInvoiceType),
		),
		rules.Field("issue_date",
			rules.Assert("03", "invoice issue date is required", cal.DateNotZero()),
		),
		rules.Field("currency",
			rules.Assert("04", "invoice currency is required", is.Present),
		),
		rules.Field("supplier",
			rules.Assert("05", "invoice supplier is required", is.Present),
			rules.Field("name",
				rules.Assert("06", "invoice supplier name is required", is.Present),
			),
		),
		// The value date indicates when taxes become liable which is also indicated by the tax point
		// so if the tax point is set, the value date should not be set to avoid confusion.
		rules.When(is.Func("has tax point", invoiceHasTaxPoint),
			rules.Field("value_date",
				rules.Assert("11", "value date cannot be set when tax point is set", is.Empty),
			),
		),
		rules.Field("customer",
			rules.When(org.PartyHasTaxIDCode(),
				rules.Field("name",
					rules.Assert("07", "invoice customer name required when tax ID is set", is.Present),
				),
			),
		),
		rules.Field("lines",
			rules.Each(
				rules.Field("item",
					rules.Field("price",
						rules.Assert("08", "invoice line item price is required", is.Present),
					),
				),
			),
		),
		rules.Field("totals",
			rules.Assert("09", "invoice totals are required", is.Present),
		),
		rules.When(is.Func("no discounts or charges", invoiceNeedsLines),
			rules.Field("lines",
				rules.Assert("10", "invoice lines are required without discounts or charges", is.Present),
			),
		),
		separatorRule("12"),
	)
}

func invoiceHasTaxPoint(val any) bool {
	var inv *Invoice
	switch v := val.(type) {
	case *Invoice:
		inv = v
	case Invoice:
		inv = &v
	default:
		return false
	}
	return inv != nil && inv.Tax != nil && inv.Tax.Point != cbc.KeyEmpty
}

func invoiceNeedsLines(val any) bool {
	var inv *Invoice
	switch v := val.(type) {
	case *Invoice:
		inv = v
	case Invoice:
		inv = &v
	default:
		return false
	}
	return inv != nil && len(inv.Discounts) == 0 && len(inv.Charges) == 0
}

// Invert effectively reverses the invoice by inverting the sign of all quantity
// or amount values. Caution should be taken when using this method as
// advances will also be inverted, while payment terms will remain the same,
// which could be confusing if no further modifications are made.
// After inverting the invoice is recalculated and any differences will raise
// an error.
func (inv *Invoice) Invert() error {
	if inv.HasTags(tax.TagBypass) {
		return fmt.Errorf("cannot invert an invoice with tag bypass")
	}

	payable := inv.Totals.Payable.Invert()

	for _, row := range inv.Lines {
		row.Quantity = row.Quantity.Invert()
		for _, d := range row.Discounts {
			d.Amount = d.Amount.Invert()
		}
		for _, c := range row.Charges {
			c.Amount = c.Amount.Invert()
		}
	}
	for _, row := range inv.Charges {
		row.Amount = row.Amount.Invert()
	}
	for _, row := range inv.Discounts {
		row.Amount = row.Amount.Invert()
	}
	if inv.Payment != nil {
		for _, row := range inv.Payment.Advances {
			row.Amount = row.Amount.Invert()
		}
	}

	inv.Totals = nil
	if err := inv.Calculate(); err != nil {
		return err
	}

	// The following check tries to ensure that any future fields do not cause
	// unexpected results.
	if !payable.Equals(inv.Totals.Payable) {
		return fmt.Errorf("inverted invoice totals do not match %s != %s", payable.String(), inv.Totals.Payable.String())
	}

	return nil
}

// Empty is a convenience method that will empty all the lines and
// related rows.
func (inv *Invoice) Empty() {
	inv.Lines = make([]*Line, 0)
	inv.Charges = make([]*Charge, 0)
	inv.Discounts = make([]*Discount, 0)
	inv.Totals = nil
	inv.Payment.ResetAdvances()
}

// Calculate performs all the normalizations and calculations required for the invoice
// totals and taxes. If the original invoice only includes partial calculations, this
// will figure out what's missing.
func (inv *Invoice) Calculate() error {
	// Try to set Regime if not already prepared from the supplier's tax ID
	if inv.Regime.IsEmpty() {
		inv.SetRegime(partyTaxCountry(inv.Supplier))
	}

	norm.Normalize(inv)

	for _, tag := range inv.Tags.List {
		if !tag.In(inv.supportedTags()...) {
			return fmt.Errorf("$tags: '%s' undefined", tag)
		}
	}

	if err := calculate(inv); err != nil {
		return err
	}

	if err := inv.prepareScenarios(); err != nil {
		return err
	}

	return nil
}

func (inv *Invoice) supportedTags() []cbc.Key {
	ts := defaultInvoiceTags
	if r := inv.RegimeDef(); r != nil {
		ts = ts.Merge(tax.TagSetForSchema(r.Tags, ShortSchemaInvoice))
	}
	for _, a := range inv.AddonDefs() {
		ts = ts.Merge(tax.TagSetForSchema(a.Tags, ShortSchemaInvoice))
	}
	return ts.Keys()
}

// RemoveIncludedTaxes is a special function that will go through all prices which may include
// the tax included in the invoice, and remove them.
//
// This method will call "Calculate" on the invoice automatically after removing the taxes.
//
// If after removing taxes the totals don't match, a rounding error will be added to the
// invoice totals. In most scenarios this shouldn't be more than a cent or two.
//
// Documents that inherit the `currency` rounding rule from their tax regime are
// switched to `precise`, as the tax-exclusive prices need more decimal places than
// the currency to reproduce the original tax amounts. A rounding rule set on the
// document itself is respected. Use RoundToCurrency afterwards when every amount
// needs to fit the currency's precision.
//
// This method will replace the invoice contents in place, or return an error.
func (inv *Invoice) RemoveIncludedTaxes() error {
	return removeIncludedTaxes(inv)
}

/** Calculation Interface Methods **/

// GetCurrency provides the documents current currency code.
func (inv *Invoice) GetCurrency() currency.Code {
	return inv.Currency
}

// GetExchangeRates provides the documents exchange rates that can be used for currency conversion.
func (inv *Invoice) GetExchangeRates() []*currency.ExchangeRate {
	return inv.ExchangeRates
}

func (inv *Invoice) getIssueDate() cal.Date {
	return inv.IssueDate
}
func (inv *Invoice) getValueDate() *cal.Date {
	return inv.ValueDate
}
func (inv *Invoice) getTax() *Tax {
	return inv.Tax
}
func (inv *Invoice) getPreceding() []*org.DocumentRef {
	return inv.Preceding
}
func (inv *Invoice) getSeparator() cbc.Separator {
	return inv.Separator
}
func (inv *Invoice) getCustomer() *org.Party {
	return inv.Customer
}
func (inv *Invoice) getLines() []*Line {
	return inv.Lines
}
func (inv *Invoice) getDiscounts() []*Discount {
	return inv.Discounts
}
func (inv *Invoice) getCharges() []*Charge {
	return inv.Charges
}
func (inv *Invoice) getPaymentDetails() *PaymentDetails {
	return inv.Payment
}
func (inv *Invoice) getTotals() *Totals {
	return inv.Totals
}
func (inv *Invoice) getComplements() []*schema.Object {
	return inv.Complements
}

func (inv *Invoice) setIssueDate(d cal.Date) {
	inv.IssueDate = d
}
func (inv *Invoice) setCurrency(c currency.Code) {
	inv.Currency = c
}
func (inv *Invoice) setTax(tx *Tax) {
	inv.Tax = tx
}
func (inv *Invoice) setTotals(t *Totals) {
	inv.Totals = t
}

// FromEndpoint returns the endpoint of the party most likely to be
// sending this invoice. By default that's the supplier; when the
// invoice is tagged `self-billed` the customer issues the invoice on
// behalf of the supplier, so the direction inverts.
func (inv *Invoice) FromEndpoint() *org.Endpoint {
	if inv == nil {
		return nil
	}
	if inv.HasTags(tax.TagSelfBilled) {
		return inv.Customer.FirstEndpoint()
	}
	return inv.Supplier.FirstEndpoint()
}

// ToEndpoint returns the endpoint of the party most likely to be
// receiving this invoice. Inverse of FromEndpoint — see notes there
// on the self-billed flip.
func (inv *Invoice) ToEndpoint() *org.Endpoint {
	if inv == nil {
		return nil
	}
	if inv.HasTags(tax.TagSelfBilled) {
		return inv.Supplier.FirstEndpoint()
	}
	return inv.Customer.FirstEndpoint()
}

/** ---- **/

// UnmarshalJSON implements the json.Unmarshaler interface and provides any
// data migrations that might be required.
func (inv *Invoice) UnmarshalJSON(data []byte) error {
	type Alias Invoice
	if err := json.Unmarshal(data, (*Alias)(inv)); err != nil {
		return err
	}
	// Ensure there is regime set when coming in from a raw JSON source.
	if inv.Regime.IsEmpty() {
		inv.SetRegime(partyTaxCountry(inv.Supplier))
	}
	// Copy the old tags array from the tax object to the invoice's $tags attribute.
	if inv.Tax != nil && len(inv.Tax.tags) > 0 {
		inv.SetTags(inv.Tax.tags...)
	}
	return nil
}

// JSONSchemaExtend extends the schema with additional property details
func (inv Invoice) JSONSchemaExtend(js *jsonschema.Schema) {
	props := js.Properties
	// Extend type list
	if its, ok := props.Get("type"); ok {
		its.OneOf = make([]*jsonschema.Schema, len(InvoiceTypes))
		for i, kd := range InvoiceTypes {
			its.OneOf[i] = &jsonschema.Schema{
				Const:       kd.Key.String(),
				Title:       kd.Name.String(),
				Description: kd.Desc.String(),
			}
		}
	}
	inv.Tags.JSONSchemaExtendWithDefs(js, defaultInvoiceTags.List)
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
