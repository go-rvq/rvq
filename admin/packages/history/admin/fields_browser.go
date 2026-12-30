package admin

import (
	"bytes"
	"encoding/json"
	"github.com/go-rvq/rvq/web/zeroer"
	"html"
	"reflect"
	"regexp"
	"slices"
	"strings"

	h "github.com/go-rvq/htmlgo"
	histmodels "github.com/go-rvq/rvq/admin/packages/history/models"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/thirdpart/gorm/datatypes"
	"github.com/go-rvq/rvq/web"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
	vx "github.com/go-rvq/rvq/x/ui/vuetifyx"
)

// The fields of two versions of a record, compared as the files of a git are
// (vx-diff-browser): on the left the fields that changed, a structured one a
// folder of its own; on the right each one opened, its two values side by side
// — as the detail of the record draws them, as text (CodeMirror's merge view),
// merged, or to choose the changes to revert.

// compareSide is a version of the record: the label of its side, the record
// as of it and its values.
type compareSide struct {
	label string
	obj   any
	snap  map[string]json.RawMessage
}

// The views of a field compared.
const (
	viewText    = "text"    // its values as text, in the merge view
	viewDetail  = "detail"  // as the detail of the record draws them
	viewMerged  = "merged"  // one HTML, what was taken out and put in marked
	viewPartial = "partial" // the changes to revert chosen
)

// fieldEntry is a field that changed.
type fieldEntry struct {
	field string
	file  vx.DiffFile
	// views are its views but the text one, in order; start, the first shown
	views []fieldView
	start string
	// editor compares its values in the editor it is written in, instead of
	// the detail's (nil: it has none); key, where the page keeps what is edited
	editor func(key string) h.HTMLComponent
	// plain: a text and nothing else (plainText)
	plain bool
	// denied: of a revert, the user may not edit it — it is only compared —;
	// outside: the layout has it not
	denied, outside bool
}

type fieldView struct {
	name string
	body h.HTMLComponent
}

func (e *fieldEntry) has(name string) bool {
	return slices.ContainsFunc(e.views, func(w fieldView) bool { return w.name == name })
}

func (e *fieldEntry) view(name string) h.HTMLComponent {
	for _, w := range e.views {
		if w.name == name {
			return w.body
		}
	}
	return nil
}

// fieldsCompare compares the fields of two versions of a record.
type fieldsCompare struct {
	mh          *ModelHistory
	recordKey   string
	left, right compareSide
	ctx         *web.EventContext
	msgr        *Messages

	// mode is what the comparison is for (presets.COMPARE, presets.REVERT)
	mode   presets.FieldMode
	places map[string]fieldPlace
	// hidden are the fields that changed and the user may not read
	hidden []string

	labels map[string]string
	// roots are the records of the sides as their forms say them (node)
	roots map[string]*presets.PathNode
}

// maxComparedFields is how many fields inside one are told apart; past it the
// field is compared whole.
const maxComparedFields = 200

// entries are the fields of fields that changed, a structured one by the ones
// inside it that did.
func (c *fieldsCompare) entries(fields []string) []*fieldEntry {
	var out []*fieldEntry
	named, seen := map[string]bool{}, map[string]bool{}
	for _, f := range fields {
		if !c.differs(f) {
			continue
		}
		leaves := c.leaves(f)
		if len(leaves) > maxComparedFields {
			leaves = []string{f}
		}
		for _, leaf := range leaves {
			if seen[leaf] {
				// versioned by itself too, besides the field it is in
				continue
			}
			seen[leaf] = true
			if read, _ := c.mh.fieldAccess(c.left.obj, leaf, c.ctx); !read {
				c.hidden = append(c.hidden, leaf)
				continue
			}
			e := c.entry(leaf)
			if named[e.file.Path] {
				// the browser knows a file by its path: one of its own
				e.file.Path += " (" + leaf + ")"
			}
			named[e.file.Path] = true
			out = append(out, e)
		}
	}
	c.arrange(out)
	return out
}

