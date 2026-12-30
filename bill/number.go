package bill

import (
	"slices"

	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/gobl/tax"
)

// numbered is implemented by the documents that are identified by a series
// and a code which may need to be joined into a single number.
type numbered interface {
	RegimeDef() *tax.RegimeDef
	AddonDefs() []*tax.AddonDef
	getSeparator() cbc.Separator
}

// joinNumber joins a series and code with the document's separator, or with
// the default of its tax regime and add-ons when it has none.
func joinNumber(doc numbered, series, code cbc.Code) cbc.Code {
	return tax.SeparatorFor(doc.getSeparator(), doc.RegimeDef(), doc.AddonDefs()...).Join(series, code)
}

// separatorRule provides the assertion shared by every numbered document: a
// separator, when set, must be one that the tax regime and add-ons accept. A
// separator that is not recognized is reported by its own rule.
func separatorRule(id rules.Code) rules.Def {
	return rules.Assert(id, "separator is not accepted by the tax regime or addons",
		is.Func("separator accepted by regime and addons", func(val any) bool {
			doc, ok := val.(numbered)
			if !ok {
				return true
			}
			sep := doc.getSeparator()
			return !sep.IsValid() || slices.Contains(tax.Separators(doc.RegimeDef(), doc.AddonDefs()...), sep)
		}),
	)
}
