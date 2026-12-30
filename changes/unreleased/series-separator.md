## Added

- `bill`: invoices, orders, deliveries and payments accept a `separator`, which says how the series and code are joined when they are written as a single number. It can be `dash` (`INV-001`), `slash` (`INV/001`), `dot` (`INV.001`), `underscore` (`INV_001`), `space` (`INV 001`) or `none` (`INV001`). The character itself may be sent instead, and it is replaced with its name. A document without a separator is not changed.
- `bill`: invoices, orders, deliveries and payments have a `Number()` method that returns the series and code joined in the way the document's tax regime and addons accept. `RefNumber()` does the same for a document they refer to. Converters should call these instead of joining the two fields themselves, so that every output shows the same number.
- `cbc`: new `Separator` type, with the list of separators that are supported.
- `tax`: regime and addon definitions accept `separators`, the list of separators they allow between a series and a code, with their default first. An addon's list takes the place of its regime's. A document that asks for a separator that is not on the list fails validation with `GOBL-BILL-INVOICE-12`, `GOBL-BILL-ORDER-07`, `GOBL-BILL-DELIVERY-06` or `GOBL-BILL-PAYMENT-12`.
- `pt`: document numbers are always joined with a slash, as in `FT A/123`.
- `co`: document numbers are always joined with nothing between the prefix and the number, as in `SETT1`.
- `in`: document numbers may be joined with a dash, a slash or nothing, because CGST rule 46 only allows hyphens and slashes in an invoice number. Any other separator is rejected.
