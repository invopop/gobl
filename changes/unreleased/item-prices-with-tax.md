## Added

- `tax`: `included` flag on combos, indicating that the tax is already included
  in the amounts it applies to. Supports multiple categories per line and mixing
  lines with and without taxes included.
- `tax`: `included` flag on rate totals. Included and additional taxes with the
  same rate are totalled separately.
- `num`: `Percentage.Add` method.

## Changed

- `bill`: `prices_include` now sets the `included` flag on every tax with the
  same category.
- `bill`: `totals.tax_included` is the sum of all included taxes, and is no
  longer set when there are only exempt taxes.

## Deprecated

- `bill`: `tax.prices_include`, use the `included` flag of each tax instead.
