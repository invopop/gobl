// Package pay handles models related to payments.
package pay

import (
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/schema"
)

// Short schema IDs of objects used inside documents
const (
	ShortSchemaInstructions = "pay/instructions"
	ShortSchemaRecord       = "pay/record"
	ShortSchemaTerms        = "pay/terms"
)

func init() {
	schema.Register(schema.GOBL.Add("pay"),
		Card{},
		CreditTransfer{},
		DirectDebit{},
		EarlyDiscount{},
		Instructions{},
		LatePenalty{},
		Online{},
		Record{},
		Terms{},
	)
	rules.Register(
		"pay",
		rules.GOBL.Add("PAY"),
		directDebitRules(),
		dueDateRules(),
		earlyDiscountRules(),
		instructionsRules(),
		latePenaltyRules(),
		onlineRules(),
		recordRules(),
		termsRules(),
	)
}
