package pay

import (
	"encoding/json"
	"strings"

	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/gobl/tax"
	"github.com/invopop/jsonschema"
)

// Terms defines when we expect the customer to pay, or have paid, for
// the contents of the document.
type Terms struct {
	// Type of terms to be applied.
	Key cbc.Key `json:"key,omitempty" jsonschema:"title=Key"`
	// Set of dates for agreed payments.
	DueDates []*DueDate `json:"due_dates,omitempty" jsonschema:"title=Due Dates"`
	// Description of the conditions for payment.
	Notes string `json:"notes,omitempty" jsonschema:"title=Notes"`
	// Discounts offered for paying early. Only the highest applicable discount applies.
	Discounts []*EarlyDiscount `json:"discounts,omitempty" jsonschema:"title=Early Payment Discounts"`
	// Penalties applied for paying late. The one with the latest start date applies.
	Penalties []*LatePenalty `json:"penalties,omitempty" jsonschema:"title=Late Payment Penalties"`
	// Extensions to the terms for local codes.
	Ext tax.Extensions `json:"ext,omitzero" jsonschema:"title=Extensions"`
}

// TermKeyDef holds a definition of a single payment term key
type TermKeyDef struct {
	// The key being defined
	Key cbc.Key `json:"key" jsonschema:"title=Key"`
	// Human readable title for the key
	Title string `json:"title" jsonschema:"title=Title"`
	// Human text for the key
	Description string `json:"description" jsonschema:"title=Description"`
	// The equivalent UNTDID 4279 Code
	UNTDID4279 cbc.Code `json:"untdid4279" jsonschema:"title=UNTDID 4279 Code"`
}

// Pre-defined Payment Terms based on UNTDID 4279
const (
	// End of Month
	TermKeyEndOfMonth cbc.Key = "end-of-month"
	// Due on a specific date
	TermKeyDueDate cbc.Key = "due-date"
	// Deferred until after the due dates
	TermKeyDeferred cbc.Key = "deferred"
	// Month after the present
	TermKeyProximo cbc.Key = "proximo"
	// on receipt of invoice
	TermKeyInstant cbc.Key = "instant"
	// chosen by buyer
	TermKeyElective cbc.Key = "elective"
	// Seller to advise buyer in separate transaction
	TermKeyPending cbc.Key = "pending"
	// Payment made in advance
	TermKeyAdvanced cbc.Key = "advanced"
	// Payment on Delivery
	TermKeyDelivery cbc.Key = "delivery"
	// Not yet defined
	TermKeyUndefined cbc.Key = "undefined"
)

// TermKeyDefinitions includes all the currently accepted
// GOBL Payment Term definitions.
var TermKeyDefinitions = []TermKeyDef{
	{TermKeyEndOfMonth, "End of Month", "End of month", "2"},
	{TermKeyDueDate, "Due Date", "Due on a specific date", "3"},
	{TermKeyDeferred, "Deferred", "Deferred until after the due date", "4"},
	{TermKeyProximo, "Proximo", "Month after the present", "9"},
	{TermKeyInstant, "Instant", "On receipt of invoice", "10"},
	{TermKeyElective, "Elective", "Chosen by the buyer", "11"},
	{TermKeyPending, "Pending", "Seller to advise buyer in separate transaction", "13"},
	{TermKeyAdvanced, "Advanced", "Payment made in advance", "32"},
	{TermKeyDelivery, "Delivery", "Payment on Delivery", "52"}, // Cash on Delivery (COD)
	{TermKeyUndefined, "Undefined", "Not yet defined", "16"},
}

func termsRules() *rules.Set {
	termKeys := make([]any, len(TermKeyDefinitions))
	for i, v := range TermKeyDefinitions {
		termKeys[i] = v.Key
	}
	return rules.For(new(Terms),
		rules.Field("key",
			rules.AssertIfPresent("01", "key must be valid", is.In(termKeys...)),
		),
	)
}

