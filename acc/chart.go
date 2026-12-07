package acc

import (
	"encoding/json"
	"slices"

	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/i18n"
	"github.com/invopop/gobl/norm"
	"github.com/invopop/gobl/pkg/here"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/gobl/tax"
	"github.com/invopop/gobl/uuid"
	"github.com/invopop/jsonschema"
)

// Account types.
const (
	AccountTypeAsset     cbc.Key = "asset"
	AccountTypeLiability cbc.Key = "liability"
	AccountTypeEquity    cbc.Key = "equity"
	AccountTypeIncome    cbc.Key = "income"
	AccountTypeExpense   cbc.Key = "expense"
)

// AccountTypes describes the types of account a chart may have.
var AccountTypes = []*cbc.Definition{
	{Key: AccountTypeAsset, Name: i18n.String{i18n.EN: "Asset"}},
	{Key: AccountTypeLiability, Name: i18n.String{i18n.EN: "Liability"}},
	{Key: AccountTypeEquity, Name: i18n.String{i18n.EN: "Equity"}},
	{Key: AccountTypeIncome, Name: i18n.String{i18n.EN: "Income"}},
	{Key: AccountTypeExpense, Name: i18n.String{i18n.EN: "Expense"}},
}

// Account roles: the accounts that entries take without anyone choosing
// them, such as the account that holds what customers owe.
const (
	AccountRoleReceivables           cbc.Key = "receivables"
	AccountRolePayables              cbc.Key = "payables"
	AccountRoleInputTax              cbc.Key = "input-tax"
	AccountRoleOutputTax             cbc.Key = "output-tax"
	AccountRoleDeferredInputTax      cbc.Key = "deferred-input-tax"
	AccountRoleDeferredOutputTax     cbc.Key = "deferred-output-tax"
	AccountRoleWithholdingReceivable cbc.Key = "withholding-receivable"
	AccountRoleWithholdingPayable    cbc.Key = "withholding-payable"
	AccountRoleBank                  cbc.Key = "bank"
	AccountRoleFXGain                cbc.Key = "fx-gain"
	AccountRoleFXLoss                cbc.Key = "fx-loss"
	AccountRoleRounding              cbc.Key = "rounding"
	AccountRoleRetainedEarnings      cbc.Key = "retained-earnings"
	AccountRoleSuspense              cbc.Key = "suspense"
)

// AccountRoleDef describes an account role, and the types of account that
// may have it.
type AccountRoleDef struct {
	cbc.Definition
	// Types of account that may have the role.
	Types []cbc.Key
	// Tax is true for roles that take the tax of documents, which accounts
	// may take for some tax codes alone.
	Tax bool
}

