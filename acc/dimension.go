package acc

import (
	"encoding/json"

	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/i18n"
	"github.com/invopop/gobl/norm"
	"github.com/invopop/gobl/pkg/here"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/gobl/uuid"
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

// Dimension lists the values of one of the ways a business analyses its
// amounts beyond their accounts, such as its cost centers, projects or
// locations.
//
// Dimensions are documents in their own right, like charts of accounts, so
// that several ledgers may share one: those of each fiscal year, or of each
// company of a group. The ledger gives the key that lines use for it.
type Dimension struct {
	uuid.Identify

	// Code used to identify the dimension, such as "DEPARTMENTS".
	Code cbc.Code `json:"code" jsonschema:"title=Code"`
	// Name of the dimension.
	Name string `json:"name" jsonschema:"title=Name"`
	// Description of the dimension and what it is used for.
	Description string `json:"description,omitempty" jsonschema:"title=Description"`
	// Values of the dimension.
	Values []*DimensionValue `json:"values" jsonschema:"title=Values"`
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

// Calculate normalizes the dimension.
func (d *Dimension) Calculate() error {
	norm.Normalize(d)
	return nil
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
		rules.Field("code",
			rules.Assert("01", "dimension code is required", is.Present),
		),
		rules.Field("name",
			rules.Assert("02", "dimension name is required", is.Present),
		),
		rules.Field("values",
			rules.Assert("03", "dimension values are required", is.Present),
			rules.Assert("04", "dimension value codes must be unique", is.Func("unique codes", dimensionValuesUnique)),
		),
		rules.Assert("05", "dimension value parents must be values of the dimension",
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

// JSONSchemaExtend adds examples to the JSON Schema.
func (Dimension) JSONSchemaExtend(s *jsonschema.Schema) {
	exs := here.Bytes(`
		[
			{
				"code": "DEPARTMENTS",
				"name": "Departments",
				"values": [
					{ "code": "200", "name": "Sales" },
					{ "code": "240", "name": "Enterprise", "parent": "200" },
					{ "code": "249", "name": "Renewals", "parent": "240" }
				]
			}
		]`)
	if err := json.Unmarshal(exs, &s.Examples); err != nil {
		panic(err)
	}
}
