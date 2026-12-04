package en16931

import (
	"fmt"

	"github.com/invopop/gobl/catalogues/cef"
	"github.com/invopop/gobl/catalogues/untdid"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/regimes/es"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/gobl/tax"
)

// Official subset of UNTDID 5305 category codes recognized by the EN 16931
const (
	TaxCategoryStandard       cbc.Code = "S"
	TaxCategoryZero           cbc.Code = "Z"
	TaxCategoryExempt         cbc.Code = "E"
	TaxCategoryReverseCharge  cbc.Code = "AE"
	TaxCategoryIntraCommunity cbc.Code = "K"
	TaxCategoryExport         cbc.Code = "G"
	TaxCategoryOutsideScope   cbc.Code = "O"
	TaxCategoryIGIC           cbc.Code = "L" // Canary Islands
	TaxCategoryIPSI           cbc.Code = "M" // Ceuta and Melilla
)

// exemptTaxCategories lists the UNTDID 5305 codes that require either
// a CEF VATEX code or an exemption reason note.
var exemptTaxCategories = []cbc.Code{
	TaxCategoryExempt, TaxCategoryReverseCharge, TaxCategoryIntraCommunity,
	TaxCategoryExport, TaxCategoryOutsideScope,
}

// VAT key mapping from GOBL tax keys to UNTDID 5305 codes.
var vatKeyMap = tax.ExtensionsOf(cbc.CodeMap{
	tax.KeyStandard:       TaxCategoryStandard,
	tax.KeyZero:           TaxCategoryZero,
	tax.KeyExempt:         TaxCategoryExempt,
	tax.KeyReverseCharge:  TaxCategoryReverseCharge,
	tax.KeyIntraCommunity: TaxCategoryIntraCommunity,
	tax.KeyExport:         TaxCategoryExport,
	tax.KeyOutsideScope:   TaxCategoryOutsideScope,
})

// EN 16931-1:2017 has no tax categories for margin schemes, so they are
// reported as exempt (E) with the CEF VATEX code of the scheme. VATEX-EU-D
// is the travel agents scheme, as in the UNTDID 5305 code D, even though
// the CEF catalogue describes it as second-hand means of transport.
// National margin schemes (plain "margin") have no VATEX code.
var marginVATEXMap = tax.ExtensionsOf(cbc.CodeMap{
	tax.KeyMarginTravel:     "VATEX-EU-D",
	tax.KeyMarginSecondHand: "VATEX-EU-F",
	tax.KeyMarginArt:        "VATEX-EU-I",
	tax.KeyMarginAntiques:   "VATEX-EU-J",
})

// vatCategoryCode provides the UNTDID 5305 code for a VAT key.
func vatCategoryCode(key cbc.Key) cbc.Code {
	if !marginVATEXMap.Get(key).IsEmpty() {
		return TaxCategoryExempt
	}
	return vatKeyMap.Get(key)
}

// NormalizeTaxCombo ensures that the tax combo object is correctly assigned
// an extension for the tax category code based on its category and key. This method
// is public so that it can be used outside of the addon context.
func NormalizeTaxCombo(tc *tax.Combo) {
	switch tc.Category {
	case tax.CategoryVAT:
		if tc.Key.IsEmpty() {
			// Try doing a reverse map of the VAT category key
			k := vatKeyMap.Lookup(tc.Ext.Get(untdid.ExtKeyTaxCategory))
			if k.IsEmpty() {
				k = tax.KeyStandard
			}
			tc.Key = k
		}
		tc.Ext = tc.Ext.Set(untdid.ExtKeyTaxCategory, vatCategoryCode(tc.Key))
		if code := marginVATEXMap.Get(tc.Key); !code.IsEmpty() {
			// The key determines the VATEX code, as it does the category.
			tc.Ext = tc.Ext.Set(cef.ExtKeyVATEX, code)
		}
	case es.TaxCategoryIGIC:
		tc.Ext = tc.Ext.Set(untdid.ExtKeyTaxCategory, TaxCategoryIGIC)
	case es.TaxCategoryIPSI:
		tc.Ext = tc.Ext.Set(untdid.ExtKeyTaxCategory, TaxCategoryIPSI)
	default:
		// Assume any other tax is outside the scope.
		tc.Ext = tc.Ext.Set(untdid.ExtKeyTaxCategory, TaxCategoryOutsideScope)
	}
}

