package rel_test

import (
	"encoding/json"
	"testing"

	"github.com/invopop/gobl/rel"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/jsonschema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
		"offering":    {rel.Offering{}.JSONSchemaExtend, func() calculable { return new(rel.Offering) }},
		"partnership": {rel.Partnership{}.JSONSchemaExtend, func() calculable { return new(rel.Partnership) }},
	}
	for name, ts := range tests {
		t.Run(name, func(t *testing.T) {
			js := new(jsonschema.Schema)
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
