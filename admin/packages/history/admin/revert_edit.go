package admin

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/go-rvq/rvq/admin/presets"
	"maps"
	"reflect"
	"slices"
	"sort"
	"strings"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/packages/history/models"
	"github.com/go-rvq/rvq/thirdpart/gorm/datatypes"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/inert"
	"github.com/go-rvq/rvq/x/perm"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
	"github.com/sergi/go-diff/diffmatchpatch"
)

// The preview of a revert is a proposal: the side of the record after it is
// edited, by hand or taking changes from the record as it is, and what it says
// is what is saved. The text of each field edited is sent with the form of the
// confirmation, by the field ("edited.Options.Layout"); a field not edited is
// restored as the revision has it.

const editedPrefix = "edited."

// editedParam are the fields the preview edited, by their texts.
func editedParam(ctx *web.EventContext) map[string]string {
	_ = ctx.R.FormValue("") // the form parsed, multipart too
	out := map[string]string{}
	for k, vs := range ctx.R.Form {
		if f, ok := strings.CutPrefix(k, editedPrefix); ok && f != "" && len(vs) > 0 {
			out[f] = unixLines(vs[len(vs)-1])
		}
	}
	return out
}

// editable says the text of the field f may be written in the preview of a
// revert: one that takes part of a content (not WholeFields), whose text says
// its whole value, the user may write.
func (c *fieldsCompare) editable(f string) bool {
	mh := c.mh
	if !mh.Revertible(f) || c.isReference(f) || mh.unitName(f) != "" {
		return false
	}
	if g := mh.groupOf(f); g != nil && g.path != f {
		// a part of a value written whole
		return false
	}
	if _, ok := mh.fieldCodecs[f]; !ok {
		for at := f; ; at = at[:strings.LastIndex(at, ".")] {
			if mh.wholeFields[at] {
				// its content is not taken in parts; a value by its input is
				if !c.dynamic(f) && !c.hasInput(f) {
					return false
				}
				break
			}
			if !strings.Contains(at, ".") {
				break
			}
		}
		if strings.ContainsAny(f, "[]") {
			return false
		}
	}
	if _, in := c.place(f); !in {
		// nothing of the form writes it
		return false
	}
	return mh.mayWrite(c.left.obj, f, c.ctx)
}

// rawOf is the text of the field f, edited, as its value in a snapshot.
func (c *fieldsCompare) rawOf(f, text string) (json.RawMessage, error) {
	quoted, err := json.Marshal(text)
	if err != nil {
		return nil, err
	}
	isJSON := json.Valid([]byte(text))
	if t, ok := snapType(c.mh.mb.NewModel(), f); ok && !c.dynamic(f) {
		el := t
		for el.Kind() == reflect.Ptr {
			el = el.Elem()
		}
		if el.Kind() == reflect.String {
			if c.mh.IsHTML(f) {
				// a block a line, to be compared (text): not in the value
				blocks := htmlBlocks(text)
				for i := range blocks {
					blocks[i] = strings.Trim(blocks[i], "\n")
				}
				return json.Marshal(strings.Join(blocks, ""))
			}
			return quoted, nil
		}
		if text == "" {
			return json.RawMessage("null"), nil
		}
		// what it is written as (a number, a list), or its text (a time)
		if isJSON {
			if err = json.Unmarshal([]byte(text), reflect.New(t).Interface()); err == nil {
				return json.RawMessage(text), nil
			}
		}
		if qerr := json.Unmarshal(quoted, reflect.New(t).Interface()); qerr == nil {
			return quoted, nil
		} else if err == nil {
			err = qerr
		}
		return nil, err
	}
	// a key of a map: as it was, a text or not
	for _, m := range []map[string]json.RawMessage{c.right.snap, c.left.snap} {
		if raw, ok := navigateRaw(m, f); ok && string(raw) != "null" {
			if raw[0] == '"' {
				return quoted, nil
			}
			break
		}
	}
	if text == "" {
		return json.RawMessage("null"), nil
	}
	if !isJSON {
		return nil, errors.New(c.msgr.InvalidValue)
	}
	return json.RawMessage(text), nil
}