// leaves are the paths of the values that changed in the field f: f itself
// when it is not told apart.
func (c *fieldsCompare) leaves(f string) []string {
	if !c.nests(f) {
		return []string{f}
	}
	l, r := rawObject(c.left.snap, f), rawObject(c.right.snap, f)
	if l == nil || r == nil {
		return []string{f}
	}
	var out []string
	for _, k := range sortedUnionKeys(l, r) {
		if k == "" || strings.ContainsAny(k, ".[]") {
			if bytes.Equal(l[k], r[k]) {
				continue
			}
			// a key a path cannot say
			return []string{f}
		}
		if p := f + "." + k; c.differs(p) {
			out = append(out, c.leaves(p)...)
		}
	}
	if len(out) == 0 && (l == nil || r == nil) {
		return []string{f}
	}
	// (nothing in it differs: what one says is the default of the other)
	return out
}

// rawObject is the value of the field f as an object (nil: it is none).
func rawObject(m map[string]json.RawMessage, f string) (o map[string]json.RawMessage) {
	if raw, ok := navigateRaw(m, f); ok && json.Unmarshal(raw, &o) != nil {
		return nil
	}
	return
}

// nests says the value of the field f is told apart by what is inside it: not
// a record chosen, a value of its own (a time, a media box), one read as a
// text (its codec), nor one compared by a function of its own that does not
// say its paths (FieldSubPaths, or its presets.PathOpener).
func (c *fieldsCompare) nests(f string) bool {
	if _, ok := c.mh.fieldCodecs[f]; ok || c.isReference(f) || c.mh.groupAt(f) != nil {
		return false
	}
	if c.mh.fieldDiffers[f] != nil && c.mh.subPaths[f] == nil && !c.mh.opens(f) {
		return false
	}
	if t, ok := snapType(c.mh.mb.NewModel(), f); ok {
		for t.Kind() == reflect.Ptr {
			t = t.Elem()
		}
		return !isWholeValueType(t)
	}
	return true
}

// isReference says the field f chooses another record: a relation the form of
// the record does not edit as its own (a nested struct).
func (c *fieldsCompare) isReference(f string) bool {
	if c.mh.refFields[f] {
		return true
	}
	return !strings.ContainsAny(f, ".[") && c.mh.isReferenceField(f) && nestedModelOf(c.mh.mb, f) == nil
}

// differs says the field f is not the same in both: none and an empty list are,
// and so are two versions of the record it chooses.
func (c *fieldsCompare) differs(f string) bool {
	if sameFieldValue(c.left.snap, c.right.snap, f) || c.sameReference(f) {
		return false
	}
	lv, _ := navigateRaw(c.left.snap, f)
	rv, _ := navigateRaw(c.right.snap, f)
	if c.sameFunc(f).Same(presets.DiffValue{Raw: lv}, presets.DiffValue{Raw: rv}) {
		return false
	}
	l, r := c.empty(c.left, f), c.empty(c.right, f)
	if l != r {
		// not said, and its default said
		if ls := c.shown(c.left, f); ls != "" && ls == c.shown(c.right, f) {
			return false
		}
		if c.onlyKey(f) {
			return false
		}
	}
	return !l || !r
}

// onlyKey says the field f, that one side alone has, is a record of its own (a
// nested struct) that says nothing: its key, and every other field of it as the
// side without it has — a configuration made with the record, never written in.
func (c *fieldsCompare) onlyKey(f string) bool {
	path := strings.Split(f, ".")
	mb := modelAt(c.mh.mb, path)
	if mb == nil || strings.Contains(f, "[") || c.isReference(f) || mb.Schema() == nil {
		return false
	}
	l, r := rawObject(c.left.snap, f), rawObject(c.right.snap, f)
	if (l == nil) == (r == nil) {
		return false
	}
	keys := map[string]bool{}
	for _, k := range mb.Schema().PrimaryFields() {
		keys[k.Name()] = true
	}
	for k, raw := range valuesOf(l, r) {
		if keys[k] {
			continue
		}
		if s := strings.TrimSpace(string(raw)); s != "false" && s != "0" && !c.none(f+"."+k) {
			return false
		}
	}
	return true
}

