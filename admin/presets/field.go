package presets

import (
	"context"
	"fmt"
	"log"
	"reflect"
	"runtime/debug"
	"strings"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/reflect_utils"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/web/datafield"
	"github.com/go-rvq/rvq/web/zeroer"
	"github.com/go-rvq/rvq/x/i18n"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
	"github.com/iancoleman/strcase"
	"github.com/sunfmin/reflectutils"
)

func FieldPathIndex(i int) string {
	return fmt.Sprintf("[%d]", i)
}

type FieldPath []string

func (p *FieldPath) AppendIndex(i int) {
	*p = append((*p), FieldPathIndex(i))
}

func (p *FieldPath) Append(v ...string) {
	*p = append(*p, v...)
}

func (p FieldPath) NoIndex() (r FieldPath) {
	for _, s := range p {
		if s[0] != '[' {
			r = append(r, s)
		}
	}
	return r
}

func (p FieldPath) Fqn() string {
	return strings.Join(p, ".")
}

type FieldContext struct {
	ToComponentOptions *ToComponentOptions
	// probing: made only to know whether it is shown (ShownFields)
	probing bool
	// omitErrors: ToComponentOptions.OmitErrors
	omitErrors   bool
	Parent       *FieldContext
	Mode         FieldModeStack
	Field        *FieldBuilder
	EventContext *web.EventContext
	Obj          interface{}
	Name         string
	FormKey      string
	Path         FieldPath
	Label        string
	// HiddenLabel: the field drawn with no label (Label, InputLabel empty)
	// — of its options (CtxFieldOptions.HiddenLabel), of its builder
	// (SetHiddenLabel), or set by a FieldContextFunc (a field that is its
	// tab: FieldTab)
	HiddenLabel bool
	// HiddenHint: the field drawn with no hint (Hint, GetOrLoadHint empty) —
	// of its options (CtxFieldOptions.HiddenHint), or set by a setup or a
	// FieldContextFunc
	HiddenHint  bool
	HintLoader  func() string
	Hint        string
	Errors      []string
	SliceErrors map[int][]string
	// SubErrors are the errors of the fields under the field's key (a form
	// in a field: `FormKey.a`, `FormKey[0].b`), by their keys — what it
	// draws says them under each.
	SubErrors map[string][]string
	ModelInfo *ModelInfo
	// Diff are the two versions a component of the mode DIFF draws
	Diff     *FieldDiff
	Nested   Nested
	Context  context.Context
	ReadOnly bool
	Required bool
	Disabled bool
	// MustInput asks the field component to render only the bare input, with no
	// label, hint or surrounding container — suitable for placing inside a table
	// cell (the column header carries the label). The default component funcs
	// honour it via InputLabel and the wrappers.
	MustInput bool
	// Density, when set (e.g. "compact"/"comfortable"), is applied to the field's
	// input by the default component funcs — used to make table-cell inputs
	// shorter. Empty keeps the component default.
	Density           string
	ValueOverride     interface{}
	ComponentHandlers []func(ctx *FieldContext, comp h.HTMLComponent) h.HTMLComponent
}

// InputLabel is the label a field component should render on its input: empty
// when MustInput is set (the label lives in the table header), otherwise Label.
func (fc *FieldContext) InputLabel() string {
	if fc.MustInput || fc.HiddenLabel {
		return ""
	}
	return fc.Label
}

func (fc *FieldContext) Root() *FieldContext {
	for fc.Parent != nil {
		fc = fc.Parent
	}
	return fc
}

func (fc *FieldContext) ChildFieldFormKey(child string) (s string) {
	if len(fc.FormKey) == 0 {
		return child
	}
	return fc.FormKey + "." + child
}

func (fc *FieldContext) ComponentHandler(f ...func(ctx *FieldContext, comp h.HTMLComponent) h.HTMLComponent) *FieldContext {
	fc.ComponentHandlers = append(fc.ComponentHandlers, f...)
	return fc
}

