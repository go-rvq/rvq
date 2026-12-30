package admin

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strings"

	htmldiff "github.com/documize/html-diff"
	h "github.com/go-rvq/htmlgo"
	histmodels "github.com/go-rvq/rvq/admin/packages/history/models"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/web"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
)

// htmlDiffConfig marks changes: green insertions, red struck deletions, amber
// replacements. Each change span also gets a class (hist-ins / hist-del) so the
// merged diff can be projected onto the OLD side (deletions only) and the NEW
// side (insertions only).
var htmlDiffConfig = &htmldiff.Config{
	Granularity:  5,
	InsertedSpan: []htmldiff.Attribute{{Key: "class", Val: "hist-ins"}, {Key: "style", Val: "background-color:#e6ffed;"}},
	DeletedSpan:  []htmldiff.Attribute{{Key: "class", Val: "hist-del"}, {Key: "style", Val: "background-color:#ffeef0;text-decoration:line-through;"}},
	ReplacedSpan: []htmldiff.Attribute{{Key: "class", Val: "hist-ins"}, {Key: "style", Val: "background-color:#fff5b1;"}},
	CleanTags:    []string{},
}

var (
	histInsRe = regexp.MustCompile(`(?s)<span class="hist-ins"[^>]*>.*?</span>`)
	histDelRe = regexp.MustCompile(`(?s)<span class="hist-del"[^>]*>.*?</span>`)
)

// oldSide is the merged diff with insertions dropped: the OLD content with its
// removed parts highlighted (red). newSide drops the deletions: the NEW content
// with its added parts highlighted (green).
func oldSide(merged string) string { return histInsRe.ReplaceAllString(merged, "") }
func newSide(merged string) string { return histDelRe.ReplaceAllString(merged, "") }

const comparePortal = "historyComparePortal"

// compare wraps the comparison in a portal, so the "invert" button can re-render
// it (its sides swapped) in place. The older of the two revisions is on the
// left, the newer on the right, whatever the order they are given in.
func (mh *ModelHistory) compare(recordKey string, aHash, bHash histmodels.Hash, ctx *web.EventContext) (h.HTMLComponent, error) {
	if a, err := mh.Revision(recordKey, aHash); err == nil {
		if b, err := mh.Revision(recordKey, bHash); err == nil && b.CreatedAt.Before(a.CreatedAt) {
			aHash, bHash = bHash, aHash
		}
	}
	inner, err := mh.compareInner(recordKey, aHash, bHash, ctx)
	if err != nil {
		return nil, err
	}
	return web.Portal(inner).Name(comparePortal), nil
}

// compareEventName is the per-model event that re-renders the comparison (used
// by the invert button).
func (mh *ModelHistory) compareEventName() string { return "history_compare_" + mh.table }

// compareEvent re-renders the comparison into its portal with the a/b the button
// passed (swapped, to invert).
func (mh *ModelHistory) compareEvent(ctx *web.EventContext) (r web.EventResponse, err error) {
	recordKey, err := mh.requestRecordKey(ctx)
	if err != nil {
		return
	}
	a, err := decodeHash(ctx.R.FormValue("a"))
	if err != nil {
		return
	}
	b, err := decodeHash(ctx.R.FormValue("b"))
	if err != nil {
		return
	}
	inner, err := mh.compareInner(recordKey, a, b, ctx)
	if err != nil {
		return
	}
	r.UpdatePortals = append(r.UpdatePortals, &web.PortalUpdate{Name: comparePortal, Body: inner})
	return
}