// valuesOf are the values of the one of l and r that is there.
func valuesOf(l, r map[string]json.RawMessage) map[string]json.RawMessage {
	if l != nil {
		return l
	}
	return r
}

// none says neither side has a value in the field p.
func (c *fieldsCompare) none(p string) bool { return c.empty(c.left, p) && c.empty(c.right, p) }

// sameFunc is when two values of the field f are the same (1.5 and 1.50); nil, by
// their JSON.
func (c *fieldsCompare) sameFunc(f string) presets.DiffSameFunc {
	if c.mh.mb == nil {
		return nil
	}
	if n := c.formNode(f); n != nil && n.Same != nil {
		return n.Same
	}
	t, ok := snapType(c.mh.mb.NewModel(), f)
	if !ok {
		return nil
	}
	return c.mh.mb.Builder().DiffSame(t)
}

// empty says the side has nothing in the field f: no value, or one its type says
// is none (zeroer: an ID, a date, a record with nothing in it). A switch that is
// off and a 0 are values.
func (c *fieldsCompare) empty(side compareSide, f string) bool {
	if emptyValue(side.snap, f) {
		return true
	}
	if c.mh.mb == nil {
		return false
	}
	t, ok := snapType(c.mh.mb.NewModel(), f)
	if !ok {
		return false
	}
	raw, _ := navigateRaw(side.snap, f)
	return zeroRaw(t, raw)
}

// zeroRaw says raw is the zero of the type t, as empty.
func zeroRaw(t reflect.Type, raw json.RawMessage) bool {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	v := reflect.New(t)
	if json.Unmarshal(raw, v.Interface()) != nil {
		return false
	}
	if _, says := v.Interface().(zeroer.Zeroer); !says {
		if k := t.Kind(); k == reflect.Bool || k >= reflect.Int && k <= reflect.Complex128 {
			return false
		}
	}
	return zeroer.IsZero(v.Elem().Interface())
}

// emptyValue says there is nothing in the field f: the comparison is as of
// folders, where such a field is not there — put in when it gets a value, taken
// out when it loses it.
func emptyValue(m map[string]json.RawMessage, f string) bool {
	raw, _ := navigateRaw(m, f)
	switch string(bytes.TrimSpace(raw)) {
	// (the last ones: an editor of rich texts with nothing written)
	case "", "null", "[]", "{}", `""`, `"<p></p>"`, `"\u003cp\u003e\u003c/p\u003e"`:
		return true
	}
	return false
}

// sameReference says the field f chooses the same record in both: what changed
// is that record, not the choice.
func (c *fieldsCompare) sameReference(f string) bool {
	if !c.isReference(f) || rawObject(c.left.snap, f) == nil || rawObject(c.right.snap, f) == nil {
		return false
	}
	id := referenceID(c.left.snap, f)
	return id != "" && id == referenceID(c.right.snap, f)
}

// entry is the field f compared.
func (c *fieldsCompare) entry(f string) *fieldEntry {
	language := c.language(f)
	l, r := c.text(c.left.snap, f, language), c.text(c.right.snap, f, language)
	e := c.textEntry(f, language, l, r)

	lc, rc, merged := c.detail(f)
	d := c.fieldDiff(f, "", lc, rc)
	body := c.diffComponent(d, presets.COMPARE)
	if d.Merged != nil {
		merged = d.Merged
	}
	if _, codec := c.mh.fieldCodecs[f]; d.Live && !codec {
		e.start = viewDetail
		e.views = append(e.views, fieldView{viewDetail, nil})
		if merged != nil {
			e.views = append(e.views, fieldView{viewMerged, merged})
		}
		// in the editor it is written in
		e.editor = func(key string) h.HTMLComponent {
			mode := presets.FieldMode(presets.COMPARE)
			if key != "" {
				mode = presets.REVERT
			}
			return c.diffComponent(c.fieldDiff(f, key, lc, rc), mode)
		}
		return e
	}
	if body == nil || d.SameDrawn || d.Live {
		// the detail does not tell them apart (or draws neither)
		return e
	}
	if merged == nil && c.plainText(f, d) {
		// nothing but the text: as text, what changed in it marked
		e.plain = true
		return e
	}
	e.views = append(e.views, fieldView{viewDetail, body})
	if merged != nil {
		e.views = append(e.views, fieldView{viewMerged, merged})
	}
	if !c.isCode(f) {
		e.start = viewDetail
	}
	return e
}

