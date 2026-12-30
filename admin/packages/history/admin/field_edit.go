package admin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"net/url"
	"reflect"
	"strings"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/web"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
	vx "github.com/go-rvq/rvq/x/ui/vuetifyx"
)

// The side of the record after a revert, edited by the input of each field: the
// one of the form of the record (an icon picker, a select, a switch), one the
// field gives (FieldEditor: a value inside it), or one of the type of a part of
// it (presets FieldBuilder.Parts). What an input says is the text of the field
// ("edited.<field>"), as typed in the merge view; the input of the form has its
// own keys, sent as they are ("pending.<field>") and read by its setter.

const pendingPrefix = "pending."

// FieldEditorInput is what draws the input of a value: the one at Path inside
// the field Field of the record Obj, bound to the JavaScript expression Bind.
type FieldEditorInput struct {
	Field, Path string
	Obj         any
	Bind        string
	Ctx         *web.EventContext
}

// FieldEditorFunc draws the input of a value (nil: it is written as text).
type FieldEditorFunc func(in *FieldEditorInput) h.HTMLComponent

// FieldReaderFunc is the value as the field keeps it of what its input says, as
// JSON gives it (nil, none); the error says what is wrong with it.
type FieldReaderFunc func(in *FieldEditorInput, value any) (any, error)

// FieldEditor is how the values inside a field are edited (ModelHistory
// FieldEditor).
type FieldEditor struct {
	// Draw draws the input of a value — of all of the field, its Path "".
	Draw FieldEditorFunc
	// Read reads what it says; nil, as it is
	Read FieldReaderFunc
	// Shown is the value as its form shows it: what the record does not say, the
	// default (nil, none); a nil func, as it is
	Shown func(in *FieldEditorInput) any
}

// FieldEditor gives the inputs of the values inside a field that is compared by
// them (FieldDiffHandler, FieldSubPaths): the side after a revert is edited by
// them.
func (mh *ModelHistory) FieldEditor(field string, e FieldEditor) *ModelHistory {
	mh.fieldEditors[field] = e
	return mh
}

// FieldParts gives the parts of a field with no builder that says them
// (presets FieldBuilder.Parts): one edited elsewhere.
func (mh *ModelHistory) FieldParts(field string, parts func(ctx context.Context) []presets.FieldPart) *ModelHistory {
	mh.parts[field] = parts
	return mh
}

// editorOf is the editor (FieldEditor) of the value f, and the field it is of;
// "" it has none.
func (mh *ModelHistory) editorOf(f string) (at string, e FieldEditor) {
	for at = f; ; at = at[:strings.LastIndex(at, ".")] {
		if e, ok := mh.fieldEditors[at]; ok {
			return at, e
		}
		if !strings.Contains(at, ".") {
			return "", e
		}
	}
}

// edited says the value f is one of a field of a FieldEditor, or that field
// when it is edited whole.
func (c *fieldsCompare) edited(f string) bool {
	at, e := c.mh.editorOf(f)
	return at != "" && (at != f || e.Draw(c.editorInput(at, f)) != nil)
}

// shown is the value f of a side as the form of its field shows it, as text;
// "" none is said, nor has it a default.
func (c *fieldsCompare) shown(side compareSide, f string) string {
	at, e := c.mh.editorOf(f)
	if at == "" || e.Shown == nil || side.obj == nil {
		return ""
	}
	in := c.editorInput(at, f)
	in.Obj = side.obj
	raw, err := json.Marshal(e.Shown(in))
	if s := string(raw); err == nil && s != "null" && s != "{}" && s != "[]" && s != `""` {
		return s
	}
	return ""
}

// absent says the side has nothing in the field f, nor a default of it.
func (c *fieldsCompare) absent(side compareSide, f string) bool {
	return c.empty(side, f) && c.shown(side, f) == ""
}

