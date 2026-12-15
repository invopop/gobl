package nz

import (
	"regexp"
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
	// IdentityTypeNZBN represents the New Zealand Business Number.
	IdentityTypeNZBN cbc.Code = "NZBN"
)

// NZBNs are GS1 Global Location Numbers allocated from the GS1 New Zealand
// prefix 94, ending in a GS1 mod-10 check digit.
var nzbnRegexp = regexp.MustCompile(`^94[0-9]{11}$`)

const nzbnLength = 13

var identityDefinitions = []*cbc.Definition{
	{
		Code: IdentityTypeNZBN,
		Name: i18n.String{
			i18n.EN: "New Zealand Business Number (NZBN)",
		},
		Desc: i18n.String{
			i18n.EN: here.Doc(`
				The New Zealand Business Number (NZBN) is the 13-digit identifier
				issued by the NZBN Register to every New Zealand business entity.
				It is a GS1 Global Location Number starting with 94 and ending in a
				check digit.
			`),
		},
	},
}

func orgIdentityRules() *rules.Set {
	return rules.For(new(org.Identity),
		rules.When(
			org.IdentityTypeIn(IdentityTypeNZBN),
			rules.Field("code",
				rules.AssertIfPresent("01", "identity code for type NZBN must be 13 digits starting with 94",
					is.MatchesRegexp(nzbnRegexp),
				),
				rules.AssertIfPresent("02", "identity code for type NZBN must be valid",
					is.Func("valid", isValidOrgIdentityCode),
				),
			),
		),
	)
}

func normalizeOrgIdentity(id *org.Identity) {
	if id == nil || id.Type != IdentityTypeNZBN {
		return
	}

	code := strings.ToUpper(id.Code.String())
	code = tax.IdentityCodeBadCharsRegexp.ReplaceAllString(code, "")
	id.Code = cbc.Code(strings.TrimPrefix(code, string(l10n.NZ)))
}

func isValidOrgIdentityCode(value any) bool {
	code, ok := value.(cbc.Code)
	if !ok || code == "" {
		return false
	}

	return validNZBN(code.String())
}

func validNZBN(code string) bool {
	if len(code) != nzbnLength {
		return false
	}

	return int(code[nzbnLength-1]-'0') == gs1CheckDigit(code[:nzbnLength-1])
}

func gs1CheckDigit(digits string) int {
	sum := 0
	for i, c := range digits {
		weight := 1
		if (len(digits)-i)%2 == 1 {
			weight = 3
		}
		sum += int(c-'0') * weight
	}

	return (10 - sum%10) % 10
}
