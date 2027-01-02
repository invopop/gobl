package acc

import (
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/gobl/uuid"
)

// Ref links to another accounting document, such as the ledger a coding is
// for, or the chart of accounts or tax table a ledger uses. The property that
// holds it says what kind of document it links to.
//
// Either the UUID or the code makes the link, and one of them is required.
// The UUID identifies the document across all of its versions; the code is
// the one the document itself sets, with its series for documents numbered
// in one, and is often the easiest way to link when the UUID isn't to hand.
// When both are set, they must name the same document.
type Ref struct {
	// UUID of the linked document.
	UUID uuid.UUID `json:"uuid,omitempty" jsonschema:"title=UUID"`
	// Series of the linked document's code, for documents numbered in one.
	Series cbc.Code `json:"series,omitempty" jsonschema:"title=Series"`
	// Code of the linked document.
	Code cbc.Code `json:"code,omitempty" jsonschema:"title=Code"`
}

func normalizeRef(r *Ref) {
	uuid.Normalize(&r.UUID)
}

func refRules() *rules.Set {
	return rules.For(new(Ref),
		rules.Assert("01", "reference requires a UUID or code",
			is.Func("UUID or code", refPresent),
		),
		rules.Assert("02", "reference series requires a code",
			is.Func("series with code", refSeriesCoded),
		),
	)
}

func refSeriesCoded(val any) bool {
	r, ok := val.(*Ref)
	return !ok || r == nil || r.Series == cbc.CodeEmpty || r.Code != cbc.CodeEmpty
}

func refPresent(val any) bool {
	r, ok := val.(*Ref)
	return !ok || r == nil || r.UUID != uuid.Empty || r.Code != cbc.CodeEmpty
}
