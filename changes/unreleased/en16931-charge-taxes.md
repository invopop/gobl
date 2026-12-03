## Changed

- `eu-en16931-v2017`: **breaking**: an invoice customer must have a name (BR-7), with or without a tax ID. Customers without a name now fail with `GOBL-EU-EN16931-BILL-INVOICE-09`.

## Fixed

- `eu-en16931-v2017`: the charge and line discount reason rules cite BR-38 and BR-42, not BR-36 (charge amount) and BR-41 (line allowance amount). Fault codes are unchanged.