// withEdits is the comparison with the side after the revert as it was edited;
// its record too. The errors are of the values that could not be read.
func (c *fieldsCompare) withEdits(edits map[string]string) (*fieldsCompare, error) {
	out := *c
	out.roots = nil
	var verr web.ValidationErrors
	for f, text := range edits {
		if !c.editable(f) {
			return nil, fmt.Errorf("history: the field %q can not be edited", f)
		}
		if _, ok := c.mh.fieldCodecs[f]; ok {
			continue
		}
		raw, err := c.rawOf(f, text)
		if err == nil && c.dynamic(f) {
			raw, err = c.readEdited(f, raw)
		}
		if err != nil {
			verr.FieldError(f, strings.ReplaceAll(c.name(f), "/", LabelSep)+": "+err.Error())
			continue
		}
		out.right.snap = withRaw(out.right.snap, f, raw)
	}
	if verr.HaveErrors() {
		return nil, &verr
	}
	obj, err := c.mh.applied(&models.Revision{RecordKey: c.recordKey, Fields: datatypes.NewJSONType(out.right.snap)})
	if err != nil {
		return nil, err
	}
	out.right.obj = obj
	return &out, nil
}

// revertEdited restores the fields of obj — those of the request the revert
// may restore — to the revision, those edited to what they were edited to;
// validated as the form of the record is.
func (mh *ModelHistory) revertEdited(obj any, edits map[string]string, ctx *web.EventContext) error {
	c, entries, err := mh.revertCompare(ctx)
	if err != nil {
		return err
	}
	kept := keptParam(ctx)
	for f := range edits {
		if kept[f] {
			// (what was typed in one that stays)
			delete(edits, f)
		}
	}
	if err = c.pendingTexts(edits, ctx); err != nil {
		return err
	}
	// only what the preview shows is edited there
	shown := map[string]bool{}
	for _, e := range entries {
		shown[e.field] = true
	}
	for f := range edits {
		if !shown[f] {
			return fmt.Errorf("history: the field %q is not in this revert", f)
		}
	}
	for f := range kept {
		if !shown[f] {
			return fmt.Errorf("history: the field %q is not in this revert", f)
		}
	}
	if err = c.checkUnits(entries, kept); err != nil {
		return err
	}
	// what is not the user's to edit stays as it is
	keep := append(slices.Clone(c.hidden), c.unasked(entries)...)
	others := len(keep)
	for _, e := range entries {
		if e.denied {
			keep = append(keep, e.field)
		}
	}
	if n := len(entries); n > 0 && len(keep)-others == n {
		// none is theirs
		var names []string
		for _, e := range entries {
			names = append(names, strings.ReplaceAll(c.name(e.field), "/", LabelSep))
		}
		var verr web.ValidationErrors
		verr.GlobalError(fmt.Sprintf(c.msgr.RevertDenied, strings.Join(names, ", ")))
		return &verr
	}
	for _, e := range entries {
		if !e.denied && kept[e.field] {
			e.denied, keep = true, append(keep, e.field)
		}
	}
	for _, f := range keep {
		raw, _ := navigateRaw(c.left.snap, f)
		c.right.snap = withRaw(c.right.snap, f, raw)
	}
	if c, err = c.withEdits(edits); err != nil {
		return err
	}
	if len(entries) > 0 && !slices.ContainsFunc(entries, func(e *fieldEntry) bool { return !e.denied && c.changes(e.field, edits) }) {
		var verr web.ValidationErrors
		verr.GlobalError(c.msgr.RevertNothingChosen)
		return &verr
	}
	done := map[string]bool{}
	for _, e := range entries {
		if e.denied {
			continue
		}
		f := e.field
		if codec, ok := mh.fieldCodecs[f]; ok {
			if text, ok := edits[f]; ok {
				if err := codec.Apply(obj, text); err != nil {
					var verr web.ValidationErrors
					verr.FieldError(f, strings.ReplaceAll(c.name(f), "/", LabelSep)+": "+err.Error())
					return &verr
				}
				continue
			}
		}
		f = mh.holder(f)
		if done[f] {
			continue
		}
		done[f] = true
		raw, ok := mh.kept(c.right.snap, f)
		if !ok {
			raw = json.RawMessage("null")
		}
		if err := setFieldFromJSON(obj, f, raw); err != nil {
			return fmt.Errorf("history: revert field %q: %w", f, err)
		}
	}
	if err := mh.syncReferences(obj, slices.Collect(maps.Keys(done))); err != nil {
		return err
	}
	if err := mh.mb.Editing().ValidateObj(obj, ctx); err != nil {
		return err
	}
	return mh.saveAndCapture(obj, ctx)
}

// holder is the field that is set to restore f: itself, or the one of the struct
// it is a key of the JSON of.
func (mh *ModelHistory) holder(f string) string {
	model := mh.mb.NewModel()
	for strings.Contains(f, ".") {
		if _, ok := structFieldType(model, f); ok {
			break
		}
		f = f[:strings.LastIndex(f, ".")]
	}
	return f
}

