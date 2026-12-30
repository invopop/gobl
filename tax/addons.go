package tax

import (
	"fmt"
	"sort"
	"strings"

	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/head"
	"github.com/invopop/gobl/i18n"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/jsonschema"
)

// AddonList defines the slice of keys to use for addons.
type AddonList []cbc.Key

// Addons adds functionality to the owner to be able to handle addons.
type Addons struct {
	// Keys identifying the tax addons that apply special normalization, scenarios, and
	// validation rules to the document.
	List AddonList `json:"$addons,omitempty" jsonschema:"title=Addons"`
}

// AddonDef is an interface that defines the methods that a tax add-on must implement.
type AddonDef struct {
	// Key that defines how to uniquely identify the add-on.
	Key cbc.Key `json:"key" jsonschema:"title=Key"`

	// Additional addons that this one depends on to operate correctly.
	Requires []cbc.Key `json:"requires,omitempty" jsonschema:"title=Requires"`

	// Name of the add-on.
	Name i18n.String `json:"name" jsonschema:"title=Name"`

	// Description of the add-on.
	Description i18n.String `json:"description,omitempty" jsonschema:"title=Description"`

	// Sources of the data used to define the add-on.
	Sources []*cbc.Source `json:"sources,omitempty" jsonschema:"title=Sources"`

	// Extensions associated with the add-on.
	Extensions []*cbc.Definition `json:"extensions" jsonschema:"title=Extensions"`

	// Stamps that may be included in envelope headers by the agency or intermediary
	// the add-on targets, registered in the head package.
	Stamps []*cbc.Definition `json:"stamps,omitempty" jsonschema:"title=Stamps"`

	// Separators that may join the series and code of a document using the
	// add-on, when the format it targets limits how a document number is written.
	// The first is used when a document does not choose one, and a document that
	// chooses one that is not listed fails validation. The list takes the place of
	// the tax regime's. When empty, the
	// add-on leaves the choice to the tax regime.
	Separators []cbc.Separator `json:"separators,omitempty" jsonschema:"title=Separators"`

	// Tag sets that define what can be assigned to each document schema.
	Tags []*TagSet `json:"tags,omitempty" jsonschema:"title=Tags"`

	// Applied to documents after normalization and before validation to ensure that
	// format specific extensions have been added.
	Scenarios []*ScenarioSet `json:"scenarios" jsonschema:"title=Scenarios"`

	// Identities that are specific for the add-on and may be validated against or
	// used during conversion processes.
	Identities []*cbc.Definition `json:"identities,omitempty" jsonschema:"title=Identities"`

	// Keys used to identify where copies of documents can be sent.
	Inboxes []*cbc.Definition `json:"inboxes,omitempty" jsonschema:"title=Inboxes"`

	// Correction definitions supported by the add-on.
	Corrections CorrectionSet `json:"corrections" jsonschema:"title=Corrections"`
}

// WithAddons prepares the Addons struct with the provided list of keys.
func WithAddons(addons ...cbc.Key) Addons {
	return Addons{List: addons}
}

// SetAddons is a helper method to set the list of addons
func (as *Addons) SetAddons(addons ...cbc.Key) {
	as.List = addons
}

// AddAddons appends the given keys to the addon list, skipping any that are
// empty or already present. Use it to declare addons programmatically before
// calculating a document; addons cannot be added during normalization.
func (as *Addons) AddAddons(keys ...cbc.Key) {
	if as == nil {
		return
	}
	for _, key := range keys {
		if key == "" {
			continue
		}
		found := false
		for _, k := range as.List {
			if k == key {
				found = true
				break
			}
		}
		if !found {
			as.List = append(as.List, key)
		}
	}
}

// GetAddons provides the list of addon keys in use.
func (as Addons) GetAddons() []cbc.Key {
	return as.List
}

// AddonDefs provides a slice of Addon Definition instances including
// any dependencies.
func (as Addons) AddonDefs() []*AddonDef {
	list := make([]*AddonDef, 0, len(as.List))
	for _, ak := range as.List {
		if a := AddonForKey(ak); a != nil {
			list = append(list, a)
		}
	}
	return list
}

// PrepareNormalization expands the addon list to include the dependencies
// (Requires) of every declared addon, transitively, dropping any keys that are
// not registered. The norm engine calls this once before normalizing so that
// the required addons' normalizers are applied in a single pass.
func (as *Addons) PrepareNormalization() {
	if as == nil {
		return
	}
	seen := make(map[cbc.Key]bool, len(as.List))
	list := make([]cbc.Key, 0, len(as.List))
	var add func(k cbc.Key)
	add = func(k cbc.Key) {
		if seen[k] {
			return
		}
		seen[k] = true
		ad := AddonForKey(k)
		if ad == nil {
			return // unregistered keys are dropped (validation reports them)
		}
		for _, r := range ad.Requires {
			add(r)
		}
		list = append(list, ad.Key)
	}
	for _, ak := range as.List {
		add(ak)
	}
	as.List = list
}

func addonRules() *rules.Set {
	return rules.For(new(Addons),
		rules.Field("$addons",
			rules.Each(
				rules.Assert("01", "add-on must be registered", addonRegistered),
			),
		),
	)
}

type addonCollection struct {
	keys []cbc.Key // ordered list
	list map[cbc.Key]*AddonDef
}

var addons = newAddonCollection()

func newAddonCollection() *addonCollection {
	return &addonCollection{
		list: make(map[cbc.Key]*AddonDef),
	}
}

