package admin

import (
	"context"
	"reflect"
	"strconv"
	"strings"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/web"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
	vx "github.com/go-rvq/rvq/x/ui/vuetifyx"
)

// revertActionName is the ParamAction of the confirmation action registered on
// the revisions child's Detailing. All revert buttons open it (a dialog showing
// what will change, grouped by field); confirming runs the revert.
const revertActionName = "revert"

// installRevertConfirm registers the revert confirmation as a Detailing action
// (the ActionForm pattern: a ComponentFunc renders the preview, an UpdateFunc
// applies on confirm). The revert parameters travel as query values and are
// preserved to the confirm submit by the form's MergeQuery.
func (mh *ModelHistory) installRevertConfirm(child *presets.ModelBuilder) {
	child.Detailing().
		Action(revertActionName).
		Icon("mdi-history").
		SetDialogWidth("'min(1500px, 96vw)'").
		SetI18nLabel(func(c context.Context) string { return getMessages(c).Revert }).
		ComponentFunc(func(id string, ctx *web.EventContext) (h.HTMLComponent, error) {
			return mh.revertPreview(ctx), nil
		}).
		UpdateFunc(func(id string, ctx *web.EventContext) error {
			return mh.applyRevert(ctx)
		})
}

// revertButtonClick builds the @click that opens the revert confirmation with
// the given scope. hash is the target revision; field/fields/hunks scope it (all
// empty = whole record). hunksExpr, when set, is a JS expression (locals.hunks).
func (mh *ModelHistory) revertButtonClick(recordKey, targetHash, field, fields, hunksExpr string) string {
	b := web.Plaid().
		EventFunc(actions.Action).
		Query(presets.ParamAction, revertActionName).
		Query(presets.ParamID, targetHash).
		Query(presets.ParamTargetPortal, actions.Dialog.PortalName()).
		Query(presets.ParamOverlay, actions.Dialog).
		Query("record", recordKey).
		Query("hash", targetHash).
		MergeQuery(true)
	if field != "" {
		b.Query("field", field)
	}
	if fields != "" {
		b.Query("fields", fields)
	}
	if hunksExpr != "" {
		b.Query("hunks", web.Var(hunksExpr))
	}
	return b.Go()
}

// applyRevert reads the scope from the request and reverts the parent record to
// the target revision (whole record, named field(s), or selected hunks of one
// field), then navigates to the parent detail. Each revert records a new
// revision (git-revert).
func (mh *ModelHistory) applyRevert(ctx *web.EventContext) (err error) {
	recordKey, err := mh.requestRecordKey(ctx)
	if err != nil {
		return
	}
	hash, err := decodeHash(ctx.R.FormValue("hash"))
	if err != nil {
		return
	}
	id, err := mh.mb.ParseRecordID(recordKey)
	if err != nil {
		return
	}
	obj := mh.mb.NewModel()
	id.SetTo(obj)
	if err = mh.db.First(obj).Error; err != nil {
		return
	}

	field := ctx.R.FormValue("field")
	switch {
	case field != "" && ctx.R.FormValue("hunks") != "":
		var target string
		if rev, rerr := mh.Revision(recordKey, hash); rerr == nil {
			if m, merr := fieldMap(rev); merr == nil {
				target = mh.snapshotText(m, field)
			}
		}
		selected := map[int]bool{}
		_ = ctx.R.ParseForm()
		for _, s := range ctx.R.Form["hunks"] {
			for _, part := range strings.Split(s, ",") {
				if nnum, e := strconv.Atoi(strings.TrimSpace(part)); e == nil {
					selected[nnum] = true
				}
			}
		}
		value := applyHunks(mh.currentText(obj, field), target, selected, mh.IsHTML(field))
		err = mh.applyFieldText(obj, field, value, ctx)
	case field != "":
		err = mh.RevertField(obj, hash, field, ctx)
	case ctx.R.FormValue("fields") != "":
		err = mh.RevertFields(obj, hash, splitCSV(ctx.R.FormValue("fields")), ctx)
	default:
		err = mh.RevertRecord(obj, hash, ctx)
	}
	if err != nil {
		return
	}

	if ctx.Resp != nil {
		presets.ShowMessage(ctx.Resp, getMessages(ctx.Context()).Reverted, "success")
		ctx.Resp.PushState = web.Location(nil).URL(mh.mb.Info().DetailingHref(recordKey))
	}
	return
}

