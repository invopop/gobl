package es_test

import (
	"testing"

	"github.com/invopop/gobl/i18n"
	"github.com/invopop/gobl/regimes/es"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTaxRegion(t *testing.T) {
	if err := rules.Validate(es.New()); err != nil {
		t.Errorf("Validation on tax def failed: %v", err.Error())
	}
}

func TestVATNameInPortuguese(t *testing.T) {
	cat := es.New().CategoryDef(tax.CategoryVAT)
	require.NotNil(t, cat)
	assert.Equal(t, "IVA", cat.Name.In(i18n.PT))
	assert.Equal(t, "Imposto sobre o Valor Acrescentado", cat.Title.In(i18n.PT))
}
