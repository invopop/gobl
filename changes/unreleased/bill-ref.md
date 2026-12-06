## Changed

- `bill`: `org.DocumentRef` moved to `bill.Ref`, as it references business documents. The JSON is unchanged, so documents are unaffected, but Go code must use `bill.Ref` and `bill.ShortSchemaRef`. The schema ID is now `bill/ref`, extension usages that name the schema `org/document-ref` must name `bill/ref`, and the rule code `GOBL-ORG-DOCUMENTREF-01` is now `GOBL-BILL-REF-01`.
