// Package gobl contains all the base models for GOBL.
package gobl

import (
	// import all the dependencies to ensure all init() methods are called.
	_ "github.com/invopop/gobl/acc"
	_ "github.com/invopop/gobl/addons"
	_ "github.com/invopop/gobl/bill"
	_ "github.com/invopop/gobl/catalogues"
	_ "github.com/invopop/gobl/currency"
	_ "github.com/invopop/gobl/dsig"
	_ "github.com/invopop/gobl/i18n"
	_ "github.com/invopop/gobl/note"
	_ "github.com/invopop/gobl/num"
	_ "github.com/invopop/gobl/org"
	_ "github.com/invopop/gobl/regimes"
	_ "github.com/invopop/gobl/rel"
	"github.com/invopop/gobl/rules"

	"github.com/invopop/gobl/schema"
)

//go:generate go run ./schema/generate.go
//go:generate go run ./regimes/generate.go
//go:generate go run ./catalogues/generate.go
//go:generate go run ./currency/generate.go
//go:generate go run ./rules/generate.go

func init() {
	schema.Register(schema.GOBL,
		Envelope{},
	)
	rules.Register(
		"gobl",
		rules.GOBL,
		envelopeRules(),
	)
}
