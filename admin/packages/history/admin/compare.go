package admin

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"sort"
	"strconv"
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
// it (OLD ↔ NEW swapped) in place.
func (mh *ModelHistory) compare(recordKey string, aHash, bHash histmodels.Hash, ctx *web.EventContext) (h.HTMLComponent, error) {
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

// compareInner shows the differences between revision aHash (OLD) and bHash
// (NEW), one collapsible panel per CHANGED field (unchanged fields are omitted).
// Each panel shows OLD (removals highlighted red) beside NEW (additions
// highlighted green): text/HTML fields through the model's DetailingBuilder with
// documize/html-diff, structured fields (struct, foreign key, slice) as a
// readable JSON summary. A top "invert" button swaps OLD and NEW.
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

	// Whether NEW (bHash) is the record's current revision — "compare with
	// current". Then the sides read Current | Revision; otherwise Before | After.
	withCurrent := false
	if latest, lerr := mh.latestHash(recordKey); lerr == nil && len(latest) > 0 {
		withCurrent = bytes.Equal(bHash, latest)
	}

	// Invert swaps OLD and NEW: re-render the portal with a/b exchanged.
	invertBtn := v.VBtn("").Icon("mdi-swap-horizontal").
		Variant(v.VariantTonal).Size(v.SizeSmall).
		Attr("title", msgr.Invert).
		Attr("@click", web.Plaid().
			EventFunc(mh.compareEventName()).
			Query("record", recordKey).
			Query("a", bHash.String()).
			Query("b", aHash.String()).
			Go())

	// Merged toggles each field between OLD | NEW and a single merged diff.
	mergedBtn := v.VBtn("").Icon("mdi-vector-difference").
		Variant(v.VariantTonal).Size(v.SizeSmall).Class("me-2").
		Attr("title", msgr.Merged).
		Attr("@click", "locals.showMerged = !locals.showMerged")

	// Revert the whole record to the OLD revision (revA) — a new revision is
	// recorded (git-revert). The event reloads the parent detail afterwards.
	revertAllBtn := v.VBtn("").Icon("mdi-history").
		Variant(v.VariantTonal).Size(v.SizeSmall).Color("warning").Class("me-2").
		Attr("title", msgr.Revert).
		Attr("@click", mh.revertButtonClick(recordKey, aHash.String(), "", "", ""))

	head := h.Div(
		h.Div(
			revInfoHeader(ctx, revA, msgr),
			h.Span(" → ").Class("mx-2 text-medium-emphasis"),
			revInfoHeader(ctx, revB, msgr),
		).Class("d-flex align-center flex-wrap"),
		h.Div(revertAllBtn, mergedBtn, invertBtn).Class("ms-auto d-flex align-center"),
	).Class("d-flex align-center justify-space-between mb-3")

	var panels h.HTMLComponents
	var open []string
	for _, f := range fields {
		if sameFieldValue(am, bm, f) {
			continue // unchanged — omit (fieldValue follows nested paths)
		}
		panels = append(panels, mh.fieldPanel(f, oldObj, newObj, am, bm, recordKey, aHash, withCurrent, ctx, msgr))
		open = append(open, strconv.Itoa(len(panels)-1))
	}

	if len(panels) == 0 {
		return h.Div(head, v.VAlert(h.Text(msgr.NoChanges)).
			Type("info").Variant(v.VariantTonal).Density(v.DensityComfortable)), nil
	}

	// The scope holds showMerged (the merged-view toggle); open every changed
	// field by default, each collapsible.
	return web.Scope(
		h.Div(
			head,
			v.VExpansionPanels(panels...).
				Attr("multiple", true).
				Attr(":model-value", "["+strings.Join(open, ",")+"]"),
		),
	).LocalsInit("{ showMerged: false }"), nil
}

// fieldPanel is one collapsible field diff: OLD and NEW side by side, plus — for
// a text/HTML field — a merged view below with removals highlighted red (struck)
// and additions green (documize/html-diff returns one merged result, not one per
// version). A structured field shows its before/after JSON.
// revertFieldButton is the whole-field "revert to this (OLD) revision" button.
// In the panel title it needs @click.stop (so it doesn't toggle the panel) and
// ms-auto; in a content top bar it uses a plain @click.
func revertFieldButton(mh *ModelHistory, f, recordKey string, aHash histmodels.Hash, msgr *Messages, inTitle bool) h.HTMLComponent {
	// A field the revert may not restore is still compared — it is part of the
	// history — but there is nothing to offer here.
	if !mh.Revertible(f) {
		return nil
	}

	btn := v.VBtn("").Icon("mdi-history").
		Variant(v.VariantText).Size(v.SizeSmall).Color("warning").
		Attr("title", msgr.Revert)
	click := mh.revertButtonClick(recordKey, aHash.String(), f, "", "")
	if inTitle {
		btn.Class("ms-auto me-2").Attr("@click.stop", click)
	} else {
		btn.Attr("@click", click)
	}
	return btn
}

