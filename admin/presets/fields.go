package presets

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"strconv"
	"strings"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/i18n"
	"github.com/go-rvq/rvq/x/perm"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
	"github.com/mpvl/unique"
	"github.com/sunfmin/reflectutils"
)

func (b *FieldBuilder) AutoNested(mb *ModelBuilder, fb *FieldsBuilder) (r *FieldBuilder) {
	switch b.rt.Kind() {
	case reflect.Slice:
		return b.Nested(NestedSlice(mb, fb))
	default:
		return b.Nested(NestedStruct(mb, fb))
	}
}

// GetNested returns the field's nested configuration, or nil.
func (b *FieldBuilder) GetNested() Nested { return b.nested }

func (b *FieldBuilder) Nested(n Nested) (r *FieldBuilder) {
	b.nested = n
	n.Build(b)
	return b
}

type NameLabel struct {
	name        string
	label       string
	labelKey    string
	i18nLabel   func(ctx context.Context) string
	hiddenLabel bool
	// i18nDescription is what it is, in the language of the request; nil:
	// the "<key>_Hint" of its translator
	i18nDescription func(ctx context.Context) string
}

func (n *NameLabel) Name() string {
	return n.name
}

func (n *NameLabel) SetName(name string) {
	n.name = name
}

func (n *NameLabel) Label() string {
	return n.label
}

func (n *NameLabel) SetLabel(label string) {
	n.label = label
}

func (n *NameLabel) LabelKey() string {
	return n.labelKey
}

func (n *NameLabel) SetLabelKey(labelKey string) {
	n.labelKey = labelKey
}

func (n *NameLabel) I18nLabel() func(ctx context.Context) string {
	return n.i18nLabel
}

func (n *NameLabel) SetI18nLabel(i18nLabel func(ctx context.Context) string) {
	n.i18nLabel = i18nLabel
}

func (n *NameLabel) SetI18nDescription(f func(ctx context.Context) string) {
	n.i18nDescription = f
}

func (n *NameLabel) I18nDescription() func(ctx context.Context) string {
	return n.i18nDescription
}

func (n *NameLabel) HiddenLabel() bool {
	return n.hiddenLabel
}

func (n *NameLabel) SetHiddenLabel(hiddenLabel bool) {
	n.hiddenLabel = hiddenLabel
}

type FieldLabelsFunc func(b *FieldsBuilder, ctx web.ContextValuer) map[string]string

type FieldsBuilder struct {
	builder                    *Builder
	model                      interface{}
	defaults                   *FieldDefaults
	fieldLabelsFromContextFunc FieldLabelsFunc
	fields                     FieldBuilders
	// string / []string / *FieldsSection
	Layout                       FieldsLayout
	skipFieldVerifier            func(name string) bool
	FieldToComponentSetup        FieldContextSetups
	BeforeSetObjectFieldsHandler SetObjectFieldsHandlers
	PostSetObjectFieldsHandler   SetObjectFieldsHandlers
	beginComponentFuncs          []func(info *ModelInfo, obj interface{}, mode FieldModeStack, parentFormValueKey string, ctx *web.EventContext) h.HTMLComponent
	hiddenFields                 []string
}

func (b *FieldsBuilder) BeginComponent(f func(info *ModelInfo, obj interface{}, mode FieldModeStack, parentFormValueKey string, ctx *web.EventContext) h.HTMLComponent) *FieldsBuilder {
	b.beginComponentFuncs = append(b.beginComponentFuncs, f)
	return b
}

// HiddenFields are the fields kept in the form but not shown (HiddenField).
func (b *FieldsBuilder) HiddenFields() []string { return b.hiddenFields }

func (b *FieldsBuilder) HiddenField(f ...string) *FieldsBuilder {
	b.hiddenFields = append(b.hiddenFields, f...)
	unique.Sort(unique.StringSlice{P: &b.hiddenFields})
	for _, name := range f {
		b.Field(name).ComponentFunc(func(field *FieldContext, ctx *web.EventContext) h.HTMLComponent {
			return h.Input("").Type("hidden").
				Attr(web.VField(field.FormKey, field.Value())...)
		})
	}
	return b
}

func (b *FieldsBuilder) SkipFieldVerifier() func(name string) bool {
	return b.skipFieldVerifier
}

func (b *FieldsBuilder) SetSkipFieldVerifier(skipFieldVerifier func(name string) bool) {
	b.skipFieldVerifier = skipFieldVerifier
}

// FieldsLayout is the ordered layout of a [FieldsBuilder]: it decides which
// fields are rendered and how they are grouped. Each entry is one of:
//
//   - string — a single field, by name.
//   - []string — a group of fields with no title (a row in a form; a group of
//     columns under an unnamed header in a table).
//   - *FieldsSection — a titled group ({Name, Title, Rows}) whose Rows are
//     flattened into the group's fields.
//   - *FieldsGroup — a (possibly nested) named/titled group of entries.
//   - *FieldsSwitch — alternatives: of its cases, the one whose value an
//     expression has (form.Provider), else its Default.
//
// A *FieldsSection and a *FieldsGroup may be shown on a condition: VIf /
// VShow, a JavaScript expression of the form (form.Provider === "deepl") —
// drawn in a form only (new, edit): the detail and the listing have no
// form —, and Condition, the same on the server (of the record): the detail
// draws, and the save validates, only what it accepts. A field the form does
// not send (under a v-if false) keeps its value (an update is a merge).
//
// Any other element type makes [FieldsLayout.ToGroup] panic. Groups nest,
// producing multi-row / column-spanning headers in the listing and in the list
// editor table.
//
// It seeds the Listing / Editing / Detailing builders, e.g.:
//
//	mb.Editing("Title", []string{"FirstName", "LastName"},
//	    &presets.FieldsSection{Title: "Address", Rows: [][]string{{"City", "State"}}})
//
// and, per mode, the columns of a [ListEditorTableBuilder].
//
// Helpers: [FieldsLayout.Names] (flattened leaf names in order),
// [FieldsLayout.WalkNames] / [FieldsLayout.WalkNamesPath] (visit each leaf),
// [FieldsLayout.Filter], and [FieldsLayout.ToGroup] (normalize every entry to
// *FieldsGroup). [FieldBuilders.FieldTreeLayout] turns a layout into the header
// tree.
type FieldsLayout []any

type FieldLayoutEntryType uint8

const (
	FieldLayoutEntryTypeLayout = iota
	FieldLayoutEntryTypeName
	FieldLayoutEntryTypeNames
	FieldLayoutEntryTypeSection
	FieldLayoutEntryTypeGroup
	FieldLayoutEntryTypeSwitch
)

const layoutTypesError = "unknown fields layout, must be string/[]string/*FieldsSection/*FieldsGroup/*FieldsSwitch"

type FieldLayoutEntry struct {
	Entry  any
	IndexI int
	IndexJ int
	Type   FieldLayoutEntryType
}

func (g FieldsLayout) WalkNames(cb func(name string) error) (err error) {
	for _, iv := range g {
		switch t := iv.(type) {
		case string:
			if err = cb(t); err != nil {
				return
			}
		case []string:
			for _, n := range t {
				if err = cb(n); err != nil {
					return
				}
			}
		case *FieldsSection:
			for _, row := range t.Rows {
				for _, n := range row {
					if err = cb(n); err != nil {
						return
					}
				}
			}
		case *FieldsGroup:
			if err = t.Items.WalkNames(cb); err != nil {
				return
			}
		case *FieldsSwitch:
			if err = t.Layout().WalkNames(cb); err != nil {
				return
			}
		default:
			return errors.New(layoutTypesError)
		}
	}
	return
}

func (g FieldsLayout) walkNamesPath(pth []*FieldLayoutEntry, cb func(pth []*FieldLayoutEntry, name string) error) (err error) {
	root := pth[len(pth)-1]

	for i, iv := range g {
		root.IndexI = i

		switch t := iv.(type) {
		case string:
			if err = cb(pth, t); err != nil {
				return
			}
		case []string:
			e := &FieldLayoutEntry{
				Entry: t,
				Type:  FieldLayoutEntryTypeNames,
			}
			pth := append(pth, e)

			for i, n := range t {
				e.IndexI = i
				if err = cb(pth, n); err != nil {
					return
				}
			}
		case *FieldsSection:
			e := &FieldLayoutEntry{
				Entry: t,
				Type:  FieldLayoutEntryTypeSection,
			}

			pth := append(pth, e)
			for i, row := range t.Rows {
				e.IndexI = i
				for j, n := range row {
					e.IndexJ = j
					if err = cb(pth, n); err != nil {
						return
					}
				}
			}
		case *FieldsGroup:
			e := &FieldLayoutEntry{
				Entry: t,
				Type:  FieldLayoutEntryTypeGroup,
			}
			pth := append(pth, e)

			if err = t.Items.walkNamesPath(pth, cb); err != nil {
				return
			}
		case *FieldsSwitch:
			e := &FieldLayoutEntry{
				Entry: t,
				Type:  FieldLayoutEntryTypeSwitch,
			}
			pth := append(pth, e)
			for i, items := range t.layouts() {
				e.IndexI = i
				if err = items.walkNamesPath(pth, cb); err != nil {
					return
				}
			}
		default:
			panic(layoutTypesError)
		}
	}
	return
}

func (g FieldsLayout) Filter(accept func(typ FieldLayoutEntryType, name string) bool) (l FieldsLayout, err error) {
	for _, iv := range g {
		switch t := iv.(type) {
		case string:
			if accept(FieldLayoutEntryTypeName, t) {
				l = append(l, t)
			}
		case []string:
			var names []string
			for _, n := range t {
				if accept(FieldLayoutEntryTypeName, n) {
					names = append(names, n)
				}
			}
			if len(names) > 0 {
				l = append(l, names)
			}
		case *FieldsSection:
			if accept(FieldLayoutEntryTypeSection, t.Name) {
				s := &FieldsSection{
					Name:      t.Name,
					Title:     t.Title,
					VIf:       t.VIf,
					VShow:     t.VShow,
					Condition: t.Condition,
				}
				for _, row := range t.Rows {
					var names []string
					for _, n := range row {
						if accept(FieldLayoutEntryTypeName, n) {
							names = append(names, n)
						}
					}
					if len(names) > 0 {
						s.Rows = append(s.Rows, names)
					}
				}
				if len(s.Rows) > 0 {
					l = append(l, s)
				}
			}
		case *FieldsGroup:
			if accept(FieldLayoutEntryTypeGroup, t.Name) {
				g := *t
				if g.Items, err = t.Items.Filter(accept); err != nil {
					return nil, err
				}
				if len(g.Items) > 0 {
					l = append(l, &g)
				}
			}
		case *FieldsSwitch:
			if accept(FieldLayoutEntryTypeSwitch, t.Name) {
				sw := *t
				sw.Cases = nil
				for _, c := range t.Cases {
					items, err := c.Items.Filter(accept)
					if err != nil {
						return nil, err
					}
					sw.Cases = append(sw.Cases, &FieldsCase{Value: c.Value, Items: items})
				}
				if sw.Default, err = t.Default.Filter(accept); err != nil {
					return nil, err
				}
				if len(sw.Layout()) > 0 {
					l = append(l, &sw)
				}
			}
		default:
			return nil, errors.New(layoutTypesError)
		}
	}
	return
}