// UnmarshalJSON handles backwards compatibility for the deprecated "detail" field.
func (t *Terms) UnmarshalJSON(data []byte) error {
	type Alias Terms
	aux := struct {
		*Alias
		Detail string `json:"detail,omitempty"`
	}{
		Alias: (*Alias)(t),
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	// Map detail to notes if detail is present
	if aux.Detail != "" {
		if t.Notes != "" {
			t.Notes = strings.TrimSpace(t.Notes)
			t.Notes, _ = strings.CutSuffix(t.Notes, ".")
			t.Notes += ". " + aux.Detail
		} else {
			t.Notes = aux.Detail
		}

	}
	return nil
}

// DueDate contains an amount that should be paid by the given date.
type DueDate struct {
	Date     *cal.Date       `json:"date" jsonschema:"title=Date,description=When the payment is due."`
	Notes    string          `json:"notes,omitempty" jsonschema:"title=Notes,description=Other details to take into account for the due date."`
	Amount   *num.Amount     `json:"amount,omitempty" jsonschema:"title=Amount,description=How much needs to be paid by the date."`
	Percent  *num.Percentage `json:"percent,omitempty" jsonschema:"title=Percent,description=Percentage of the total that should be paid by the date."`
	Currency currency.Code   `json:"currency,omitempty" jsonschema:"title=Currency,description=If different from the parent document's base currency."`
}

func dueDateRules() *rules.Set {
	return rules.For(new(DueDate),
		rules.Field("date",
			rules.Assert("01", "date is required", is.Present),
		),
		rules.Field("amount",
			rules.Assert("02", "amount must not be zero", num.NotZero),
		),
	)
}

// EarlyDiscount describes a discount offered on the amount to be paid if payment
// is made before the end date. It does not alter the document's totals.
type EarlyDiscount struct {
	// Last date on which payment qualifies for the discount.
	End *cal.Date `json:"end" jsonschema:"title=End Date"`
	// Percentage of the total with tax to be discounted.
	Percent *num.Percentage `json:"percent,omitempty" jsonschema:"title=Percent"`
	// Amount, including tax, to be discounted.
	Amount *num.Amount `json:"amount,omitempty" jsonschema:"title=Amount"`
}

func earlyDiscountRules() *rules.Set {
	return rules.For(new(EarlyDiscount),
		rules.Field("end",
			rules.Assert("01", "end date is required", is.Present),
		),
	)
}

// LatePenalty describes a penalty added to the amount to be paid if payment is
// made after the start date. It does not alter the document's totals.
type LatePenalty struct {
	// Date from which the penalty applies.
	Start *cal.Date `json:"start" jsonschema:"title=Start Date"`
	// Yearly interest percentage of the total with tax.
	Percent *num.Percentage `json:"percent,omitempty" jsonschema:"title=Yearly Interest Percent"`
	// Fixed amount, including tax, to be added.
	Amount *num.Amount `json:"amount,omitempty" jsonschema:"title=Amount"`
}

func latePenaltyRules() *rules.Set {
	return rules.For(new(LatePenalty),
		rules.Field("start",
			rules.Assert("01", "start date is required", is.Present),
		),
	)
}

// UNTDID4279 returns the UNTDID 4279 code associated with the terms key.
func (t *Terms) UNTDID4279() cbc.Code {
	for _, v := range TermKeyDefinitions {
		if t.Key == v.Key {
			return v.UNTDID4279
		}
	}
	return cbc.CodeEmpty
}

// CalculateDues goes through each DueDate. If it has a percentage
// value set, it'll be used to calculate the amount, which is removed
// when nothing remains to be paid. Due dates without an amount or
// percentage are left untouched.
func (t *Terms) CalculateDues(zero num.Amount, sum num.Amount) {
	if t == nil {
		return
	}
	for _, dd := range t.DueDates {
		if dd == nil {
			continue
		}
		if dd.Percent != nil && !dd.Percent.IsZero() {
			if sum.IsZero() {
				dd.Amount = nil
				continue
			}
			a := dd.Percent.Of(sum)
			dd.Amount = &a
		}
		if dd.Amount != nil {
			a := dd.Amount.Rescale(zero.Exp())
			dd.Amount = &a
		}
	}
}

// JSONSchemaExtend adds the payment terms key list to the schema.
func (Terms) JSONSchemaExtend(schema *jsonschema.Schema) {
	prop, ok := schema.Properties.Get("key")
	if ok {
		prop.OneOf = make([]*jsonschema.Schema, len(TermKeyDefinitions))
		for i, v := range TermKeyDefinitions {
			prop.OneOf[i] = &jsonschema.Schema{
				Const:       v.Key,
				Title:       v.Title,
				Description: v.Description,
			}
		}
	}
}
