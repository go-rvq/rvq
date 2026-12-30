package admin

import (
	"context"
	"slices"
	"strconv"
	"strings"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/perm"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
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
		BuildComponentFunc(func(id string, ctx *web.EventContext, b *presets.ContentComponentBuilder) error {
			if ctx.R.Context().Value(nothingToRevert{}) != nil {
				// nothing the user may edit: nothing to confirm
				b.PrimaryAction, b.BottomActions = nil, nil
			}
			return nil
		}).
		UpdateFunc(func(id string, ctx *web.EventContext) error {
			return mh.applyRevert(ctx)
		})
}

// revertButtonClick builds the @click that opens the revert confirmation with
// the given scope. hash is the target revision; field (a
// name, or a web.Var)/fields/hunks scope it (all empty = whole record). hunksExpr, when set, is a JS expression (locals.hunks).
func (mh *ModelHistory) revertButtonClick(ctx *web.EventContext, recordKey, targetHash string, field any, fields, hunksExpr string) string {
	b := mh.revisionsEvent(ctx).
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

// revisionsEvent is an event of the revisions of the record of the request, sent
// to their address: what shows them may be a dialog over another page (the
// listing of the records), whose address would not know the event.
func (mh *ModelHistory) revisionsEvent(ctx *web.EventContext) *web.VueEventTagBuilder {
	return web.Plaid().URL(mh.revisions.Info().ListingHrefCtx(ctx))
}

// targetHash is the revision a revert of the request goes to: its "hash", else
// the record of the action (opened by the menu of the revision's detail).
func targetHash(ctx *web.EventContext) string {
	if s := ctx.R.FormValue("hash"); s != "" {
		return s
	}
	return ctx.R.FormValue(presets.ParamID)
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
	hash, err := decodeHash(targetHash(ctx))
	if err != nil {
		return
	}
	obj, err := mh.loadedRecord(recordKey, ctx)
	if err != nil {
		return
	}

	if !mh.mb.Editing().CanEditObj(obj, ctx) {
		return perm.PermissionDenied
	}

	field, edits := ctx.R.FormValue("field"), editedParam(ctx)
	if err = mh.verifyStamp(obj, ctx); err != nil {
		return
	}
	if err = mh.checkRequested(obj, edits, ctx); err != nil {
		return
	}
	switch {
	case field != "" && ctx.R.FormValue("hunks") != "" && !mh.goesWhole(field):
		var target string
		if rev, rerr := mh.Revision(recordKey, hash); rerr == nil {
			if m, merr := fieldMap(rev); merr == nil {
				target = mh.snapshotText(m, field)
			}
		}
		value := applyHunks(mh.currentText(obj, field), target, hunksParam(ctx), mh.IsHTML(field))
		err = mh.applyFieldText(obj, field, value, ctx)
	case field != "" && !mh.Revertible(field):
		// (it refuses)
		err = mh.RevertField(obj, hash, field, ctx)
	default:
		// what its preview shows, value by value: those the user may edit
		err = mh.revertEdited(obj, edits, ctx)
	}
	if err != nil {
		return
	}

	if ctx.Resp != nil {
		presets.ShowMessage(ctx.Resp, getMessages(ctx.Context()).Reverted, "success")
		ctx.Resp.PushState = web.Location(nil).URL(mh.recordHref(recordKey, ctx))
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

// revertCompare compares the record as it is with it as the revert of the
// request leaves it: the fields that change, and only those it may restore.
func (mh *ModelHistory) revertCompare(ctx *web.EventContext) (c *fieldsCompare, entries []*fieldEntry, err error) {
	recordKey, err := mh.requestRecordKey(ctx)
	if err != nil {
		return
	}
	hash, err := decodeHash(targetHash(ctx))
	if err != nil {
		return
	}
	cur, err := mh.loadedRecord(recordKey, ctx)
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
	target, err := mh.applied(rev)
	if err != nil {
		return
	}
	targetMap, err := fieldMap(rev)
	if err != nil {
		return
	}
	if err = mh.fillOwned(target, targetMap, curMap); err != nil {
		return
	}
	curMap = mh.fold(curMap)
	targetMap = mh.keepGroups(mh.fold(targetMap), curMap)
	msgr := getMessages(ctx.Context())
	c = &fieldsCompare{
		mode: presets.REVERT, mh: mh, recordKey: recordKey, ctx: ctx, msgr: msgr,
		left:  compareSide{label: msgr.Current, obj: cur, snap: curMap},
		right: compareSide{label: msgr.AfterRevert, obj: target, snap: targetMap},
	}

	field := ctx.R.FormValue("field")
	_ = ctx.R.ParseForm()
	if field != "" && ctx.R.FormValue("hunks") != "" && !mh.goesWhole(field) {
		// some of its changes: on its text (its codec's: a YAML)
		if !mh.Revertible(field) {
			return
		}
		curVal := mh.currentText(cur, field)
		newVal := applyHunks(curVal, mh.snapshotText(targetMap, field), hunksParam(ctx), mh.IsHTML(field))
		if curVal != newVal {
			entries = []*fieldEntry{c.textEntry(field, c.language(field), curVal, newVal)}
			entries[0].denied = !mh.mayWrite(cur, field, ctx)
		}
		return
	}

	fields := mh.resolved
	switch {
	case field != "":
		fields = []string{field}
	case ctx.R.FormValue("fields") != "":
		fields = splitCSV(ctx.R.FormValue("fields"))
	}
	// What the preview promises is what the revert does: a field it may not
	// restore, or the revision does not have, is not part of either.
	var restored []string
	for _, f := range mh.revertible(mh.grouped(mh.withUnits(fields))) {
		_, ok := navigateRaw(targetMap, f)
		if !ok && f != topField(f) && c.dynamic(f) {
			// a key its JSON does not write: nothing, of a field it has
			_, ok = navigateRaw(targetMap, mh.holder(f))
		}
		if ok {
			restored = append(restored, f)
		}
	}
	entries = c.entries(restored)
	for _, e := range entries {
		e.denied = !mh.mayWrite(cur, e.field, ctx)
	}
	mh.denyUnits(entries)
	return
}

// hunksParam are the changes of a field chosen in the request ("hunks").
func hunksParam(ctx *web.EventContext) map[int]bool {
	out := map[int]bool{}
	_ = ctx.R.ParseForm()
	for _, s := range ctx.R.Form["hunks"] {
		for _, part := range strings.Split(s, ",") {
			if n, err := strconv.Atoi(strings.TrimSpace(part)); err == nil {
				out[n] = true
			}
		}
	}
	return out
}

// nothingToRevert marks the request of a preview with no field the user may edit.
type nothingToRevert struct{}

// revertPreview renders the confirmation body: the fields the revert changes,
// browsed as the changes of a git — each one's value now and after the revert
// side by side.
func (mh *ModelHistory) revertPreview(ctx *web.EventContext) h.HTMLComponent {
	msgr := getMessages(ctx.Context())
	// (read first: a field drawn takes its errors away)
	verr, _ := ctx.Flash.(*web.ValidationErrors)
	wrong := verr.AllFieldErrors()
	c, entries, err := mh.revertCompare(ctx)
	if err != nil {
		return v.VAlert(literal(err.Error())).Type(v.TypeError).Variant(v.VariantTonal)
	}
	if len(entries) == 0 {
		return v.VAlert(h.Text(msgr.NoChanges)).Type("info").Variant(v.VariantTonal)
	}
	// an HTML, block by block
	for _, e := range entries {
		for i := range e.views {
			if e.views[i].name == viewDetail && e.editor == nil && mh.IsHTML(e.field) {
				e.views[i].body, _ = c.revertViews(e.field, "", false)
			}
		}
	}
	var reverted []string
	for _, e := range entries {
		if !e.denied {
			reverted = append(reverted, e.field)
		}
	}
	if len(reverted) == 0 {
		ctx.R = ctx.R.WithContext(context.WithValue(ctx.R.Context(), nothingToRevert{}, true))
	}
	body := h.Div(mh.stampFields(c.left.obj, verr != nil, ctx),
		h.Input("").Type("hidden").Attr(web.VField(revertFieldsKey, strings.Join(reverted, ","))...))
	// refused: its errors, and the texts as they were edited
	if verr != nil {
		// the record's are said over the form already
		var fields web.ValidationErrors
		for f, errs := range wrong {
			for _, e := range errs {
				fields.FieldError(f, e)
			}
		}
		body.AppendChildren(validationAlert(&fields))
		if mh.verifyStamp(c.left.obj, ctx) != nil {
			body.AppendChildren(mh.reopen(ctx))
		}
		edits := editedParam(ctx)
		for f := range edits {
			if !slices.Contains(reverted, f) {
				delete(edits, f)
			}
		}
		// (what was wrong in one is told above: it is as it was)
		_ = c.pendingTexts(edits, ctx)
		if now, err := c.withEdits(edits); err == nil {
			c = now
		}
		edited := map[string]string{}
		for f, text := range edits {
			edited[editedPrefix+f] = text
		}
		for f := range keptParam(ctx) {
			edited[keptPrefix+f] = "1"
		}
		body.Attr(web.VAssign("form", edited)...)
	}
	return body.AppendChildren(
		v.VAlert(h.Text(msgr.RevertConfirmHint)).Type("warning").Variant(v.VariantTonal).Density(v.DensityCompact).Class("mb-3"),
		c.browser(entries, browserOptions{height: "65vh", edit: true}),
	)
}
