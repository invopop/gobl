## Added

- `bill`: invoices, orders, deliveries and payments accept a `separator`, which says how the series and code are joined when they are written as a single number: `dash` (`INV-001`), `slash` (`INV/001`), `dot` (`INV.001`), `underscore` (`INV_001`), `space` (`INV 001`) or `none` (`INV001`). The character itself may be sent instead and is replaced with its name. Documents without a separator are not changed.
- `bill`: `Number()` on invoices, orders, deliveries and payments returns the series and code joined as the document's tax regime and addons accept, and `RefNumber()` does the same for a document they refer to. Converters should use them instead of joining the two themselves, so that every output shows the same number.
- `org`: document references accept a `separator`, so a document is cited with the number it was issued with. Correcting an invoice copies it from the original.
- `cbc`: `Separator` type, with the list of separators supported and the character each stands for.
- `tax`: regime and addon definitions accept `separators`, the list they allow between a series and a code, starting with their default. A document that sets a separator outside the list has it replaced with the default when it is built, and fails with `GOBL-BILL-INVOICE-12`, `GOBL-BILL-ORDER-07`, `GOBL-BILL-DELIVERY-06` or `GOBL-BILL-PAYMENT-12` if it is validated without being built.
- `pt`: document numbers are always joined with a slash, as in `FT A/123`.
- `co`: document numbers are always joined with nothing between the prefix and the number, as in `SETT1`.
- `in`: document numbers may be joined with a dash, a slash or nothing, as CGST rule 46 only allows hyphens and slashes in an invoice number. Any other separator is replaced with a dash.