// plainText says the value of the field f is a text its detail draws as it is:
// not one that stands for something else (a choice by its label, an icon, a
// color).
func (c *fieldsCompare) plainText(f string, d *presets.FieldDiff) bool {
	if !d.IsText {
		return false
	}
	for _, s := range []*presets.DiffSide{&d.Old, &d.Current} {
		if s.Absent {
			continue
		}
		html := c.html(s.Detail())
		if textInput(html) {
			// a model with no detail: by the input it is typed in
			continue
		}
		html = stripScaffold(html)
		// (but for the spaces: a break of line is a tag)
		if htmlDrawer.MatchString(html) || strings.Join(strings.Fields(textOf(html)), "") != strings.Join(strings.Fields(s.Text), "") {
			return false
		}
	}
	return true
}

// textInput says an input is one a text is typed in, not a choice.
func textInput(html string) bool {
	return textInputTag.MatchString(html) && !choiceInputTag.MatchString(html)
}

// textEntry is the field f by its two texts.
func (c *fieldsCompare) textEntry(f, language, l, r string) *fieldEntry {
	status := "M"
	switch {
	case (l == "" || c.empty(c.left, f)) && c.absent(c.left, f):
		status = "A"
	case (r == "" || c.empty(c.right, f)) && c.absent(c.right, f):
		status = "D"
	}
	return &fieldEntry{field: f, file: vx.NewDiffFile(c.name(f), status, language, l, r), start: viewText}
}

// isCode says the field f was given the language it is written in.
func (c *fieldsCompare) isCode(f string) bool {
	return !c.mh.IsHTML(f) && c.mh.fieldLanguage(f) != ""
}

// language is the language the field f is compared in, as text: HTML's, the
// one it was given (FieldLanguage), JSON for a structured value.
func (c *fieldsCompare) language(f string) string {
	if c.mh.IsHTML(f) {
		return "html"
	}
	if l := c.mh.fieldLanguage(f); l != "" {
		return l
	}
	for _, m := range []map[string]json.RawMessage{c.left.snap, c.right.snap} {
		if raw, ok := navigateRaw(m, f); ok {
			if raw = bytes.TrimSpace(raw); len(raw) > 0 && (raw[0] == '{' || raw[0] == '[') {
				return "json"
			}
		}
	}
	return ""
}

// text is the value of the field f as text: its codec's, an HTML a block a
// line, a structured value indented.
func (c *fieldsCompare) text(m map[string]json.RawMessage, f, language string) string {
	if _, ok := c.mh.fieldCodecs[f]; ok {
		return c.mh.snapshotText(m, f)
	}
	s := prismText(m, f, language)
	if c.mh.IsHTML(f) {
		var blocks []string
		for _, b := range htmlBlocks(s) {
			if b = strings.Trim(b, "\n"); b != "" {
				blocks = append(blocks, b)
			}
		}
		return strings.Join(blocks, "\n")
	}
	if s == "null" {
		return ""
	}
	return s
}

