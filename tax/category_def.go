package tax

import (
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/i18n"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
)

// CategoryDef contains the definition of a general type of tax inside a region.
type CategoryDef struct {
	// Code to be used in documents.
	Code cbc.Code `json:"code" jsonschema:"title=Code"`

	// Short name of the category to be used instead of the code in output.
	Name i18n.String `json:"name" jsonschema:"title=Name"`

	// Human readable name of the category used for titles.
	Title i18n.String `json:"title,omitempty" jsonschema:"title=Title"`

	// Useful description of the category.
	Description *i18n.String `json:"desc,omitempty" jsonschema:"title=Description"`

	// When true, the tax amount will be retained by the buyer on behalf of the
	// supplier, and thus subtracted from the invoice taxable base total. Typically
	// used for taxes related to income.
	Retained bool `json:"retained,omitempty" jsonschema:"title=Retained"`

	// When true, the tax amount will be calculated and reported but will not affect
	// the invoice totals. Typically used for taxes that are embedded in the base
	// amount or don't impact the final payable amount.
	Informative bool `json:"informative,omitempty" jsonschema:"title=Informative"`

	// Definition of the base of the tax on each line when it isn't the line total,
	// unless the tax combo sets its own base.
	Base *BaseDef `json:"base,omitempty" jsonschema:"title=Base"`

	// Specific tax definitions inside this category.
	Keys []*KeyDef `json:"keys,omitempty" jsonschema:"title=Keys"`

	// Set of rates that can be used with this category.
	Rates []*RateDef `json:"rates,omitempty" jsonschema:"title=Rates"`

	// Extension keys that may be used or required as an alternative to or alongside
	// a rate for the tax category. Every key must be defined in the regime's
	// extensions table.
	Extensions []cbc.Key `json:"extensions,omitempty" jsonschema:"title=Extensions"`

	// Regime specific code mappings.
	Map cbc.CodeMap `json:"map,omitempty" jsonschema:"title=Map"`

	// List of sources for the information contained in this category and most importantly,
	// an official source where the tax rates can be reviewed and updated in the future.
	Sources []*cbc.Source `json:"sources,omitempty" jsonschema:"title=Sources"`

	// Extension key-value pairs that will be copied to the tax combo if this
	// category is used.
	Ext Extensions `json:"ext,omitzero" jsonschema:"title=Extensions"`

	// Additional information about the category that is relevant for local frequently
	// used formats.
	Meta cbc.Meta `json:"meta,omitempty" jsonschema:"title=Meta"`
}

func categoryDefRules() *rules.Set {
	return rules.For(new(CategoryDef),
		rules.Field("code",
			rules.Assert("01", "category def code is required", is.Present),
		),
		rules.Field("name",
			rules.Assert("02", "category def name is required", is.Present),
		),
		rules.Field("title",
			rules.Assert("03", "category def title is required", is.Present),
		),
		rules.Assert("04", "category def cannot be retained and informative",
			is.Expr("!Retained || !Informative"),
		),
	)
}

// KeyDef provides the key definition for the category, if it exists.
func (c *CategoryDef) KeyDef(key cbc.Key) *KeyDef {
	if c == nil {
		return nil
	}
	for _, k := range c.Keys {
		if k.Key == key {
			return k
		}
	}
	return nil
}

// RateDef provides the rate definition for the category, if it exists,
// for a given key and rate. The key may be empty, in which case the rate
// must be defined without any keys.
func (c *CategoryDef) RateDef(key, rate cbc.Key) *RateDef {
	if c == nil {
		return nil
	}
	// First try to find exact match
	var scnd *RateDef
	for _, r := range c.Rates {
		if !r.HasKey(key) {
			continue
		}
		if r.Rate == rate {
			return r
		}
		// Use the second match as a fallback
		if rate.HasPrefix(r.Rate) && scnd == nil {
			scnd = r
		}
	}
	return scnd
}
