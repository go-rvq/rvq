package presets

import (
	"fmt"
	"regexp"
	"time"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/web/vue"
	"github.com/go-rvq/rvq/web/zeroer"
	"github.com/go-rvq/rvq/x/i18n"
	"github.com/go-rvq/rvq/x/inert"
	"github.com/go-rvq/rvq/x/ui/editorjs"
	. "github.com/go-rvq/rvq/x/ui/vuetify"
	vx "github.com/go-rvq/rvq/x/ui/vuetifyx"
	"github.com/sunfmin/reflectutils"
)

func TDReadonlyBoolComponentFunc(field *FieldContext, _ *web.EventContext) h.HTMLComponent {
	var c h.HTMLComponent
	if zeroer.IsZero(field.Value()) {
		c = h.Text("-")
	} else {
		c = VIcon("mdi-check")
	}
	return h.Td(c)
}

func TDStringComponentFunc(field *FieldContext, _ *web.EventContext) h.HTMLComponent {
	return h.Td(inert.Text(field.StringValue()))
}

// TDDateTimeComponentFunc is the cell of an instant (time.Time, *time.Time) in
// the time zone of the admin; empty when zero or nil.
func TDDateTimeComponentFunc(field *FieldContext, ctx *web.EventContext) h.HTMLComponent {
	t := timeFieldValue(field)
	if t == nil {
		return h.Td()
	}
	msgr := i18n.MustGetModuleMessages(ctx.Context(), CoreI18nModuleKey, Messages_en_US).(*Messages)
	return h.Td(h.Text(t.In(TimeLocationOf(ctx)).Format(msgr.TimeFormats.DateTime)))
}

func CheckboxComponentFunc(field *FieldContext, _ *web.EventContext) h.HTMLComponent {
	return FieldWithHint(field, VCheckbox().
		Attr(web.VField(field.FormKey, field.Value().(bool))...).
		Density(DensityCompact).
		Label(field.InputLabel()).
		ErrorMessages(field.Errors...).
		Disabled(field.ReadOnly))
}

func CheckboxReadonlyComponentFunc(field *FieldContext, _ *web.EventContext) h.HTMLComponent {
	if zeroer.IsZero(field.Value()) {
		return nil
	}
	return FormFieldComponentWrapper(VChip(h.Text(field.Label)).PrependIcon("mdi-check"))
}

func SwitchComponentFunc(field *FieldContext, _ *web.EventContext) h.HTMLComponent {
	return FieldWithHint(field, VSwitch().
		Attr(web.VField(field.FormKey, field.Value().(bool))...).
		Label(field.InputLabel()).
		ErrorMessages(field.Errors...).
		Disabled(field.ReadOnly))
}

func NumberComponentFunc(field *FieldContext, _ *web.EventContext) h.HTMLComponent {
	return FieldWithHint(field, VTextField().
		Type("number").
		Variant(FieldVariantUnderlined).
		Attr(web.VField(field.FormKey, field.StringValue())...).
		Label(field.InputLabel()).
		ErrorMessages(field.Errors...).
		Disabled(field.ReadOnly))
}

// timeFieldValue is the instant of a time field, nil when zero.
func timeFieldValue(field *FieldContext) *time.Time {
	switch vt := field.Value().(type) {
	case nil:
		return nil
	case time.Time:
		if !vt.IsZero() {
			return &vt
		}
	case *time.Time:
		if vt != nil && !vt.IsZero() {
			return vt
		}
	default:
		panic(fmt.Sprintf("unknown time type: %T\n", vt))
	}
	return nil
}

// defaultNowOf is now in the admin's time zone for a new record's empty
// field DefaultNow with no error; nil otherwise.
func defaultNowOf(field *FieldContext, ctx *web.EventContext) *time.Time {
	// a new record: its global mode (a form of an action draws its fields
	// NEW, EDIT)
	novo := len(field.Mode) > 0 && (field.Mode.Global().Has(NEW) || field.Mode.Dot().Has(NEW))
	if field.Field == nil || !field.Field.defaultNow || !novo || len(field.Errors) > 0 {
		return nil
	}
	var p *Builder
	if field.ModelInfo != nil && field.ModelInfo.mb != nil {
		p = field.ModelInfo.mb.p
	}
	now := p.Now().In(TimeLocationOf(ctx))
	return &now
}