// AccountRoles describes the roles an account may have.
var AccountRoles = []*AccountRoleDef{
	{
		Definition: cbc.Definition{Key: AccountRoleReceivables, Name: i18n.String{i18n.EN: "Receivables"},
			Desc: i18n.String{i18n.EN: "What customers owe."}},
		Types: []cbc.Key{AccountTypeAsset},
	},
	{
		Definition: cbc.Definition{Key: AccountRolePayables, Name: i18n.String{i18n.EN: "Payables"},
			Desc: i18n.String{i18n.EN: "What is owed to suppliers."}},
		Types: []cbc.Key{AccountTypeLiability},
	},
	{
		Definition: cbc.Definition{Key: AccountRoleInputTax, Name: i18n.String{i18n.EN: "Input tax"},
			Desc: i18n.String{i18n.EN: "Deductible tax on purchases."}},
		Types: []cbc.Key{AccountTypeAsset},
		Tax:   true,
	},
	{
		Definition: cbc.Definition{Key: AccountRoleOutputTax, Name: i18n.String{i18n.EN: "Output tax"},
			Desc: i18n.String{i18n.EN: "Tax charged on sales."}},
		Types: []cbc.Key{AccountTypeLiability},
		Tax:   true,
	},
	{
		Definition: cbc.Definition{Key: AccountRoleDeferredInputTax, Name: i18n.String{i18n.EN: "Deferred input tax"},
			Desc: i18n.String{i18n.EN: "Input tax not yet due, as under cash accounting."}},
		Types: []cbc.Key{AccountTypeAsset},
		Tax:   true,
	},
	{
		Definition: cbc.Definition{Key: AccountRoleDeferredOutputTax, Name: i18n.String{i18n.EN: "Deferred output tax"},
			Desc: i18n.String{i18n.EN: "Output tax not yet due."}},
		Types: []cbc.Key{AccountTypeLiability},
		Tax:   true,
	},
	{
		Definition: cbc.Definition{Key: AccountRoleWithholdingReceivable, Name: i18n.String{i18n.EN: "Withholding receivable"},
			Desc: i18n.String{i18n.EN: "Tax customers withheld from what they paid."}},
		Types: []cbc.Key{AccountTypeAsset},
		Tax:   true,
	},
	{
		Definition: cbc.Definition{Key: AccountRoleWithholdingPayable, Name: i18n.String{i18n.EN: "Withholding payable"},
			Desc: i18n.String{i18n.EN: "Tax withheld from suppliers, to be paid over."}},
		Types: []cbc.Key{AccountTypeLiability},
		Tax:   true,
	},
	{
		Definition: cbc.Definition{Key: AccountRoleBank, Name: i18n.String{i18n.EN: "Bank"},
			Desc: i18n.String{i18n.EN: "A bank or cash account."}},
		Types: []cbc.Key{AccountTypeAsset},
	},
	{
		Definition: cbc.Definition{Key: AccountRoleFXGain, Name: i18n.String{i18n.EN: "Exchange gains"}},
		Types:      []cbc.Key{AccountTypeIncome},
	},
	{
		Definition: cbc.Definition{Key: AccountRoleFXLoss, Name: i18n.String{i18n.EN: "Exchange losses"}},
		Types:      []cbc.Key{AccountTypeExpense},
	},
	{
		Definition: cbc.Definition{Key: AccountRoleRounding, Name: i18n.String{i18n.EN: "Rounding"},
			Desc: i18n.String{i18n.EN: "Rounding differences of entries."}},
		Types: []cbc.Key{AccountTypeIncome, AccountTypeExpense},
	},
	{
		Definition: cbc.Definition{Key: AccountRoleRetainedEarnings, Name: i18n.String{i18n.EN: "Retained earnings"},
			Desc: i18n.String{i18n.EN: "Results of past periods, which closing entries clear the income and expense accounts into."}},
		Types: []cbc.Key{AccountTypeEquity},
	},
	{
		Definition: cbc.Definition{Key: AccountRoleSuspense, Name: i18n.String{i18n.EN: "Suspense"},
			Desc: i18n.String{i18n.EN: "Amounts not yet known where to go, such as unidentified receipts or differences in opening balances."}},
		Types: []cbc.Key{AccountTypeAsset, AccountTypeLiability},
	},
}

// AccountRoleDefFor provides the definition of the role, or nil.
func AccountRoleDefFor(key cbc.Key) *AccountRoleDef {
	for _, rd := range AccountRoles {
		if rd.Key == key {
			return rd
		}
	}
	return nil
}

// Account types that the lines of documents may be assigned to.
var (
	SaleAccountTypes     = []cbc.Key{AccountTypeIncome}
	PurchaseAccountTypes = []cbc.Key{AccountTypeExpense, AccountTypeAsset}
)

// Chart is a chart of accounts: the accounts a business keeps its books in.
// Accounts are kept for what the business owns, owes and earns, never for each
// of its customers or suppliers: what they owe or are owed is kept in a single
// account for the role.
//
// Charts are documents in their own right: a chart may be published for a
// country and copied or referred to by the businesses that use it.
type Chart struct {
	tax.Regime
	uuid.Identify

	// Code used to identify the chart, such as "PGC-2008".
	Code cbc.Code `json:"code" jsonschema:"title=Code"`
	// Name of the chart.
	Name string `json:"name" jsonschema:"title=Name"`
	// Description of the chart and what it is used for.
	Description string `json:"description,omitempty" jsonschema:"title=Description"`
	// Accounts in the chart.
	Accounts []*Account `json:"accounts" jsonschema:"title=Accounts"`
	// Additional semi-structured information about the chart.
	Meta cbc.Meta `json:"meta,omitempty" jsonschema:"title=Meta"`
}

