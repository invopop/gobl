## Added

- `tax`: VAT keys for margin schemes: `margin+travel`, `margin+second-hand`,
  `margin+art`, `margin+antiques`, and `margin` for national margin schemes.
  A combo with one of them keeps its percent, but no tax amount is calculated
  from it, nor removed from prices that include the tax, as the tax is due on
  the supplier's margin and is not shown on the document.
- `tax`: `no_amount` on key definitions, for keys like the margin schemes, and
  on rate totals, so that a total recalculated from its bases keeps a zero
  amount.
- `eu-en16931-v2017`: margin scheme combos are reported as exempt (`E`) with
  the scheme's VATEX code, `VATEX-EU-D` (travel agents), `VATEX-EU-F`
  (second-hand goods), `VATEX-EU-I` (works of art) or `VATEX-EU-J`
  (collector's items and antiques), replacing any other VATEX code. As an
  exempt category requires a 0% rate (BR-E-05), their percent must be 0%
  (`GOBL-EU-EN16931-TAX-COMBO-09`). The `margin` key has no equivalent in
  EN 16931-1:2017 and is refused (`GOBL-EU-EN16931-TAX-COMBO-08`), as are
  margin scheme keys for IGIC (`GOBL-EU-EN16931-TAX-COMBO-10`).
