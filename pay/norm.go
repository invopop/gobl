package pay

import (
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/norm"
	"github.com/invopop/gobl/uuid"
)

// init registers the intrinsic normalizers for the pay package's types. The
// norm engine handles recursion, the global cleaning of codes and extensions,
// and the application of regime/addon normalizers.
func init() {
	norm.Register(
		norm.For(normalizeRecord),
		norm.For(normalizeInstructions),
		norm.For(normalizeDirectDebit),
		norm.For(normalizeTerms),
	)
}

func normalizeRecord(r *Record) {
	uuid.Normalize(&r.UUID)
	r.Description = cbc.NormalizeString(r.Description)
}

func normalizeInstructions(i *Instructions) {
	i.Detail = cbc.NormalizeString(i.Detail)
	i.Notes = cbc.NormalizeString(i.Notes)
}

func normalizeDirectDebit(dd *DirectDebit) {
	dd.Name = cbc.NormalizeString(dd.Name)
}

func normalizeTerms(t *Terms) {
	t.Notes = cbc.NormalizeString(t.Notes)
}