func (g FieldsLayout) WalkNamesPath(cb func(pth []*FieldLayoutEntry, name string) error) (err error) {
	return g.walkNamesPath([]*FieldLayoutEntry{
		{
			Entry: g,
			Type:  FieldLayoutEntryTypeLayout,
		},
	}, cb)
}

func (g FieldsLayout) Names() (names []string) {
	if err := g.WalkNames(func(name string) error {
		names = append(names, name)
		return nil
	}); err != nil {
		panic(err)
	}
	return
}

func (g FieldsLayout) ToGroup() (tree FieldsLayout) {
	tree = make(FieldsLayout, len(g))

	for i, iv := range g {
		switch t := iv.(type) {
		case string:
			tree[i] = t
		case []string:
			g := &FieldsGroup{
				Items: make(FieldsLayout, len(t)),
			}

			tree[i] = g

			for i, n := range t {
				g.Items[i] = n
			}
		case *FieldsSection:
			g := &FieldsGroup{
				Name:      t.Name,
				VIf:       t.VIf,
				VShow:     t.VShow,
				Condition: t.Condition,
			}

			if t.Title != "" {
				g.Title = func(ctx context.Context) string {
					return t.Title
				}
			}

			tree[i] = g

			for _, row := range t.Rows {
				for _, n := range row {
					g.Items = append(g.Items, n)
				}
			}
		case *FieldsGroup:
			g := *t
			g.Items = t.Items.ToGroup()
			tree[i] = &g
		case *FieldsSwitch:
			// the listing's columns: those of every case
			tree[i] = &FieldsGroup{
				Name:  t.Name,
				Items: t.Layout().ToGroup(),
			}
		default:
			panic(layoutTypesError)
		}
	}
	return
}

type FieldsGroup struct {
	Name      string
	AutoTitle bool
	Title     func(ctx context.Context) string
	AutoHint  bool
	Hint      func(ctx context.Context) string
	Items     FieldsLayout
	// Tabs draws the group, in a form, as tabs: each of its items that is a
	// *FieldsGroup a tab — titled by the group's title —, its fields under
	// it; what is not a group goes in a tab of its own, untitled. A tab with
	// a field in error is marked.
	Tabs bool
	// VIf, VShow: in a form, the group drawn under v-if (its fields not
	// mounted, so not sent: they keep their values) or v-show — JavaScript
	// of the form: form.Provider === "deepl". In tabs, of the tab.
	VIf, VShow string
	// Condition: the group drawn (and its fields validated) only when it
	// accepts the record — the detail, which has no form, and the save.
	Condition FieldsCondition

	// fieldContextFuncs, fieldContextFallback: what makes the context of
	// its fields (FieldContextFunc, FieldContextFallback)
	fieldContextFuncs    map[string]FieldContextFunc
	fieldContextFallback FieldContextFunc
	// fieldTab is the field the group is the tab of (FieldTab): its title
	// the field's label
	fieldTab string
	// icon is the icon of its tab (Icon)
	icon string
	// tabsLayout, tabsSwitchable: how its tabs are laid out (TabsLayout),
	// and whether who uses them may switch it (TabsSwitchable)
	tabsLayout     TabsLayout
	tabsSwitchable bool
	// section: the group is a title between tabs, not a tab (TabsSection)
	section bool
	// badge is the count of its tab (Badge)
	badge TabBadgeFunc
	// onClick is the click of its tab (OnClick)
	onClick TabClickFunc
}

// FieldsCondition says, on the server, whether a group of fields is of the
// record obj.
type FieldsCondition func(obj any, ctx *web.EventContext) bool

// accepts says whether c accepts obj (nil: always).
func (c FieldsCondition) accepts(obj any, ctx *web.EventContext) bool {
	return c == nil || c(obj, ctx)
}

// FieldsSwitch is a choice of fields: of its Cases, the one whose Value the
// JavaScript expression Expr has (form.Provider); none, Default. In a form
// the cases are a v-if / v-else-if / v-else chain (Show: v-show, all
// mounted); elsewhere — the detail, the save's validation — the case is the
// one of the record's Value (nil: all drawn). The listing has the columns
// of every case.
type FieldsSwitch struct {
	Name    string
	Expr    string
	Value   func(obj any, ctx *web.EventContext) string
	Show    bool
	Cases   []*FieldsCase
	Default FieldsLayout
}

// FieldsCase is a case of a FieldsSwitch: its fields, of the value Value.
type FieldsCase struct {
	Value string
	Items FieldsLayout
}

// NewFieldsSwitch is a switch of the expression expr, its server value
// value.
func NewFieldsSwitch(name, expr string, value func(obj any, ctx *web.EventContext) string) *FieldsSwitch {
	return &FieldsSwitch{Name: name, Expr: expr, Value: value}
}

// Case adds the case of value, its fields items.
func (s *FieldsSwitch) Case(value string, items ...any) *FieldsSwitch {
	s.Cases = append(s.Cases, &FieldsCase{Value: value, Items: items})
	return s
}

// Else sets the fields of none of the cases.
func (s *FieldsSwitch) Else(items ...any) *FieldsSwitch {
	s.Default = items
	return s
}

// layouts are the layouts of its cases, then the default's.
func (s *FieldsSwitch) layouts() (l []FieldsLayout) {
	for _, c := range s.Cases {
		l = append(l, c.Items)
	}
	return append(l, s.Default)
}

// Layout is every field of it: its cases', then the default's.
func (s *FieldsSwitch) Layout() (l FieldsLayout) {
	for _, items := range s.layouts() {
		l = append(l, items...)
	}
	return
}

// chosen is the layout of the case of obj (server side); all, without Value.
func (s *FieldsSwitch) chosen(obj any, ctx *web.EventContext) FieldsLayout {
	if s.Value == nil {
		return s.Layout()
	}
	v := s.Value(obj, ctx)
	for _, c := range s.Cases {
		if c.Value == v {
			return c.Items
		}
	}
	return s.Default
}

// ActiveNames are the names of the fields of l that are of obj: those of a
// group or a section whose Condition refuses it, and of the cases of a
// switch not its, out.
func (l FieldsLayout) ActiveNames(obj any, ctx *web.EventContext) (names []string) {
	for _, iv := range l {
		switch t := iv.(type) {
		case string:
			names = append(names, t)
		case []string:
			names = append(names, t...)
		case *FieldsSection:
			if t.Condition.accepts(obj, ctx) {
				for _, row := range t.Rows {
					names = append(names, row...)
				}
			}
		case *FieldsGroup:
			if t.Condition.accepts(obj, ctx) {
				names = append(names, t.Items.ActiveNames(obj, ctx)...)
			}
		case *FieldsSwitch:
			names = append(names, t.chosen(obj, ctx).ActiveNames(obj, ctx)...)
		default:
			panic(layoutTypesError)
		}
	}
	return
}

// FieldsTabParam is the query parameter that opens a tab of the group of tabs
// name: its value the name of the tab's group — a link to a record with a
// tab of its detail open.
func FieldsTabParam(name string) string { return "fields_tab." + name }

// FieldsTabFormKey is the key of the form that holds the tab open of the
// tabs name (FieldsGroup.Tabs) — set as the user changes it —: the form drawn
// again (a row added, an error) opens it again.
func FieldsTabFormKey(name string) string { return "__" + FieldsTabParam(name) }

// NewFieldsTabs is a group drawn as tabs (FieldsGroup.Tabs): each of tabs a
// tab.
func NewFieldsTabs(name string, tabs ...*FieldsGroup) *FieldsGroup {
	g := &FieldsGroup{Name: name, Tabs: true}
	for _, t := range tabs {
		g.Items = append(g.Items, t)
	}
	return g
}

func NewFieldsGroup(name string, items ...any) *FieldsGroup {
	return &FieldsGroup{Name: name, Items: items}
}

func (g *FieldsGroup) WithTitleString(title string) *FieldsGroup {
	g.Title = func(ctx context.Context) string {
		return title
	}
	return g
}

func (g *FieldsGroup) WithTitle(f func(ctx context.Context) string) *FieldsGroup {
	g.Title = f
	return g
}

func (g *FieldsGroup) WithItemsFromStrings(v []string) *FieldsGroup {
	g.Items = make([]any, len(v))
	for i, s := range v {
		g.Items[i] = s
	}
	return g
}

func (g *FieldsGroup) Append(v ...any) *FieldsGroup {
	g.Items = append(g.Items, v...)
	return g
}

type FieldsSection struct {
	Name  string
	Title string
	Rows  [][]string
	// VIf, VShow, Condition: as of a FieldsGroup.
	VIf, VShow string
	Condition  FieldsCondition
}

func NewFieldsBuilder(builder *Builder) *FieldsBuilder {
	return &FieldsBuilder{
		builder: builder,
	}
}

func (b *FieldsBuilder) FieldNames() (r []any) {
	for _, field := range b.fields {
		r = append(r, field.name)
	}
	return
}

func (b *FieldsBuilder) Defaults(v *FieldDefaults) (r *FieldsBuilder) {
	b.defaults = v
	return b
}

func (b *FieldsBuilder) Unmarshal(opts *FieldsSetterOptions, toObj interface{}, info *ModelInfo, removeDeletedAndSort bool, ctx *web.EventContext) (vErr web.ValidationErrors) {
	t := reflect.TypeOf(toObj)
	if t.Kind() != reflect.Ptr {
		panic("toObj must be pointer")
	}

	if opts == nil {
		opts = &FieldsSetterOptions{}
	}
	if opts.Record == nil {
		o := *opts
		o.Record = toObj
		opts = &o
	}

	fromObj := reflect.New(t.Elem()).Interface()
	// don't panic for fields that set in SetterFunc
	_ = ctx.UnmarshalForm(fromObj)

	// a standalone FieldsBuilder has no model behind it (info is nil), and then
	// there are no model handlers to run.
	if info != nil {
		if err := info.mb.BeforeFormUnmarshallHandlers.Handler(toObj, ctx); err != nil {
			vErr.GlobalError(err.Error())
			return
		}
	}

	modifiedIndexes := ContextModifiedIndexesBuilder(ctx).FromHidden(ctx.R)

	vErr = b.SetObjectFields(opts, fromObj, toObj, &FieldContext{
		ToComponentOptions: &ToComponentOptions{
			SkipPermVerify: opts.SkipsPermVerify(),
		},
		EventContext: ctx,
		Obj:          fromObj,
		ModelInfo:    info,
	}, removeDeletedAndSort, modifiedIndexes, ctx)

	if info != nil {
		if err := info.mb.PostFormUnmarshallHandlers.Handler(toObj, ctx); err != nil {
			vErr.GlobalError(err.Error())
		}
	}
	return
}

func (b *FieldsBuilder) DoSkipFieldVerifier(field string) bool {
	if b.skipFieldVerifier != nil {
		return b.skipFieldVerifier(field)
	}
	return false
}

// CanReadField and CanWriteField say whether the request may read, or write,
// the field of obj (a record of info's model; field its path from the record),
// unless the builder skips verifying the field. See ModelInfo.CanReadField.
func (b *FieldsBuilder) CanReadField(r *http.Request, info *ModelInfo, obj any, field string) bool {
	return b.DoSkipFieldVerifier(field) || info.CanReadField(r, obj, field)
}

