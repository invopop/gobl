package acc

import (
	"testing"

	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/rules"
	"github.com/stretchr/testify/assert"
)

// TestRuleTestsIgnoreOtherValues checks that the tests behind the rules pass
// values they don't apply to, such as nil or another type, leaving them to
// the rules that require them.
func TestRuleTestsIgnoreOtherValues(t *testing.T) {
	tests := map[string]func(any) bool{
		"accountCodesUnique":      accountCodesUnique,
		"chartParentsDefined":     chartParentsDefined,
		"codingOneDocument":       codingOneDocument,
		"codingDocumentUUID":      codingDocumentUUID,
		"dimensionCodesPresent":   dimensionCodesPresent,
		"dimensionParentsDefined": dimensionParentsDefined,
		"dimensionValuesUnique":   dimensionValuesUnique,
		"ledgerDimensionsUnique":  ledgerDimensionsUnique,
		"refPresent":              refPresent,
		"refSeriesCoded":          refSeriesCoded,
		"taxRowsUnique":           taxRowsUnique,
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			assert.True(t, test("other"))
		})
	}
	t.Run("nil pointers", func(t *testing.T) {
		assert.True(t, chartParentsDefined((*Chart)(nil)))
		assert.True(t, codingOneDocument((*Coding)(nil)))
		assert.True(t, codingDocumentUUID((*Coding)(nil)))
		assert.True(t, dimensionParentsDefined((*Dimension)(nil)))
		assert.True(t, refPresent((*Ref)(nil)))
		assert.True(t, refSeriesCoded((*Ref)(nil)))
	})
	t.Run("combo of another value", func(t *testing.T) {
		test := taxRowComboValid(func(rules.Context, any) bool { return false })
		var ctx rules.Context
		assert.True(t, test(ctx, &org.Party{}))
		assert.True(t, test(ctx, (*TaxRow)(nil)))
	})
}
