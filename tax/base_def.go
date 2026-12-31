package tax

// BaseDef defines how the base of a tax is determined on each line when it
// isn't the line total.
type BaseDef struct {
	// Taxes on the same line whose amounts are subtracted from the line total.
	Subtract []*Filter `json:"subtract,omitempty" jsonschema:"title=Subtract"`
}

// subtracts reports whether the combo's amount is subtracted from the base.
func (bd *BaseDef) subtracts(c *Combo) bool {
	if bd == nil {
		return false
	}
	for _, f := range bd.Subtract {
		if f.matches(c.Category, c.Key, c.Ext) {
			return true
		}
	}
	return false
}
