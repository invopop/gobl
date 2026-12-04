## Added

- `tax`: `Chart` document, a business's tax codes, each standing for a single tax combination with how its tax reaches the books: side, profile, exigibility, deductible percentage, and when it's inferred for a line.
- `acc`: new package with the `Chart` document, a chart of accounts with their types, roles and parents, and the `Coding` document, the accounts, cost centers and tax codes an owner assigns to the lines of an invoice, or by default to those of a party, an item, or a party's item.
- `rel`: new package with the `Partner` document, a commercial relationship between two parties from one's point of view, and the `Offering` document, an item a supplier offers, as the supplier names and prices it.
