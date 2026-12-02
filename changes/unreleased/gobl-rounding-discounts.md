## Fixed

- `bill`: under the `precise` rounding rule, fixed document-level discount and
  charge amounts keep their precision, so recalculating a document, for
  example after `RemoveIncludedTaxes`, no longer changes its totals.