// editorInput is what the editor of the field at draws, or reads, f by.
func (c *fieldsCompare) editorInput(at, f string) *FieldEditorInput {
	obj := c.right.obj
	if c.empty(c.right, f) {
		obj = c.left.obj
	}
	return &FieldEditorInput{Field: at, Path: strings.TrimPrefix(f[len(at):], "."), Obj: obj, Bind: "field.value",
		Ctx: detailRequestCtx(c.ctx, c.mh.mb.Info().DetailingHref(c.recordKey))}
}

// readEdited is raw, what the input of f says, as its field keeps it; nil, none.
func (c *fieldsCompare) readEdited(f string, raw json.RawMessage) (json.RawMessage, error) {
	at, e := c.mh.editorOf(f)
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil, err
	}
	if e.Read != nil {
		var err error
		if value, err = e.Read(c.editorInput(at, f), value); err != nil {
			return nil, err
		}
	}
	if value == nil {
		return nil, nil
	}
	return json.Marshal(value)
}

// pendingParam are the fields whose inputs were changed and not yet read, by
// their values (JSON, by the keys of the form).
func pendingParam(ctx *web.EventContext) map[string]string {
	_ = ctx.R.FormValue("")
	out := map[string]string{}
	for k, vs := range ctx.R.Form {
		if f, ok := strings.CutPrefix(k, pendingPrefix); ok && f != "" && len(vs) > 0 {
			out[f] = vs[len(vs)-1]
		}
	}
	return out
}

// pendingTexts adds to edits the texts of the fields whose inputs were changed
// and not yet read; those that could not be are in the errors.
func (c *fieldsCompare) pendingTexts(edits map[string]string, ctx *web.EventContext) error {
	var out web.ValidationErrors
	for f, raw := range pendingParam(ctx) {
		text, err := c.formText(f, raw, edits)
		var verr *web.ValidationErrors
		switch {
		case err == nil:
			edits[f] = text
		case errors.As(err, &verr):
			out.Merge(*verr)
		default:
			return err
		}
	}
	if out.HaveErrors() {
		return &out
	}
	return nil
}

// formText is the text of the field f as its setter reads the values of its
// input, raw.
func (c *fieldsCompare) formText(f, raw string, edits map[string]string) (string, error) {
	if !c.editable(f) {
		return "", fmt.Errorf("history: the field %q can not be edited", f)
	}
	form, err := formValues(raw)
	if err != nil {
		return "", err
	}
	// only what is its own
	for k := range form {
		if k != f && !strings.HasPrefix(k, f+".") && !strings.HasPrefix(k, f+"[") {
			delete(form, k)
		}
	}
	now, err := c.withEdits(edits)
	if err != nil {
		return "", err
	}
	obj := now.right.obj
	if len(edits) == 0 {
		// (the record of the comparison is not to be written)
		if now, err = c.withEdits(nil); err != nil {
			return "", err
		}
		obj = now.right.obj
	}
	ctx := *c.ctx
	ctx.R = c.ctx.R.Clone(c.ctx.R.Context())
	ctx.R.Form, ctx.R.PostForm = form, form
	ctx.R.MultipartForm = &multipart.Form{Value: form}
	verr := c.mh.mb.Editing().FieldsBuilder.Only(c.formFields(f)...).Unmarshal(nil, obj, c.mh.mb.Info(), false, &ctx)
	if verr.HaveErrors() {
		return "", &verr
	}
	snap, _, err := c.mh.snapshot(obj)
	if err != nil {
		return "", err
	}
	return c.text(snap, f, c.language(f)), nil
}

// formFields are the fields of the form that read the value f: the one it is in,
// and of an ID the record's.
func (c *fieldsCompare) formFields(f string) []any {
	fb := &c.mh.mb.Editing().FieldsBuilder
	var out []any
	if fb.HasField(topField(f)) {
		out = append(out, topField(f))
	}
	if r := topField(recordField(f)); r != "" && r != topField(f) && fb.HasField(r) {
		out = append(out, r)
	}
	return out
}

