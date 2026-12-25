package ar

import (
	"errors"
	"slices"

	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/gobl/tax"
)

// CUIT (Clave Única de Identificación Tributaria) and CUIL (Clave Única de Identificación Laboral)
// are 11-digit tax identification codes used in Argentina.
//
// Format: XX-XXXXXXXX-X (typically displayed with hyphens, but stored without)
//
// The validation algorithm uses modulo 11 with specific multipliers.
// Multipliers sequence: [5, 4, 3, 2, 7, 6, 5, 4, 3, 2]
//
// Validation steps:
//  1. Multiply each of the first 10 digits by the corresponding multiplier
//  2. Sum all the results
//  3. Calculate: checkDigit = 11 - (sum % 11)
//  4. Special cases:
//     - If checkDigit = 11, then checkDigit = 0
//     - If checkDigit = 10, then checkDigit = 9
//
// Common prefixes:
//   - 20: Male individual (CUIL)
//   - 23: Individual with check digit conflict resolution
//   - 24: Individual (contingency prefix, used when 20/27 is unavailable, e.g. a shared DNI)
//   - 27: Female individual (CUIL)
//   - 30: Company/Legal entity (CUIT)
//   - 33: Company with check digit conflict resolution
//   - 34: Company/Legal entity (CUIT), e.g. 34-99903208-9 (Gobierno de la Ciudad de Buenos Aires)
//
// References:
// - Algorithm explanation: https://whiz.tools/en/legal-business/argentinian-cuit-cuil-generator-validator
// - Wikipedia: https://es.wikipedia.org/wiki/Clave_%C3%9Anica_de_Identificaci%C3%B3n_Tributaria
// - Prefix 34 in use: https://buenosaires.gob.ar/gcaba_historico/cuit-del-gobierno-de-la-ciudad

var validTypeCodes = []string{"20", "23", "24", "27", "30", "33", "34"}

func normalizeTaxIdentity(tID *tax.Identity) {
	// Use standard normalization to remove spaces and convert to uppercase
	tax.NormalizeIdentity(tID)
}

func taxIdentityRules() *rules.Set {
	return rules.For(new(tax.Identity),
		rules.When(tax.IdentityIn("AR"),
			rules.Field("code",
				rules.AssertIfPresent("01", "invalid Argentine tax identity code",
					is.Func("valid", isValidTaxIdentityCode),
				),
			),
		),
	)
}

func isValidTaxIdentityCode(value any) bool {
	code, ok := value.(cbc.Code)
	if !ok || code == "" {
		return false
	}
	return validateTaxCode(code.String()) == nil
}

func validateTaxCode(val string) error {
	// CUIT/CUIL must be exactly 11 digits
	if len(val) != 11 {
		return errors.New("must have 11 digits")
	}

	// Verify all characters are digits
	for _, char := range val {
		if char < '0' || char > '9' {
			return errors.New("must contain only digits")
		}
	}

	// Validate prefix
	prefix := val[0:2]
	if !slices.Contains(validTypeCodes, prefix) {
		return errors.New("invalid prefix")
	}

	// Validate using modulo 11 algorithm
	return validateCUITCUILChecksum(val)
}

func validateCUITCUILChecksum(code string) error {
	// Multipliers for CUIT/CUIL validation
	multipliers := []int{5, 4, 3, 2, 7, 6, 5, 4, 3, 2}

	// Calculate the sum
	sum := 0
	for i := 0; i < 10; i++ {
		digit := int(code[i] - '0')
		sum += digit * multipliers[i]
	}

	// Calculate expected check digit
	remainder := sum % 11
	expectedCheckDigit := 11 - remainder

	// Special cases for check digit
	switch expectedCheckDigit {
	case 11:
		expectedCheckDigit = 0
	case 10:
		expectedCheckDigit = 9
	}

	// Get actual check digit (last digit)
	actualCheckDigit := int(code[10] - '0')

	// Verify check digit matches
	if actualCheckDigit != expectedCheckDigit {
		return errors.New("verification digit mismatch")
	}

	return nil
}
