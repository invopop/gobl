package bill

import (
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/tax"
)

// numbered is implemented by the documents that are identified by a series
// and a code which may need to be joined into a single number.
type numbered interface {
	RegimeDef() *tax.RegimeDef
	AddonDefs() []*tax.AddonDef
}

// joinNumber joins a series and code with the separator the document asks
// for when its tax regime and add-ons accept it, and with their default
// otherwise.
func joinNumber(doc numbered, sep cbc.Separator, series, code cbc.Code) cbc.Code {
	return tax.SeparatorFor(sep, doc.RegimeDef(), doc.AddonDefs()...).Join(series, code)
}

// normalizeSeparator replaces a separator that the document's tax regime or
// add-ons do not accept with the one they use by default. A document without
// a separator is left as it is, as is one whose separator is not recognized,
// which validation will reject.
func normalizeSeparator(doc numbered, sep *cbc.Separator) {
	if sep.IsValid() {
		*sep = tax.SeparatorFor(*sep, doc.RegimeDef(), doc.AddonDefs()...)
	}
}