func splitCSV(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// revertChange is a field a revert changes: its value now and after it, as
// the texts compared, and their language.
type revertChange struct {
	field, language, current, reverted string
}

// revertChanges computes, per affected field, the current value and the value
// after the revert. Only fields that actually change appear.
func (mh *ModelHistory) revertChanges(ctx *web.EventContext) (recordKey string, byField []revertChange, err error) {
	if recordKey, err = mh.requestRecordKey(ctx); err != nil {
		return
	}
	hash, err := decodeHash(ctx.R.FormValue("hash"))
	if err != nil {
		return
	}
	cur, err := mh.currentRecord(recordKey)
	if err != nil {
		return
	}
	curMap, _, err := mh.snapshot(cur)
	if err != nil {
		return
	}
	rev, err := mh.Revision(recordKey, hash)
	if err != nil {
		return
	}
	targetMap, err := fieldMap(rev)
	if err != nil {
		return
	}

	field := ctx.R.FormValue("field")
	var fields []string
	switch {
	case field != "":
		fields = []string{field}
	case ctx.R.FormValue("fields") != "":
		fields = splitCSV(ctx.R.FormValue("fields"))
	default:
		fields = mh.resolved
	}
	// What the preview promises is what the revert does: a field it may not
	// restore is not part of either.
	fields = mh.revertible(fields)

	_ = ctx.R.ParseForm()
	hunksSel := map[int]bool{}
	partial := field != "" && ctx.R.FormValue("hunks") != ""
	if partial {
		for _, s := range ctx.R.Form["hunks"] {
			for _, part := range strings.Split(s, ",") {
				if nnum, e := strconv.Atoi(strings.TrimSpace(part)); e == nil {
					hunksSel[nnum] = true
				}
			}
		}
	}

	for _, f := range fields {
		var curVal, newVal string
		language := mh.revertLanguage(f)
		if partial && f == field {
			// Codec-aware: diff/apply happen on the text form (e.g. YAML).
			curVal = mh.currentText(cur, f)
			newVal = applyHunks(curVal, mh.snapshotText(targetMap, f), hunksSel, mh.IsHTML(f))
		} else if _, ok := mh.fieldCodecs[f]; ok {
			// as its text form too, whole
			curVal, newVal = mh.snapshotText(curMap, f), mh.snapshotText(targetMap, f)
		} else {
			curVal = prismText(curMap, f, language)
			newVal = prismText(targetMap, f, language)
		}
		if curVal == newVal {
			continue
		}
		byField = append(byField, revertChange{field: f, language: language, current: curVal, reverted: newVal})
	}
	return
}

// revertLanguage is the language a field's value is compared in: HTML's, the
// one it was given (FieldLanguage), JSON for a structured value.
func (mh *ModelHistory) revertLanguage(field string) string {
	if mh.IsHTML(field) {
		return "html"
	}
	if l := mh.fieldLanguage(field); l != "" {
		return l
	}
	if ft, ok := structFieldType(mh.mb.NewModel(), field); ok {
		for ft.Kind() == reflect.Ptr {
			ft = ft.Elem()
		}
		switch ft.Kind() {
		case reflect.Struct, reflect.Slice, reflect.Map, reflect.Array:
			return "json"
		}
	}
	return ""
}

// revertFiles are the changes as the files of a diff browser, each named by
// its field's label (a nested one in the folder of its parent's).
func (mh *ModelHistory) revertFiles(changes []revertChange, ctx *web.EventContext) []vx.DiffFile {
	files := make([]vx.DiffFile, 0, len(changes))
	named := map[string]bool{}
	for _, c := range changes {
		name := strings.ReplaceAll(mh.fieldLabelPath(c.field, ctx), " / ", "/")
		if name == "" || named[name] {
			// the browser knows a file by its path: one of its own
			name = strings.TrimSpace(name + " (" + c.field + ")")
		}
		named[name] = true
		status := "M"
		switch {
		case c.current == "":
			status = "A"
		case c.reverted == "":
			status = "D"
		}
		files = append(files, vx.NewDiffFile(name, status, c.language, c.current, c.reverted))
	}
	return files
}

// revertPreview renders the confirmation body: the fields the revert changes,
// browsed as the changes of a git (vx-diff-browser) — each one's value now and
// after the revert side by side, aligned, scrolling together.
func (mh *ModelHistory) revertPreview(ctx *web.EventContext) h.HTMLComponent {
	msgr := getMessages(ctx.Context())
	_, changes, err := mh.revertChanges(ctx)
	if err != nil {
		return v.VAlert(literal(err.Error())).Type(v.TypeError).Variant(v.VariantTonal)
	}
	if len(changes) == 0 {
		return v.VAlert(h.Text(msgr.NoChanges)).Type("info").Variant(v.VariantTonal)
	}
	return h.Div(
		v.VAlert(h.Text(msgr.RevertConfirmHint)).Type("warning").Variant(v.VariantTonal).Density(v.DensityCompact).Class("mb-3"),
		vx.VXDiffBrowser(mh.revertFiles(changes, ctx)...).Height("65vh").
			Attr("files-title", msgr.Changes, "old-label", msgr.Current, "new-label", msgr.AfterRevert,
				"tree-text", msgr.FieldsTree),
	).Attr("data-revert-changes", len(changes))
}
