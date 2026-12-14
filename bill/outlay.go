package bill

import (
	"encoding/json"

	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/gobl/uuid"
)

// Outlay is an amount charged on behalf of a third party that is not part of
// the invoice itself, but must still be paid. Outlays are not taxed and are
// added to the amount payable.
type Outlay struct {
	uuid.Identify
	// What the outlay was for.
	Description string `json:"description" jsonschema:"title=Description"`
	// Amount to be paid.
	Amount num.Amount `json:"amount" jsonschema:"title=Amount"`
}

func outlayRules() *rules.Set {
	return rules.For(new(Outlay),
		rules.Field("description",
			rules.Assert("01", "description is required", is.Present),
		),
		rules.Field("amount",
			rules.Assert("02", "amount is required", num.NotZero),
		),
	)
}

func normalizeOutlay(o *Outlay) {
	uuid.Normalize(&o.UUID)
	o.Description = cbc.NormalizeString(o.Description)
}

// UnmarshalJSON migrates the legacy desc field to description.
func (o *Outlay) UnmarshalJSON(data []byte) error {
	type Alias Outlay
	aux := struct {
		Desc string `json:"desc"`
		*Alias
	}{
		Alias: (*Alias)(o),
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	if aux.Desc != "" && o.Description == "" {
		o.Description = aux.Desc
	}
	return nil
}

// calculateOutlays rounds each outlay to the currency and returns their sum,
// or nil when there are none.
func calculateOutlays(outlays []*Outlay, zero num.Amount) *num.Amount {
	var sum *num.Amount
	for _, o := range outlays {
		if o == nil {
			continue
		}
		o.Amount = o.Amount.Rescale(zero.Exp())
		if sum == nil {
			sum = &zero
		}
		s := sum.Add(o.Amount)
		sum = &s
	}
	return sum
}

func convertOutlaysInto(ex *currency.ExchangeRate, outlays []*Outlay) []*Outlay {
	if len(outlays) == 0 {
		return nil
	}
	os := make([]*Outlay, len(outlays))
	for i, o := range outlays {
		o2 := *o
		o2.Amount = o2.Amount.Upscale(defaultCurrencyConversionAccuracy).Multiply(ex.Amount)
		os[i] = &o2
	}
	return os
}