// name is the field f as the path of a file: its labels, from the top.
func (c *fieldsCompare) name(f string) string {
	if c.labels == nil {
		// the words of the paths inside a field (FieldSubPaths)
		c.labels = map[string]string{}
		for _, obj := range []any{c.left.obj, c.right.obj} {
			if obj == nil || len(c.mh.subPaths) == 0 {
				continue
			}
			for _, p := range c.mh.fieldPaths(obj, c.ctx) {
				if p.Label != "" {
					c.labels[p.Path] = p.Label
				}
			}
		}
	}
	labels := c.mh.pathLabels(f, c.ctx)
	if n := c.formNode(f); n != nil {
		// what the model does not name, its form does
		segs, said := strings.Split(f, "."), n.Labels()
		for i := range labels {
			if len(said) == len(labels) && labels[i] == segs[i] {
				labels[i] = said[i]
			}
		}
	} else if l := c.labels[f]; l != "" {
		labels = strings.Split(l, LabelSep)
	}
	var out []string
	for _, l := range labels {
		// a "/" of a label makes no folder
		if l = strings.TrimSpace(strings.ReplaceAll(l, "/", "∕")); l != "" {
			out = append(out, l)
		}
	}
	if len(out) == 0 {
		return f
	}
	return strings.Join(out, "/")
}

// detail are the two values of the field f as the detail of the record draws
// them — by the function the field is compared by (FieldDiffHandler), when it
// has one —, and the two merged (an HTML's); nil when it draws none.
func (c *fieldsCompare) detail(f string) (l, r, merged h.HTMLComponent) {
	// (its URLs those of the record's detail)
	pctx := detailRequestCtx(c.ctx, c.mh.mb.Info().DetailingHref(c.recordKey))
	presets.SetDiff(pctx)
	in := &FieldDiffInput{
		MH: c.mh, Field: f, OldObj: c.left.obj, NewObj: c.right.obj,
		OldSnap: c.left.snap, NewSnap: c.right.snap, RecordKey: c.recordKey, Ctx: pctx, Msgr: c.msgr,
	}
	// its own function; or the one of a field it is in, given that field with
	// this value alone changed
	for at := f; ; at = at[:strings.LastIndex(at, ".")] {
		if fn := c.mh.fieldDiffers[at]; fn != nil && (at == f || !c.dynamic(f)) {
			if at != f {
				in.Field, in.Path = at, f[len(at)+1:]
				value, _ := navigateRaw(c.right.snap, f)
				in.NewSnap = withRaw(c.left.snap, f, value)
				obj, err := c.mh.applied(&histmodels.Revision{RecordKey: c.recordKey, Fields: datatypes.NewJSONType(in.NewSnap)})
				if err != nil {
					return nil, nil, nil
				}
				in.NewObj = obj
			}
			if l, r, merged, ok := fn(in); ok {
				return l, r, merged
			}
			return nil, nil, nil
		}
		if !strings.Contains(at, ".") {
			break
		}
	}

	switch {
	case c.isReference(f):
		l, r, merged, _ = ReferenceDiff(in)
		return
	case c.mh.IsHTML(f):
		lh, rh := c.mh.fieldDetail(c.left.obj, c.recordKey, f, c.ctx), c.mh.fieldDetail(c.right.obj, c.recordKey, f, c.ctx)
		if lh == "" && rh == "" {
			return literalSides(fieldValue(c.left.snap, f), fieldValue(c.right.snap, f))
		}
		return htmlSideDiff(stripScaffold(lh), stripScaffold(rh))
	}
	ls, rs := c.mh.fieldDetail(c.left.obj, c.recordKey, f, c.ctx), c.mh.fieldDetail(c.right.obj, c.recordKey, f, c.ctx)
	if r := recordField(f); ls == "" && rs == "" && r != "" {
		ls, rs = c.mh.fieldDetail(c.left.obj, c.recordKey, r, c.ctx), c.mh.fieldDetail(c.right.obj, c.recordKey, r, c.ctx)
	}
	return h.RawHTML(ls), h.RawHTML(rs), nil
}

