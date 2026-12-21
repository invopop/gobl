## Added

- `hr`: the `PP` tax category for the consumption tax (porez na potrošnju), a municipal tax of up to 3% on drinks served in catering. It has no rates, so each tax combo gives its percent.
- `bill`: `tax.prices_include` takes a list of tax categories, such as `[VAT, PP]`. A line's price includes the listed taxes that the line has, all on the same base: a drink with 25% VAT and 3% PP is divided by 1.28, and food with 13% VAT by 1.13. A single category is still read and written as a plain string, so existing documents keep their JSON.
- `bill`: rule `GOBL-BILL-TAX-03` refuses a category that appears twice in `prices_include`, because its tax would be taken out of the prices twice.

## Changed

- `bill`: **breaking** for Go code: `Tax.PricesInclude` is a `tax.CategoryCodes` list instead of a `cbc.Code`. Use `PricesInclude.Has(tax.CategoryVAT)` to check it, and `tax.CategoryCodes{tax.CategoryVAT}` to set it.
- `tax`: **breaking** for Go code: `TotalCalculator.Includes` is a `CategoryCodes` list.
- `it-ticket-v1`: rule `GOBL-IT-TICKET-BILL-INVOICE-03` still allows only `VAT` in `prices_include`, and now checks each category of the list.