func (b *FieldsBuilder) CanWriteField(r *http.Request, info *ModelInfo, obj any, field string) bool {
	return b.DoSkipFieldVerifier(field) || info.CanWriteField(r, obj, field)
}

// fieldFqn is the path of the field name under parent, from the record,
// without indexes: "Title", "Tags.Name".
func fieldFqn(parent *FieldContext, name string) string {
	var p FieldPath
	if parent != nil {
		p = append(p, parent.Path...)
	}
	return append(p, name).NoIndex().Fqn()
}

// mayWrite is the write permission of the field f of the record being
// unmarshaled.
func (b *FieldsBuilder) mayWrite(opts *FieldsSetterOptions, info *ModelInfo, parent *FieldContext, toObj any, f *FieldBuilder, ctx *web.EventContext) bool {
	if opts.SkipsPermVerify() || info == nil {
		return true
	}
	record := opts.Record
	if record == nil {
		record = toObj
	}
	return b.CanWriteField(ctx.R, info.Root(), record, fieldFqn(parent, f.name))
}

func (b *FieldsBuilder) IsAllowed(r *http.Request, info *ModelInfo, obj interface{}, field string, perm ...string) bool {
	if !b.DoSkipFieldVerifier(field) {
		v := info.Permissioner().ReqObjectFielder(r, obj, field)
		for _, perm := range perm {
			if !v.Do(perm).Allowed() {
				return false
			}
		}
	}
	return true
}

// SkipsPermVerify is nil-safe: these options are optional at most call sites.
func (o *FieldsSetterOptions) SkipsPermVerify() bool {
	return o != nil && o.SkipPermVerify
}

type FieldsSetterOptions struct {
	SkipPermVerify bool
	// Record is the record the form writes (Unmarshal sets it): a field's write
	// permission is asked on it, as creating when it is not saved yet.
	Record any
}

// formCarriesField reports whether the submitted form carried the given field
// key — as the key itself, or as a structured sub-key (key.sub, key[i]) for
// media boxes, nested structs and slices. An empty key (nothing to look up)
// counts as carried, so behaviour is unchanged for fields without a form key.
// A suffix is another key the field is submitted under: formKey+suffix
// (FieldBuilder.FormKeySuffixes).
func formCarriesField(ctx *web.EventContext, formKey string, suffixes ...string) bool {
	if formKey == "" {
		return true
	}
	for _, suffix := range suffixes {
		if formCarriesField(ctx, formKey+suffix) {
			return true
		}
	}
	dot, brk := formKey+".", formKey+"["
	match := func(vals map[string][]string) bool {
		if _, ok := vals[formKey]; ok {
			return true
		}
		for k := range vals {
			if strings.HasPrefix(k, dot) || strings.HasPrefix(k, brk) {
				return true
			}
		}
		return false
	}
	if mf := ctx.R.MultipartForm; mf != nil {
		if match(mf.Value) {
			return true
		}
		for k := range mf.File {
			if k == formKey || strings.HasPrefix(k, dot) || strings.HasPrefix(k, brk) {
				return true
			}
		}
	}
	if ctx.R.Form != nil && match(ctx.R.Form) {
		return true
	}
	return false
}

func (b *FieldsBuilder) SetObjectFields(opts *FieldsSetterOptions, fromObj interface{}, toObj interface{}, parent *FieldContext, removeDeletedAndSort bool, modifiedIndexes *ModifiedIndexesBuilder, ctx *web.EventContext) (vErr web.ValidationErrors) {
	if err := b.BeforeSetObjectFieldsHandler.Handler(fromObj, toObj, parent); err != nil {
		vErr.FieldError(parent.FormKey, err.Error())
		return
	}

	for _, f := range b.fields {
		if f.disabled {
			continue
		}

		info := parent.ModelInfo
		if !b.mayWrite(opts, info, parent, toObj, f, ctx) {
			continue
		}

		if f.nested != nil {
			switch f.rt.Kind() {
			case reflect.Slice:
				vErr.Merge(b.setWithChildFromObjs(opts, fromObj, parent, f, info, modifiedIndexes, toObj, removeDeletedAndSort, ctx))
				// setWithChildFromObjs only sees the items the form submitted:
				// the deleted ones it did not send (and the new order) still
				// have to be applied to the slice itself.
				b.setToObjNilOrDelete(toObj, parent.ChildFieldFormKey(f.name), f, modifiedIndexes, removeDeletedAndSort)
				continue
			default:
				rt := reflectutils.GetType(toObj, f.name)
				childFromObj := reflectutils.MustGet(fromObj, f.name)
				if childFromObj == nil {
					childFromObj = reflect.New(rt.Elem()).Interface()
				}
				childToObj := reflectutils.MustGet(toObj, f.name)
				if childToObj == nil {
					childToObj = reflect.New(rt.Elem()).Interface()
				}
				if rt.Kind() == reflect.Struct {
					prv := reflect.New(rt)
					prv.Elem().Set(reflect.ValueOf(childToObj))
					childToObj = prv.Interface()
				}
				childInfo := f.nested.Model().Info().ChildOf(info, fromObj)
				pf := f.NewContext(childInfo, ctx, parent, childFromObj)

				vErr.Merge(f.nested.FieldsBuilder().SetObjectFields(opts, childFromObj, childToObj, pf, removeDeletedAndSort, modifiedIndexes, ctx))
				if err := reflectutils.Set(toObj, f.name, childToObj); err != nil {
					panic(err)
				}
				continue
			}
		}

		fctx := f.NewContext(info, ctx, parent, toObj)

		// A field the form did not carry keeps its fetched value: an update is a
		// merge, so an absent field is "unchanged", not "set to empty". Only a
		// field actually submitted (even with an empty value) is written. This
		// makes partial updates safe — omitting a field no longer wipes it.
		if !formCarriesField(ctx, fctx.FormKey, f.formKeySuffixes...) {
			continue
		}

		val, err1 := reflectutils.Get(fromObj, f.name)
		if err1 != nil {
			switch err1.Error() {
			case "no such field",
				"reflect: call of reflect.Value.Interface on zero Value",
				"reflect.Value.Interface: cannot return value obtained from unexported field or method":
				goto set
			default:
			}
		} else {
			fctx.ValueOverride = val
		}

		if err1 = f.ValueFormatters.FormatValue(fctx); err1 != nil {
			vErr.FieldError(f.name, err1.Error())
			continue
		}

		reflectutils.Set(toObj, f.name, fctx.ValueOverride)

	set:
		if f.setterFunc == nil {
			continue
		}

		f.Setup.Setup(fctx)

		err1 = f.setterFunc(toObj, fctx, ctx)
		if fe, ok := err1.(web.FieldErrorsHolder); ok && len(fe.FieldErrors()) > 0 {
			// what is wrong field by field: under each
			for k, msgs := range fe.FieldErrors() {
				for _, m := range msgs {
					vErr.FieldError(k, m)
				}
			}
		} else if err1 != nil {
			vErr.FieldError(fctx.FormKey, err1.Error())
		}
	}

	if vErr.HaveErrors() {
		return
	}

	if err := b.BeforeSetObjectFieldsHandler.Handler(fromObj, toObj, parent); err != nil {
		vErr.FieldError(parent.FormKey, err.Error())
	}
	return
}

func (b *FieldsBuilder) setToObjNilOrDelete(toObj interface{}, formKey string, f *FieldBuilder, modifiedIndexes *ModifiedIndexesBuilder, removeDeletedAndSort bool) {
	if !removeDeletedAndSort {
		if modifiedIndexes.deletedValues != nil && modifiedIndexes.deletedValues[formKey] != nil {
			// deletedValues is a SET of indexes (AppendDeleted stores index → true),
			// so the index is the KEY. Ranging over the value took the bool instead
			// and built "Name[%!s(bool=true)]", which made reflectutils.Set fail and
			// this function panic.
			for idx, deleted := range modifiedIndexes.deletedValues[formKey] {
				if !deleted {
					continue
				}
				sliceFieldName := fmt.Sprintf("%s[%d]", f.name, idx)
				err := reflectutils.Set(toObj, sliceFieldName, nil)
				if err != nil {
					panic(err)
				}
			}
		}
		return
	}

	childToObjs := reflectutils.MustGet(toObj, f.name)
	if childToObjs == nil {
		return
	}

	t := reflectutils.GetType(toObj, f.name)
	newSlice := reflect.MakeSlice(t, 0, 0)
	modifiedIndexes.SortedForEach(childToObjs, formKey, func(obj interface{}, i int) {
		// remove deleted
		if modifiedIndexes.DeletedContains(formKey, i) {
			return
		}
		newSlice = reflect.Append(newSlice, reflect.ValueOf(obj))
	})

	err := reflectutils.Set(toObj, f.name, newSlice.Interface())
	if err != nil {
		panic(err)
	}

}