// unasked are the other values that changed in what is set to restore entries
// (holder), the revert asked for some of them only: they stay as they are.
func (c *fieldsCompare) unasked(entries []*fieldEntry) (out []string) {
	holders := map[string]bool{}
	for _, e := range entries {
		if f := c.mh.holder(e.field); f != e.field {
			holders[f] = true
		}
	}
	all := *c
	all.hidden = nil
	var changed []string
	for _, e := range all.entries(slices.Sorted(maps.Keys(holders))) {
		changed = append(changed, e.field)
	}
	within := func(a, b string) bool { return a == b || strings.HasPrefix(a, b+".") || strings.HasPrefix(a, b+"[") }
	for _, f := range append(changed, all.hidden...) {
		if !slices.ContainsFunc(entries, func(e *fieldEntry) bool { return within(f, e.field) || within(e.field, f) }) {
			out = append(out, f)
		}
	}
	return
}

// revertViewEventName is the event that draws a field of the preview of a
// revert again, as it was edited ("view_field"), a change of an HTML taken from
// the record as it is first ("take", its index).
func (mh *ModelHistory) revertViewEventName() string { return "history_revert_view_" + mh.table }

func revertViewPortal(field, view string) string { return "historyRevertView_" + view + "_" + field }

func (mh *ModelHistory) revertViewEvent(ctx *web.EventContext) (r web.EventResponse, err error) {
	field := ctx.R.FormValue("view_field")
	c, entries, err := mh.revertCompare(ctx)
	if err != nil {
		return
	}
	if verr := mh.verifyStamp(c.left.obj, ctx); verr != nil {
		// said early: what is confirmed is refused
		presets.ShowMessage(&r, verr.Error(), "error")
		return
	}
	var entry *fieldEntry
	for _, e := range entries {
		if e.field == field {
			entry = e
		}
	}
	if entry == nil {
		return r, perm.PermissionDenied
	}
	edits := map[string]string{}
	if text, ok := editedParam(ctx)[field]; ok {
		edits[field] = text
	}
	if raw, ok := pendingParam(ctx)[field]; ok {
		// its input's values, as its text
		text, ferr := c.formText(field, raw, edits)
		if ctx.R.FormValue("set") != "" {
			var verr *web.ValidationErrors
			switch {
			case ferr == nil:
				r.RunScript = "state.done(" + h.JSONString(text) + ")"
			case errors.As(ferr, &verr):
				r.RunScript = "state.fail(" + h.JSONString(strings.Join(errorLines(verr), " ")) + ")"
			default:
				err = ferr
			}
			return
		}
		if ferr == nil {
			edits[field] = text
			key := h.JSONString(pendingPrefix + field)
			r.RunScript = "if (form[" + key + "] === " + h.JSONString(raw) + ") { delete form[" + key + "]; form[" +
				h.JSONString(editedPrefix+field) + "] = " + h.JSONString(text) + " }"
		}
	}
	if take := ctx.R.FormValue("take"); take != "" && mh.IsHTML(field) {
		text, ok := edits[field]
		if !ok {
			text = entry.file.New
		}
		edits[field] = takeHunk(entry.file.Old, text, take)
		value, _ := json.Marshal(edits[field])
		key, _ := json.Marshal(editedPrefix + field)
		r.RunScript = "form[" + string(key) + "] = " + string(value)
	}
	var detail, merged h.HTMLComponent
	if c, err = c.withEdits(edits); err == nil {
		detail, merged = c.revertViews(field, edits[field], len(edits) > 0)
		if entry.editor == nil && c.editable(field) {
			if input := c.fieldEdit(field); input != nil {
				detail = input
			}
		}
	} else {
		var verr *web.ValidationErrors
		if !errors.As(err, &verr) {
			return
		}
		// not a value yet
		detail, err = validationAlert(verr), nil
	}
	if entry.editor == nil {
		r.UpdatePortal(revertViewPortal(field, viewDetail), detail)
	}
	if merged != nil {
		r.UpdatePortal(revertViewPortal(field, viewMerged), merged)
	}
	return
}

// revertViews are the views of the field f in the preview of a revert: an
// HTML's, block by block, each change with the button that keeps the current.
func (c *fieldsCompare) revertViews(f, text string, edited bool) (detail, merged h.HTMLComponent) {
	l, r, merged := c.detail(f)
	if !c.mh.IsHTML(f) {
		return c.diffComponent(c.fieldDiff(f, "", l, r), presets.COMPARE), merged
	}
	if !edited {
		text = c.text(c.right.snap, f, "html")
	}
	return c.htmlBlocks(f, c.text(c.left.snap, f, "html"), text), merged
}

