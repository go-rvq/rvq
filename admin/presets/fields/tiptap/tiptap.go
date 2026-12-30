package tiptap

import (
	"context"
	"github.com/go-rvq/rvq/admin/mediastore"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/web/vue"
	"github.com/go-rvq/rvq/x/inert"
	vx "github.com/go-rvq/rvq/x/ui/vuetifyx"
)

type Storer interface {
	Store(ctx context.Context, format string, data []byte, alt string) (url string, err error)
}
type StoreFunc func(ctx context.Context, format string, data []byte, alt string) (url string, err error)

func (f StoreFunc) Store(ctx context.Context, format string, data []byte, alt string) (string, error) {
	return f(ctx, format, data, alt)
}

// DocNode is the document of the guide of the editor (rvq userdocs): the
// help of its fields (presets DocHref).
const DocNode = "guides/text-editors/01-rich-text"

// SheetsDocNode is the guide of the Sheets (the tables of formulas of the
// table builder, go-rvq/rvq#37): the help of their formulas.
const SheetsDocNode = "guides/text-editors/03-sheets"

// FormulasDocNode is the guide of the formulas (LaTeX, go-rvq/rvq#37): the
// help of the formula panel and its palette.
const FormulasDocNode = "guides/text-editors/04-formulas"

type Builder struct {
	store             Storer
	mb                *presets.ModelBuilder
	updator           func(t *Builder, do presets.DataOperator) presets.DataOperator
	fieldNames        []string
	wrapComp          func(ctx *presets.FieldContext, comp h.HTMLComponent) h.HTMLComponent
	maxViewHeight     int
	maxEditHeight     int
	wrapReadonlyValue func(ctx *presets.FieldContext, value string) (string, error)
	wrapEditor        func(ctx *presets.FieldContext, comp *vx.VXTipTapEditorBuilder)
	validateScript    presets.FieldValidatorFunc
	plugins           []string
	// stores are the stores of media of the editor (admin/mediastore: its
	// tabs of the image), upload the one an image sent goes to
	stores []string
	upload string
}

func New() *Builder {
	return &Builder{}
}

// MediaStores are the stores of media (admin/mediastore, by name) of the
// editor written: each a tab of its image; upload the one an image sent
// (dropped, pasted, chosen) goes to, checked first ("" none: kept in the
// text, Store keeps it on save). A store not registered, left out.
func (b *Builder) MediaStores(upload string, names ...string) *Builder {
	b.upload, b.stores = upload, names
	return b
}

func (b *Builder) Store(saver Storer) *Builder {
	b.store = saver
	return b
}

func (b *Builder) WrapSaver(wraper func(saver Storer) Storer) *Builder {
	b.store = wraper(b.store)
	return b
}

func (b *Builder) Model(mb *presets.ModelBuilder) *Builder {
	b.mb = mb
	return b
}

func (b *Builder) Fields(fieldNames ...string) *Builder {
	b.fieldNames = fieldNames
	return b
}

func (b *Builder) Updator(f func(t *Builder, do presets.DataOperator) presets.DataOperator) *Builder {
	b.updator = f
	return b
}

func (b *Builder) WrapComp(f func(ctx *presets.FieldContext, comp h.HTMLComponent) h.HTMLComponent) *Builder {
	b.wrapComp = f
	return b
}

func (b *Builder) WrapReadonly(f func(ctx *presets.FieldContext, value string) (string, error)) *Builder {
	b.wrapReadonlyValue = f
	return b
}

func (b *Builder) WrapEditor(f func(ctx *presets.FieldContext, comp *vx.VXTipTapEditorBuilder)) *Builder {
	if b.wrapEditor == nil {
		b.wrapEditor = f
	} else {
		old := b.wrapEditor
		b.wrapEditor = func(ctx *presets.FieldContext, comp *vx.VXTipTapEditorBuilder) {
			old(ctx, comp)
			f(ctx, comp)
		}
	}
	return b
}