// withRaw is the values of m with value at the path f (nil: none there) — in
// each of them that holds it: a field inside another may be versioned by itself
// too ("Options" and "Options.Layout").
func withRaw(m map[string]json.RawMessage, f string, value json.RawMessage) map[string]json.RawMessage {
	out := make(map[string]json.RawMessage, len(m))
	var set func(o map[string]json.RawMessage, names []string)
	set = func(o map[string]json.RawMessage, names []string) {
		if len(names) == 1 {
			if value != nil {
				o[names[0]] = value
			} else {
				delete(o, names[0])
			}
			return
		}
		in := map[string]json.RawMessage{}
		if json.Unmarshal(o[names[0]], &in) != nil || in == nil {
			in = map[string]json.RawMessage{}
		}
		set(in, names[1:])
		if raw, err := json.Marshal(in); err == nil {
			o[names[0]] = raw
		}
	}
	held := false
	for k, raw := range m {
		out[k] = raw
		switch {
		case k == f:
			held = true
			set(out, []string{k})
		case strings.HasPrefix(f, k+"."):
			held = true
			set(out, append([]string{k}, strings.Split(f[len(k)+1:], ".")...))
		case strings.HasPrefix(k, f+"."):
			if inner, ok := navigateRaw(map[string]json.RawMessage{"v": value}, "v."+k[len(f)+1:]); ok {
				out[k] = inner
			} else {
				delete(out, k)
			}
		}
	}
	if !held {
		set(out, strings.Split(f, "."))
	}
	return out
}

func (c *fieldsCompare) html(comp h.HTMLComponent) string { return renderHTML(comp, c.ctx) }

// drawn is comp, the detail of the value f of a side, as HTML: one that says
// nothing of a value there is — a record that is no more, one with no title —,
// the value itself.
func (c *fieldsCompare) drawn(comp h.HTMLComponent, side compareSide, f string) string {
	s := c.html(comp)
	if s == "" || !blankHTML(s) || c.absent(side, f) {
		return s
	}
	text := c.shown(side, f)
	if text == "" {
		text = fieldValue(side.snap, f)
	}
	return c.html(h.Span(strings.Trim(text, `"`)).Attr("v-pre", true))
}

var (
	htmlTag = regexp.MustCompile(`<[^>]*>`)
	// the inputs a text is typed in, and those it is chosen in
	textInputTag   = regexp.MustCompile(`<(v-text-field|v-textarea|vx-text-field|vx-textarea)\b`)
	choiceInputTag = regexp.MustCompile(`<(v-select|v-autocomplete|v-combobox|vx-autocomplete|vx-select|v-radio|v-btn-toggle|v-color)|type='(password|color)'`)
	htmlDrawer     = regexp.MustCompile(`<(v-|vx-|i\b|img|svg|iframe|video|audio|canvas|hr|input|table|script|style)`)
)

// blankHTML says nothing is seen of s: no text, no picture nor component.
func blankHTML(s string) bool {
	return !htmlDrawer.MatchString(s) && strings.TrimSpace(textOf(s)) == ""
}

// textOf is the text of an HTML.
func textOf(s string) string { return html.UnescapeString(htmlTag.ReplaceAllString(s, "")) }

// renderHTML is comp drawn ("" for one that draws nothing).
func renderHTML(comp h.HTMLComponent, ctx *web.EventContext) string {
	if comp == nil {
		return ""
	}
	var buf bytes.Buffer
	if err := h.Fprint(&buf, comp, web.ContextWithEventContext(ctx.Context(), ctx)); err != nil {
		return ""
	}
	return strings.TrimSpace(buf.String())
}

// currentView is the view the file of a slot is shown by: the one chosen, else
// the first; among the others of its folder — the form of them —, its detail.
const currentView = `((file.inFolder && locals.fields[file.path]?.views.includes("detail") ? "detail" : locals.view[file.path]) || (locals.fields[file.path] || {}).start || "text")`

