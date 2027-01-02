package acc

import (
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/i18n"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/jsonschema"
)

// Keys of the dimensions most businesses use. Ledgers may use any others.
const (
	DimensionKeyCostCenter cbc.Key = "cost-center"
	DimensionKeyProject    cbc.Key = "project"
	DimensionKeyClass      cbc.Key = "class"
	DimensionKeyLocation   cbc.Key = "location"
)

// DimensionKeys describes the keys suggested for the dimensions most
// businesses use.
var DimensionKeys = []*cbc.Definition{
	{
		Key:  DimensionKeyCostCenter,
		Name: i18n.String{i18n.EN: "Cost center"},
		Desc: i18n.String{i18n.EN: "The part of the business an amount is for, such as a department."},
	},
	{
		Key:  DimensionKeyProject,
		Name: i18n.String{i18n.EN: "Project"},
		Desc: i18n.String{i18n.EN: "The project or job an amount is for."},
	},
	{
		Key:  DimensionKeyClass,
		Name: i18n.String{i18n.EN: "Class"},
		Desc: i18n.String{i18n.EN: "The kind of business an amount is for, such as a product or line of business."},
	},
	{
		Key:  DimensionKeyLocation,
		Name: i18n.String{i18n.EN: "Location"},
		Desc: i18n.String{i18n.EN: "The place an amount is for, such as an office or region."},
	},
}

// Dimension is one of the ways a ledger analyses its amounts beyond their
// accounts, such as by cost center, project or location, with the values lines
// may have for it.
type Dimension struct {
	// Key lines use for the dimension, such as "cost-center".
	Key cbc.Key `json:"key" jsonschema:"title=Key"`
	// Name the business gives the dimension, such as "Department".
	Name string `json:"name,omitempty" jsonschema:"title=Name"`
	// Values lines may have for the dimension. Empty means they may have any
	// code.
	Values []*DimensionValue `json:"values,omitempty" jsonschema:"title=Values"`
	// Additional semi-structured information about the dimension.
	Meta cbc.Meta `json:"meta,omitempty" jsonschema:"title=Meta"`
}

// DimensionValue is a single value of a dimension, such as one cost center.
type DimensionValue struct {
	// Code that identifies the value in the dimension, as lines use it.
	Code cbc.Code `json:"code" jsonschema:"title=Code"`
	// Name of the value.
	Name string `json:"name" jsonschema:"title=Name"`
	// Code of the value that groups this one. Unlike accounts, values that
	// group others may be used by lines too.
	Parent cbc.Code `json:"parent,omitempty" jsonschema:"title=Parent"`
	// Whether the value is no longer used for new entries.
	Inactive bool `json:"inactive,omitempty" jsonschema:"title=Inactive"`
	// Additional semi-structured information about the value, such as the
	// code another system knows it by.
	Meta cbc.Meta `json:"meta,omitempty" jsonschema:"title=Meta"`
}

// ValueFor provides the value with the given code, or nil.
func (d *Dimension) ValueFor(code cbc.Code) *DimensionValue {
	if d == nil {
		return nil
	}
	for _, v := range d.Values {
		if v != nil && v.Code == code {
			return v
		}
	}
	return nil
}

func dimensionRules() *rules.Set {
	return rules.For(new(Dimension),
		rules.Field("key",
			rules.Assert("01", "dimension key is required", is.Present),
		),
		rules.Field("values",
			rules.AssertIfPresent("02", "dimension value codes must be unique", is.Func("unique codes", dimensionValuesUnique)),
		),
		rules.Assert("03", "dimension value parents must be values of the dimension",
			is.Func("parents defined", dimensionParentsDefined),
		),
	)
}

func dimensionValueRules() *rules.Set {
	return rules.For(new(DimensionValue),
		rules.Field("code",
			rules.Assert("01", "dimension value code is required", is.Present),
		),
		rules.Field("name",
			rules.Assert("02", "dimension value name is required", is.Present),
		),
	)
}

func dimensionValuesUnique(val any) bool {
	values, ok := val.([]*DimensionValue)
	if !ok {
		return true
	}
	seen := make(map[cbc.Code]bool, len(values))
	for _, v := range values {
		if v == nil {
			continue
		}
		if seen[v.Code] {
			return false
		}
		seen[v.Code] = true
	}
	return true
}

func dimensionParentsDefined(val any) bool {
	d, ok := val.(*Dimension)
	if !ok || d == nil {
		return true
	}
	for _, v := range d.Values {
		if v == nil || v.Parent == cbc.CodeEmpty {
			continue
		}
		if v.Parent == v.Code || d.ValueFor(v.Parent) == nil {
			return false
		}
	}
	return true
}

// dimensionCodesPresent checks that each of a line's dimensions has a code.
func dimensionCodesPresent(val any) bool {
	m, ok := val.(cbc.CodeMap)
	if !ok {
		return true
	}
	for _, c := range m {
		if c == cbc.CodeEmpty {
			return false
		}
	}
	return true
}

// JSONSchemaExtend suggests the keys of the dimensions most businesses use.
func (Dimension) JSONSchemaExtend(s *jsonschema.Schema) {
	if prop, ok := s.Properties.Get("key"); ok {
		prop.AnyOf = append(keyDefsSchema(DimensionKeys), &jsonschema.Schema{
			Pattern: cbc.KeyPattern,
			Title:   "Other",
		})
	}
}