func (b *FieldsBuilder) setWithChildFromObjs(
	opts *FieldsSetterOptions,
	fromObj interface{},
	parent *FieldContext,
	f *FieldBuilder,
	info *ModelInfo,
	modifiedIndexes *ModifiedIndexesBuilder,
	toObj interface{},
	removeDeletedAndSort bool,
	ctx *web.EventContext,
) (verr web.ValidationErrors) {
	// items belong to the nested model: derive the child ModelInfo (as the nested
	// struct case does) so per-item id/permission lookups key by the ITEM's
	// primary key — otherwise the parent's key is assumed, which panics for
	// composite / non-"ID" primary keys.
	if f.nested != nil {
		info = f.nested.Model().Info().ChildOf(info, fromObj)
	}

	fieldFormKey := parent.ChildFieldFormKey(f.name)
	// an item the form carries no plain field of — only lists of text
	// ("…[0].Resources[0].__value") and the editor's flags — the decoder made
	// none of: one each index the form names
	growFormItems(fromObj, f.name, fieldFormKey, ctx)

	childFromObjs := reflectutils.MustGet(fromObj, f.name)
	if childFromObjs == nil || reflect.TypeOf(childFromObjs).Kind() != reflect.Slice ||
		reflect.ValueOf(childFromObjs).Len() == 0 {
		// the list in the form with no item (present, empty): none kept
		if ListEditorInitialized(ListEditorFormValues(ctx), fieldFormKey) {
			if t := reflectutils.GetType(toObj, f.name); t != nil && t.Kind() == reflect.Slice {
				if err := reflectutils.Set(toObj, f.name, reflect.MakeSlice(t, 0, 0).Interface()); err != nil {
					panic(err)
				}
			}
		}
		return
	}

	// a patch: the items posted, a part of the list
	vals := ListEditorFormValues(ctx)
	if vals.Get(fieldFormKey+"."+ListEditorPatchField) == "1" {
		return b.setPatchChildFromObjs(opts, childFromObjs, toObj, parent, f, info, fieldFormKey, vals, removeDeletedAndSort, modifiedIndexes, ctx)
	}

	// the record's items by their primary key: an item of the form with its
	// key is the record's of that key — not the one at its place —, at the
	// place it came (the form's order); one with none, a new one. Items of a
	// model with no primary key go by their place.
	pks := itemPrimaryKeys(f)
	var byKey map[string]any
	if len(pks) > 0 {
		byKey = map[string]any{}
		if cur := reflectutils.MustGet(toObj, f.name); cur != nil {
			reflectutils.ForEach(cur, func(it interface{}) {
				if k := itemKey(it, pks); k != "" {
					byKey[k] = it
				}
			})
		}
	}

	i := 0

	reflectutils.ForEach(childFromObjs, func(childFromObj interface{}) {
		defer func() { i++ }()
		if childFromObj == nil {
			return
		}

		sliceFieldName := fmt.Sprintf("%s[%d]", f.name, i)

		if byKey != nil {
			var place any
			if k := itemKey(childFromObj, pks); k != "" {
				// of the record: its item (a key of none, by its place — the
				// saver refuses one not of the record)
				if it, ok := byKey[k]; ok {
					place = it
				} else {
					place = reflectutils.MustGet(toObj, sliceFieldName)
				}
			}
			// none: a new one (nil, made below)
			if err := reflectutils.Set(toObj, sliceFieldName, place); err != nil {
				panic(err)
			}
		}

		childToObj := reflectutils.MustGet(toObj, sliceFieldName)
		if childToObj == nil {
			arrayElementType := reflectutils.GetType(toObj, sliceFieldName)

			if arrayElementType.Kind() == reflect.Ptr {
				arrayElementType = arrayElementType.Elem()
			} else {
				panic(fmt.Sprintf("%s (%T) must be a pointer", sliceFieldName, arrayElementType))
			}

			err := reflectutils.Set(toObj, sliceFieldName, reflect.New(arrayElementType).Interface())
			if err != nil {
				panic(err)
			}
			childToObj = reflectutils.MustGet(toObj, sliceFieldName)
		}
		// if is deleted, do nothing, later, it will be set to nil
		if modifiedIndexes.DeletedContains(fieldFormKey, i) {
			err := reflectutils.Set(toObj, sliceFieldName, nil)
			if err != nil {
				panic(err)
			}
			return
		}

		pf := f.NewContextBuilder(info, ctx, parent, fromObj).Index(i).Build()

		// fmt.Printf("childFromObj %#+v\n", childFromObj)
		// fmt.Printf("childToObj %#+v\n", childToObj)
		// fmt.Printf("fieldContext %#+v\n", pf)
		verr2 := f.nested.FieldsBuilder().SetObjectFields(opts, childFromObj, childToObj, pf, removeDeletedAndSort, modifiedIndexes, ctx)
		if verr2.HaveErrors() {
			verr.Merge(verr2)
		}
	})

	// by key, the list is the form's: the record's items it did not carry —
	// beyond its length, each moved to its place or left out — not kept
	if byKey != nil {
		if cur := reflect.ValueOf(reflectutils.MustGet(toObj, f.name)); cur.Kind() == reflect.Slice && cur.Len() > i {
			if err := reflectutils.Set(toObj, f.name, cur.Slice(0, i).Interface()); err != nil {
				panic(err)
			}
		}
	}
	return
}

// setPatchChildFromObjs sets the items of a patch of the list of f
// (ListEditorPatchField): each item of the form with its key over the
// record's of that key, in its place; a new one before the record's
// (ListEditorAtStart) or after them; the record's not posted, as they are.
// The flags of the form (__deleted, __new) are put at the places the items
// end in, where the saver reads them.
func (b *FieldsBuilder) setPatchChildFromObjs(
	opts *FieldsSetterOptions,
	childFromObjs interface{},
	toObj interface{},
	parent *FieldContext,
	f *FieldBuilder,
	info *ModelInfo,
	fieldFormKey string,
	vals url.Values,
	removeDeletedAndSort bool,
	modifiedIndexes *ModifiedIndexesBuilder,
	ctx *web.EventContext,
) (verr web.ValidationErrors) {
	pks := itemPrimaryKeys(f)
	sliceType := reflectutils.GetType(toObj, f.name)
	elemType := sliceType.Elem()
	if elemType.Kind() != reflect.Ptr {
		panic(fmt.Sprintf("%s (%s) must be a slice of pointers", f.name, sliceType))
	}

	// the record's items, and by their key
	var existing []any
	byKey := map[string]int{}
	if cur := reflectutils.MustGet(toObj, f.name); cur != nil {
		reflectutils.ForEach(cur, func(it interface{}) {
			if k := itemKey(it, pks); k != "" {
				byKey[k] = len(existing)
			}
			existing = append(existing, it)
		})
	}

	type placed struct {
		obj  any
		form int    // its index in the form; -1 a record's not posted
		key  string // its primary key (itemKey), once
	}
	var (
		start, end, foreign []placed
		inPlace             = make([]placed, len(existing))
	)
	for i, it := range existing {
		inPlace[i] = placed{obj: it, form: -1, key: itemKey(it, pks)}
	}

	i := 0
	reflectutils.ForEach(childFromObjs, func(childFromObj interface{}) {
		defer func() { i++ }()
		if childFromObj == nil {
			return
		}
		var (
			target any
			at     = -1
		)
		if k := itemKey(childFromObj, pks); k != "" {
			if idx, ok := byKey[k]; ok {
				target, at = existing[idx], idx
			}
		}
		if target == nil {
			target = reflect.New(elemType.Elem()).Interface()
		}
		pf := f.NewContextBuilder(info, ctx, parent, childFromObj).Index(i).Build()
		if verr2 := f.nested.FieldsBuilder().SetObjectFields(opts, childFromObj, target, pf, removeDeletedAndSort, modifiedIndexes, ctx); verr2.HaveErrors() {
			verr.Merge(verr2)
		}
		p := placed{obj: target, form: i, key: itemKey(target, pks)}
		switch {
		case at >= 0:
			inPlace[at] = p
		case vals.Get(fmt.Sprintf("%s[%d].%s", fieldFormKey, i, ListEditorAtField)) == ListEditorAtStart:
			start = append(start, p)
		case vals.Get(fmt.Sprintf("%s[%d].%s", fieldFormKey, i, ListEditorNewField)) != "":
			end = append(end, p)
		default:
			// a key of none of the record's: after them (the saver refuses it)
			foreign = append(foreign, p)
		}
	})

	final := append(append(append(append([]placed{}, start...), inPlace...), end...), foreign...)

	// the moves, in the form's order: an item of the record to the start, the
	// end, or after / before another by its key (ListEditorMaxMoves at most)
	moves := 0
	for form := 0; form < i; form++ {
		ik := fmt.Sprintf("%s[%d]", fieldFormKey, form)
		where := vals.Get(ik + "." + ListEditorMoveField)
		if where == "" {
			continue
		}
		if moves++; moves > ListEditorMaxMoves {
			verr.FieldError(fieldFormKey, fmt.Sprintf("more than %d moves", ListEditorMaxMoves))
			break
		}
		from := -1
		for at, p := range final {
			if p.form == form {
				from = at
			}
		}
		if from < 0 {
			continue
		}
		p := final[from]
		if _, ofRecord := byKey[p.key]; p.key == "" || !ofRecord {
			verr.FieldError(ik, "not an item of the record: not moved")
			continue
		}
		final = append(final[:from], final[from+1:]...)
		var to int
		switch where {
		case ListEditorAtStart:
			to = 0
		case ListEditorAtEnd:
			to = len(final)
		case ListEditorMoveAfter, ListEditorMoveBefore:
			var parts []string
			for _, pk := range pks {
				parts = append(parts, vals.Get(ik+"."+ListEditorMoveRefField+"."+pk))
			}
			ref := strings.Join(parts, "\x00")
			to = slices.IndexFunc(final, func(q placed) bool { return q.key == ref })
			if to < 0 {
				verr.FieldError(ik, "the item to move it by is not in the list")
				final = append(final[:from], append([]placed{p}, final[from:]...)...)
				continue
			}
			if where == ListEditorMoveAfter {
				to++
			}
		default:
			verr.FieldError(ik, "not a move: "+where)
			final = append(final[:from], append([]placed{p}, final[from:]...)...)
			continue
		}
		final = append(final[:to], append([]placed{p}, final[to:]...)...)
	}

	out := reflect.MakeSlice(sliceType, 0, len(final))
	for _, p := range final {
		out = reflect.Append(out, reflect.ValueOf(p.obj))
	}
	if err := reflectutils.Set(toObj, f.name, out.Interface()); err != nil {
		panic(err)
	}

	// the form's keys of each item at its place in the list
	reindexListValues(ctx, fieldFormKey, func(form int) int {
		for at, p := range final {
			if p.form == form {
				return at
			}
		}
		return -1
	})
	return
}

// reindexListValues moves the form's keys of the items of the list
// fieldFormKey (`<key>[i]…`) to the index newIndex gives each (-1: dropped),
// in every map of the form's values of ctx.
func reindexListValues(ctx *web.EventContext, fieldFormKey string, newIndex func(form int) int) {
	prefix := fieldFormKey + "["
	done := map[uintptr]bool{}
	move := func(vals url.Values) {
		// (a map once: the form's maps may be the same)
		if vals == nil || done[reflect.ValueOf(vals).Pointer()] {
			return
		}
		done[reflect.ValueOf(vals).Pointer()] = true
		moved := url.Values{}
		for k, vs := range vals {
			if !strings.HasPrefix(k, prefix) {
				continue
			}
			rest := k[len(prefix):]
			end := strings.IndexByte(rest, ']')
			if end < 0 {
				continue
			}
			form, err := strconv.Atoi(rest[:end])
			if err != nil {
				continue
			}
			delete(vals, k)
			if at := newIndex(form); at >= 0 {
				moved[fmt.Sprintf("%s%d%s", prefix, at, rest[end:])] = vs
			}
		}
		for k, vs := range moved {
			vals[k] = vs
		}
	}
	if mf := ctx.R.MultipartForm; mf != nil {
		move(mf.Value)
	}
	move(ctx.R.Form)
	move(ctx.R.PostForm)
}

// itemPrimaryKeys are the names of the primary key of the items of the list
// of f (none: a model with no primary key, or none known).
func itemPrimaryKeys(f *FieldBuilder) (names []string) {
	if f.nested == nil || f.nested.Model() == nil {
		return
	}
	s := f.nested.Model().Info().Schema()
	if s == nil {
		return
	}
	for _, pk := range s.PrimaryFields() {
		names = append(names, pk.Name())
	}
	return
}

// itemKey is the primary key of the item it (its fields pks) as a text; ""
// when it has none (nil, or every field of it zero).
func itemKey(it any, pks []string) string {
	if it == nil || reflect.ValueOf(it).IsZero() {
		return ""
	}
	var (
		parts []string
		zero  = true
	)
	for _, name := range pks {
		v, err := reflectutils.Get(it, name)
		if err != nil {
			return ""
		}
		if v != nil && !reflect.ValueOf(v).IsZero() {
			zero = false
		}
		parts = append(parts, fmt.Sprint(v))
	}
	if zero {
		return ""
	}
	return strings.Join(parts, "\x00")
}

func (b FieldsBuilder) Clone() *FieldsBuilder {
	b.fields = append([]*FieldBuilder{}, b.fields...)
	return &b
}

func (b *FieldsBuilder) Model(v interface{}) (r *FieldsBuilder) {
	b.model = v
	return b
}

func (b *FieldsBuilder) GetModel() interface{} {
	return b.model
}