// browserOptions say what the browser of the fields offers.
type browserOptions struct {
	height string
	// revert is the button of each field that takes it back, drawn in the
	// scope of its file — its field, locals.fields[file.path].field —, for the
	// fields revertible says; nil, none
	revert     h.HTMLComponent
	revertible func(field string) bool
	// edit: the right side is a proposal, edited (revert_edit.go)
	edit bool
}

// browser is the entries, browsed.
func (c *fieldsCompare) browser(entries []*fieldEntry, o browserOptions) h.HTMLComponent {
	type meta struct {
		Field  string   `json:"field"`
		Start  string   `json:"start"`
		Views  []string `json:"views"`
		Revert bool     `json:"revert"`
		// Key is the name of its edited text in the form
		Key string `json:"key,omitempty"`
		// Denied: the user may not edit it
		Denied bool `json:"denied,omitempty"`
	}
	var (
		files  = make([]vx.DiffFile, 0, len(entries))
		fields = map[string]meta{}
		views  h.HTMLComponents
	)
	for _, e := range entries {
		file, key := e.file, ""
		if o.edit && !file.Binary && !e.denied && !e.outside && c.editable(e.field) {
			key = editedPrefix + e.field
			file.EditKey = key
		}
		if o.edit && !e.denied {
			file.KeepKey, file.PendingKey, file.Unit = keptPrefix+e.field, pendingPrefix+e.field, c.mh.unitName(e.field)
		}
		files = append(files, file)
		// edited by its own input
		var input h.HTMLComponent
		if key != "" && e.editor == nil {
			if input = c.fieldEdit(e.field); input != nil {
				// (a plain text: edited in the merge view, its input an eye away)
				if !e.plain || !textInput(c.html(input)) {
					e.start = viewDetail
				}
				if !e.has(viewDetail) {
					e.views = append([]fieldView{{name: viewDetail}}, e.views...)
				}
			}
		}
		denied := o.edit && e.denied
		if denied && !e.has(viewDetail) {
			// (its note is there)
			d := c.fieldDiff(e.field, "", literal(e.file.Old), literal(e.file.New))
			e.views, e.start = append([]fieldView{{viewDetail, presets.ValueDiffComponentFunc(&presets.FieldContext{Diff: d}, c.ctx)}}, e.views...), viewDetail
		}
		m := meta{Denied: denied, Key: key, Field: e.field, Start: e.start, Views: []string{}, Revert: o.revert != nil && o.revertible(e.field)}
		if e.has(viewDetail) {
			m.Views = append(m.Views, viewDetail)
		}
		m.Views = append(m.Views, viewText)
		path, _ := json.Marshal(e.file.Path)
		for _, w := range e.views {
			if w.name != viewDetail {
				m.Views = append(m.Views, w.name)
			}
			body := w.body
			if w.name == viewDetail && e.editor != nil {
				// it follows what is edited by itself
				body = e.editor(key)
			} else if o.edit {
				if w.name == viewDetail && input != nil {
					body = input
				}
				// drawn again as it is edited
				body = web.Portal(body).Name(revertViewPortal(e.field, w.name))
			}
			if denied {
				body = h.Components(deniedNote(c.msgr), body)
			}
			views = append(views, h.Div(body).
				Attr("v-if", "file.path === "+string(path)+" && "+currentView+" === \""+w.name+"\"").
				Attr("data-history-view", w.name).
				Style("flex:1 1 auto;min-height:0;overflow:auto"))
		}
		fields[e.file.Path] = m
	}

	redraw := map[string]string{}
	if o.edit {
		// a field edited (once): its views, of what it says now
		s := `; const f = locals.fields[file.path]; if (f.key && (form[f.key] !== undefined || f.drawn)) { f.drawn = true; ` +
			c.viewEvent(web.Var("f.field")).Go() + ` }`
		redraw[viewDetail], redraw[viewMerged] = s, s
	}
	var toolbar h.HTMLComponents
	for _, b := range []struct{ view, icon, title string }{
		{viewDetail, "mdi-eye-outline", c.msgr.ViewDetail},
		{viewText, "mdi-code-tags", c.msgr.ViewText},
		{viewMerged, "mdi-vector-difference", c.msgr.Merged},
		{viewPartial, "mdi-checkbox-multiple-marked-outline", c.msgr.PartialRevert},
	} {
		is := currentView + ` === "` + b.view + `"`
		toolbar = append(toolbar, v.VBtn("").Icon(b.icon).Size(v.SizeSmall).Density(v.DensityComfortable).
			Attr("title", b.title).
			Attr(":variant", is+` ? "tonal" : "text"`).
			Attr(":color", is+` ? "primary" : undefined`).
			Attr("v-if", `locals.fields[file.path]?.views.length > 1 && locals.fields[file.path].views.includes("`+b.view+`")`).
			Attr("data-history-view-btn", b.view).
			Attr("@click", `locals.view[file.path] = "`+b.view+`"`+redraw[b.view]))
	}

	browser := vx.VXDiffBrowser(files...).Height(o.height).
		// in the order of the layout
		Attr(":ordered", "true").
		// a folder opened: the form of what changed in it, the two versions
		Attr(":folders", "true").
		Attr("files-title", c.msgr.Changes, "old-label", c.left.label, "new-label", c.right.label).
		ToolbarSlot(toolbar...).
		ViewSlot(`(file) => `+currentView+` !== "text"`, views...)
	if o.edit {
		browser.Edited("form").Parts().Attr("revert-text", c.msgr.KeepCurrent, "to-old-text", c.msgr.AcceptReverted, "restore-text", c.msgr.RestoreRevision,
			"take-old-text", c.msgr.KeepAllCurrent, "part-text", c.msgr.RevertPart, "file-text", c.msgr.RevertThisField,
			"all-text", c.msgr.RevertAllFields, "kept-text", c.msgr.FieldKept)
		browser.ActionsSlot(v.VIcon("mdi-link-variant").Size(v.SizeXSmall).Attr("title", c.msgr.RevertTogether).
			Attr("v-if", "file.unit").Attr("data-history-unit", true),
			v.VIcon("mdi-lock-outline").Size(v.SizeXSmall).Attr("title", c.msgr.RevertFieldDenied).
				Attr("v-if", "locals.fields[file.path]?.denied"))
	}
	if o.revert != nil {
		browser.ActionsSlot(h.Span("").Children(o.revert).Attr("v-if", "locals.fields[file.path]?.revert"))
	}
	init, _ := json.Marshal(map[string]any{"fields": fields, "view": map[string]string{}})
	return web.Scope(h.Div(browser).Attr("data-history-fields", len(entries))).LocalsInit(string(init))
}

