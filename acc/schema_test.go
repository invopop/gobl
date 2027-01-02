package acc_test

import (
	"encoding/json"
	"testing"

	"github.com/invopop/gobl/acc"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/jsonschema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// schemaWith provides a JSON Schema with the empty properties given.
func schemaWith(t *testing.T, props string) *jsonschema.Schema {
	t.Helper()
	js := new(jsonschema.Schema)
	require.NoError(t, json.Unmarshal([]byte(`{"type":"object","properties":{`+props+`}}`), js))
	return js
}

type calculable interface {
	Calculate() error
}

// TestSchemaExamples checks that the examples added to each document's
// schema are valid documents themselves.
func TestSchemaExamples(t *testing.T) {
	tests := map[string]struct {
		extend func(*jsonschema.Schema)
		doc    func() calculable
	}{
		"chart":     {acc.Chart{}.JSONSchemaExtend, func() calculable { return new(acc.Chart) }},
		"coding":    {acc.Coding{}.JSONSchemaExtend, func() calculable { return new(acc.Coding) }},
		"dimension": {acc.Dimension{}.JSONSchemaExtend, func() calculable { return new(acc.Dimension) }},
		"journal":   {acc.Journal{}.JSONSchemaExtend, func() calculable { return new(acc.Journal) }},
		"ledger":    {acc.Ledger{}.JSONSchemaExtend, func() calculable { return new(acc.Ledger) }},
		"tax table": {acc.TaxTable{}.JSONSchemaExtend, func() calculable { return new(acc.TaxTable) }},
	}
	for name, ts := range tests {
		t.Run(name, func(t *testing.T) {
			js := schemaWith(t, "")
			ts.extend(js)
			require.NotEmpty(t, js.Examples)
			for _, ex := range js.Examples {
				data, err := json.Marshal(ex)
				require.NoError(t, err)
				doc := ts.doc()
				require.NoError(t, json.Unmarshal(data, doc))
				require.NoError(t, doc.Calculate())
				assert.NoError(t, rules.Validate(doc))
			}
		})
	}
}

func TestSchemaKeyDefinitions(t *testing.T) {
	t.Run("account", func(t *testing.T) {
		js := schemaWith(t, `"type":{},"role":{}`)
		acc.Account{}.JSONSchemaExtend(js)
		prop, _ := js.Properties.Get("type")
		assert.Len(t, prop.OneOf, len(acc.AccountTypes))
		assert.Equal(t, acc.AccountTypes[0].Key.String(), prop.OneOf[0].Const)
		assert.Equal(t, acc.AccountTypes[0].Name.String(), prop.OneOf[0].Title)
		prop, _ = js.Properties.Get("role")
		assert.Len(t, prop.OneOf, len(acc.AccountRoles))
	})
	t.Run("tax row", func(t *testing.T) {
		js := schemaWith(t, `"side":{},"profile":{},"exigibility":{}`)
		acc.TaxRow{}.JSONSchemaExtend(js)
		prop, _ := js.Properties.Get("side")
		assert.Len(t, prop.OneOf, len(acc.TaxRowSides))
		prop, _ = js.Properties.Get("profile")
		assert.Len(t, prop.OneOf, len(acc.TaxRowProfiles))
		prop, _ = js.Properties.Get("exigibility")
		assert.Len(t, prop.OneOf, len(acc.TaxRowExigibilities))
	})
	t.Run("journal", func(t *testing.T) {
		js := schemaWith(t, `"type":{}`)
		acc.Journal{}.JSONSchemaExtend(js)
		prop, _ := js.Properties.Get("type")
		assert.Len(t, prop.OneOf, len(acc.JournalTypes))
	})
	t.Run("ledger dimension", func(t *testing.T) {
		js := schemaWith(t, `"key":{}`)
		acc.LedgerDimension{}.JSONSchemaExtend(js)
		prop, _ := js.Properties.Get("key")
		assert.Len(t, prop.AnyOf, len(acc.DimensionKeys)+1, "and any other")
	})
	t.Run("tax row without properties", func(t *testing.T) {
		js := schemaWith(t, "")
		assert.NotPanics(t, func() { acc.TaxRow{}.JSONSchemaExtend(js) })
	})
	t.Run("tax row match", func(t *testing.T) {
		js := schemaWith(t, `"parties":{"type":"array","items":{"type":"string"}}`)
		acc.TaxRowMatch{}.JSONSchemaExtend(js)
		prop, _ := js.Properties.Get("parties")
		assert.Len(t, prop.Items.OneOf, len(acc.TaxRowParties))
	})
}