func (fc *FieldContext) StringValue() (r string) {
	v := fc.Value()

	if v == nil {
		return ""
	}

	if s, _ := v.(FieldStringer); s != nil {
		return s.FieldString(fc)
	}

	return ToStringContext(fc.EventContext, v)
}

func (fc *FieldContext) RawValue() (r interface{}) {
	if fc.Field != nil && fc.Field.valueFunc != nil {
		return fc.Field.valueFunc(fc.Obj)
	}
	fieldName := fc.Name
	return reflectutils.MustGet(fc.Obj, fieldName)
}

func (fc *FieldContext) Value() (r interface{}) {
	if fc.ValueOverride != nil {
		return fc.ValueOverride
	}
	return fc.RawValue()
}

func (fc *FieldContext) LoadHint() *FieldContext {
	if fc.HiddenHint {
		fc.Hint = ""
	} else if fc.HintLoader != nil {
		fc.Hint = fc.HintLoader()
	}
	return fc
}

func (fc *FieldContext) CheckHint() *FieldContext {
	if len(fc.Hint) == 0 {
		fc.LoadHint()
	}
	return fc
}

func (fc *FieldContext) GetOrLoadHint() string {
	if len(fc.Hint) == 0 {
		fc.LoadHint()
	}
	return fc.Hint
}

func (fc *FieldContext) SetContextValue(key, value interface{}) {
	if fc.Context == nil {
		fc.Context = context.WithValue(context.Background(), key, value)
	} else {
		fc.Context = context.WithValue(fc.Context, key, value)
	}
}

func (fc *FieldContext) ContextValue(key interface{}) (r interface{}) {
	if fc.Context == nil {
		return
	}
	return fc.Context.Value(key)
}

func (fc *FieldContext) Error(err error) *FieldContext {
	if err != nil {
		fc.Errors = append(fc.Errors, err.Error())
	}
	return fc
}

func (fc *FieldContext) AddError(err string) *FieldContext {
	fc.Errors = append(fc.Errors, err)
	return fc
}

type FieldContextSetup func(ctx *FieldContext)

type FieldContextSetups []FieldContextSetup

func (f *FieldContextSetups) Add(fc FieldContextSetup) {
	*f = append(*f, fc)
}

func (f FieldContextSetups) Setup(ctx *FieldContext) {
	for _, setup := range f {
		setup(ctx)
	}
}

type FieldBuilder struct {
	// noColumn: no column of a table (NoColumn)
	noColumn bool
	NameLabel
	mode        FieldMode
	structField *reflect_utils.IndexableStructField
	compFunc    FieldComponentFunc
	// open: PathOpener
	open PathOpener
	// fill: the field takes the room of a form that fills its area (Fill)
	fill bool
	// compWraps are the wraps given while the field had no component
	// (WrapComponentFunc): applied, in order, to the one it gets. Until then the
	// field has none, and is skipped.
	compWraps  []func(old FieldComponentFunc) FieldComponentFunc
	setterFunc FieldSetterFunc
	// formKeySuffixes are the other keys the form submits the field under —
	// its form key plus each (FormKeySuffixes)
	formKeySuffixes  []string
	context          context.Context
	rt               reflect.Type
	nested           Nested
	disabled         bool
	enabled          func(ctx *FieldContext) bool
	Setup            FieldContextSetups
	ToComponentSetup FieldContextSetups
	Validators       FieldValidators
	ValueFormatters  FieldValueFormatters
	audited          bool
	hint             bool
	required         bool
	// valueFunc reads the value of the field from its record (ValueFunc)
	valueFunc func(obj any) any
	// defaultNow: an instant (a day) of a new record, empty, is now
	// (DefaultNow)
	defaultNow bool

	datafield.DataField[*FieldBuilder]
}

func (n *FieldBuilder) SetLabelKey(labelKey string) *FieldBuilder {
	n.labelKey = labelKey
	return n
}