// DateTimeComponentFunc is the input of an instant, in the time zone of the
// admin (TimeLocationOf).
func DateTimeComponentFunc(field *FieldContext, ctx *web.EventContext) h.HTMLComponent {
	msgr := i18n.MustGetModuleMessages(ctx.Context(), CoreI18nModuleKey, Messages_en_US).(*Messages)
	val := ""
	if t := timeFieldValue(field); t != nil {
		val = t.In(TimeLocationOf(ctx)).Format("2006-01-02 15:04")
	} else if now := defaultNowOf(field, ctx); now != nil {
		val = now.Format("2006-01-02 15:04")
	}
	return vx.VXDateTimePicker().
		Label(field.InputLabel()).
		Attr(web.VField(field.FormKey, val)...).
		Value(val).
		TimePickerProps(vx.TimePickerProps{
			Format:     "24hr",
			Scrollable: true,
		}).
		Hint(field.GetOrLoadHint()).
		PersistentHint(true).
		ErrorMessages(field.Errors...).
		Disabled(field.ReadOnly).
		DialogWidth(640).
		ClearText(msgr.Clear).
		OkText(msgr.OK)
}

// DateTimeReadonlyComponentFunc shows an instant in the time zone of the
// admin.
func DateTimeReadonlyComponentFunc(field *FieldContext, ctx *web.EventContext) h.HTMLComponent {
	t := timeFieldValue(field)
	if t == nil {
		return nil
	}
	msgr := i18n.MustGetModuleMessages(ctx.Context(), CoreI18nModuleKey, Messages_en_US).(*Messages)
	return vx.VXReadonlyField().
		Label(field.InputLabel()).
		Value(t.In(TimeLocationOf(ctx)).Format(msgr.TimeFormats.DateTime))
}

// DateTimeComponentFuncSetter reads an instant typed in the time zone of the
// admin, stored in UTC.
func DateTimeComponentFuncSetter(obj interface{}, field *FieldContext, ctx *web.EventContext) (err error) {
	v := ctx.R.Form.Get(field.FormKey)
	if v == "" {
		return reflectutils.Set(obj, field.Name, nil)
	}
	t, err := time.ParseInLocation("2006-01-02 15:04", v, TimeLocationOf(ctx))
	if err != nil {
		return err
	}
	return reflectutils.Set(obj, field.Name, t.UTC())
}

// DateComponentFunc is the input of a day (a date with no time of day — a
// due date): no time zone, the day as stored.
func DateComponentFunc(field *FieldContext, ctx *web.EventContext) h.HTMLComponent {
	val := ""
	if t := timeFieldValue(field); t != nil {
		val = t.UTC().Format("2006-01-02")
	} else if now := defaultNowOf(field, ctx); now != nil {
		// today of the admin's time zone
		val = now.Format("2006-01-02")
	}
	return FieldWithHint(field, VTextField().
		Type("date").
		Variant(FieldVariantUnderlined).
		Attr(web.VField(field.FormKey, val)...).
		Label(field.InputLabel()).
		ErrorMessages(field.Errors...).
		Disabled(field.ReadOnly))
}

// DateReadonlyComponentFunc shows a day: no time zone.
func DateReadonlyComponentFunc(field *FieldContext, ctx *web.EventContext) h.HTMLComponent {
	t := timeFieldValue(field)
	if t == nil {
		return nil
	}
	msgr := i18n.MustGetModuleMessages(ctx.Context(), CoreI18nModuleKey, Messages_en_US).(*Messages)
	layout := msgr.TimeFormats.Date
	if layout == "" {
		layout = "2006-01-02"
	}
	return vx.VXReadonlyField().
		Label(field.InputLabel()).
		Value(t.UTC().Format(layout))
}

// TDDateComponentFunc is the cell of a day: no time zone.
func TDDateComponentFunc(field *FieldContext, ctx *web.EventContext) h.HTMLComponent {
	t := timeFieldValue(field)
	if t == nil {
		return h.Td()
	}
	msgr := i18n.MustGetModuleMessages(ctx.Context(), CoreI18nModuleKey, Messages_en_US).(*Messages)
	layout := msgr.TimeFormats.Date
	if layout == "" {
		layout = "2006-01-02"
	}
	return h.Td(h.Text(t.UTC().Format(layout)))
}

// DateComponentFuncSetter reads a day, stored at midnight UTC.
func DateComponentFuncSetter(obj interface{}, field *FieldContext, ctx *web.EventContext) (err error) {
	v := ctx.R.Form.Get(field.FormKey)
	if v == "" {
		return reflectutils.Set(obj, field.Name, nil)
	}
	t, err := time.ParseInLocation("2006-01-02", v, time.UTC)
	if err != nil {
		return err
	}
	return reflectutils.Set(obj, field.Name, t)
}