// compareInner shows the differences between the revisions aHash, on the left,
// and bHash, on the right (the older on the left: compare): the fields that changed, browsed as the files of a git
// (fieldsCompare) — a structured field a folder of what changed inside it —,
// each one's two values side by side. A top "invert" button
// swaps the sides: each keeps its name, the older is Before on either side.
func (mh *ModelHistory) compareInner(recordKey string, aHash, bHash histmodels.Hash, ctx *web.EventContext) (h.HTMLComponent, error) {
	revA, err := mh.Revision(recordKey, aHash)
	if err != nil {
		return nil, err
	}
	revB, err := mh.Revision(recordKey, bHash)
	if err != nil {
		return nil, err
	}
	oldObj, err := mh.applied(revA)
	if err != nil {
		return nil, err
	}
	newObj, err := mh.applied(revB)
	if err != nil {
		return nil, err
	}
	am, err := fieldMap(revA)
	if err != nil {
		return nil, err
	}
	bm, err := fieldMap(revB)
	if err != nil {
		return nil, err
	}

	msgr := getMessages(ctx.Context())

	// ?field= scopes to the given fields (possibly nested paths); otherwise every
	// versioned field. Only the ones that actually changed are shown.
	fields := mh.resolved
	if sel := fieldsParam(ctx); len(sel) > 0 {
		fields = sel
	}
	fields = mh.grouped(fields)

	if err = mh.fillOwned(oldObj, am, bm); err != nil {
		return nil, err
	}
	if err = mh.fillOwned(newObj, bm, am); err != nil {
		return nil, err
	}
	am, bm = mh.fold(am), mh.fold(bm)
	left := compareSide{label: msgr.Old, obj: oldObj, snap: am}
	right := compareSide{label: msgr.New, obj: newObj, snap: bm}
	// the older of the two, which a revert goes back to
	target, targetSide := aHash, &left
	if revB.CreatedAt.Before(revA.CreatedAt) {
		target, targetSide = bHash, &right
		left.label, right.label = msgr.New, msgr.Old
	}
	// one of them the current revision ("compare with current"): Revision and
	// Current, in place of Before and After
	withCurrent := false
	if latest, lerr := mh.latestHash(recordKey); lerr == nil && len(latest) > 0 {
		switch {
		case bytes.Equal(bHash, latest):
			withCurrent, target, targetSide = true, aHash, &left
			left.label, right.label = msgr.Revision, msgr.Current
		case bytes.Equal(aHash, latest):
			withCurrent, target, targetSide = true, bHash, &right
			left.label, right.label = msgr.Current, msgr.Revision
		}
	}

	// Invert swaps the sides: re-render the portal with a/b exchanged.
	invertBtn := v.VBtn("").Icon("mdi-swap-horizontal").
		Variant(v.VariantTonal).Size(v.SizeSmall).
		Attr("title", msgr.Invert).
		Attr("@click", mh.revisionsEvent(ctx).
			EventFunc(mh.compareEventName()).
			Query("record", recordKey).
			Query("a", bHash.String()).
			Query("b", aHash.String()).
			Go())

	// Revert the whole record to the older revision — a new revision is
	// recorded (git-revert). The event reloads the parent detail afterwards.
	revertAllBtn := v.VBtn("").Icon("mdi-history").
		Variant(v.VariantTonal).Size(v.SizeSmall).Color("warning").Class("me-2").
		Attr("title", msgr.Revert).
		Attr("@click", mh.revertButtonClick(ctx, recordKey, target.String(), "", "", ""))

	head := h.Div(
		h.Div(
			revInfoHeader(ctx, revA, msgr),
			h.Span(" → ").Class("mx-2 text-medium-emphasis"),
			revInfoHeader(ctx, revB, msgr),
		).Class("d-flex align-center flex-wrap"),
		h.Div(revertAllBtn, invertBtn).Class("ms-auto d-flex align-center"),
	).Class("d-flex align-center justify-space-between mb-3")

	c := &fieldsCompare{mh: mh, recordKey: recordKey, left: left, right: right, ctx: ctx, msgr: msgr}
	entries := c.entries(fields)
	if len(entries) == 0 {
		return h.Div(head, v.VAlert(h.Text(msgr.NoChanges)).
			Type("info").Variant(v.VariantTonal).Density(v.DensityComfortable)), nil
	}
	if withCurrent {
		mh.partialViews(c, entries, target, targetSide.snap)
	}

	revertBtn := v.VBtn("").Icon("mdi-history").
		Variant(v.VariantText).Size(v.SizeXSmall).Color("warning").
		Attr("title", msgr.RevertField).Attr("data-history-revert-field", true).
		Attr("@click.stop", mh.revertButtonClick(ctx, recordKey, target.String(),
			web.Var("locals.fields[file.path].field"), "", ""))
	return h.Div(head, c.browser(entries, browserOptions{height: "70vh", revert: revertBtn, revertible: mh.revertibleAlone})), nil
}