func (n *FieldBuilder) SetI18nLabel(i18nLabel func(ctx context.Context) string) *FieldBuilder {
	n.i18nLabel = i18nLabel
	return n
}

func (n *FieldBuilder) SetI18nLabelString(v string) *FieldBuilder {
	n.i18nLabel = func(ctx context.Context) string {
		return v
	}
	return n
}

func (n *FieldBuilder) SetHiddenLabel(hiddenLabel bool) *FieldBuilder {
	n.hiddenLabel = hiddenLabel
	return n
}

func (n *FieldBuilder) SetHint(hint bool) *FieldBuilder {
	n.hint = hint
	return n
}

func (n *FieldBuilder) Hint() bool {
	return n.hint
}

func (b *FieldBuilder) String() string {
	return b.name
}

// ColumnName is the column of the field: the column of its gorm tag
// (`gorm:"column:usage_key"`), else its name in snake case; none ("") of a
// field gorm leaves out (`gorm:"-"`).
func (b *FieldBuilder) ColumnName() string {
	if b.structField != nil {
		for _, part := range strings.Split(b.structField.Tag.Get("gorm"), ";") {
			part = strings.TrimSpace(part)
			if part == "-" || strings.HasPrefix(part, "-:") {
				return ""
			}
			if c, ok := strings.CutPrefix(part, "column:"); ok && c != "" {
				return c
			}
		}
	}
	return strcase.ToSnake(b.NameLabel.name)
}

func (b *FieldBuilder) Mode() FieldMode {
	return b.mode
}

func (b *FieldBuilder) SetMode(mode FieldMode) *FieldBuilder {
	b.mode = mode
	return b
}

func (b *FieldBuilder) StructField() *reflect_utils.IndexableStructField {
	return b.structField
}

func (b *FieldBuilder) Enabled() func(ctx *FieldContext) bool {
	return b.enabled
}

func (b *FieldBuilder) SetEnabled(enabled func(ctx *FieldContext) bool) *FieldBuilder {
	b.enabled = enabled
	return b
}
func (b *FieldBuilder) Enable(v bool) *FieldBuilder {
	b.enabled = func(*FieldContext) bool {
		return v
	}
	return b
}

func (b *FieldBuilder) WrapEnabled(do func(old func(ctx *FieldContext) bool) func(ctx *FieldContext) bool) *FieldBuilder {
	old := b.enabled
	if old == nil {
		old = func(ctx *FieldContext) bool {
			return true
		}
	}
	b.enabled = do(old)
	return b
}

func (b *FieldBuilder) IsEnabled(ctx *FieldContext) bool {
	if b.enabled != nil {
		return b.enabled(ctx)
	}
	return true
}

// NoColumn marks a field that draws nothing itself (a selector's id, its
// value bound by another field): no column of a table of a list editor.
func (b *FieldBuilder) NoColumn(v bool) *FieldBuilder {
	b.noColumn = v
	return b
}

// IsNoColumn says whether the field has no column in a table (NoColumn).
func (b *FieldBuilder) IsNoColumn() bool {
	return b.noColumn
}

func (b *FieldBuilder) SetDisabled(v bool) *FieldBuilder {
	b.disabled = v
	return b
}

func (b *FieldBuilder) Disabled() bool {
	return b.disabled
}

func (b *FieldBuilder) GetCompFunc() FieldComponentFunc {
	return b.compFunc
}

func (b *FieldBuilder) Label(v string) (r *FieldBuilder) {
	b.label = v
	return b
}

func (b *FieldBuilder) Audited() bool {
	return b.audited
}

func (b *FieldBuilder) SetAudited(audited bool) *FieldBuilder {
	b.audited = audited
	return b
}

func (b *FieldBuilder) SetData(key, value any) *FieldBuilder {
	b.DataField.SetData(key, value)
	return b
}