// fieldDetail is the field f of the record obj as its detail draws it (its
// form, a model with no detail) — one inside a nested struct, as the struct's
// fields do —, with no label nor hint: what shows it names it already; ""
// when it does not draw it.
func (mh *ModelHistory) fieldDetail(obj any, recordKey, f string, ctx *web.EventContext) string {
	fbs := []*presets.FieldsBuilder{&mh.mb.Editing().FieldsBuilder}
	if mh.mb.HasDetailing() {
		fbs = []*presets.FieldsBuilder{&mh.mb.Detailing().FieldsBuilder, fbs[0]}
	}
	// on the path of the record's detail (its URLs, its events), a rich text
	// as its HTML
	pctx := detailRequestCtx(ctx, mh.mb.Info().DetailingHref(recordKey))
	presets.SetDiff(pctx)
	for _, fb := range fbs {
		comp := fb.PathComponent(&presets.ToComponentOptions{OmitErrors: true}, mh.mb.Info(), obj, strings.Split(f, "."),
			presets.FieldModeStack{presets.DETAIL}, pctx, func(field *presets.FieldContext) {
				field.HiddenLabel, field.HiddenHint = true, true
			})
		if comp == nil {
			continue
		}
		if s := renderHTML(comp, pctx); s != "" {
			return s
		}
	}
	return ""
}