func taxComboRules() *rules.Set {
	return rules.For(new(tax.Combo),
		rules.Field("ext",
			rules.Assert("01", "tax category extension is required",
				tax.ExtensionsRequire(untdid.ExtKeyTaxCategory),
			),
		),
		rules.When(is.Func("is VAT", taxComboIsVAT),
			rules.Field("ext",
				rules.Assert("02", "VAT category code must be valid",
					tax.ExtensionsHasCodes(untdid.ExtKeyTaxCategory, vatKeyMap.Values()...),
				),
			),
			rules.Field("key",
				rules.Assert("08",
					fmt.Sprintf(
						"VAT key '%s' is not supported by EN 16931-1:2017, which has no category for national margin schemes; use '%s', '%s', '%s' or '%s' if one applies",
						tax.KeyMargin, tax.KeyMarginTravel, tax.KeyMarginSecondHand, tax.KeyMarginArt, tax.KeyMarginAntiques,
					),
					is.NotIn(tax.KeyMargin),
				),
			),
		),
		// BR-E-05: margin schemes are reported as exempt, which requires a 0% rate
		rules.When(is.Func("is margin scheme", taxComboIsMarginScheme),
			rules.Field("percent",
				rules.AssertIfPresent("09", "margin scheme VAT percent must be 0% under EN 16931-1:2017, which reports margin schemes as exempt (BR-E-05)",
					num.Equals(num.PercentageZero),
				),
			),
		),
		rules.When(is.Func("is IGIC", taxComboIsIGIC),
			rules.Field("ext",
				rules.Assert("03", "must use IGIC category code",
					tax.ExtensionsHasCodes(untdid.ExtKeyTaxCategory, TaxCategoryIGIC),
				),
			),
			// IGIC shares the VAT keys, but margin schemes are only mapped for VAT
			rules.Field("key",
				rules.Assert("10", "IGIC margin scheme keys are not supported by EN 16931-1:2017, which reports margin schemes only for VAT",
					is.Not(cbc.HasValidKeyIn(tax.KeyMargin)),
				),
			),
		),
		rules.When(is.Func("is IPSI", taxComboIsIPSI),
			rules.Field("ext",
				rules.Assert("04", "must use IPSI category code",
					tax.ExtensionsHasCodes(untdid.ExtKeyTaxCategory, TaxCategoryIPSI),
				),
			),
		),
		rules.When(is.Func("is outside scope", taxComboIsOutsideScope),
			rules.Field("ext",
				rules.Assert("05", "must use outside scope category code",
					tax.ExtensionsHasCodes(untdid.ExtKeyTaxCategory, TaxCategoryOutsideScope),
				),
			),
		),
		// BR-S-10, BR-Z-10: standard, zero-rated, IGIC, and IPSI shall NOT have a VATEX code
		rules.When(is.Func("is non-exempt", taxComboIsNonExempt),
			rules.Field("ext",
				rules.Assert("07", "VATEX extension must not be set for standard, zero, IGIC, or IPSI categories (BR-S-10, BR-Z-10)",
					tax.ExtensionsExclude(cef.ExtKeyVATEX),
				),
			),
		),
	)
}

func taxComboIsVAT(val any) bool {
	tc, ok := val.(*tax.Combo)
	return ok && tc != nil && tc.Category == tax.CategoryVAT
}

func taxComboIsMarginScheme(val any) bool {
	tc, ok := val.(*tax.Combo)
	return ok && tc != nil && tc.Category == tax.CategoryVAT && !marginVATEXMap.Get(tc.Key).IsEmpty()
}

func taxComboIsIGIC(val any) bool {
	tc, ok := val.(*tax.Combo)
	return ok && tc != nil && tc.Category == es.TaxCategoryIGIC
}

func taxComboIsIPSI(val any) bool {
	tc, ok := val.(*tax.Combo)
	return ok && tc != nil && tc.Category == es.TaxCategoryIPSI
}

func taxComboIsOutsideScope(val any) bool {
	tc, ok := val.(*tax.Combo)
	return ok && tc != nil && !tc.Category.In(tax.CategoryVAT, es.TaxCategoryIGIC, es.TaxCategoryIPSI)
}

func taxComboIsNonExempt(val any) bool {
	tc, ok := val.(*tax.Combo)
	return ok && tc != nil && tc.Ext.Get(untdid.ExtKeyTaxCategory).In(TaxCategoryStandard, TaxCategoryZero, TaxCategoryIGIC, TaxCategoryIPSI)
}