func (b FieldBuilder) Clone() *FieldBuilder {
	b.Setup = append(FieldContextSetups{}, b.Setup...)
	b.ToComponentSetup = append(FieldContextSetups{}, b.ToComponentSetup...)
	b.ValueFormatters = append(FieldValueFormatters{}, b.ValueFormatters...)
	b.compWraps = append([]func(old FieldComponentFunc) FieldComponentFunc(nil), b.compWraps...)
	b.Validators = append(FieldValidators{}, b.Validators...)
	b.formKeySuffixes = append([]string(nil), b.formKeySuffixes...)
	b.DataField = b.DataField.Clone()
	return &b
}

// GetComponentFunc is the component of the field; nil, none was given.
func (b *FieldBuilder) GetComponentFunc() FieldComponentFunc { return b.compFunc }

func (b *FieldBuilder) ComponentFunc(v FieldComponentFunc) (r *FieldBuilder) {
	if v == nil {
		panic("value required")
	}
	b.compFunc = v
	for _, wrap := range b.compWraps {
		b.compFunc = wrap(b.compFunc)
	}
	b.compWraps = nil
	return b
}

// WrapComponentFunc wraps the field's component. A field without one is not
// given one by the wrap — it stays skipped (not drawn, no permission asked) —:
// the wrap waits for the component the field gets, so old is never nil.
func (b *FieldBuilder) WrapComponentFunc(v func(old FieldComponentFunc) FieldComponentFunc) (r *FieldBuilder) {
	if v == nil {
		panic("value required")
	}
	if b.compFunc == nil {
		b.compWraps = append(b.compWraps, v)
		return b
	}
	b.compFunc = v(b.compFunc)
	return b
}

func (b *FieldBuilder) DisableZeroRender() *FieldBuilder {
	return b.WrapComponentFunc(func(old FieldComponentFunc) FieldComponentFunc {
		return func(field *FieldContext, ctx *web.EventContext) h.HTMLComponent {
			if zeroer.IsZero(field.Value()) {
				return nil
			}
			return old(field, ctx)
		}
	})
}

// FormKeySuffixes says the other keys the form submits the field under: its
// form key plus each suffix — a selector of a belongs-to submits "PageID" for
// "Page". An update writes a field only when the form carries it (a partial
// update keeps the others), under its key or one of these.
func (b *FieldBuilder) FormKeySuffixes(suffixes ...string) (r *FieldBuilder) {
	b.formKeySuffixes = suffixes
	return b
}

func (b *FieldBuilder) SetterFunc(v FieldSetterFunc) (r *FieldBuilder) {
	b.setterFunc = v
	return b
}

func (b *FieldBuilder) WrapSetterFunc(f func(old FieldSetterFunc) FieldSetterFunc) (r *FieldBuilder) {
	old := b.setterFunc
	if old == nil {
		old = func(obj interface{}, field *FieldContext, ctx *web.EventContext) (err error) {
			return nil
		}
	}

	b.setterFunc = f(old)
	return b
}

func (b *FieldBuilder) GetSetterFunc() FieldSetterFunc {
	return b.setterFunc
}

func (b *FieldBuilder) WithContextValue(key interface{}, val interface{}) (r *FieldBuilder) {
	if b.context == nil {
		b.context = context.Background()
	}
	b.context = context.WithValue(b.context, key, val)
	return b
}

func (b *FieldBuilder) ContextPtr() *context.Context {
	return &b.context
}

func (b *FieldBuilder) ContextLabel(info *ModelInfo, ctx context.Context, fallback ...func(ctx context.Context, nameLabel NameLabel) string) (label string) {
	if b.hiddenLabel {
		return ""
	}

	label = b.labelKey

	if label == "" {
		if b.i18nLabel != nil {
			return b.i18nLabel(ctx)
		}

		if b.label != "" {
			for _, f := range fallback {
				if label = f(ctx, NameLabel{name: label}); label != "" {
					return label
				}
			}
			label = b.label
		} else {
			for _, f := range fallback {
				if label = f(ctx, b.NameLabel); label != "" {
					return label
				}
			}

			label = b.name
		}
	}

	if info != nil {
		label = i18n.Translate(info.mb.FieldTranslator(), ctx, label)
	} else {
		msgr := MustGetMessages(ctx)
		label = msgr.Common.Get(label)
	}

	if label == "" {
		label = HumanizeString(b.name)
	}

	return label
}