// revertibleAlone says the field f — one inside another too — can be restored
// by itself: it may be, and it is a field of the record's type (a key of a map
// is restored with the map).
func (mh *ModelHistory) revertibleAlone(f string) bool {
	if !mh.Revertible(f) {
		return false
	}
	if !strings.ContainsAny(f, ".[") {
		return true
	}
	_, ok := structFieldType(mh.mb.NewModel(), f)
	return ok
}

// partialViews gives each field whose changes can be chosen one by one the
// panel to revert some of them, on the record as it is, to the revision target
// (its values snap).
func (mh *ModelHistory) partialViews(c *fieldsCompare, entries []*fieldEntry, target histmodels.Hash, snap map[string]json.RawMessage) {
	cur, err := mh.loadedRecord(c.recordKey, c.ctx)
	if err != nil {
		return
	}
	for _, e := range entries {
		f := e.field
		if strings.ContainsAny(f, ".[") || !mh.AcceptsPartial(f) {
			continue
		}
		curVal, revVal := mh.currentText(cur, f), mh.snapshotText(snap, f)
		var panel h.HTMLComponent
		if mh.IsHTML(f) {
			// whole blocks (vx-diff-hunks): a <p>…</p>, not a shard
			panel = mh.hunkSelectPanel(c.recordKey, f, curVal, revVal, target.String(), nil, c.ctx)
		} else {
			panel = mh.prismCodeHunkPanel(c.recordKey, f, mh.fieldLanguage(f), curVal, revVal, target.String(), nil, c.ctx)
		}
		e.views = append(e.views, fieldView{viewPartial, h.Div(panel).Class("pa-3")})
	}
}

// scaffoldRe matches the hidden form inputs the detail render emits around a
// field's value (Vue directives, no content).
var scaffoldRe = regexp.MustCompile(`(?s)<input\b[^>]*>`)

// stripScaffold removes those hidden inputs, leaving the field's clean content.
func stripScaffold(s string) string { return scaffoldRe.ReplaceAllString(s, "") }

// prettyJSONPath renders the value at a (possibly nested/indexed) path as
// readable JSON.
func prettyJSONPath(m map[string]json.RawMessage, path string) string {
	raw, ok := navigateRaw(m, path)
	if !ok {
		return ""
	}
	return prettyJSON(raw)
}

// prettyJSON renders a snapshot value for reading: a JSON string is unquoted, an
// object/array is indented, anything else is its raw form.
func prettyJSON(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var buf bytes.Buffer
	if json.Indent(&buf, raw, "", "  ") == nil {
		return buf.String()
	}
	return string(raw)
}

// revInfoHeader shows a revision's hash, time, author and status badges.
func revInfoHeader(ctx *web.EventContext, rev *histmodels.Revision, msgr *Messages) h.HTMLComponent {
	meta := h.HTMLComponents{
		h.Code(shortHash(rev.Hash)),
		h.Span(" · " + presets.InTimeLocation(ctx, rev.CreatedAt).Format("2006-01-02 15:04")).Class("text-medium-emphasis"),
		literal(" · " + rev.Creator).Class("text-medium-emphasis"),
	}
	if rev.Published {
		meta = append(meta, v.VChip(h.Text(msgr.Published)).Color("success").Size(v.SizeXSmall).Variant(v.VariantTonal).Class("ms-1"))
	}
	if rev.Tag != "" {
		meta = append(meta, v.VChip(literal(msgr.Tag+": "+rev.Tag)).Size(v.SizeXSmall).Variant(v.VariantOutlined).Class("ms-1"))
	}
	if rev.AccessCount > 0 {
		meta = append(meta, v.VChip(h.Text(fmt.Sprintf("%s: %d", msgr.Accesses, rev.AccessCount))).Size(v.SizeXSmall).Variant(v.VariantOutlined).Class("ms-1"))
	}
	return h.Div(meta...).Class("text-caption d-flex align-center flex-wrap")
}

// detailRequestCtx clones ctx with the request URL set to detailPath.
func detailRequestCtx(ctx *web.EventContext, detailPath string) *web.EventContext {
	c := *ctx
	r := ctx.R.Clone(ctx.R.Context())
	u := *r.URL
	u.Path = detailPath
	u.RawQuery = ""
	r.URL = &u
	c.R = r
	return &c
}

