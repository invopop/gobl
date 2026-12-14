package addons_test

import (
	"testing"

	// Importing the addons package (the package under test) runs its init,
	// registering the curated approved external-addon list.
	_ "github.com/invopop/gobl/addons"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestApprovedAddons(t *testing.T) {
	byKey := make(map[cbc.Key]*tax.ExternalAddon)
	for _, ea := range tax.ApprovedAddons() {
		byKey[ea.Key] = ea
	}

	groups := []struct {
		name    string
		modules map[cbc.Key]string
	}{
		{
			name: "FR CTC",
			modules: map[cbc.Key]string{
				"fr-ctc-flow2-v1":  "github.com/invopop/gobl.fr.ctc",
				"fr-ctc-flow6-v1":  "github.com/invopop/gobl.fr.ctc",
				"fr-ctc-flow10-v1": "github.com/invopop/gobl.fr.ctc",
				"fr-facturx-v1":    "github.com/invopop/gobl.fr.ctc",
			},
		},
		{
			name: "DE XInvoice",
			modules: map[cbc.Key]string{
				"de-xrechnung-v3": "github.com/invopop/gobl.de.xinvoice",
				"de-zugferd-v2":   "github.com/invopop/gobl.de.xinvoice",
			},
		},
		{
			name: "PT SAF-T",
			modules: map[cbc.Key]string{
				"pt-saft-v1": "github.com/invopop/gobl.pt.saft",
			},
		},
		{
			name: "BR",
			modules: map[cbc.Key]string{
				"br-nfe-v4":  "github.com/invopop/gobl.br.nfe",
				"br-nfse-v1": "github.com/invopop/gobl.br.nfse",
			},
		},
		{
			name: "MX CFDI",
			modules: map[cbc.Key]string{
				"mx-cfdi-v4": "github.com/invopop/gobl.mx.cfdi",
			},
		},
		{
			name: "DK OIOUBL",
			modules: map[cbc.Key]string{
				"dk-oioubl-v2": "github.com/invopop/gobl.dk.oioubl",
			},
		},
		{
			name: "FI Finvoice",
			modules: map[cbc.Key]string{
				"fi-finvoice-v3": "github.com/invopop/gobl.fi.finvoice",
			},
		},
		{
			name: "IT SDI",
			modules: map[cbc.Key]string{
				"it-sdi-v1": "github.com/invopop/gobl.it.sdi",
			},
		},
		{
			name: "ES FacturaE",
			modules: map[cbc.Key]string{
				"es-facturae-v3": "github.com/invopop/gobl.es.facturae",
			},
		},
		{
			name: "ES VeriFactu",
			modules: map[cbc.Key]string{
				"es-verifactu-v1": "github.com/invopop/gobl.es.verifactu",
			},
		},
		{
			name: "AR ARCA",
			modules: map[cbc.Key]string{
				"ar-arca-v4": "github.com/invopop/gobl.ar.arca",
			},
		},
		{
			name: "Peppol",
			modules: map[cbc.Key]string{
				"peppol-bis-v3":  "github.com/invopop/gobl.peppol",
				"peppol-pint-v1": "github.com/invopop/gobl.peppol",
			},
		},
		{
			name: "RO e-Factura",
			modules: map[cbc.Key]string{
				"ro-efactura-v1": "github.com/invopop/gobl.ro.anaf",
			},
		},
		{
			name: "CZ EET",
			modules: map[cbc.Key]string{
				"cz-eet-v1": "github.com/invopop/gobl.cz.eet",
			},
		},
		{
			name: "HR Fiskal B2C",
			modules: map[cbc.Key]string{
				"hr-fiskal-b2c-v1": "github.com/invopop/gobl.hr.fiskal",
			},
		},
	}

	for _, group := range groups {
		t.Run(group.name, func(t *testing.T) {
			for key, module := range group.modules {
				ea, ok := byKey[key]
				require.Truef(t, ok, "expected %s on the approved list", key)
				assert.Equal(t, module, ea.Module, "%s module", key)
				assert.NotEmpty(t, ea.Name.String(), "%s should carry a name", key)

				// The implementation is external, so the key is not runtime-registered
				// in core — recognition only, not a runtime bypass.
				assert.Nil(t, tax.AddonForKey(key), "%s should not be registered in core", key)
			}
		})
	}
}