func TextFieldComponentFunc(field *FieldContext, _ *web.EventContext) h.HTMLComponent {
	return FieldWithHint(field, VTextField().
		Type("text").
		Variant(FieldVariantUnderlined).
		Attr(web.VField(field.FormKey, field.StringValue())...).
		Label(field.InputLabel()).
		ErrorMessages(field.Errors...).
		Disabled(field.ReadOnly))
}

func LongTextFieldComponentFunc(field *FieldContext, _ *web.EventContext) *VTextareaBuilder {
	return FieldWithHint(field, VTextarea().
		Type("text").
		Variant(FieldVariantUnderlined).
		Attr(web.VField(field.FormKey, field.StringValue())...).
		Label(field.InputLabel()).
		ErrorMessages(field.Errors...).
		Disabled(field.ReadOnly))
}

// IconFieldComponentFunc is the field of an icon's name (mdi-…): the icon
// shown, chosen in a dialog that searches the icons of the font by name
// (vx-icon-input). In a detail, the icon and its name (AsIcon).
func IconFieldComponentFunc(field *FieldContext, _ *web.EventContext) h.HTMLComponent {
	return FieldWithHint(field, vx.VXIconInput().
		Variant(FieldVariantUnderlined).
		Attr(web.VField(field.FormKey, field.StringValue())...).
		Label(field.InputLabel()).
		ErrorMessages(field.Errors...).
		Disabled(field.ReadOnly))
}

// iconViewComponentFunc is an icon's name read: the icon, then its name —
// as text (v-pre: a value is never a Vue template).
func iconViewComponentFunc(field *FieldContext, _ *web.EventContext) h.HTMLComponent {
	name := field.StringValue()
	var c h.HTMLComponent = h.Text("-")
	if name != "" {
		c = h.Span("").Children(VIcon(name).Size(SizeSmall).Class("me-1"), h.Span(name).Attr("v-pre", true)).
			Class("d-inline-flex align-center")
	}
	return vx.VXReadonlyField(c).Label(field.Label)
}

// iconNameRe is the name of an icon of the font (mdi-…).
var iconNameRe = regexp.MustCompile(`^mdi-[a-z0-9]+(-[a-z0-9]+)*$`)

// validIconName refuses a value of a field of an icon that is not the name
// of one (empty: none, taken).
func validIconName(field *FieldContext) (verr web.ValidationErrors) {
	if v := field.StringValue(); v != "" && !iconNameRe.MatchString(v) {
		verr.FieldError(field.FormKey, MustGetMessages(field.EventContext.Context()).ErrIconName)
	}
	return
}

// AsIcon makes the field (of a string) an icon's name: chosen in the dialog
// of the icons (IconFieldComponentFunc) — in a detail or a listing (the mode
// it is drawn in, not the builder's: an editing's has the detail's too), the
// icon shown —, a value that is not the name of one refused (ErrIconName).
func (f *FieldBuilder) AsIcon() *FieldBuilder {
	return f.ComponentFunc(IconComponentFunc).Validator(FieldValidatorFunc(validIconName))
}

// IconComponentFunc is an icon's name: chosen in a form
// (IconFieldComponentFunc), shown in a detail or a listing.
func IconComponentFunc(field *FieldContext, ctx *web.EventContext) h.HTMLComponent {
	if field.Mode.Dot().HasAny(DETAIL, LIST) {
		return iconViewComponentFunc(field, ctx)
	}
	return IconFieldComponentFunc(field, ctx)
}

func (f *FieldBuilder) AsSlice() *FieldBuilder {
	f.ComponentFunc(WriteSortableTextSliceFieldComponentFuncWraper()).SetterFunc(func(obj interface{}, field *FieldContext, ctx *web.EventContext) (err error) {
		return reflectutils.Set(obj, field.Name, ctx.FormSliceValues(field.FormKey))
	})
	return f
}

func RuneFieldComponentFunc(field *FieldContext, _ *web.EventContext) h.HTMLComponent {
	if r, ok := field.Value().(rune); ok {
		if r == 0 {
			field.ValueOverride = ""
		} else {
			field.ValueOverride = string(r)
		}
	}

	if field.ReadOnly {
		return ReadonlyComponentFunc(field, nil)
	}
	return TextFieldComponentFunc(field, nil).(*VTextFieldBuilder).MaxLength(1)
}

func ReadonlyComponentFunc(field *FieldContext, _ *web.EventContext) h.HTMLComponent {
	// A zero value has nothing to show on a read-only view: omit the field's row
	// entirely (a nil component drops it). This already dropped empty strings —
	// the zero value of a string — and now covers every zero value the same way
	// (a 0 number, a zero time), instead of printing "0".
	if zeroer.IsZero(field.Value()) {
		return nil
	}
	if v := field.StringValue(); len(v) > 0 {
		return vx.VXReadonlyField().
			Label(field.InputLabel()).
			Value(v)
	}
	return nil
}

