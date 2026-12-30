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
// accepted in place of the name, and replaced with it during normalization.
type Separator string

// Separators that may join a series and a code.
const (
	SeparatorDash       Separator = "dash"       // INV-001
	SeparatorSlash      Separator = "slash"      // INV/001
	SeparatorDot        Separator = "dot"        // INV.001
	SeparatorUnderscore Separator = "underscore" // INV_001
	SeparatorSpace      Separator = "space"      // INV 001
	SeparatorNone       Separator = "none"       // INV001
)

// separators lists each separator with the text it writes, starting with the
// one used when nothing else says otherwise.
var separators = []struct {
	key  Separator
	char string
}{
	{SeparatorDash, "-"},
	{SeparatorSlash, "/"},
	{SeparatorDot, "."},
	{SeparatorUnderscore, "_"},
	{SeparatorSpace, " "},
	{SeparatorNone, ""},
}

// Separators lists every separator supported, starting with the default.
func Separators() []Separator {
	list := make([]Separator, len(separators))
	for i, d := range separators {
		list[i] = d.key
	}
	return list
}

// IsValid returns true when the separator is one of those supported.
func (s Separator) IsValid() bool {
	for _, d := range separators {
		if d.key == s {
			return true
		}
	}
	return false
}

// Normalize replaces the character a separator stands for with its name, so
// that `/` becomes `slash`, and tidies the case and spacing of a name.
func (s Separator) Normalize() Separator {
	for _, d := range separators {
		if s != "" && d.char == string(s) {
			return d.key
		}
	}
	return Separator(strings.ToLower(strings.TrimSpace(string(s))))
}

// Join returns the series and code joined with the separator, or with a dash
// when the separator is empty or not recognized. When either the series or
// the code is empty, the other is returned alone.
func (s Separator) Join(series, code Code) Code {
	if series == CodeEmpty || code == CodeEmpty {
		return series + code
	}
	char := string(DefaultCodeSeparator)
	for _, d := range separators {
		if d.key == s {
			char = d.char
		}
	}
	return Code(string(series) + char + string(code))
}

func separatorRules() *rules.Set {
	return rules.For(Separator(""),
		rules.Assert("01", "separator must be one of dash, slash, dot, underscore, space or none",
			is.Func("valid separator", func(value any) bool {
				s, ok := value.(Separator)
				return ok && (s == "" || s.IsValid())
			}),
		),
	)
}

// JSONSchema lists the name of each separator, followed by the character that
// is accepted in its place.
func (Separator) JSONSchema() *jsonschema.Schema {
	js := &jsonschema.Schema{
		Type:        "string",
		Title:       "Separator",
		Description: "What is written between the series and the code of a document when they are joined into a single number. The character may be given in place of the name, and is replaced with it when the document is built.",
	}
	for _, d := range separators {
		js.Enum = append(js.Enum, string(d.key))
		if d.char != "" {
			js.Enum = append(js.Enum, d.char)
		}
	}
	return js
}
