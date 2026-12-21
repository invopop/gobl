package tax_test

import (
	"encoding/json"
	"testing"

	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCategoryCodesJSON(t *testing.T) {
	t.Run("reads a plain string as a list of one", func(t *testing.T) {
		var cc tax.CategoryCodes
		require.NoError(t, json.Unmarshal([]byte(`"VAT"`), &cc))
		assert.Equal(t, tax.CategoryCodes{tax.CategoryVAT}, cc)
	})
	t.Run("reads an empty string as an empty list", func(t *testing.T) {
		cc := tax.CategoryCodes{tax.CategoryVAT}
		require.NoError(t, json.Unmarshal([]byte(`""`), &cc))
		assert.True(t, cc.IsEmpty())
	})
	t.Run("reads a list", func(t *testing.T) {
		var cc tax.CategoryCodes
		require.NoError(t, json.Unmarshal([]byte(`["VAT","PP"]`), &cc))
		assert.Equal(t, tax.CategoryCodes{tax.CategoryVAT, "PP"}, cc)
	})
	t.Run("refuses anything else", func(t *testing.T) {
		var cc tax.CategoryCodes
		assert.Error(t, json.Unmarshal([]byte(`{"cat":"VAT"}`), &cc))
	})
	t.Run("writes one code as a plain string", func(t *testing.T) {
		data, err := json.Marshal(tax.CategoryCodes{tax.CategoryVAT})
		require.NoError(t, err)
		assert.JSONEq(t, `"VAT"`, string(data))
	})
	t.Run("writes several codes as a list", func(t *testing.T) {
		data, err := json.Marshal(tax.CategoryCodes{tax.CategoryVAT, "PP"})
		require.NoError(t, err)
		assert.JSONEq(t, `["VAT","PP"]`, string(data))
	})
}

func TestCategoryCodesHas(t *testing.T) {
	cc := tax.CategoryCodes{tax.CategoryVAT, "PP"}
	assert.True(t, cc.Has("PP"))
	assert.False(t, cc.Has(tax.CategoryGST))
	assert.False(t, tax.CategoryCodes(nil).Has(tax.CategoryVAT))
}

func TestCategoryCodesJSONSchema(t *testing.T) {
	s := tax.CategoryCodes{}.JSONSchema()
	require.Len(t, s.OneOf, 2)
	assert.Equal(t, "string", s.OneOf[0].Type)
	assert.Equal(t, "array", s.OneOf[1].Type)
	assert.Equal(t, s.OneOf[0], s.OneOf[1].Items)
	assert.True(t, s.OneOf[1].UniqueItems)
}