func (b *FieldsBuilder) Field(name string) (r *FieldBuilder) {
	r = b.GetField(name)
	if r != nil {
		return
	}

	r = b.appendNewFieldWithName(name)
	return
}

func (b *FieldsBuilder) CloneField(name ...string) (r *FieldsBuilder) {
	for _, name := range name {
		for i, f := range b.fields {
			if f.name == name {
				b.fields[i] = f.Clone()
			}
		}
	}
	return b
}

func (b *FieldsBuilder) FieldLabelsFromContextFunc(f FieldLabelsFunc) (r *FieldsBuilder) {
	b.fieldLabelsFromContextFunc = f
	return b
}

func (b *FieldsBuilder) WrapFieldLabelsFromContextFunc(f func(old FieldLabelsFunc) FieldLabelsFunc) (r *FieldsBuilder) {
	if b.fieldLabelsFromContextFunc != nil {
		b.fieldLabelsFromContextFunc = f(b.fieldLabelsFromContextFunc)
	} else {
		b.fieldLabelsFromContextFunc = f(func(b *FieldsBuilder, ctx web.ContextValuer) map[string]string {
			return nil
		})
	}
	return b
}

func (b *FieldsBuilder) GetFieldLabelsFromContext(ctx web.ContextValuer) (labels map[string]string) {
	if labels = GetFieldLabels(ctx, b); labels == nil {
		if b.fieldLabelsFromContextFunc != nil {
			labels = b.fieldLabelsFromContextFunc(b, ctx)
		}
		WithFieldLabels(ctx, b, labels)
	}
	return
}

func (b *FieldsBuilder) GetFieldOrDefault(name string) (r *FieldBuilder) {
	if r = b.GetField(name); r == nil {
		r = b.NewFieldWithName(name)
	}
	return
}

func (b *FieldsBuilder) GetField(name string) (r *FieldBuilder) {
	for _, f := range b.fields {
		if f.name == name {
			return f
		}
	}
	return
}

func (b *FieldsBuilder) HasField(name string) bool {
	for _, f := range b.fields {
		if f.name == name {
			return true
		}
	}
	return false
}

func (b *FieldsBuilder) Prepend(names ...any) (r *FieldsBuilder) {
	return b.Only(append(names, b.Layout...)...)
}

func (b *FieldsBuilder) Append(names ...any) (r *FieldsBuilder) {
	return b.Only(append(b.Layout, names...)...)
}

func (b *FieldsBuilder) Only(vs ...interface{}) (r *FieldsBuilder) {
	if len(vs) == 0 {
		return b
	}

	r = b.Clone()

	r.Layout = vs
	var (
		newFields []*FieldBuilder
		exists    = make(map[string]any)
	)
	for _, fn := range r.Layout.Names() {
		if _, ok := exists[fn]; !ok {
			exists[fn] = nil
			field := b.GetField(fn)
			if field == nil {
				// a name with no field behind it is a VIRTUAL field: a section, or
				// the page builder's preview card. Dropping it silently lost the
				// component someone mounts on it later, and with it the position
				// the layout gave it.
				field = r.NewFieldWithName(fn)
			}
			if field != nil {
				newFields = append(newFields, field)
			}
		}
	}

	// A hidden field is rendered outside the layout (see ToComponent), so
	// dropping its builder here does not keep it hidden — it makes it VISIBLE:
	// the render looks the name up again, finds nothing, and builds a default
	// field for it, which is an ordinary input. Carry those builders over.
	for _, name := range r.hiddenFields {
		if _, ok := exists[name]; ok {
			continue
		}
		if field := b.GetField(name); field != nil {
			exists[name] = nil
			newFields = append(newFields, field)
		}
	}

	r.fields = newFields
	return
}

func (b *FieldsBuilder) appendNewFieldWithName(name string) (r *FieldBuilder) {
	r = b.NewFieldWithName(name)
	if r != nil {
		b.fields = append(b.fields, r)
	}
	return
}

func (b *FieldsBuilder) NewFieldWithName(name string) (r *FieldBuilder) {
	r = &FieldBuilder{
		mode: ALL,
	}

	r.name = name

	if b.model == nil {
		panic("model must be provided")
	}

	fType := reflectutils.GetType(b.model, name)

	// A field of the model still needs the defaults registered for its type —
	// that is how l10n's Locale gets its chips column, for one. Without them it
	// has no component at all and renders nothing.
	//
	// A VIRTUAL field (no such field on the model) gets none: whatever mounts it
	// — a section, the page builder's preview card — provides the component, and
	// those check whether one is already set before installing theirs.
	if fType == nil {
		r.rt = reflect.TypeOf("")
		return
	}

	r.rt = fType

	if b.defaults != nil {
		ft := b.defaults.fieldTypeByTypeOrCreate(fType)
		if ft.compFunc != nil {
			r.ComponentFunc(ft.compFunc)
		}
		if ft.setterFunc != nil {
			r.SetterFunc(ft.setterFunc)
		}
	}
	return
}

func (b *FieldsBuilder) appendFieldAfterClone(ob *FieldsBuilder, name string) {
	f := ob.GetField(name)
	if f == nil {
		b.appendNewFieldWithName(name)
	} else {
		b.fields = append(b.fields, f.Clone())
	}
}

func (b *FieldsBuilder) Except(patterns ...string) (r *FieldsBuilder) {
	if len(patterns) == 0 {
		return b
	}

	r = b.Clone()
	r.fields = nil

	for _, f := range b.fields {
		if hasMatched(patterns, f.name) {
			continue
		}
		r.appendFieldAfterClone(b, f.name)
	}

	// A hidden field is rendered outside the layout, from this list, so an
	// excluded name has to leave it too — otherwise the same lookup rebuilds it
	// from the defaults and the field turns up visible instead of gone.
	if len(r.hiddenFields) > 0 {
		var kept []string
		for _, name := range r.hiddenFields {
			if !hasMatched(patterns, name) {
				kept = append(kept, name)
			}
		}
		r.hiddenFields = kept
	}

	// the layout decides what is rendered, so an excluded name has to leave it
	// too — otherwise the field is looked up again at render time (and created
	// from the defaults if it is gone), and the exclusion has no effect.
	if len(r.Layout) > 0 {
		if l, err := r.Layout.Filter(func(_ FieldLayoutEntryType, name string) bool {
			return !hasMatched(patterns, name)
		}); err == nil {
			r.Layout = l
		}
	}
	return
}

func (b *FieldsBuilder) String() (r string) {
	var names []string
	for _, f := range b.fields {
		names = append(names, f.name)
	}
	return fmt.Sprint(names)
}

func (b *FieldsBuilder) CurrentLayout() (layout FieldsLayout) {
	if b.Layout == nil {
		layout = make(FieldsLayout, 0, len(b.fields))
		for _, f := range b.fields {
			layout = append(layout, f.name)
		}
	} else {
		layout = b.Layout[:]
		layoutFM := make(map[string]struct{})
		for _, fn := range b.Layout.Names() {
			layoutFM[fn] = struct{}{}
		}
		for _, f := range b.fields {
			if _, ok := layoutFM[f.name]; ok {
				continue
			}
			layout = append(layout, f.name)
		}
	}
	return
}

// SkipsPermVerify is nil-safe: these options are optional at most call sites.
func (o *ToComponentOptions) SkipsPermVerify() bool {
	return o != nil && o.SkipPermVerify
}

type ToComponentOptions struct {
	FieldVerifier  *perm.Verifier
	SkipPermVerify bool
	// ItemFormKeyIndex, when set, maps a slice position to the bracket index used
	// in the item's form key (e.g. the list editor's stable __index), decoupling
	// the persisted form key from the volatile slice position. It applies to the
	// immediate ToComponentForEach level only (not propagated to nested lists).
	// Defaults to identity when nil.
	ItemFormKeyIndex func(slicePos int) int
	// probing: the components are made only to know which there are
	// (ShownFields) — one that fails is not logged
	probing bool
	// OmitErrors: a field that fails to be drawn is left out, its error in
	// the log only — where the field is not the subject (a comparison)
	OmitErrors bool
}

func (b *FieldsBuilder) ToComponent(opts *ToComponentOptions, info *ModelInfo, obj interface{}, mode FieldModeStack, ctx *web.EventContext) h.HTMLComponent {
	return b.toComponentWithModifiedIndexes(opts, info, obj, mode, nil, ctx)
}

func (b *FieldsBuilder) ToComponentFull(pre, post []ModeObjectComponentFunc, opts *ToComponentOptions, info *ModelInfo, obj interface{}, mode FieldModeStack, ctx *web.EventContext) h.HTMLComponent {
	var (
		comp h.HTMLComponents
		add  = func(c h.HTMLComponent) {
			if comps, ok := c.(h.HTMLComponents); ok {
				comp = append(comp, comps...)
			} else {
				comp = append(comp, c)
			}
		}
	)

	for _, f := range pre {
		add(f(mode, obj, ctx))
	}

	add(b.toComponentWithModifiedIndexes(opts, info, obj, mode, nil, ctx))

	for _, f := range post {
		add(f(mode, obj, ctx))
	}

	return comp
}

func (b *FieldsBuilder) toComponentWithModifiedIndexes(opts *ToComponentOptions, info *ModelInfo, obj interface{}, mode FieldModeStack, parent *FieldContext, ctx *web.EventContext) h.HTMLComponent {
	modifiedIndexes := ContextModifiedIndexesBuilder(ctx)
	return b.toComponentWithFormValueKey(opts, info, obj, mode, parent, modifiedIndexes, ctx)
}