// Plugins are the plugins of its editors (vx VXTipTapEditorBuilder.Plugins):
// "footnotes", "tables", "cards", "data", "math", "diagrams", "details", an
// application's.
func (b *Builder) Plugins(names ...string) *Builder {
	b.plugins = append(b.plugins, names...)
	return b
}

// editor is a new editor of the field: its plugins.
func (b *Builder) editor() *vx.VXTipTapEditorBuilder {
	comp := vx.VXTipTapEditor()
	if len(b.plugins) > 0 {
		comp.Plugins(b.plugins...)
	}
	return comp
}

func (b *Builder) WithValidateScript(f presets.FieldValidatorFunc) *Builder {
	b.validateScript = f
	return b
}

func (b *Builder) MaxViewHeight(height int) *Builder {
	b.maxViewHeight = height
	return b
}

func (b *Builder) MaxEditHeight(height int) *Builder {
	b.maxEditHeight = height
	return b
}

func (b *Builder) TableComponentFunc(*presets.FieldContext, *web.EventContext) (r h.HTMLComponent) {
	return h.Td(h.Text("❮...❯"))
}

func (b *Builder) DetailComponentFunc(field *presets.FieldContext, ctx *web.EventContext) (r h.HTMLComponent) {
	value := field.StringValue()
	if len(value) == 0 {
		return nil
	}

	if b.wrapReadonlyValue != nil {
		var err error
		if value, err = b.wrapReadonlyValue(field, value); err != nil {
			panic(err)
		}
	}

	// In a diff/comparison, render the content as plain HTML instead of the
	// interactive TipTap editor: the editor is a Vue widget that does not survive
	// being injected as diff markup, and a visual diff wants the raw HTML anyway.
	// Sanitized: the text runs nothing (a script, a "{{ … }}" of Vue).
	if presets.IsDiff(ctx) {
		r = inert.HTML(inert.Rich(value)).Class(web.StdContentClass)
		if b.wrapComp != nil {
			r = b.wrapComp(field, r)
		}
		return r
	}

	var (
		comp = b.editor().
			// the context of the data of its text (its Sheets and charts:
			// the record's), read by its cards and drawings
			Attr("data-mdkit-data-context", b.mb.Builder().DataContext(ctx, field.Obj)).
			Label(field.Label).
			Lang("pt").
			Output("html").
			Readonly(true).
			ReadonlyClass(web.StdContentClass)
	)

	if b.maxViewHeight > 0 {
		comp.MaxHeight(b.maxViewHeight)
	}

	if b.wrapComp != nil {
		defer func() {
			r = b.wrapComp(field, r)
		}()
	}

	comp = comp.Attr("model-value", value)

	if b.wrapEditor != nil {
		b.wrapEditor(field, comp)
	}

	r = comp

	if b.wrapComp != nil {
		r = b.wrapComp(field, r)
	}

	return comp
}

func (b *Builder) AutoComponentFunc(field *presets.FieldContext, ctx *web.EventContext) (r h.HTMLComponent) {
	ro := field.ReadOnly || !field.Mode.IsWrite()
	comp := b.configured(field, ctx, ro)

	if b.wrapComp != nil {
		defer func() {
			r = b.wrapComp(field, r)
		}()
	}

	if ro {
		return comp.Attr("model-value", field.StringValue())
	}

	return vue.FormField(comp).
		Value(field.FormKey, field.Value()).
		Bind()
}

// DiffComponent is two versions of the text of the field, each in its editor
// (the component of the mode DIFF).
func (b *Builder) DiffComponent(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
	return field.Diff.Editors(func(value ...any) h.HTMLComponent {
		return b.configured(field, ctx, false).Attr(value...)
	})
}

