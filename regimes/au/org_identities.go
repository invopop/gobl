package au

import (
	"strings"

	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/i18n"
	"github.com/invopop/gobl/l10n"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/pkg/here"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/gobl/tax"
)

const (
	// IdentityTypeABN represents the Australian Business Number.
	IdentityTypeABN cbc.Code = "ABN"
)

var identityDefinitions = []*cbc.Definition{
	{
		Code: IdentityTypeABN,
		Name: i18n.String{
			i18n.EN: "Australian Business Number (ABN)",
		},
		Desc: i18n.String{
			i18n.EN: here.Doc(`
				The Australian Business Number (ABN) is the 11-digit identifier issued
				by the Australian Business Register to every business entity. It is
				also used as the GST registration number of registered businesses.
			`),
		},
	},
}

func orgIdentityRules() *rules.Set {
	return rules.For(new(org.Identity),
		rules.When(
			org.IdentityTypeIn(IdentityTypeABN),
			rules.Field("code",
				rules.AssertIfPresent("01", "identity code for type ABN must be 11 digits",
					is.MatchesRegexp(abnRegexp),
				),
				rules.AssertIfPresent("02", "identity code for type ABN must be valid",
					is.Func("valid", isValidABNCode),
				),
			),
		),
	)
}

func normalizeOrgIdentity(id *org.Identity) {
	if id == nil || id.Type != IdentityTypeABN {
		return
	}

	code := strings.ToUpper(id.Code.String())
	code = tax.IdentityCodeBadCharsRegexp.ReplaceAllString(code, "")
	id.Code = cbc.Code(strings.TrimPrefix(code, string(l10n.AU)))
}