func FileFieldComponentFunc(field *FieldContext, _ *web.EventContext) h.HTMLComponent {
	return FieldWithHint(field, VFileInput().
		Variant(FieldVariantUnderlined).
		Attr(web.VField(field.FormKey, "")...).
		Label(field.InputLabel()).
		ErrorMessages(field.Errors...).
		Disabled(field.ReadOnly))
}

// PasswordFieldComponentFunc is a password being set (a new one, an
// account's): autocomplete "new-password", so the browser never fills it
// with a password it saved — the admin's own login.
func PasswordFieldComponentFunc(field *FieldContext, ctx *web.EventContext) h.HTMLComponent {
	return PasswordFieldComponentFuncAutocomplete("new-password")(field, ctx)
}

// PasswordFieldComponentFuncAutocomplete is the password field with the
// autocomplete given: "current-password" for the password one already has
// (the browser may fill it), "new-password" for one being set.
func PasswordFieldComponentFuncAutocomplete(autocomplete string) FieldComponentFunc {
	return func(field *FieldContext, ctx *web.EventContext) h.HTMLComponent {
		if field.ReadOnly {
			v := field.StringValue()
			if v == "" {
				return nil
			}
			field.ValueOverride = "***"
			return ReadonlyComponentFunc(field, nil)
		}
		return vue.FormField(
			FieldWithHint(field, VTextField().
				Variant(FieldVariantUnderlined).
				Label(field.InputLabel()).
				ErrorMessages(field.Errors...).
				Attr("autocomplete", autocomplete).
				Attr(":append-inner-icon", []byte(`visible.v ? "mdi-eye-off" : "mdi-eye"`)).
				Attr(`:type`, []byte(`visible.v ? "text" : "password"`)).
				Attr("v-model", "fieldValue.value").
				PrependInnerIcon("mdi-lock-outline").
				Attr(`@click:append-inner`, []byte(`visible.v = !visible.v`))),
		).Value(field.FormKey, field.Value()).
			ScopeVar("visible", `{v:false}`)
	}
}

func EditorJSComponentFunc(field *FieldContext, _ *web.EventContext) h.HTMLComponent {
	if mode := field.Mode.Dot(); mode.HasAny(EDIT, NEW) {
		return EditorJSComponentWriteFunc(field, nil)
	} else if mode.Has(LIST) {
		s, _ := field.Value().(string)
		var (
			comp h.HTMLComponent
			err  error
		)
		if s, err = editorjs.Htmlify(s); err != nil {
			comp = h.Div(inert.Text(err.Error())).Class("text-error")
		} else {
			comp = inert.HTML(inert.Rich(s))
		}
		return h.Td(comp)
	}
	return EditorJSComponentReadFunc(field, nil)
}

func EditorJSComponentReadFunc(field *FieldContext, _ *web.EventContext) h.HTMLComponent {
	v := field.Value()
	if v == nil {
		return nil
	}

	s, _ := v.(string)

	var (
		comp h.HTMLComponent
		err  error
	)

	if len(s) > 0 && s[0] == '<' {
		comp = inert.HTML(inert.Rich(s))
	} else if s, err = editorjs.Htmlify(s); err != nil {
		comp = h.Div(inert.Text(err.Error())).Class("text-error")
	} else {
		comp = inert.HTML(inert.Rich(s))
	}

	return h.HTMLComponents{
		h.Div(
			h.Label(field.InputLabel()),
		),
		VCard(
			VCardText(comp).Class("editorjs-body"),
		).MaxHeight(700).Class("overflow-auto"),
	}
}

func EditorJSComponentWriteFunc(field *FieldContext, _ *web.EventContext) h.HTMLComponent {
	s, _ := field.Value().(string)
	_, err := editorjs.Parse([]byte(s))
	return vx.EditorJS().Label(field.InputLabel()).FormField(field.FormKey, field.Value().(string)).Errors(err)
}

func FieldWithHint[C h.TagGetter](field *FieldContext, comp C) C {
	if field.Density != "" {
		comp.GetHTMLTagBuilder().Attr("density", field.Density)
	}
	if field.MustInput {
		// bare input for a table cell: hide the details area only while there is
		// nothing to show there — keep it (so the error renders) when the field
		// has errors.
		if len(field.Errors) == 0 {
			comp.GetHTMLTagBuilder().Attr("hide-details", true)
		}
		return comp
	}
	field.CheckHint()
	if len(field.Hint) > 0 {
		tag := comp.GetHTMLTagBuilder()
		tag.Attr("hint", field.Hint, "persistent-hint", true)
	}
	return comp
}