func (b *FieldBuilder) DefaultContextLabel(ctx context.Context) string {
	return b.ContextLabel(nil, ctx)
}

func (b *FieldBuilder) ContextHint(info *ModelInfo, ctx context.Context) string {
	if info != nil {
		return i18n.TranslateD(info.mb.HintTranslator(), nil, ctx, b.name+"_Hint")
	}

	msgr := MustGetMessages(ctx)
	return msgr.Common.Get(b.name)
}

// ContextDescription is what the field is, in the language of ctx: the
// "<Model><Field>_Desc" of the model's hints; "" when there is none.
func (b *FieldBuilder) ContextDescription(info *ModelInfo, ctx context.Context) string {
	if info == nil {
		return ""
	}
	return i18n.TranslateD(info.mb.HintTranslator(), nil, ctx, b.name+"_Desc")
}

// ContextFormHint is the text under the field in a form: its description
// (ContextDescription), then its hint (ContextHint) — how to fill it.
func (b *FieldBuilder) ContextFormHint(info *ModelInfo, ctx context.Context) string {
	return joinText(b.ContextDescription(info, ctx), b.ContextHint(info, ctx))
}

// joinText is the texts not empty, separated by a space.
func joinText(texts ...string) string {
	var parts []string
	for _, t := range texts {
		if t = strings.TrimSpace(t); t != "" {
			parts = append(parts, t)
		}
	}
	return strings.Join(parts, " ")
}

func (b *FieldBuilder) DefaultContextHint(ctx context.Context) string {
	return b.ContextHint(nil, ctx)
}

func (b *FieldBuilder) SetupFunc(fc FieldContextSetup) *FieldBuilder {
	b.Setup.Add(fc)
	return b
}

func (b *FieldBuilder) ToComponent(ctx *FieldContext) (comp h.HTMLComponent) {
	panics := true
	defer func() {
		if panics {
			if r := recover(); r != nil {
				// the page shows the error where the field would be; the log
				// says where it happened — but of a probe (ShownFields)
				if !ctx.probing {
					log.Printf("presets: field %q: %v\n%s", b.name, r, debug.Stack())
				}
				if ctx.omitErrors {
					comp = nil
					return
				}
				comp = FieldComponentWrapper(func(field *FieldContext, ctx *web.EventContext) h.HTMLComponent {
					return v.VAlert().
						Type(v.TypeError).
						Density(v.DensityCompact).
						Variant(v.VariantTonal).
						Text(fmt.Sprintf("%v", r))
				})(ctx, ctx.EventContext)
			}
		}
	}()
	comp = b.compFunc(ctx, ctx.EventContext)
	if ctx.Required {
		markRequired(comp)
	}
	if b.fill && comp != nil {
		comp = h.Div(comp).Class(FieldFillClass)
	}
	for _, f := range ctx.ComponentHandlers {
		comp = f(ctx, comp)
	}
	panics = false
	return
}

func (b *FieldBuilder) ContextSetup(f func(ctx *FieldContext)) *FieldBuilder {
	b.ToComponentSetup = append(b.ToComponentSetup, f)
	return b
}

func (b *FieldBuilder) Validate(ctx *FieldContext) (err web.ValidationErrors) {
	if b.required {
		if !(ctx.ReadOnly || (ctx.EventContext != nil && ContextIsSkipFieldRequirementCheck(GetSaveContext(ctx.EventContext), ctx.FormKey))) {
			if zeroer.IsZero(ctx.Value()) || len(strings.TrimSpace(ctx.StringValue())) == 0 {
				if st := ctx.Field.StructField(); st != nil {
					typ := st.Type
					if typ.Kind() == reflect.Pointer {
						typ = typ.Elem()
					}
					if typ.Kind() == reflect.Struct {
						if v, err2 := reflectutils.Get(ctx.Obj, ctx.Name+"ID"); err2 == nil && v != nil {
							if !zeroer.IsZero(v) {
								return
							}
						}
					}
				}

				err.FieldError(ctx.FormKey, MustGetMessages(ctx.EventContext.Context()).ErrFieldRequired.Error())
				return
			}
		}
	}

	return b.Validators.Validate(ctx)
}