// configured is the editor of the field, with no value; ro, only read.
func (b *Builder) configured(field *presets.FieldContext, ctx *web.EventContext, ro bool) *vx.VXTipTapEditorBuilder {
	var (
		comp = b.editor().
			// the context of the data of its text (its Sheets and charts:
			// the record's), read by its cards and drawings
			Attr("data-mdkit-data-context", b.mb.Builder().DataContext(ctx, field.Obj)).
			Label(field.Label).
			Lang("pt").
			Output("html").
			Readonly(ro).
			ErrorMessages(field.Errors).
			Class("mb-3")
	)

	if ro {
		if b.maxViewHeight > 0 {
			comp.MaxHeight(b.maxViewHeight)
		}
	} else if b.maxEditHeight > 0 {
		comp.MaxHeight(b.maxEditHeight)
	}
	// its stores of media: the tabs of its image, where an image sent goes
	if !ro && len(b.stores) > 0 {
		if es := mediastore.Of(b.mb.Builder()).Editor(ctx.R.Context(), nil, b.stores...); len(es) > 0 {
			comp.MediaStores(es).UploadStore(b.upload)
		}
	}
	// written: the guide of the editor (the documentation's, when there is
	// one), in a dialog (its data) and its page
	if href := b.mb.Builder().DocHref(DocNode); !ro && href != "" {
		comp.HelpHref(href).HelpDoc(b.mb.Builder().DocData(DocNode))
	}
	// the guide of the Sheets: the help of the formulas of the table builder
	if href := b.mb.Builder().DocHref(SheetsDocNode); !ro && href != "" {
		comp.SheetsHelpHref(href)
	}
	// the guide of the formulas: the help of the formula panel
	if href := b.mb.Builder().DocHref(FormulasDocNode); !ro && href != "" {
		comp.FormulasHelpHref(href)
	}

	if b.wrapEditor != nil {
		b.wrapEditor(field, comp)
	}
	return comp
}

func (b *Builder) ComponentFunc(mode presets.FieldMode) presets.FieldComponentFunc {
	if mode.Is(presets.EDIT, presets.NEW) {
		return b.AutoComponentFunc
	}

	if mode.Has(presets.DETAIL) && b.mb.HasDetailing() {
		return b.DetailComponentFunc
	}

	if mode.Has(presets.LIST) {
		return b.TableComponentFunc
	}

	return nil
}

func (b *Builder) SetFieldsComponentFunc(fb *presets.FieldsBuilder, mode presets.FieldMode) {
	for _, name := range b.fieldNames {
		fb.Field(name).ComponentFunc(b.ComponentFunc(mode))
		if f := b.mb.Diffing().Field(name); f.GetComponentFunc() == nil {
			f.ComponentFunc(b.DiffComponent)
		}
	}
}

func (b *Builder) _validateScript(ed *presets.EditingBuilder) {
	if b.validateScript != nil {
		for _, name := range b.fieldNames {
			ed.Field(name).Validator(b.validateScript)
		}
	}
}

func (b *Builder) Build(mode presets.FieldMode) *Builder {
	ed := b.mb.Editing()

	if b.updator != nil && mode.IsWrite() {
		b.mb.UpdateDataOperator(func(do presets.DataOperator) presets.DataOperator {
			return b.updator(b, do)
		})
	}

	if mode.Has(presets.EDIT) {
		b.SetFieldsComponentFunc(&ed.FieldsBuilder, presets.EDIT)
		b._validateScript(ed)
	}

	if mode.Has(presets.NEW) && ed.HasCreatingBuilder() {
		nb := ed.Creating()
		b.SetFieldsComponentFunc(&nb.FieldsBuilder, presets.NEW)
		b._validateScript(nb)
	}

	if mode.Has(presets.DETAIL) && b.mb.HasDetailing() {
		b.SetFieldsComponentFunc(&b.mb.Detailing().FieldsBuilder, presets.DETAIL)
	}

	if mode.Has(presets.LIST) {
		b.SetFieldsComponentFunc(&b.mb.Listing().FieldsBuilder, presets.LIST)
	}

	return b
}
