## Added

- `tax`: `Chart` document, a business's tax codes, each standing for a single tax combination with how its tax reaches the books: side, profile, exigibility, deductible percentage, and when it's inferred for a line.
- `acc`: new package with the `Ledger` document, the books a party keeps, with their currency, charts and the period they cover, usually a fiscal year; the `Chart` document, a chart of accounts with their types, roles and parents; and the `Coding` document, the accounts, cost centers and tax codes assigned in a ledger to the lines, charges and discounts of an invoice, payment, order or delivery.
- `rel`: new package with the `Partnership` document, how a supplier sells to a customer, in one direction, with the codes each uses for the other and their terms, and the `Offering` document, an item a supplier offers, as the supplier names and prices it.