func (b *FieldBuilder) ConfigureContext(ctx *FieldContext) {
	b.Setup.Setup(ctx)
	if b.required && !ctx.Mode.Dot().HasAny(DETAIL, LIST) {
		ctx.Required = true
	}
	b.ToComponentSetup.Setup(ctx)
}

// markRequired marks comp — the component of a required field — as required
// (aria-required="true"; not the attribute required, which a form of the page
// would check in the browser): on the input of an input of Vuetify (its
// attributes not props go to its input), on a wrapper else. The admin's
// style (assets/fix-layout.css) then shows " *" after the label of its
// v-input — the label's text as it is.
func markRequired(comp h.HTMLComponent) {
	if t, ok := comp.(h.TagGetter); ok {
		if tb := t.GetHTMLTagBuilder(); tb != nil {
			tb.Attr("aria-required", "true")
		}
	}
}

// Required makes the field required. In a form (not in a detail nor a
// listing) its context is Required (FieldContext.Required) and its component
// is marked aria-required="true": the admin's style shows " *" after the
// label of its input — no " *" to put in the label, whose text stays as it is
// (FieldContext.Label: in messages, headers, the same). Its Validate reports
// ErrFieldRequired when its value is empty.
//
// A field drawn out of the presets (a dialog of its own) is marked the same:
// its input with aria-required="true" (Attr("aria-required", "true") on a
// VTextField, a VSelect…), never Required(true) of the tag (the attribute
// required: the browser's own check, in the form of the page).
// FieldFillClass is the class of the field that takes the room of a form that
// fills its area (FieldBuilder.Fill, EditingBuilder.Fill).
const FieldFillClass = "rvq-field-fill"

// Fill makes the field take the room of its form when the form fills its
// area (EditingBuilder.Fill, DetailingBuilder.Fill): the rest of the height
// of the dialog, the drawer, the page — a text editor's, say.
func (b *FieldBuilder) Fill(v bool) *FieldBuilder {
	b.fill = v
	return b
}

func (b *FieldBuilder) Required(v bool) *FieldBuilder {
	b.required = v
	return b
}

// SetRequired is a Set*-named alias of Required, marking the field as required
// (its Validate reports ErrFieldRequired when the value is empty).
func (b *FieldBuilder) SetRequired(v bool) *FieldBuilder {
	return b.Required(v)
}

// ValueFunc is how the value of the field is read from its record: a field
// of no struct field of its name — a virtual one, of a component and a
// setter of its own — gives it so, for its Required and its validators to
// read it. nil (the default): the struct field of its name.
func (b *FieldBuilder) ValueFunc(f func(obj any) any) *FieldBuilder {
	b.valueFunc = f
	return b
}

// DefaultNow makes the input of an instant or of a day of a new record start
// with the current one (Builder.Now) in the admin's time zone
// (TimeLocationOf) when it is empty — not once the record was refused with
// an error on it.
func (b *FieldBuilder) DefaultNow(v bool) *FieldBuilder {
	b.defaultNow = v
	return b
}

func (b *FieldBuilder) IsRequired() bool {
	return b.required
}

type FieldBuilders []*FieldBuilder

func (b FieldBuilders) Get(name string) *FieldBuilder {
	for _, fb := range b {
		if fb.name == name {
			return fb
		}
	}
	return nil
}

func (b FieldBuilders) Len() int {
	return len(b)
}