// add will register the addon in the collection
func (c *addonCollection) add(ad *AddonDef) {
	c.keys = append(c.keys, ad.Key)
	sort.Slice(c.keys, func(i, j int) bool {
		return c.keys[i].String() < c.keys[j].String()
	})
	c.list[ad.Key] = ad
}

// RegisterAddonDef adds a new add-on to the shared global list of tax add-on definitions.
// This is expected to be called from module init functions.
func RegisterAddonDef(addon *AddonDef) {
	RegisterExtension(addon.Extensions...)
	head.RegisterStamp(addon.Stamps...)
	addons.add(addon)
}

// AddonForKey provides the add-on for the given key.
func AddonForKey(key cbc.Key) *AddonDef {
	return addons.list[key]
}

// AllAddonDefs provides a slice of all the addons defined.
func AllAddonDefs() []*AddonDef {
	all := make([]*AddonDef, len(addons.list))
	for i, ao := range addons.keys {
		all[i] = addons.list[ao]
	}
	return all
}

// RulesContext implements rules.ContextAdder so that any struct embedding
// Addons automatically injects each addon definition into the validation context.
// This allows guards like is.InContext(tax.AddonIn(key)) to work on
// nested objects without needing access to the root document.
func (as Addons) RulesContext() rules.WithContext {
	return func(rc *rules.Context) {
		for _, key := range as.List {
			if def := AddonForKey(key); def != nil {
				rc.Set(rules.ContextKey(key), def)
			}
		}
	}
}

type implementsAddon interface {
	GetAddons() []cbc.Key
}

// HasAddon provides a test to check that an object provided to the test responds to the
// GetAddons method and that the addon key provided is supported.
func HasAddon(key cbc.Key) rules.Test {
	return is.Func(fmt.Sprintf("has addon %v", key), func(value any) bool {
		obj, ok := value.(implementsAddon)
		if !ok {
			return false // do not continue
		}
		return key.In(obj.GetAddons()...)
	})
}

// AddonIn returns a Test that checks whether the context contains the given addon key.
// It is symmetric with RegimeIn and works with addon definitions stored in the
// validation context via InContext(AddonIn(key)).
func AddonIn(keys ...cbc.Key) rules.Test {
	parts := make([]string, len(keys))
	ctxKeys := make([]rules.ContextKey, len(keys))
	for i, k := range keys {
		parts[i] = k.String()
		ctxKeys[i] = rules.ContextKey(k)
	}
	return &addonInTest{
		desc:    "addon in [" + strings.Join(parts, ",") + "]",
		keys:    keys,
		ctxKeys: ctxKeys,
	}
}

// addonInTest is a Test returned by AddonIn that also implements
// rules.ContextKeyable so the engine can index guards by addon key.
type addonInTest struct {
	desc    string
	keys    []cbc.Key
	ctxKeys []rules.ContextKey
}

func (t *addonInTest) Check(value any) bool {
	def, ok := value.(*AddonDef)
	if !ok {
		return false
	}
	return def.Key.In(t.keys...)
}

func (t *addonInTest) String() string {
	return t.desc
}

// ContextKeys implements rules.ContextKeyable.
func (t *addonInTest) ContextKeys() []rules.ContextKey {
	return t.ctxKeys
}

// AddonContext returns a rules.WithContext option that injects the given addon
// key(s) into the validation context. Useful for testing rules against specific
// addons without a fully calculated document.
func AddonContext(keys ...cbc.Key) rules.WithContext {
	return func(rc *rules.Context) {
		for _, key := range keys {
			if def := AddonForKey(key); def != nil {
				rc.Set(rules.ContextKey(key), def)
			}
		}
	}
}

// addonRegistered will check that an add-on with the key to be validated
// has been registered.
var addonRegistered = is.Func("add-on must be registered", func(value any) bool {
	key, _ := value.(cbc.Key)
	return AddonForKey(key) != nil
})

func addonDefRules() *rules.Set {
	return rules.For(new(AddonDef),
		rules.Field("key",
			rules.Assert("01", "addon must have a key", is.Present),
		),
		rules.Field("name",
			rules.Assert("02", "addon must have a name", is.Present),
		),
	)
}

// JSONSchemaExtend will add the addon options to the JSON list. The enum is
// the union of the runtime-registered addons and the curated list of approved
// external addons (see ApprovedAddons), so a key whose implementation lives in
// a separate module is still a recognised `$addons` value. A registered
// definition takes precedence over an approved stub of the same key. Note that
// being listed here does not relax the runtime "$addons must be registered"
// check — the module must still be imported for validation to succeed.
func (AddonList) JSONSchemaExtend(js *jsonschema.Schema) {
	titles := make(map[cbc.Key]string)
	keys := make([]cbc.Key, 0)
	add := func(k cbc.Key, title string) {
		if _, ok := titles[k]; !ok {
			keys = append(keys, k)
		}
		titles[k] = title
	}
	for _, ao := range AllAddonDefs() {
		add(ao.Key, ao.Name.String())
	}
	for _, ea := range ApprovedAddons() {
		if _, ok := titles[ea.Key]; ok {
			continue // a registered definition wins over an approved stub
		}
		add(ea.Key, ea.Name.String())
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i].String() < keys[j].String() })
	js.Items.OneOf = make([]*jsonschema.Schema, len(keys))
	for i, k := range keys {
		js.Items.OneOf[i] = &jsonschema.Schema{
			Const: k.String(),
			Title: titles[k],
		}
	}
}