func (mh *ModelHistory) fieldPanel(f string, oldObj, newObj any, am, bm map[string]json.RawMessage, recordKey string, aHash histmodels.Hash, withCurrent bool, ctx *web.EventContext, msgr *Messages) h.HTMLComponent {
	side := func(label string, body h.HTMLComponent, cls string) *h.HTMLTagBuilder {
		return h.Div(
			h.Div(h.Strong(label)).Class("text-caption text-medium-emphasis mb-1"),
			body,
		).Class("flex-1-1-0 " + cls)
	}

	var (
		children   h.HTMLComponents
		titleExtra = revertFieldButton(mh, f, recordKey, aHash, msgr, true)
	)

	// A partial-capable field compared against the current revision shows only the
	// clickable partial-revert diff (Current | Revision), whose whole-field Revert
	// button leads its top bar — so there is a single side-by-side, not a second.
	if withCurrent && mh.AcceptsPartial(f) {
		if cur, cerr := mh.currentRecord(recordKey); cerr == nil {
			leading := revertFieldButton(mh, f, recordKey, aHash, msgr, false)
			curVal, tgtVal := mh.currentText(cur, f), mh.snapshotText(am, f)
			if mh.IsHTML(f) {
				// HTML: block-level hunks (vx-diff-hunks), so a hunk is a whole
				// <p>…</p>, not a shard.
				children = append(children, mh.hunkSelectPanel(
					recordKey, f, curVal, tgtVal, aHash.String(), leading, ctx))
			} else {
				// Text (and codec-backed fields like a JSON map edited as YAML):
				// the Prism code panel — syntax highlighting with the changed spans
				// clickable to select their hunk for partial revert.
				children = append(children, mh.prismCodeHunkPanel(
					recordKey, f, mh.fieldLanguage(f), curVal, tgtVal, aHash.String(), leading, ctx))
			}
			titleExtra = nil
		}
	}

	// Otherwise the plain side-by-side diff: Current | Revision when comparing with
	// the current revision, Before | After when comparing two past revisions.
	if children == nil {
		oldC, newC, mergedC := mh.diffField(f, oldObj, newObj, am, bm, recordKey, ctx, msgr)
		leftLabel, rightLabel, leftC, rightC := msgr.Old, msgr.New, oldC, newC
		if withCurrent {
			// NEW is the current; OLD is the selected revision.
			leftLabel, rightLabel, leftC, rightC = msgr.Current, msgr.Revision, newC, oldC
		}
		children = h.HTMLComponents{
			h.Div(
				side(leftLabel, leftC, "pe-2").Style("border-right:1px solid rgba(0,0,0,.12)"),
				side(rightLabel, rightC, "ps-2"),
			).Class("d-flex align-start").Attr("v-if", "!locals.showMerged"),
		}
		if mergedC != nil {
			children = append(children, h.Div(mergedC).Class("pa-1").Attr("v-if", "locals.showMerged"))
		}
	}

	return v.VExpansionPanel(
		v.VExpansionPanelTitle().Children(
			h.Div(
				h.Strong("").Children(literal(mh.fieldLabelPath(f, ctx))),
				titleExtra,
			).Class("d-flex align-center flex-grow-1"),
		),
		v.VExpansionPanelText().Children(children...),
	)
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

// detailComponent renders obj's given fields through the historized model's own
// DetailingBuilder. It renders as if the request were on the parent's detail
// path (/…/posts/{id}) — the builder derives its URLs/events from the request
// path, so rendering from the nested /…/revisions subpath would point them at
// the wrong route.
func (mh *ModelHistory) detailComponent(obj any, recordKey string, fields []string, ctx *web.EventContext) (h.HTMLComponent, *web.EventContext) {
	pctx := detailRequestCtx(ctx, mh.mb.Info().DetailingHref(recordKey))
	// Tell field detail components they are rendering a diff, so e.g. the TipTap
	// field emits plain HTML instead of its interactive editor.
	presets.SetDiff(pctx)
	if len(fields) == 0 {
		return h.Div(), pctx
	}
	fb := *mh.mb.Detailing().FieldsBuilder.Only(anySlice(fields)...)
	comp := fb.ToComponent(
		&presets.ToComponentOptions{}, mh.mb.Info(), obj, presets.FieldModeStack{presets.DETAIL}, pctx)
	return comp, pctx
}

func anySlice(ss []string) []any {
	r := make([]any, len(ss))
	for i, s := range ss {
		r[i] = s
	}
	return r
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

// detailHTML renders obj's given (text/HTML) fields to an HTML string — the
// input to the visual diff. Empty when there are no such fields.
func (mh *ModelHistory) detailHTML(obj any, recordKey string, fields []string, ctx *web.EventContext) (string, error) {
	if len(fields) == 0 {
		return "", nil
	}
	comp, pctx := mh.detailComponent(obj, recordKey, fields, ctx)
	var buf bytes.Buffer
	// Render with the EventContext in the context: detail field components (e.g. a
	// media box, QMediaBoxBuilder.Write) look it up via web.MustGetEventContext,
	// which panics ("EventContext required") when it is missing.
	c := web.ContextWithEventContext(pctx.Context(), pctx)
	if err := h.Fprint(&buf, comp, c); err != nil {
		return "", err
	}
	return buf.String(), nil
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
// by the model, each sub-field's by the nested model of the one above it (its
// name when there is none); nil without ctx.
func (mh *ModelHistory) pathLabels(p string, ctx *web.EventContext) []string {
	if ctx == nil {
		return nil
	}
	mb := mh.mb
	var out []string
	for _, seg := range strings.Split(p, ".") {
		out = append(out, fieldLabelOf(mb, seg, ctx))
		mb = nestedModelOf(mb, seg)
	}
	return out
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
