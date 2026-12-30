package tax

import (
	"slices"

	"github.com/invopop/gobl/cbc"
)

// Separators returns the separators that may join the series and code of a
// document issued under the regime and add-ons provided, starting with the
// one to use when the document does not choose its own.
//
// An add-on that declares separators decides for the documents that use it,
// and the last one does when several declare them. Otherwise the regime's
// list is used, and every separator when the regime declares none.
func Separators(r *RegimeDef, addons ...*AddonDef) []cbc.Separator {
	for i := len(addons) - 1; i >= 0; i-- {
		if a := addons[i]; a != nil && len(a.Separators) > 0 {
			return a.Separators
		}
	}
	if r != nil && len(r.Separators) > 0 {
		return r.Separators
	}
	return cbc.Separators()
}

// SeparatorFor returns the separator to join a series and code with under the
// regime and add-ons provided: the one given when they accept it, and their
// default when they do not or when none is given.
func SeparatorFor(sep cbc.Separator, r *RegimeDef, addons ...*AddonDef) cbc.Separator {
	list := Separators(r, addons...)
	if slices.Contains(list, sep) {
		return sep
	}
	return list[0]
}
