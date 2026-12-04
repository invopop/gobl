## Added

- `bill`: invoice `outlays` for amounts charged on behalf of a third party, each with a `description` and `amount`. They are not taxed and their sum, `totals.outlays`, is added to the amount payable.

## Deprecated

- `bill`: the `outlay` charge key. Use invoice `outlays` for amounts charged on behalf of a third party.