func (b *FieldsBuilder) toComponentWithFormValueKey(opts *ToComponentOptions, info *ModelInfo, obj interface{}, mode FieldModeStack, parent *FieldContext, modifiedIndexes *ModifiedIndexesBuilder, ctx *web.EventContext) h.HTMLComponent {
	var (
		comps     []h.HTMLComponent
		okNames   = make(map[string]any)
		parentKey string
	)

	if parent == nil {
		comps = append(comps, modifiedIndexes.ToFormHidden())
	} else {
		parentKey = parent.FormKey
	}

	vErr, _ := ctx.Flash.(*web.ValidationErrors)
	if vErr == nil {
		vErr = &web.ValidationErrors{}
	}

	// a form (new, edit) has the form of the JavaScript of the conditions
	// (VIf, VShow, FieldsSwitch.Expr); the detail and the listing, only the
	// server's (Condition, FieldsSwitch.Value) — by the mode asked, before
	// the one of an embedded record is pushed below
	inForm := len(mode) == 0 || !mode.Dot().HasAny(LIST, DETAIL)

	// changes mode if not is embedded
	if s := info.Schema(); s != nil && model.HasPrimaryFields(s) {
		if !mode.Dot().HasAny(LIST, DETAIL) {
			if id, _, _ := info.LookupID(obj); id.IsZero() {
				mode = append(mode, NEW)
			}
		}
	} else {
		mode = append(mode, EDIT)
	}

	for _, f := range b.beginComponentFuncs {
		comps = append(comps, f(info, obj, mode, parentKey, ctx))
	}

	for _, name := range b.hiddenFields {
		fComp := b.fieldToComponentWithFormValueKey(opts, info, obj, mode, parent, ctx, name, vErr)
		if fComp != nil {
			comps = append(comps, fComp)
		}
	}

	onCondition := func(comp h.HTMLComponent, vIf, vShow string) h.HTMLComponent {
		if comp == nil || !inForm {
			return comp
		}
		if vShow != "" {
			comp = h.Div(comp).Attr("v-show", vShow)
		}
		if vIf != "" {
			comp = h.Template(comp).Attr("v-if", vIf)
		}
		return comp
	}

	// hs are the FieldContextFunc of the groups being drawn (in a group,
	// its own over the ones around it): set as a group is entered, put back
	// as it is left — the drawing is one, recursive
	var hs *fieldContextFuncs
	var doLayout func(layout FieldsLayout) (comps []h.HTMLComponent)
	// inGroups draws layout in the groups gs (each in the one before)
	inGroups := func(layout FieldsLayout, gs ...*FieldsGroup) []h.HTMLComponent {
		prev := hs
		for _, g := range gs {
			hs = hs.with(g)
		}
		defer func() { hs = prev }()
		return doLayout(layout)
	}
	doLayout = func(layout FieldsLayout) (comps []h.HTMLComponent) {
		for _, iv := range layout {
			var comp h.HTMLComponent
			switch t := iv.(type) {
			case string:
				if _, ok := okNames[t]; ok {
					continue
				}
				okNames[t] = nil

				comp = b.fieldComponent(opts, info, obj, mode, parent, ctx, t, vErr, hs)
			case []string:
				colsComp := make([]h.HTMLComponent, 0, len(t))
				for _, n := range t {
					if _, ok := okNames[n]; ok {
						continue
					}
					okNames[n] = nil
					fComp := b.fieldComponent(opts, info, obj, mode, parent, ctx, n, vErr, hs)
					if fComp == nil {
						continue
					}
					colsComp = append(colsComp, v.VCol(fComp).Class("pr-4"))
				}
				if len(colsComp) > 0 {
					comp = v.VRow(colsComp...).NoGutters(true)
				}
			case *FieldsSection:
				if !t.Condition.accepts(obj, ctx) {
					continue
				}
				rowsComp := make([]h.HTMLComponent, 0, len(t.Rows))
				for _, row := range t.Rows {
					colsComp := make([]h.HTMLComponent, 0, len(row))
					for _, n := range row {
						if _, ok := okNames[n]; ok {
							continue
						}
						okNames[n] = nil

						fComp := b.fieldComponent(opts, info, obj, mode, parent, ctx, n, vErr, hs)
						if fComp == nil {
							continue
						}
						colsComp = append(colsComp, v.VCol(fComp).Class("pr-4"))
					}
					if len(colsComp) > 0 {
						rowsComp = append(rowsComp, v.VRow(colsComp...).NoGutters(true))
					}
				}
				if len(rowsComp) > 0 {
					var titleComp h.HTMLComponent
					if t.Title != "" {
						titleComp = h.Label(t.Title).Class("v-label theme--light text-caption")
					}
					comp = onCondition(h.Div(
						titleComp,
						v.VCard(rowsComp...).Variant(v.VariantOutlined).Class("mx-0 mt-1 mb-4 px-4 pb-0 pt-4"),
					), t.VIf, t.VShow)
				}
			case *FieldsGroup:
				if !t.Condition.accepts(obj, ctx) {
					continue
				}
				if t.Tabs {
					tabs := t
					comp = onCondition(b.tabsComponent(t, info, obj, parentKey, vErr, inForm, ctx,
						func(tab *FieldsGroup, layout FieldsLayout) []h.HTMLComponent {
							return inGroups(layout, tabs, tab)
						}), t.VIf, t.VShow)
					break
				}
				if g := inGroups(t.Items, t); len(g) > 0 {
					var (
						titleComp,
						hintComp h.HTMLComponent
						title, hint string
					)

					if t.AutoTitle {
						title = b.GroupTitle(info, ctx.Context(), t.Name)
					} else if t.Title != nil {
						title = t.Title(ctx.Context())
					}

					if len(title) > 0 {
						titleComp = h.Label(title).Class("v-label input-fields-group_title text-caption")
					}

					if t.AutoHint {
						hint = b.GroupHint(info, ctx.Context(), t.Name)
					} else if t.Hint != nil {
						hint = t.Hint(ctx.Context())
					}

					if len(hint) > 0 {
						hintComp = h.Div(h.RawHTML(hint)).Class("input-fields-group_hint text-caption mb-3 opacity-60")
					}

					if hintComp != nil {
						g = append(h.HTMLComponents{hintComp}, g...)
					}

					comp = onCondition(h.Div(
						titleComp,
						v.VCard(g...).Variant(v.VariantOutlined).Class("mx-0 mt-1 mb-4 px-4 pb-0 pt-4"),
					), t.VIf, t.VShow)
				}
			case *FieldsSwitch:
				comp = b.switchComponent(t, inForm, obj, ctx, okNames, doLayout)
			default:
				panic(layoutTypesError)
			}
			if comp == nil {
				continue
			}
			comps = append(comps, comp)
		}

		return
	}

	return h.Components(append(comps, doLayout(b.CurrentLayout())...)...)
}

// tabsComponent draws the group g as tabs (FieldsGroup.Tabs): a tab of each
// of its groups, its fields drawn by doLayout — all of them, eager: a field
// of a tab not shown is still in the form —; a tab with a field in error
// (vErr) is marked, and the first of them is the one open.
func (b *FieldsBuilder) tabsComponent(g *FieldsGroup, info *ModelInfo, obj any, parentKey string, vErr *web.ValidationErrors, inForm bool,
	ctx *web.EventContext, doLayout func(tab *FieldsGroup, layout FieldsLayout) []h.HTMLComponent) h.HTMLComponent {
	type tab struct {
		name, title, icon string
		group             *FieldsGroup
		layout            FieldsLayout
		vIf, vShow        string
		// section is the title before it (TabsSection); its title
		section, sectionTitle string
	}
	var tabs []tab
	var loose FieldsLayout
	titleOf := func(sub *FieldsGroup) string {
		switch {
		case sub.fieldTab != "":
			// the field as the tab (FieldTab): its label, as the field
			// translates it
			return b.GetFieldOrDefault(sub.fieldTab).ContextLabel(info, ctx.Context())
		case sub.AutoTitle:
			return b.GroupTitle(info, ctx.Context(), sub.Name)
		case sub.Title != nil:
			return sub.Title(ctx.Context())
		}
		return ""
	}
	// the section the next tab is under
	var section *FieldsGroup
	for _, it := range g.Items {
		sub, ok := it.(*FieldsGroup)
		if !ok {
			loose = append(loose, it)
			continue
		}
		if !sub.Condition.accepts(obj, ctx) {
			continue
		}
		if sub.section {
			section = sub
			continue
		}
		title := titleOf(sub)
		layout := sub.Items
		if sub.Tabs {
			layout = FieldsLayout{sub}
		}
		tab := tab{name: sub.Name, title: title, icon: sub.icon, group: sub, layout: layout}
		if section != nil {
			tab.section, tab.sectionTitle = section.Name, titleOf(section)
			section = nil
		}
		if inForm {
			tab.vIf, tab.vShow = sub.VIf, sub.VShow
		}
		tabs = append(tabs, tab)
	}
	if len(loose) > 0 {
		tabs = append([]tab{{layout: loose}}, tabs...)
	}

	key := func(name string) string {
		if parentKey == "" {
			return name
		}
		return parentKey + "." + name
	}
	// vertical: the tabs at the side (TabsVertical, or as switched), from
	// the md breakpoint up — JavaScript of the scope
	capable := g.tabsLayout == TabsVertical || g.tabsSwitchable
	vertical := "(locals.vertical && $vuetify.display.mdAndUp)"
	var (
		heads []h.HTMLComponent
		// clicks: the tabs of a click of their own (OnClick)
		clicks  []int
		windows []h.HTMLComponent
		drawn   []int
		open    = -1
		// the section of a tab not drawn: before the next drawn
		carry, carryTitle string
	)
	for i, t := range tabs {
		// before drawing: a field drawn takes its errors (GetRemoveFieldErrors)
		inError := false
		_ = t.layout.WalkNames(func(name string) error {
			if len(vErr.GetFieldErrors(key(name))) > 0 || len(vErr.GetFieldErrorsUnder(key(name))) > 0 {
				inError = true
			}
			return nil
		})
		if t.section != "" {
			carry, carryTitle = t.section, t.sectionTitle
		}
		// a tab of a click of its own (OnClick): its head alone
		var click string
		if t.group != nil && t.group.onClick != nil {
			click = t.group.onClick(obj, ctx)
		}
		content := doLayout(t.group, t.layout)
		if len(content) == 0 && click == "" {
			continue
		}
		if carry != "" {
			heads = append(heads, tabsSectionHead(carry, carryTitle, capable, vertical))
			carry = ""
		}
		var badge h.HTMLComponent
		if t.group != nil && t.group.badge != nil {
			if n, color := t.group.badge(obj, ctx); n > 0 {
				chip := v.VChip(h.Text(fmt.Sprint(n))).Size(v.SizeXSmall).Variant(v.VariantTonal).Class("ms-2").
					Attr("data-fields-tab-badge", n)
				if color != "" {
					chip.Color(color)
				}
				badge = chip
			}
		}
		head := v.VTab(h.Text(t.title), badge).Value(i).Attr("data-fields-tab", i)
		if t.icon != "" {
			head.PrependIcon(t.icon)
		}
		if inError {
			head.PrependIcon("mdi-alert-circle").Color("error")
			if open < 0 {
				open = i
			}
		}
		if click != "" {
			head.Attr("@click", click).Attr("data-fields-tab-click", true)
			clicks = append(clicks, i)
			heads = append(heads, head)
			continue
		}
		window := v.VWindowItem(content...).Value(i).Eager(true).Class("pt-4")
		// a tab on a condition: its head and its window
		for _, c := range []struct{ attr, expr string }{{"v-if", t.vIf}, {"v-show", t.vShow}} {
			if c.expr != "" {
				head.Attr(c.attr, c.expr)
				window.Attr(c.attr, c.expr)
			}
		}
		drawn = append(drawn, i)
		heads = append(heads, head)
		windows = append(windows, window)
	}
	if len(heads) == 0 {
		return nil
	}
	if open < 0 {
		// the tab the form was on (FieldsTabFormKey: the form drawn again —
		// a row added —), else the one the address asks for
		// (FieldsTabParam), else the first
		want := ctx.R.FormValue(FieldsTabFormKey(g.Name))
		if want == "" {
			want = ctx.R.URL.Query().Get(FieldsTabParam(g.Name))
		}
		if want != "" {
			for _, i := range drawn {
				if tabs[i].name == want {
					open = i
					break
				}
			}
		}
	}
	if open < 0 {
		open = drawn[0]
	}
	tabsHead := v.VTabs(heads...).Attr("v-model", "locals.tab").Color(v.ColorPrimary).Density(v.DensityCompact)
	if !capable {
		tabsHead.Class("border-b")
	}
	if g.tabsLayout == TabsWrap {
		// broken into lines (tabsWrapStyle): no arrows
		tabsHead.Attr("data-fields-tabs-wrap", true).Attr(":show-arrows", "false")
	}
	// the tab chosen: kept (locals.last); one of a click of its own
	// (OnClick) runs it, the tab before it chosen again
	chosen := "locals.last = $event"
	if inForm {
		// the tab chosen goes with the form: drawn again by the server, it
		// stays the open one
		names := make([]string, len(tabs))
		for i, t := range tabs {
			names[i] = t.name
		}
		chosen += fmt.Sprintf(`, (typeof form !== "undefined") && (form[%q] = %s[$event])`,
			FieldsTabFormKey(g.Name), h.JSONString(names))
	}
	if len(clicks) > 0 {
		tabsHead.Attr("@update:model-value", fmt.Sprintf(`%s.includes($event) ? $nextTick(() => { locals.tab = locals.last }) : (%s)`,
			h.JSONString(clicks), chosen))
	} else if inForm {
		tabsHead.Attr("@update:model-value", chosen)
	}
	window := v.VWindow(windows...).Attr("v-model", "locals.tab")
	if !capable {
		body := h.Div(tabsHead, window).Class("mb-4").Attr("data-fields-tabs", g.Name)
		if g.tabsLayout == TabsWrap {
			body.AppendChildren(h.RawHTML(tabsWrapStyle))
		}
		return web.Scope(body).LocalsInit(fmt.Sprintf(`{tab: %d, last: %d}`, open, open)).Slot("{ locals }")
	}
	// the tabs at the side, or on top: a column (sticky) and the content
	// beside it, or a row above it; the button that switches them
	tabsHead.Attr(":direction", vertical+" ? 'vertical' : 'horizontal'")
	headBox := h.Div(tabsHead).Attr(":class", vertical+" ? 'd-flex flex-column border-e me-4 flex-shrink-0' : 'd-flex align-center border-b'").
		Attr(":style", vertical+" ? {position: 'sticky', top: '72px', alignSelf: 'flex-start', width: '230px'} : {}").
		Attr("data-fields-tabs-head", true)
	if g.tabsSwitchable {
		msgr := MustGetMessages(ctx.Context())
		key := h.JSONString(TabsStorageKey(g.Name))
		headBox.AppendChildren(v.VBtn("").Variant(v.VariantText).Size(v.SizeSmall).
			Attr(":icon", "locals.vertical ? 'mdi-tab' : 'mdi-page-layout-sidebar-left'").
			Attr(":title", fmt.Sprintf("locals.vertical ? %s : %s", h.JSONString(msgr.TabsHorizontal), h.JSONString(msgr.TabsVertical))).
			Attr(":class", vertical+" ? 'align-self-end order-first' : 'ms-1'").
			Attr("v-if", "$vuetify.display.mdAndUp").
			Attr("@click", "locals.vertical = !locals.vertical; $storage.set("+key+", locals.vertical ? 'v' : 'h')").
			Attr("data-fields-tabs-switch", true))
	}
	start := h.JSONString(g.tabsLayout == TabsVertical)
	init := fmt.Sprintf(`{tab: %d, last: %d, vertical: %s}`, open, open, start)
	if g.tabsSwitchable {
		// the choice kept ($storage: corejs's, the browser's localStorage)
		init = fmt.Sprintf(`{tab: %d, last: %d, vertical: ((v) => v ? v === "v" : %s)($storage.get(%s))}`,
			open, open, start, h.JSONString(TabsStorageKey(g.Name)))
	}
	return web.Scope(h.Div(
		headBox,
		window.Attr(":class", vertical+" ? 'flex-grow-1' : ''").Style("min-width: 0"),
	).Class("mb-4").Attr(":class", "{'d-flex': "+vertical+"}").Attr("data-fields-tabs", g.Name)).
		LocalsInit(init).Slot("{ locals }")
}