// formValues are the values of an input (a JSON object, by key) as a form sends
// them.
func formValues(raw string) (url.Values, error) {
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.UseNumber()
	var m map[string]any
	if err := dec.Decode(&m); err != nil {
		return nil, err
	}
	one := func(x any) string {
		switch x := x.(type) {
		case nil:
			return ""
		case string:
			return unixLines(x)
		case map[string]any, []any:
			b, _ := json.Marshal(x)
			return string(b)
		}
		return fmt.Sprint(x)
	}
	out := url.Values{}
	for k, x := range m {
		if list, ok := x.([]any); ok {
			for _, it := range list {
				out.Add(k, one(it))
			}
			continue
		}
		out.Set(k, one(x))
	}
	return out, nil
}

// fieldEdit is the field f with its old value and the input it is written
// with; nil, it is written as text.
func (c *fieldsCompare) fieldEdit(f string) h.HTMLComponent {
	if _, ok := c.mh.fieldCodecs[f]; ok || c.isCode(f) || c.mh.IsHTML(f) {
		return nil
	}
	const bind = "field.value"
	if at, e := c.mh.editorOf(f); at != "" {
		if input := e.Draw(c.editorInput(at, f)); input != nil {
			return c.editedBy(f, input)
		}
		return nil
	}
	for at := f; ; at = at[:strings.LastIndex(at, ".")] {
		if c.mh.fieldDiffers[at] != nil {
			return nil
		}
		if !strings.Contains(at, ".") {
			break
		}
	}
	t, ok := snapType(c.mh.mb.NewModel(), f)
	if !ok || !plainType(t) {
		return nil
	}
	input := c.formInput(f)
	if input != nil {
		return c.editedBy(f, input).Submit(pendingPrefix+f,
			c.viewEventIn("{form, state}", f).Query("set", "1").Go(), c.viewEvent(f).Go())
	}
	part := partOf(c.mh.mb, strings.Split(f, "."), c.ctx)
	if part == nil {
		// drawn by nothing: a switch, a number say theirs better than a text
		el := t
		for el.Kind() == reflect.Pointer {
			el = el.Elem()
		}
		if el.Kind() != reflect.Bool && (el.Kind() < reflect.Int || el.Kind() > reflect.Float64) {
			return nil
		}
		part = &presets.FieldPart{}
	}
	return c.editedBy(f, partInput(part, t, bind))
}

// formInput is the input of the form that writes the value f: its field's, or of
// an ID the one of its record; nil, none does.
func (c *fieldsCompare) formInput(f string) h.HTMLComponent {
	pctx := detailRequestCtx(c.ctx, c.mh.mb.Info().DetailingHref(c.recordKey))
	for _, at := range []string{f, recordField(f)} {
		if at == "" {
			continue
		}
		input := c.mh.mb.Editing().PathComponent(&presets.ToComponentOptions{OmitErrors: true}, c.mh.mb.Info(), c.right.obj,
			strings.Split(at, "."), presets.FieldModeStack{presets.EDIT}, pctx, func(field *presets.FieldContext) {
				field.HiddenLabel, field.HiddenHint = true, true
			})
		if renderHTML(input, pctx) != "" {
			return input
		}
	}
	return nil
}

// hasInput says the form writes the value f alone: by its input, or as a part
// of a field.
func (c *fieldsCompare) hasInput(f string) bool {
	t, ok := snapType(c.mh.mb.NewModel(), f)
	return ok && plainType(t) && (partOf(c.mh.mb, strings.Split(f, "."), c.ctx) != nil || c.formInput(f) != nil)
}

// recordField is the field of the record whose ID is the field f ("PageID":
// "Page"); "" when f is not named so.
func recordField(f string) string {
	r, ok := strings.CutSuffix(f, "ID")
	if !ok || r == "" || strings.HasSuffix(r, ".") {
		return ""
	}
	return r
}