// fieldsParam is the fields the revisions view is scoped to. It reads the
// "field" filter, whose value carries comma-separated paths (possibly nested,
// like "PageOptions.Layout") under "field", "field.in" or "field.notIn"
// depending on how the filter serialized it. Empty means the whole record.
func fieldsParam(ctx *web.EventContext) []string {
	_ = ctx.R.ParseForm()
	var out []string
	for _, key := range []string{"field", "field.in", "field.notIn"} {
		for _, raw := range ctx.R.Form[key] {
			for _, f := range strings.Split(raw, ",") {
				if f = strings.TrimSpace(f); f != "" {
					out = append(out, f)
				}
			}
		}
	}
	return out
}

// fieldPaths lists the versioned fields plus, for struct fields, their nested
// sub-paths (e.g. "PageOptions", "PageOptions.Layout"). Slices, maps and the
// media/time value types are left whole — but a field whose sub-paths are
// given (FieldSubPaths), by them, of the record obj (nil: none). It is the
// option list for the field filter, each path with its labels translated by
// ctx — the field's (the model's), a struct's sub-field's (its nested
// model's), a sub-path's given — from the top (FieldPath.Labels; nil ctx:
// none).
func (mh *ModelHistory) fieldPaths(obj any, ctx *web.EventContext) []FieldPath {
	var paths []string
	model := mh.mb.NewModel()
	var walk func(prefix string, t reflect.Type, depth int)
	walk = func(prefix string, t reflect.Type, depth int) {
		paths = append(paths, prefix)
		if depth <= 0 {
			return
		}
		for t != nil && t.Kind() == reflect.Ptr {
			t = t.Elem()
		}
		// Only plain structs are expanded; a media box / time / other value type
		// is compared whole.
		if t == nil || t.Kind() != reflect.Struct || isWholeValueType(t) {
			return
		}
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			if !f.IsExported() {
				continue
			}
			walk(prefix+"."+f.Name, f.Type, depth-1)
		}
	}
	var out []FieldPath
	for _, f := range mh.resolved {
		paths = paths[:0]
		if fn := mh.subPaths[f]; fn != nil {
			top := mh.pathLabels(f, ctx)
			out = append(out, FieldPath{Path: f, Label: strings.Join(top, LabelSep)})
			if obj != nil {
				for _, p := range fn(obj) {
					label := strings.Join(append(append([]string(nil), top...), p.Label), LabelSep)
					if p.Label == "" {
						label = ""
					}
					out = append(out, FieldPath{Path: f + "." + p.Path, Label: label})
				}
			}
			continue
		}
		if obj != nil && mh.opens(f) {
			// by its form
			top := mh.pathLabels(f, ctx)
			out = append(out, FieldPath{Path: f, Label: strings.Join(top, LabelSep)})
			root := mh.recordNode(mh.formOf(f), obj, presets.EDIT, mh.mb.MustRecordID(obj).String(), ctx)
			var walk func(n *presets.PathNode, labels []string)
			walk = func(n *presets.PathNode, labels []string) {
				for _, in := range n.Children() {
					label := in.Label
					if label == "" {
						label = in.Name
					}
					ls := append(slices.Clone(labels), label)
					out = append(out, FieldPath{Path: in.Path, Label: strings.Join(ls, LabelSep)})
					walk(in, ls)
				}
			}
			walk(root.At(f), top)
			continue
		}
		if ft, ok := structFieldType(model, f); ok {
			walk(f, ft, 2)
		} else {
			paths = append(paths, f)
		}
		for _, p := range paths {
			out = append(out, FieldPath{Path: p, Label: strings.Join(mh.pathLabels(p, ctx), LabelSep)})
		}
	}
	return out
}

// LabelSep joins the labels of a path, from the top: "Configurações ›
// Página › Margens › Superior" (the field filter's tree draws them as a
// breadcrumb, split by it).
const LabelSep = " › "

// pathLabels are the labels of the path p (dotted), from the top: its field's
// by the model, each sub-field's by the nested model of the one above it, or by
// its name when there is none; nil without ctx.
func (mh *ModelHistory) pathLabels(p string, ctx *web.EventContext) []string {
	if ctx == nil {
		return nil
	}
	return pathLabelsOf(mh.mb, strings.Split(p, "."), ctx)
}

