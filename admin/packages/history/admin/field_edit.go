package admin

import (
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
	vx "github.com/go-rvq/rvq/x/ui/vuetifyx"
)

// The side of the record after a revert, edited by the input of each value: what
// the form of the record says of it (presets.PathNode), drawn by the component of
// its mode REVERT. What an input says is the text of the field
// ("edited.<field>"), as typed in the merge view; one of the form has its own
// keys, sent as they are ("pending.<field>") and read by its setter.

const pendingPrefix = "pending."

// keptPrefix is of the fields not chosen in the preview ("kept.<field>"): they
// stay as they are.
const keptPrefix = "kept."

// node is the value f of a side as the record says it, in mode (DETAIL, EDIT):
// its words, how it is drawn; nil, no field says it.
func (c *fieldsCompare) node(side compareSide, f string, mode presets.FieldMode) *presets.PathNode {
	if side.obj == nil || c.mh.mb == nil {
		return nil
	}
	fbs := []*presets.FieldsBuilder{c.mh.formOf(f)}
	if mode == presets.DETAIL && c.mh.mb.HasDetailing() {
		fbs = []*presets.FieldsBuilder{&c.mh.mb.Detailing().FieldsBuilder, fbs[0]}
	}
	var found *presets.PathNode
	for i, fb := range fbs {
		key := fmt.Sprintf("%p|%d|%d", side.obj, mode, i)
		if fb == &c.mh.mb.Diffing().FieldsBuilder {
			key += "|diffing"
		}
		root := c.roots[key]
		if root == nil {
			root = c.mh.recordNode(fb, side.obj, mode, c.recordKey, c.ctx)
			if c.roots == nil {
				c.roots = map[string]*presets.PathNode{}
			}
			c.roots[key] = root
		}
		if n := root.At(f); n != nil {
			if n.Detail != nil || n.Editor != nil {
				return n
			}
			if found == nil {
				found = n
			}
		}
	}
	return found
}

// formNode is the value f as the form of the record has it: of the side after,
// else of the one before; nil, it has none.
func (c *fieldsCompare) formNode(f string) *presets.PathNode {
	n := c.node(c.right, f, presets.EDIT)
	if n == nil || n.Absent {
		if l := c.node(c.left, f, presets.EDIT); l != nil && !l.Absent {
			return l
		}
	}
	return n
}

// dynamic says f is a value inside a field with a form of its own
// (presets.PathOpener), read by it.
func (c *fieldsCompare) dynamic(f string) bool {
	n := c.formNode(f)
	return n != nil && n.Read != nil
}

// shown is the value f of a side as the form of its field shows it, as text;
// "" none is said, nor has it a default.
func (c *fieldsCompare) shown(side compareSide, f string) string {
	if s := c.start(side, f); s != "{}" && s != "[]" && s != `""` {
		return s
	}
	return ""
}

// start is the value f of a side as the form of its field starts with it: as
// shown, and of a record or a list with nothing an empty one — its inputs are
// bound to what is in it.
func (c *fieldsCompare) start(side compareSide, f string) string {
	n := c.node(side, f, presets.EDIT)
	if n == nil || n.Shown == nil {
		return ""
	}
	if raw, err := json.Marshal(n.Shown()); err == nil && string(raw) != "null" {
		return string(raw)
	}
	return ""
}

// absent says the side has nothing in the field f, nor a default of it.
func (c *fieldsCompare) absent(side compareSide, f string) bool {
	if c.mh.groupAt(f) != nil {
		// a rule that says nothing is one: of everyone
		_, said := navigateRaw(side.snap, f)
		return !said
	}
	return c.empty(side, f) && c.shown(side, f) == ""
}

// fieldDiff are the two versions of f, as l and r (a side's detail) show them,
// for the component of its mode; key, where what is edited is kept.
func (c *fieldsCompare) fieldDiff(f, key string, l, r h.HTMLComponent) *presets.FieldDiff {
	language := c.language(f)
	t, _ := snapType(c.mh.mb.NewModel(), f)
	side := func(s compareSide, comp h.HTMLComponent, mode presets.FieldMode) presets.DiffSide {
		raw, _ := navigateRaw(s.snap, f)
		return presets.DiffSide{
			Label: s.label, Value: presets.DiffValue{Raw: raw, Type: t}, Node: c.node(s, f, mode),
			Text: c.text(s.snap, f, language), Shown: c.start(s, f), Absent: c.absent(s, f),
			Detail: func() h.HTMLComponent {
				if s := c.drawn(comp, s, f); s != "" {
					return h.RawHTML(s)
				}
				return nil
			},
		}
	}
	d := &presets.FieldDiff{
		Path: f, Key: key, IsText: c.isText(f), Lines: c.mh.IsHTML(f),
		TakeOld: c.msgr.KeepCurrent, TakeCurrent: c.msgr.AcceptReverted,
		TakePart: c.msgr.RevertPart, TakeAllOld: c.msgr.KeepAllCurrent, TakeAllCurrent: c.msgr.RestoreRevision,
		Old: side(c.left, l, presets.DETAIL), Current: side(c.right, r, presets.DETAIL),
	}
	if key != "" {
		d.Keep = keptPrefix + f
		d.Current.Node = c.formInput(f)
		d.Submit = func(b *vx.VXFieldEditBuilder) {
			b.Submit(pendingPrefix+f, c.viewEventIn("{form, state}", f).Query("set", "1").Go(), c.viewEvent(f).Go())
		}
		// (as its own field: its text the one it is compared by)
		d.Old.Text, d.Current.Text = c.text(c.left.snap, f, language), c.text(c.right.snap, f, language)
	}
	return d
}