// htmlBlocks are the two values of the HTML field f side by side, their blocks
// aligned, each change with the button that takes the current's.
func (c *fieldsCompare) htmlBlocks(f, l, r string) h.HTMLComponent {
	canEdit := c.editable(f)
	cell := func(s, tint string) h.HTMLComponent {
		return h.Div(inert.HTML(inert.Rich(s)).Class(web.StdContentClass)).
			Style("min-width:0;overflow-x:auto;padding:2px 12px;" + tint)
	}
	head := func(label string) h.HTMLComponent { return h.Div(h.Text(label)).Class("vx-diff-side-label") }
	cells := h.HTMLComponents{head(c.left.label), h.Div(), head(c.right.label)}
	eachHunk(l, r, func(i int, changed bool, old, new string) {
		if !changed {
			if strings.TrimSpace(old) != "" {
				cells = append(cells, cell(old, ""), h.Div(), cell(new, ""))
			}
			return
		}
		var take h.HTMLComponent = h.Div()
		if canEdit {
			take = h.Div(v.VBtn("").Icon("mdi-chevron-right").Size(v.SizeXSmall).Variant(v.VariantText).Color("primary").
				Attr("title", c.msgr.KeepCurrent).Attr("data-history-take", i).
				Attr("@click", c.viewEvent(f).Query("take", fmt.Sprint(i)).Go())).Class("text-center")
		}
		cells = append(cells, cell(old, "background:rgba(var(--v-theme-error),.12)"), take,
			cell(new, "background:rgba(var(--v-theme-success),.14)"))
	})
	return h.Div(cells...).Style("display:grid;grid-template-columns:minmax(0,1fr) 34px minmax(0,1fr);row-gap:4px").
		Attr("data-history-blocks", f)
}

// viewEvent draws the views of the field f again (revertViewEvent).
func (c *fieldsCompare) viewEvent(f any) *web.VueEventTagBuilder { return c.viewEventIn("{form}", f) }

func (c *fieldsCompare) viewEventIn(scope string, f any) *web.VueEventTagBuilder {
	return c.mh.revisionsEvent(c.ctx).MergeQuery(true).Scope(web.Var(scope)).EventFunc(c.mh.revertViewEventName()).
		Query("record", c.recordKey).Query("hash", targetHash(c.ctx)).
		Query("field", c.ctx.R.FormValue("field")).Query("fields", c.ctx.R.FormValue("fields")).
		Query("hunks", c.ctx.R.FormValue("hunks")).
		Query("view_field", f)
}

// eachHunk gives the blocks of two HTML texts, in order: those the same, and
// each change (i, its index) by its two sides.
func eachHunk(l, r string, f func(i int, changed bool, old, new string)) {
	var old, now strings.Builder
	in, i := false, 0
	flush := func() {
		if in {
			f(i, true, old.String(), now.String())
			old.Reset()
			now.Reset()
			in = false
			i++
		}
	}
	for _, d := range tokenDiffs(diffmatchpatch.New(), htmlBlocks(l), htmlBlocks(r), nil) {
		switch d.Type {
		case diffmatchpatch.DiffEqual:
			flush()
			f(i, false, d.Text, d.Text)
		case diffmatchpatch.DiffDelete:
			in = true
			old.WriteString(d.Text)
		case diffmatchpatch.DiffInsert:
			in = true
			now.WriteString(d.Text)
		}
	}
	flush()
}

// takeHunk is the HTML r with its change of the index take as l has it.
func takeHunk(l, r, take string) string {
	var b strings.Builder
	eachHunk(l, r, func(i int, changed bool, old, new string) {
		if changed && fmt.Sprint(i) == take {
			b.WriteString(old)
			return
		}
		b.WriteString(new)
	})
	return b.String()
}

// validationAlert says the errors of a validation (nil: none).
func validationAlert(verr *web.ValidationErrors) h.HTMLComponent {
	if verr == nil || !verr.HaveErrors() {
		return nil
	}
	var lines h.HTMLComponents
	for _, e := range errorLines(verr) {
		lines = append(lines, h.Div(literal(e)))
	}
	return v.VAlert(lines...).Type(v.TypeError).Variant(v.VariantTonal).Density(v.DensityCompact).Class("mb-3").
		Attr("data-history-revert-errors", true)
}

// errorLines are the errors of a validation, the record's first.
func errorLines(verr *web.ValidationErrors) []string {
	out := slices.Clone(verr.GetGlobalErrors())
	all := verr.AllFieldErrors()
	fields := make([]string, 0, len(all))
	for f := range all {
		fields = append(fields, f)
	}
	sort.Strings(fields)
	for _, f := range fields {
		out = append(out, all[f]...)
	}
	return out
}