func (b FieldBuilders) HasMode(mode FieldMode, cb ...func(fb *FieldBuilder) bool) (r FieldBuilders) {
	b.Filter(func(fb *FieldBuilder) bool {
		if fb.mode.Has(mode) {
			for _, f := range cb {
				if !f(fb) {
					return true
				}
			}
			r = append(r, fb)
		}
		return true
	})
	return
}

func (b FieldBuilders) FirstFilter(f func(fb *FieldBuilder) bool) *FieldBuilder {
	for _, fb := range b {
		if f(fb) {
			return fb
		}
	}
	return nil
}

func (b FieldBuilders) First() *FieldBuilder {
	if len(b) == 0 {
		return nil
	}
	return b[0]
}

func (b FieldBuilders) Last() *FieldBuilder {
	if len(b) == 0 {
		return nil
	}
	return b[len(b)-1]
}

func (b FieldBuilders) EachHavesComponent(cb func(fb *FieldBuilder) bool) {
	for _, fb := range b {
		if fb.compFunc != nil {
			if !cb(fb) {
				break
			}
		}
	}
}

func (b FieldBuilders) FieldsFromLayout(layout []interface{}, filter ...FieldFilter) (res FieldBuilders) {
	for _, f := range b.FieldsGenFromLayout(layout, filter...) {
		res = append(res, f)
	}
	return
}

func (b FieldBuilders) FilterLayout(layout FieldsLayout, filter ...FieldFilter) FieldsLayout {
	accept := FieldFilters(filter).Accept
	l, err := layout.Filter(func(typ FieldLayoutEntryType, name string) bool {
		if typ == FieldLayoutEntryTypeName {
			if f := b.Get(name); f != nil {
				return accept(f)
			}
			return false
		}
		return true
	})
	if err != nil {
		panic(err)
	}
	return l
}

func (b FieldBuilders) FieldsGenFromLayout(layout FieldsLayout, filter ...FieldFilter) func(func(int, *FieldBuilder) bool) {
	accept := FieldFilters(filter).Accept

	return func(yield_ func(int, *FieldBuilder) bool) {
		var (
			i     int
			yield = func(f *FieldBuilder) bool {
				if !accept(f) {
					return true
				}
				if !yield_(i, f) {
					return false
				}
				i++
				return true
			}
		)
		for _, name := range layout.Names() {
			if f := b.Get(name); f != nil {
				if !yield(f) {
					return
				}
			}
		}
	}
}

func (b FieldBuilders) FieldTreeLayout(layout FieldsLayout) (roots FieldBuilderTreeNodes) {
	layout = layout.ToGroup()
	roots = make(FieldBuilderTreeNodes, len(layout))

	for i, e := range layout {
		node := &FieldBuilderTreeNode{}
		switch t := e.(type) {
		case *FieldsGroup:
			node.IsTree = true
			node.Tree = &FieldsBuilderTree{
				Name:  t.Name,
				Title: t.Title,
				Nodes: b.FieldTreeLayout(t.Items),
			}
		default:
			name := t.(string)
			node.Field = b.Get(name)
		}

		roots[i] = node
	}
	return
}

type FieldBuilderTreeNode struct {
	IsTree bool
	Field  *FieldBuilder
	Tree   *FieldsBuilderTree
}

type FieldBuilderTreeNodes []*FieldBuilderTreeNode

func (t FieldBuilderTreeNodes) Walk(cb func(n *FieldBuilderTreeNode) error) (err error) {
	for _, node := range t {
		if err = cb(node); err != nil {
			return
		}
		if node.IsTree {
			if err = node.Tree.Nodes.Walk(cb); err != nil {
				return
			}
		}
	}
	return
}

func (t FieldBuilderTreeNodes) Fields() (fields FieldBuilders) {
	_ = t.Walk(func(n *FieldBuilderTreeNode) error {
		if !n.IsTree {
			fields = append(fields, n.Field)
		}
		return nil
	})
	return
}

type FieldsBuilderTree struct {
	Name  string
	Title func(ctx context.Context) string
	Nodes FieldBuilderTreeNodes
}