// Account is a single account of a chart.
type Account struct {
	// Code that identifies the account in the chart.
	Code cbc.Code `json:"code" jsonschema:"title=Code"`
	// Name of the account.
	Name string `json:"name" jsonschema:"title=Name"`
	// Type of account.
	Type cbc.Key `json:"type" jsonschema:"title=Type"`
	// Role the account has, if any. Accounts with a role are taken by entries
	// on their own, and are never assigned to lines.
	Role cbc.Key `json:"role,omitempty" jsonschema:"title=Role"`
	// Code of the account that groups this one. An account that groups others
	// is never assigned to lines.
	Parent cbc.Code `json:"parent,omitempty" jsonschema:"title=Parent"`
	// Tax codes whose tax the account takes in place of the usual account for
	// its role. Only accounts with a tax role may have them.
	Taxes []cbc.Code `json:"taxes,omitempty" jsonschema:"title=Taxes"`
	// Whether the account is no longer used for new entries.
	Inactive bool `json:"inactive,omitempty" jsonschema:"title=Inactive"`
	// Additional semi-structured information about the account, such as the
	// code another system knows it by.
	Meta cbc.Meta `json:"meta,omitempty" jsonschema:"title=Meta"`
}

// Calculate normalizes the chart.
func (c *Chart) Calculate() error {
	norm.Normalize(c)
	return nil
}

// AccountFor provides the account with the given code, or nil.
func (c *Chart) AccountFor(code cbc.Code) *Account {
	if c == nil {
		return nil
	}
	for _, a := range c.Accounts {
		if a != nil && a.Code == code {
			return a
		}
	}
	return nil
}

// IsGroup reports whether any other account of the chart has the account as
// its parent.
func (c *Chart) IsGroup(code cbc.Code) bool {
	for _, a := range c.Accounts {
		if a != nil && a.Parent == code {
			return true
		}
	}
	return false
}

// Assignable reports whether lines may be assigned to the account with the
// code, as one of the types: it must exist, be active, have no role, and
// group no others.
func (c *Chart) Assignable(code cbc.Code, types ...cbc.Key) bool {
	a := c.AccountFor(code)
	if a == nil || a.Inactive || a.Role != cbc.KeyEmpty || c.IsGroup(code) {
		return false
	}
	return len(types) == 0 || slices.Contains(types, a.Type)
}

// Postable reports whether journal lines may be posted to the account with
// the code: it must exist, be active, and group no others. Unlike assigning,
// posting may use accounts with a role, such as receivables and payables.
func (c *Chart) Postable(code cbc.Code) bool {
	a := c.AccountFor(code)
	return a != nil && !a.Inactive && !c.IsGroup(code)
}

func chartRules() *rules.Set {
	return rules.For(new(Chart),
		rules.Field("code",
			rules.Assert("01", "chart code is required", is.Present),
		),
		rules.Field("name",
			rules.Assert("02", "chart name is required", is.Present),
		),
		rules.Field("accounts",
			rules.Assert("03", "chart accounts are required", is.Present),
			rules.Assert("04", "chart account codes must be unique", is.Func("unique codes", accountCodesUnique)),
		),
		rules.Assert("05", "chart account parents must be accounts of the chart",
			is.Func("parents defined", chartParentsDefined),
		),
	)
}

