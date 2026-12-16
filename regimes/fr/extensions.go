package fr

import (
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/i18n"
	"github.com/invopop/gobl/tax"
)

// Extension keys used by the French regime.
const (
	ExtKeyRegion cbc.Key = "fr-region"
)

// Region codes for the overseas departments with their own VAT rates.
const (
	RegionGuadeloupe cbc.Code = "GP"
	RegionMartinique cbc.Code = "MQ"
	RegionReunion    cbc.Code = "RE"
)

var extensionKeys = []*cbc.Definition{
	{
		Key: ExtKeyRegion,
		Name: i18n.String{
			i18n.EN: "DGFiP: Region",
			i18n.FR: "DGFiP : Région",
		},
		Desc: i18n.String{
			i18n.EN: "Overseas department whose VAT rates apply to the tax line. Mainland rates apply when it is not set.",
			i18n.FR: "Département d'outre-mer dont les taux de TVA s'appliquent à la ligne. Sans cette extension, les taux de métropole s'appliquent.",
		},
		Usage: &cbc.Usage{
			Codes:   []cbc.Code{CountryCode},
			Schemas: []string{tax.ShortSchemaCombo},
		},
		Values: []*cbc.Definition{
			{
				Code: RegionGuadeloupe,
				Name: i18n.String{
					i18n.EN: "Guadeloupe",
					i18n.FR: "Guadeloupe",
				},
			},
			{
				Code: RegionMartinique,
				Name: i18n.String{
					i18n.EN: "Martinique",
					i18n.FR: "Martinique",
				},
			},
			{
				Code: RegionReunion,
				Name: i18n.String{
					i18n.EN: "Réunion",
					i18n.FR: "La Réunion",
				},
			},
		},
	},
}