// tabsWrapStyle breaks the tabs of TabsWrap into lines.
const tabsWrapStyle = `<style>[data-fields-tabs-wrap] .v-slide-group__content { flex-wrap: wrap; }` +
	`[data-fields-tabs-wrap] .v-slide-group__prev, [data-fields-tabs-wrap] .v-slide-group__next { display: none; }</style>`

// tabsSectionHead is the title of a section between tabs (TabsSection): at
// the side, a small title over the tabs under it; on top, a divider between
// them, the title its hint. capable: the tabs may be at the side
// (vertical, JavaScript of the scope).
func tabsSectionHead(name, title string, capable bool, vertical string) h.HTMLComponent {
	divider := v.VDivider().Vertical(true).Class("mx-1 my-2").Attr("title", title)
	if !capable {
		return h.Div(divider).Class("d-flex").Attr("data-fields-tabs-section", name)
	}
	return h.Div(
		h.Div(h.Text(title)).Class("text-overline text-medium-emphasis px-4 pt-2").Attr("v-if", vertical),
		h.Div(divider).Class("d-flex").Attr("v-else", true),
	).Attr("data-fields-tabs-section", name)
}

// switchComponent draws the switch s: in a form, every case under its
// condition — a v-if / v-else-if / v-else chain, or v-show (s.Show) —; else
// the case of the record. A case (or the default) with nothing to draw is not
// drawn — its value still its, never the default's —; nothing drawn, nil. A
// field may be in several cases: each case is drawn from the fields drawn
// before the switch (okNames).
func (b *FieldsBuilder) switchComponent(s *FieldsSwitch, inForm bool, obj any, ctx *web.EventContext, okNames map[string]any,
	doLayout func(FieldsLayout) []h.HTMLComponent) h.HTMLComponent {
	if !inForm || s.Expr == "" {
		if comps := doLayout(s.chosen(obj, ctx)); len(comps) > 0 {
			return h.Div(comps...).Attr("data-fields-switch", s.Name)
		}
		return nil
	}
	before := maps.Clone(okNames)
	drawn := maps.Clone(okNames)
	draw := func(items FieldsLayout) []h.HTMLComponent {
		clear(okNames)
		maps.Copy(okNames, before)
		comps := doLayout(items)
		maps.Copy(drawn, okNames)
		return comps
	}
	var (
		parts   []h.HTMLComponent
		values  []string
		skipped bool
	)
	for _, c := range s.Cases {
		value := string(h.JSONString(c.Value))
		// its value is the case's even when nothing of it is drawn: the
		// default is not shown for it
		values = append(values, value)
		expr := fmt.Sprintf("(%s) === %s", s.Expr, value)
		comps := draw(c.Items)
		switch {
		case len(comps) == 0:
			skipped = true
		case s.Show:
			parts = append(parts, h.Div(comps...).Attr("v-show", expr))
		case len(parts) == 0:
			parts = append(parts, h.Template(comps...).Attr("v-if", expr))
		default:
			parts = append(parts, h.Template(comps...).Attr("v-else-if", expr))
		}
	}
	if comps := draw(s.Default); len(comps) > 0 {
		not := fmt.Sprintf("![%s].includes(%s)", strings.Join(values, ", "), s.Expr)
		switch {
		case s.Show:
			parts = append(parts, h.Div(comps...).Attr("v-show", not))
		case len(s.Cases) == 0:
			parts = append(parts, h.Components(comps...))
		case skipped:
			// a case not drawn: the chain does not tell its value apart
			parts = append(parts, h.Template(comps...).Attr("v-if", not))
		default:
			parts = append(parts, h.Template(comps...).Attr("v-else", true))
		}
	}
	if len(parts) == 0 {
		clear(okNames)
		maps.Copy(okNames, drawn)
		return nil
	}
	clear(okNames)
	maps.Copy(okNames, drawn)
	return h.Div(parts...).Attr("data-fields-switch", s.Name)
}

func (b *FieldsBuilder) GroupTitle(info *ModelInfo, ctx context.Context, name string) (r string) {
	if info != nil {
		r = i18n.Translate(info.mb.FieldTranslator(), ctx, name)
	} else {
		msgr := MustGetMessages(ctx)
		r = msgr.Common.Get(name)
	}

	if r == "" {
		r = HumanizeString(name)
	}
	return
}

func (b *FieldsBuilder) GroupHint(info *ModelInfo, ctx context.Context, name string) (r string) {
	if info != nil {
		r = i18n.TranslateD(info.mb.HintTranslator(), nil, ctx, name+"_Hint")
	} else {
		msgr := MustGetMessages(ctx)
		r = msgr.Common.Get(name + "_Hint")
	}
	return
}

func (b *FieldsBuilder) fieldToComponentWithFormValueKey(opts *ToComponentOptions, info *ModelInfo, obj interface{}, mode FieldModeStack, parent *FieldContext, ctx *web.EventContext, name string, vErr *web.ValidationErrors) h.HTMLComponent {
	return b.fieldComponent(opts, info, obj, mode, parent, ctx, name, vErr, nil)
}

// fieldComponent is fieldToComponentWithFormValueKey, the FieldContextFunc
// of hs (the groups the field is in) applied to its context.
func (b *FieldsBuilder) fieldComponent(opts *ToComponentOptions, info *ModelInfo, obj interface{}, mode FieldModeStack, parent *FieldContext, ctx *web.EventContext, name string, vErr *web.ValidationErrors, hs *fieldContextFuncs) h.HTMLComponent {
	f := b.GetFieldOrDefault(name)

	if f.disabled || (f.compFunc == nil && f.nested == nil) {
		return nil
	}

	fctx := f.NewContext(info, ctx, parent, obj)
	fctx.Mode = mode
	fctx.probing = opts != nil && opts.probing
	fctx.omitErrors = opts != nil && opts.OmitErrors
	fctx.Errors = vErr.GetRemoveFieldErrors(fctx.FormKey)
	fctx.SubErrors = vErr.GetFieldErrorsUnder(fctx.FormKey)

	if !opts.SkipsPermVerify() && info != nil {
		var (
			root, record = info.Root(), fctx.Root().Obj
			fqn          = fctx.Path.NoIndex().Fqn()
			mode         = mode.Dot()
			allowed      bool
		)
		switch mode {
		case EDIT, NEW:
			allowed = b.CanWriteField(ctx.R, root, record, fqn)
		default:
			allowed = b.CanReadField(ctx.R, root, record, fqn)
		}

		if !allowed {
			// a field that may be read but not written is shown, read only
			if mode == EDIT && b.CanReadField(ctx.R, root, record, fqn) {
				fctx.ReadOnly = true
			} else {
				return nil
			}
		}
	}

	b.FieldToComponentSetup.Setup(fctx)
	f.ConfigureContext(fctx)
	// the groups' handler of it (FieldsGroup.FieldContextFunc)
	if fn := hs.of(name); fn != nil {
		fn(fctx)
	}
	if fctx.HiddenLabel {
		fctx.Label = ""
	}
	if fctx.HiddenHint {
		fctx.Hint = ""
	}

	if fctx.Disabled || !f.IsEnabled(fctx) {
		return nil
	}

	return f.ToComponent(fctx)
}

// RowFunc receives the item body as a lazy builder (content) instead of an
// already-rendered component: some callers (e.g. the list editor table
// renderer) re-render each field into their own cells and never use the body,
// and building it eagerly would consume the item's field validation errors
// (GetRemoveFieldErrors) before those callers can read them.
// RowFunc receives, besides the item body (see below), the item's slice
// position (slicePos) and its form key. When ItemFormKeyIndex remaps the form
// key, slicePos still refers to the real decoded-slice index — read this item's
// submitted per-item flags at slicePos (they are aligned with the decoded slice,
// e.g. after ReorderSlicesByPos), while formKey carries the (possibly stable)
// bracket index used for output.
type RowFunc func(obj interface{}, path FieldPath, formKey string, slicePos int, content func() h.HTMLComponent, ctx *web.EventContext) h.HTMLComponent