func accountRules() *rules.Set {
	return rules.For(new(Account),
		rules.Field("code",
			rules.Assert("01", "account code is required", is.Present),
		),
		rules.Field("name",
			rules.Assert("02", "account name is required", is.Present),
		),
		rules.Field("type",
			rules.Assert("03", "account type is required", is.Present),
			rules.Assert("04", "account type must be valid", cbc.InKeyDefs(AccountTypes)),
		),
		rules.Field("role",
			rules.AssertIfPresent("05", "account role must be valid", is.Func("valid role", accountRoleValid)),
		),
		rules.Assert("06", "account type must be one the role may have", is.Func("type for role", accountTypeForRole)),
		rules.When(is.Func("has taxes", accountHasTaxes),
			rules.Field("role",
				rules.Assert("07", "account with taxes must have a tax role", is.Func("tax role", accountRoleIsTax)),
			),
		),
	)
}

func accountRoleValid(val any) bool {
	k, ok := val.(cbc.Key)
	return !ok || AccountRoleDefFor(k) != nil
}

func accountRoleIsTax(val any) bool {
	k, _ := val.(cbc.Key)
	rd := AccountRoleDefFor(k)
	return rd != nil && rd.Tax
}

func accountHasTaxes(val any) bool {
	a, ok := val.(*Account)
	return ok && a != nil && len(a.Taxes) > 0
}

func accountTypeForRole(val any) bool {
	a, ok := val.(*Account)
	if !ok || a == nil || a.Role == cbc.KeyEmpty {
		return true
	}
	rd := AccountRoleDefFor(a.Role)
	return rd == nil || slices.Contains(rd.Types, a.Type)
}

func accountCodesUnique(val any) bool {
	accounts, ok := val.([]*Account)
	if !ok {
		return true
	}
	seen := make(map[cbc.Code]bool, len(accounts))
	for _, a := range accounts {
		if a == nil {
			continue
		}
		if seen[a.Code] {
			return false
		}
		seen[a.Code] = true
	}
	return true
}

func chartParentsDefined(val any) bool {
	c, ok := val.(*Chart)
	if !ok || c == nil {
		return true
	}
	for _, a := range c.Accounts {
		if a == nil || a.Parent == cbc.CodeEmpty {
			continue
		}
		if a.Parent == a.Code || c.AccountFor(a.Parent) == nil {
			return false
		}
	}
	return true
}

// JSONSchemaExtend adds examples to the JSON Schema.
func (Chart) JSONSchemaExtend(s *jsonschema.Schema) {
	exs := here.Bytes(`
		[
			{
				"$regime": "ES",
				"code": "PGC-2008",
				"name": "Plan General de Contabilidad",
				"accounts": [
					{ "code": "43", "name": "Clientes", "type": "asset" },
					{ "code": "430", "name": "Clientes", "type": "asset", "role": "receivables", "parent": "43" },
					{ "code": "472", "name": "H.P. IVA soportado", "type": "asset", "role": "input-tax" },
					{ "code": "629", "name": "Otros servicios", "type": "expense" },
					{ "code": "700", "name": "Ventas de mercaderías", "type": "income" }
				]
			}
		]`)
	if err := json.Unmarshal(exs, &s.Examples); err != nil {
		panic(err)
	}
}

// JSONSchemaExtend adds the definitions of the account's types and roles to
// the JSON Schema.
func (Account) JSONSchemaExtend(s *jsonschema.Schema) {
	if prop, ok := s.Properties.Get("type"); ok {
		prop.OneOf = keyDefsSchema(AccountTypes)
	}
	if prop, ok := s.Properties.Get("role"); ok {
		defs := make([]*cbc.Definition, len(AccountRoles))
		for i, rd := range AccountRoles {
			defs[i] = &rd.Definition
		}
		prop.OneOf = keyDefsSchema(defs)
	}
}

func keyDefsSchema(defs []*cbc.Definition) []*jsonschema.Schema {
	out := make([]*jsonschema.Schema, len(defs))
	for i, d := range defs {
		out[i] = &jsonschema.Schema{
			Const:       d.Key.String(),
			Title:       d.Name.String(),
			Description: d.Desc.String(),
		}
	}
	return out
}