// diffComponent draws d by the component of its value in mode: its field's, or
// of the value inside it; else its type's.
func (c *fieldsCompare) diffComponent(d *presets.FieldDiff, mode presets.FieldMode) h.HTMLComponent {
	n := c.formNode(d.Path)
	if n == nil {
		n = c.node(c.right, d.Path, presets.DETAIL)
	}
	var draw presets.FieldComponentFunc
	if n != nil && n.Diff != nil {
		draw = n.Diff(mode)
	}
	if draw == nil {
		if draw = c.mh.mb.Builder().DiffComponent(d.Current.Value.Type, mode); c.mh.fieldDiffers[d.Path] != nil {
			// drawn by the function it was given
			draw = presets.ValueDiffComponentFunc
		}
	}
	pctx := detailRequestCtx(c.ctx, c.mh.recordHref(c.recordKey, c.ctx))
	field := &presets.FieldContext{Name: d.Path[strings.LastIndex(d.Path, ".")+1:], Obj: c.right.obj, ModelInfo: c.mh.mb.Info()}
	if n != nil && n.Field != nil {
		own := *n.Field
		field = &own
	}
	field.Mode, field.EventContext, field.Diff = presets.FieldModeStack{mode}, pctx, d
	// named by what shows it already
	field.Label, field.Hint, field.HiddenLabel, field.HiddenHint = "", "", true, true
	return draw(field, pctx)
}

// readEdited is raw, what the input of f says, as its field keeps it; nil, none.
func (c *fieldsCompare) readEdited(f string, raw json.RawMessage) (json.RawMessage, error) {
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil, err
	}
	if n := c.formNode(f); n != nil && n.Read != nil {
		var err error
		if value, err = n.Read(value); err != nil {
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
	kept, out := keptParam(ctx), map[string]string{}
	for k, vs := range ctx.R.Form {
		if f, ok := strings.CutPrefix(k, pendingPrefix); ok && f != "" && len(vs) > 0 && !kept[f] {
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
	verr := c.mh.formOf(f).Only(c.formFields(f)...).Unmarshal(nil, obj, c.mh.mb.Info(), false, &ctx)
	if verr.HaveErrors() {
		return "", &verr
	}
	snap, _, err := c.mh.snapshot(obj)
	if err != nil {
		return "", err
	}
	snap = c.mh.fold(snap)
	return c.text(snap, f, c.language(f)), nil
}

// formFields are the fields of the form that read the value f: the one it is in,
// and of an ID the record's.
func (c *fieldsCompare) formFields(f string) []any {
	fb := c.mh.formOf(f)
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

// fieldEdit is the field f with its old value and the input it is written with,
// by the component of its mode REVERT; nil, it is written as text.
func (c *fieldsCompare) fieldEdit(f string) h.HTMLComponent {
	if _, ok := c.mh.fieldCodecs[f]; ok || c.isCode(f) || c.mh.IsHTML(f) {
		return nil
	}
	if !c.dynamic(f) && c.mh.groupAt(f) == nil {
		for at := f; ; at = at[:strings.LastIndex(at, ".")] {
			if c.mh.fieldDiffers[at] != nil {
				return nil
			}
			if !strings.Contains(at, ".") {
				break
			}
		}
		if t, ok := snapType(c.mh.mb.NewModel(), f); !ok || !plainType(t) {
			return nil
		}
	}
	l, r, _ := c.detail(f)
	return c.diffComponent(c.fieldDiff(f, editedPrefix+f, l, r), presets.REVERT)
}

// formInput is what of the form writes the value f: its field, or of an ID the
// one of its record; nil, none does.
func (c *fieldsCompare) formInput(f string) *presets.PathNode {
	if n := c.formNode(f); n != nil && n.Read != nil {
		return n
	}
	for _, at := range []string{f, recordField(f)} {
		if at == "" {
			continue
		}
		if n := c.node(c.right, at, presets.EDIT); n != nil && n.Editor != nil && !blankHTML(c.html(n.Editor(presets.DiffBind))) {
			return n
		}
	}
	return nil
}

// hasInput says the form writes the value f alone.
func (c *fieldsCompare) hasInput(f string) bool {
	t, ok := snapType(c.mh.mb.NewModel(), f)
	return ok && (plainType(t) || c.mh.groupAt(f) != nil) && c.formInput(f) != nil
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

// isText says the value of the field f is a text, as rawOf reads it.
func (c *fieldsCompare) isText(f string) bool {
	if c.dynamic(f) {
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
