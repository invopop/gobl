## Added

- `tax`: combos accept an optional `base`, used instead of the line total to calculate the tax. It can't be set on the category included in prices, and follows the invoice when inverted, converted into another currency or rounded to the currency.
- `tax`: categories may define a `base` that subtracts the amounts of other taxes on the same line from the line total, used unless the tax combo sets its own base.