func defaultRowFunc(obj interface{}, path FieldPath, formKey string, slicePos int, content func() h.HTMLComponent, ctx *web.EventContext) h.HTMLComponent {
	return content()
}

func (b *FieldsBuilder) ToComponentForEach(opts *ToComponentOptions, field *FieldContext, slice interface{}, mode FieldModeStack, ctx *web.EventContext, rowFunc RowFunc) h.HTMLComponents {
	var (
		info            *ModelInfo
		r               []h.HTMLComponent
		modifiedIndexes = ContextModifiedIndexesBuilder(ctx)
	)

	if field != nil {
		info = field.ModelInfo
		// The items belong to the nested model, not the parent: use the nested
		// model's ModelInfo so per-item id/schema lookups (LookupID, HasPrimaryFields)
		// key by the ITEM's primary key. Otherwise the parent's key is assumed —
		// which only works by accident when the item also has an "ID" field, and
		// panics for composite / non-"ID" primary keys.
		if field.Nested != nil {
			info = field.Nested.Model().Info().ChildOf(field.ModelInfo, field.Obj)
		}
	} else {
		field = &FieldContext{
			ToComponentOptions: opts,
			FormKey:            "",
		}
	}

	if rowFunc == nil {
		rowFunc = defaultRowFunc
	}

	// the form-key indexer (if any) applies to this level only; build a child
	// opts with it cleared so nested lists key by their own slice position.
	itemOpts := opts
	if opts != nil && opts.ItemFormKeyIndex != nil {
		o := *opts
		o.ItemFormKeyIndex = nil
		itemOpts = &o
	}

	modifiedIndexes.SortedForEach(slice, field.FormKey, func(obj interface{}, i int) {
		if modifiedIndexes.DeletedContains(field.FormKey, i) {
			return
		}

		// keyIdx is the bracket index used in the emitted form key. It defaults to
		// the slice position i, but ItemFormKeyIndex may map it to a stable id (the
		// list editor's __index) so the form key survives reordering.
		keyIdx := i
		if opts != nil && opts.ItemFormKeyIndex != nil {
			keyIdx = opts.ItemFormKeyIndex(i)
		}

		parent := *field
		parent.FormKey = fmt.Sprintf("%s[%d]", parent.FormKey, keyIdx)
		parent.Path.AppendIndex(i)
		// build the item body lazily so builders that never render it don't
		// consume this item's field validation errors (see RowFunc doc).
		body := func() h.HTMLComponent {
			return b.toComponentWithFormValueKey(itemOpts, info.ItemOf(slice, i), obj, mode, &parent, modifiedIndexes, ctx)
		}
		r = append(r, rowFunc(obj, parent.Path, parent.FormKey, i, body, ctx))
	})

	return h.Components(r...)
}

type ModifiedIndexesBuilder struct {
	deletedValues map[string]map[int]bool
	sortedValues  map[string][]string
}

type deletedIndexBuilderKeyType int

const theDeleteIndexBuilderKey deletedIndexBuilderKeyType = iota

const (
	deletedHiddenNamePrefix = "__Deleted"
	sortedHiddenNamePrefix  = "__Sorted"
)

func ContextModifiedIndexesBuilder(ctx *web.EventContext) (r *ModifiedIndexesBuilder) {
	r, ok := ctx.R.Context().Value(theDeleteIndexBuilderKey).(*ModifiedIndexesBuilder)
	if !ok {
		r = &ModifiedIndexesBuilder{
			deletedValues: make(map[string]map[int]bool),
		}
		ctx.R = ctx.R.WithContext(context.WithValue(ctx.R.Context(), theDeleteIndexBuilderKey, r))
	}
	return r
}

func (b *ModifiedIndexesBuilder) AppendDeleted(sliceFormKey string, index int) (r *ModifiedIndexesBuilder) {
	if v, ok := b.deletedValues[sliceFormKey]; ok {
		v[index] = true
	} else {
		b.deletedValues[sliceFormKey] = map[int]bool{index: true}
	}
	return b
}

func (b *ModifiedIndexesBuilder) SetSorted(sliceFormKey string, indexes []string) (r *ModifiedIndexesBuilder) {
	if b.sortedValues == nil {
		b.sortedValues = make(map[string][]string)
	}
	b.sortedValues[sliceFormKey] = indexes
	return b
}

func (b *ModifiedIndexesBuilder) DeletedContains(sliceFormKey string, index int) (r bool) {
	if b.deletedValues == nil || b.deletedValues[sliceFormKey] == nil {
		return false
	}
	return b.deletedValues[sliceFormKey][index]
}

func (b *ModifiedIndexesBuilder) HasDeletions(sliceFormKey string) (r bool) {
	if b.deletedValues == nil || b.deletedValues[sliceFormKey] == nil {
		return false
	}
	return len(b.deletedValues[sliceFormKey]) > 0
}

func (b *ModifiedIndexesBuilder) SortedForEach(slice interface{}, sliceFormKey string, f func(obj interface{}, i int)) {
	sortedIndexes, ok := b.sortedValues[sliceFormKey]
	if !ok {
		sliceVal := reflect.ValueOf(slice)
		for i := 0; i < sliceVal.Len(); i++ {
			obj := sliceVal.Index(i).Interface()
			f(obj, i)
		}
		return
	}

	sliceLen := reflect.ValueOf(slice).Len()
	for j1 := 0; j1 < sliceLen; j1++ {
		if slices.Contains(sortedIndexes, fmt.Sprint(j1)) {
			continue
		}
		sortedIndexes = append(sortedIndexes, fmt.Sprint(j1))
	}

	for _, j := range sortedIndexes {
		obj, err := reflectutils.Get(slice, fmt.Sprintf("[%s]", j))
		if obj == nil || err != nil {
			continue
		}
		j1, _ := strconv.Atoi(j)
		f(obj, j1)
	}
}

func deleteHiddenSliceFormKey(sliceFormKey string) string {
	return deletedHiddenNamePrefix + "." + sliceFormKey
}

func sortedHiddenSliceFormKey(sliceFormKey string) string {
	return sortedHiddenNamePrefix + "." + sliceFormKey
}

func (b *ModifiedIndexesBuilder) FromHidden(req *http.Request) (r *ModifiedIndexesBuilder) {
	if b.deletedValues == nil {
		b.deletedValues = make(map[string]map[int]bool)
	}
	if b.sortedValues == nil {
		b.sortedValues = make(map[string][]string)
	}
	for k, vs := range req.Form {
		// a prefix, one separator (a list editor's ".", a section's "_"),
		// and a field: a key of nothing after the prefix is none
		if strings.HasPrefix(k, deletedHiddenNamePrefix) && len(k) > len(deletedHiddenNamePrefix)+1 {
			m := make(map[int]bool)
			for _, s := range strings.Split(vs[0], ",") {
				if i, err := strconv.Atoi(s); err == nil {
					m[i] = true
				}
			}
			b.deletedValues[k[len(deletedHiddenNamePrefix)+1:]] = m
		}

		if strings.HasPrefix(k, sortedHiddenNamePrefix) && len(k) > len(sortedHiddenNamePrefix)+1 {
			b.sortedValues[k[len(sortedHiddenNamePrefix)+1:]] = strings.Split(vs[0], ",")
		}
	}
	return b
}

// sortedMapKeys keeps rendering deterministic (see ToFormHidden).
func sortedMapKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

func (b *ModifiedIndexesBuilder) ToFormHidden() h.HTMLComponent {
	var hidden []h.HTMLComponent
	// Both are maps, so everything here is SORTED: two renders of the same state
	// must produce the same HTML — otherwise the form changes shape on its own
	// between re-renders, and nothing that compares output can be trusted.
	for _, sliceFormKey := range sortedMapKeys(b.deletedValues) {
		var keys []int
		for k := range b.deletedValues[sliceFormKey] {
			keys = append(keys, k)
		}
		slices.Sort(keys)

		var s []string
		for _, k := range keys {
			s = append(s, fmt.Sprint(k))
		}

		hidden = append(hidden, h.Input("").Type("hidden").
			Attr(web.VField(deleteHiddenSliceFormKey(sliceFormKey), strings.Join(s, ","))...))
	}

	for _, sliceFormKey := range sortedMapKeys(b.sortedValues) {
		hidden = append(hidden, h.Input("").Type("hidden").
			Attr(web.VField(sortedHiddenSliceFormKey(sliceFormKey), strings.Join(b.sortedValues[sliceFormKey], ","))...))
	}
	return h.Components(hidden...)
}

// ShownFields are the names of the fields the form shows for obj in mode to
// the request of ctx, in the order of its layout: those it would make a
// component of (fieldToComponentWithFormValueKey). A field shown depending
// on the record (SetEnabled) is among them whatever obj is; one whose
// component cannot be made of obj (it panics) too.
func (b *FieldsBuilder) ShownFields(info *ModelInfo, obj any, mode FieldModeStack, ctx *web.EventContext) (names []string) {
	seen := map[string]bool{}
	for _, name := range b.hiddenFields {
		seen[name] = true
	}
	for _, name := range b.CurrentLayout().Names() {
		if seen[name] {
			continue
		}
		seen[name] = true
		f := b.GetFieldOrDefault(name)
		if f.disabled || (f.compFunc == nil && f.nested == nil) {
			continue
		}
		if f.enabled != nil || b.shows(info, obj, mode, ctx, name) {
			names = append(names, name)
		}
	}
	return
}

// shows says the field name has a component for obj in mode.
func (b *FieldsBuilder) shows(info *ModelInfo, obj any, mode FieldModeStack, ctx *web.EventContext, name string) (ok bool) {
	defer func() {
		if recover() != nil {
			ok = true
		}
	}()
	return b.fieldToComponentWithFormValueKey(&ToComponentOptions{probing: true}, info, obj, mode, nil, ctx, name, &web.ValidationErrors{}) != nil
}

// growFormItems makes the slice name of obj as long as the items the form
// names under formKey (formKey[i].…), the missing ones new — the decoder makes
// an item only of a plain field of it it carries.
func growFormItems(obj any, name, formKey string, ctx *web.EventContext) {
	keys := ctx.FormSliceKeys(formKey)
	if len(keys) == 0 {
		return
	}
	n := keys[len(keys)-1].Index + 1
	rt := reflectutils.GetType(obj, name)
	if rt == nil || rt.Kind() != reflect.Slice {
		return
	}
	cur := reflect.MakeSlice(rt, 0, n)
	if v := reflectutils.MustGet(obj, name); v != nil {
		cur = reflect.AppendSlice(cur, reflect.ValueOf(v))
	}
	if cur.Len() >= n {
		return
	}
	elem := rt.Elem()
	for cur.Len() < n {
		if elem.Kind() == reflect.Ptr {
			cur = reflect.Append(cur, reflect.New(elem.Elem()))
		} else {
			cur = reflect.Append(cur, reflect.Zero(elem))
		}
	}
	if err := reflectutils.Set(obj, name, cur.Interface()); err != nil {
		panic(err)
	}
}