// editedBy is the field f edited by input.
func (c *fieldsCompare) editedBy(f string, input h.HTMLComponent) *vx.VXFieldEditBuilder {
	language := c.language(f)
	var old h.HTMLComponent
	if !c.absent(c.left, f) {
		l, _, _ := c.detail(f)
		if s := c.drawn(l, c.left, f); s != "" {
			old = h.RawHTML(s)
		}
	}
	return vx.VXFieldEdit(old, input).
		Edited("form", editedPrefix+f).
		Texts(c.text(c.left.snap, f, language), c.text(c.right.snap, f, language), c.isText(f)).
		Shown(c.shown(c.left, f), c.shown(c.right, f)).
		Labels(c.left.label, c.right.label, c.msgr.KeepCurrent)
}

// isText says the value of the field f is a text, as rawOf reads it.
func (c *fieldsCompare) isText(f string) bool {
	if at, _ := c.mh.editorOf(f); at != "" {
		for _, s := range []string{c.shown(c.right, f), c.shown(c.left, f)} {
			if s != "" {
				return s[0] == '"'
			}
		}
	}
	if t, ok := snapType(c.mh.mb.NewModel(), f); ok {
		for t.Kind() == reflect.Pointer {
			t = t.Elem()
		}
		return t.Kind() == reflect.String
	}
	for _, side := range []compareSide{c.right, c.left} {
		if raw, ok := navigateRaw(side.snap, f); ok && len(raw) > 0 && string(raw) != "null" {
			return raw[0] == '"'
		}
	}
	return false
}

// plainType says a value of the type is one its input says whole: a text, a
// number, a switch, a time, an ID, a list of them.
func plainType(t reflect.Type) bool {
	for t.Kind() == reflect.Pointer || t.Kind() == reflect.Slice && t.Elem().Kind() != reflect.Uint8 {
		t = t.Elem()
	}
	switch t.Kind() {
	case reflect.String, reflect.Bool, reflect.Float32, reflect.Float64,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return true
	case reflect.Array:
		// a UUID
		return t.Len() == 16 && t.Elem().Kind() == reflect.Uint8
	}
	return t.String() == "time.Time"
}

// partInput is the input of a part of a field: a select of what it may be, else
// the one of its type.
func partInput(p *presets.FieldPart, t reflect.Type, bind string) h.HTMLComponent {
	var items []map[string]any
	if p.Items != nil {
		if items = p.Items(); items == nil {
			items = []map[string]any{}
		}
	}
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	switch {
	case t.Kind() == reflect.Slice:
		if items != nil {
			return v.VAutocomplete().Items(items).ItemTitle("title").ItemValue("value").Multiple(true).Chips(true).ClosableChips(true).
				Variant(v.FieldVariantUnderlined).Attr("v-model", bind)
		}
		return v.VCombobox().Multiple(true).Chips(true).ClosableChips(true).Variant(v.FieldVariantUnderlined).Attr("v-model", bind)
	case items != nil:
		return v.VSelect().Items(items).ItemTitle("title").ItemValue("value").Variant(v.FieldVariantUnderlined).Attr("v-model", bind)
	case t.Kind() == reflect.Bool:
		return v.VSwitch().Color("primary").Density(v.DensityCompact).HideDetails(true).Attr("v-model", bind)
	case t.Kind() >= reflect.Int && t.Kind() <= reflect.Float64:
		return v.VTextField().Type("number").Variant(v.FieldVariantUnderlined).Attr("v-model.number", bind)
	}
	return v.VTextField().Variant(v.FieldVariantUnderlined).Attr("v-model", bind)
}

// partWords is the value of a part of a field in words: the titles of what it
// may be; "" when it says none.
func partWords(p *presets.FieldPart, value json.RawMessage) string {
	if p.Items == nil {
		return ""
	}
	var x any
	if json.Unmarshal(value, &x) != nil || x == nil {
		return ""
	}
	list, ok := x.([]any)
	if !ok {
		list = []any{x}
	}
	titles := map[string]string{}
	for _, it := range p.Items() {
		titles[fmt.Sprint(it["value"])] = fmt.Sprint(it["title"])
	}
	var out []string
	for _, it := range list {
		s := fmt.Sprint(it)
		if t, ok := titles[s]; ok {
			s = t
		}
		out = append(out, s)
	}
	return strings.Join(out, ", ")
}