// FieldPath is a path of a field the history of a record is filtered by:
// "Settings.page.margins.top", and its words — of FieldSubPaths, relative to
// the field ("Página › Margens › Superior", joined by LabelSep); of the
// filter's options, from the top ("Configurações › Página › …") — what the
// filter shows it by, a search finds it by too.
type FieldPath struct {
	Path, Label string
	// Unknown marks a path the revisions recorded that the record no longer
	// has (a field taken out of its class): the filter shows it warned
	Unknown bool
}

// unknownPaths are the paths the revisions of the record of ctx recorded as
// changed that offered has not — fields taken out of the form, still in its
// history —, by their paths: Unknown, labelled only while a translation of
// their last segment still exists (labels from the top, LabelSep).
func (mh *ModelHistory) unknownPaths(ctx *web.EventContext, offered map[string]bool) []FieldPath {
	key := mh.recordKey(ctx)
	if key == "" {
		return nil
	}
	revs, err := mh.Chain(key)
	if err != nil {
		return nil
	}
	seen := map[string]bool{}
	var out []FieldPath
	for i := range revs {
		for _, c := range revs[i].ChangedFields.Data {
			if offered[c] || seen[c] {
				continue
			}
			seen[c] = true
			p := FieldPath{Path: c, Unknown: true}
			labels := mh.pathLabels(c, ctx)
			last := c[strings.LastIndex(c, ".")+1:]
			if n := len(labels); n > 0 && labels[n-1] != last {
				p.Label = strings.Join(labels, LabelSep)
			}
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

// opens says the field f has a form of its own that says what is inside it
// (presets.PathOpener).
func (mh *ModelHistory) opens(f string) bool {
	if mh.mb == nil {
		return false
	}
	fb := mh.formOf(f)
	segs := strings.Split(f, ".")
	for _, seg := range segs[:len(segs)-1] {
		if fb = nestedFields(fb, seg); fb == nil {
			return false
		}
	}
	field := fb.GetField(segs[len(segs)-1])
	return field != nil && field.GetPathOpener() != nil
}

// formOf are the fields that say the value f: the form's; of a field the form has
// not — written elsewhere, versioned here (ExtraFields) —, those of Diffing, when
// one of them says what is inside it (presets.PathOpener).
func (mh *ModelHistory) formOf(f string) *presets.FieldsBuilder {
	if top := topField(f); !mh.mb.Editing().HasField(top) {
		if fb := &mh.mb.Diffing().FieldsBuilder; fb.HasField(top) && fb.GetField(top).GetPathOpener() != nil {
			return fb
		}
	}
	return &mh.mb.Editing().FieldsBuilder
}

// recordNode is the record obj as the form fb says it (presets.PathNode), in mode
// (DETAIL, EDIT): its fields with no label, said by what shows them.
func (mh *ModelHistory) recordNode(fb *presets.FieldsBuilder, obj any, mode presets.FieldMode, recordKey string, ctx *web.EventContext) *presets.PathNode {
	pctx := detailRequestCtx(ctx, mh.recordHref(recordKey, ctx))
	presets.SetDiff(pctx)
	return fb.PathNode(&presets.ToComponentOptions{OmitErrors: true}, mh.mb.Info(), obj, presets.FieldModeStack{mode}, pctx,
		func(field *presets.FieldContext) { field.HiddenLabel, field.HiddenHint = true, true })
}

// FieldSubPaths gives the paths inside the field (a map: the settings of a
// form) the field filter offers — paths relative to it ("page.margins.top"),
// of the record obj, each with its words —, and so a search of the filter
// finds an inner one ("top"): the revisions that changed it are the ones
// listed (ChangedFields records the paths below a field that changed).
func (mh *ModelHistory) FieldSubPaths(field string, fn func(obj any) []FieldPath) *ModelHistory {
	mh.subPaths[field] = fn
	return mh
}

// isWholeValueType reports whether a struct type is one that should be compared
// as a whole (a media box, a time), not expanded into its internal fields.
func isWholeValueType(t reflect.Type) bool {
	switch t.String() {
	case "time.Time", "media_library.MediaBox", "slug.Slug":
		return true
	}
	// A type that marshals itself specially (implements json.Marshaler) is opaque.
	return t.Implements(reflect.TypeOf((*json.Marshaler)(nil)).Elem())
}
