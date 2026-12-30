package cbc

import (
	"strings"

	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/jsonschema"
)

// Separator names what is written between the series and the code of a
// document when the two are joined into a single number, such as `INV-001`
// or `INV/001`.
//
// Separators are named, as there is no character to stand for "none" and a
// lone space does not survive most text handling. The character itself is
// accepted as an alias and replaced with its name during normalization.
type Separator string

// Separators that may join a series and a code.
const (
	// SeparatorDash joins with a hyphen: `INV-001`.
	SeparatorDash Separator = "dash"
	// SeparatorSlash joins with a forward slash: `INV/001`.
	SeparatorSlash Separator = "slash"
	// SeparatorDot joins with a full stop: `INV.001`.
	SeparatorDot Separator = "dot"
	// SeparatorUnderscore joins with an underscore: `INV_001`.
	SeparatorUnderscore Separator = "underscore"
	// SeparatorSpace joins with a single space: `INV 001`.
	SeparatorSpace Separator = "space"
	// SeparatorNone joins with nothing: `INV001`.
	SeparatorNone Separator = "none"
)

// SeparatorEmpty is used when no separator has been set.
const SeparatorEmpty Separator = ""

// separatorDef describes a separator and the character it stands for.
type separatorDef struct {
	key  Separator
	char string
	name string
	desc string
}

// separatorDefs lists the separators in the order they are offered. The first
// is the one used when nothing else says otherwise.
var separatorDefs = []separatorDef{
	{SeparatorDash, "-", "Dash", "Series and code joined with a hyphen, as in `INV-001`. Used when no separator is set."},
	{SeparatorSlash, "/", "Slash", "Series and code joined with a forward slash, as in `INV/001`."},
	{SeparatorDot, ".", "Dot", "Series and code joined with a full stop, as in `INV.001`."},
	{SeparatorUnderscore, "_", "Underscore", "Series and code joined with an underscore, as in `INV_001`."},
	{SeparatorSpace, " ", "Space", "Series and code joined with a single space, as in `INV 001`."},
	{SeparatorNone, "", "None", "Series and code joined with nothing between them, as in `INV001`."},
}

// Separators lists every separator supported, starting with the default.
func Separators() []Separator {
	list := make([]Separator, len(separatorDefs))
	for i, d := range separatorDefs {
		list[i] = d.key
	}
	return list
}

// String provides the name of the separator.
func (s Separator) String() string {
	return string(s)
}

// IsEmpty returns true when no separator has been set.
func (s Separator) IsEmpty() bool {
	return s == SeparatorEmpty
}

// IsValid returns true when the separator is one of those supported.
func (s Separator) IsValid() bool {
	return s.def() != nil
}

// In returns true when the separator is in the list provided.
func (s Separator) In(list ...Separator) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// Normalize replaces the character a separator stands for with its name, so
// that `/` becomes `slash`, and tidies the case and spacing of a name. Values
// that are not recognized are returned as they are, for validation to reject.
func (s Separator) Normalize() Separator {
	if s == SeparatorEmpty || s.IsValid() {
		return s
	}
	for _, d := range separatorDefs {
		if d.char != "" && d.char == string(s) {
			return d.key
		}
	}
	n := Separator(strings.ToLower(strings.TrimSpace(string(s))))
	if n.IsValid() {
		return n
	}
	return s
}

// Character provides the text the separator writes between a series and a
// code. An empty or unrecognized separator writes the default dash.
func (s Separator) Character() string {
	if d := s.def(); d != nil {
		return d.char
	}
	return string(DefaultCodeSeparator)
}

// Join returns the series and code joined with the separator. When either is
// empty the other is returned alone.
func (s Separator) Join(series, code Code) Code {
	if series == CodeEmpty {
		return code
	}
	if code == CodeEmpty {
		return series
	}
	return Code(string(series) + s.Character() + string(code))
}

func (s Separator) def() *separatorDef {
	for i := range separatorDefs {
		if separatorDefs[i].key == s {
			return &separatorDefs[i]
		}
	}
	return nil
}

func separatorRules() *rules.Set {
	return rules.For(Separator(""),
		rules.Assert("01", "separator must be one of dash, slash, dot, underscore, space or none",
			is.Func("valid separator", separatorIsValid),
		),
	)
}

func separatorIsValid(value any) bool {
	s, ok := value.(Separator)
	return ok && (s.IsEmpty() || s.IsValid())
}

// JSONSchema provides a representation of the type for usage in Schema,
// listing each separator and the character accepted in its place.
func (Separator) JSONSchema() *jsonschema.Schema {
	js := &jsonschema.Schema{
		Type:        "string",
		Title:       "Separator",
		Description: "What is written between the series and the code of a document when they are joined into a single number.",
	}
	for _, d := range separatorDefs {
		js.OneOf = append(js.OneOf, &jsonschema.Schema{
			Const:       d.key.String(),
			Title:       d.name,
			Description: d.desc,
		})
	}
	for _, d := range separatorDefs {
		if d.char == "" {
			continue
		}
		js.OneOf = append(js.OneOf, &jsonschema.Schema{
			Const:       d.char,
			Title:       d.name + " (character)",
			Description: "Replaced with `" + d.key.String() + "` when the document is built.",
		})
	}
	return js
}
