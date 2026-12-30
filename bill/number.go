package bill

import (
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/org"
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

// separatorFor returns the separator the document's series and code are
// joined with: its own when the tax regime and add-ons accept it, and their
// default otherwise.
func separatorFor(doc numbered) cbc.Separator {
	return tax.SeparatorFor(doc.getSeparator(), doc.RegimeDef(), doc.AddonDefs()...)
}

// refNumber joins the series and code of a document that doc refers to, with
// the reference's own separator when it has one and as doc itself is joined
// when it does not.
func refNumber(doc numbered, ref *org.DocumentRef) cbc.Code {
	if ref == nil {
		return cbc.CodeEmpty
	}
	sep := ref.Separator
	if !sep.IsValid() {
		sep = separatorFor(doc)
	}
	return sep.Join(ref.Series, ref.Code)
}

// normalizeSeparator replaces a separator that the document's tax regime or
// add-ons do not accept with the one they use by default. A document without
// a separator is left as it is, as is one whose separator is not recognized,
// which validation will reject.
func normalizeSeparator(doc numbered, sep *cbc.Separator) {
	if sep.IsValid() {
		*sep = separatorFor(doc)
	}
}

// separatorAccepted checks that the document's separator, when set, is one
// that its tax regime and add-ons accept.
var separatorAccepted = is.Func("separator accepted by regime and addons",
	func(val any) bool {
		doc, ok := val.(numbered)
		if !ok {
			return true
		}
		sep := doc.getSeparator()
		if !sep.IsValid() {
			return true // nothing set, or reported by the separator's own rule
		}
		return sep == separatorFor(doc)
	},
)

// separatorRule provides the assertion shared by every numbered document.
func separatorRule(id rules.Code) rules.Def {
	return rules.Assert(id, "separator is not accepted by the tax regime or addons", separatorAccepted)
}
