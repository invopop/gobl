package tax

import "github.com/invopop/gobl/cbc"

// Separators returns the separators that may join the series and code of a
// document issued under the regime and add-ons provided, starting with the
// one to use when the document does not choose its own.
//
// Every separator is offered to begin with. The regime's list narrows that
// down, and then each add-on's list in turn, so that the result is what all of
// them accept, in the order of the last one to state a preference. A list
// that shares nothing with what came before is ignored, so that there is
// always at least one separator to use.
func Separators(r *RegimeDef, addons ...*AddonDef) []cbc.Separator {
	list := cbc.Separators()
	if r != nil {
		list = narrowSeparators(list, r.Separators)
	}
	for _, a := range addons {
		if a != nil {
			list = narrowSeparators(list, a.Separators)
		}
	}
	return list
}

// SeparatorFor returns the separator to join a series and code with under the
// regime and add-ons provided: the one given when they accept it, and their
// default when they do not or when none is given.
func SeparatorFor(sep cbc.Separator, r *RegimeDef, addons ...*AddonDef) cbc.Separator {
	list := Separators(r, addons...)
	if sep.In(list...) {
		return sep
	}
	return list[0]
}

// narrowSeparators returns the separators in declared that are also in list,
// keeping the declared order. The list is returned untouched when nothing is
// declared, or when nothing declared is in it.
func narrowSeparators(list, declared []cbc.Separator) []cbc.Separator {
	if len(declared) == 0 {
		return list
	}
	out := make([]cbc.Separator, 0, len(declared))
	for _, s := range declared {
		if s.In(list...) && !s.In(out...) {
			out = append(out, s)
		}
	}
	if len(out) == 0 {
		return list
	}
	return out
}
