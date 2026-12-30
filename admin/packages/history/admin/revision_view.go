package admin

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"

	h "github.com/go-rvq/htmlgo"
	histmodels "github.com/go-rvq/rvq/admin/packages/history/models"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/web"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
	"gorm.io/gorm"
)

// The detail of a revision (go-rvq/rvq#35): the record as it was then — made
// of the revision's fields alone, so a record deleted since shows too —, a
// bar atop it saying it is a revision (and that the record is deleted, when
// it is), and the action Compare: the revisions in a dialog, this one the
// reference each of them is compared with.

// ActionCompareRevisions is the action of the detail of a revision that opens
// its revisions, it the reference (ParamReference).
const ActionCompareRevisions = "compare_revisions"

// ParamReference is the parameter of the listing of the revisions naming the
// revision (its hash, hex) each of them is compared with — told apart as
// ParamHighlight; none, each is compared with the current one.
const ParamReference = "reference"

// referenceOf is the reference revision of the request (nil none).
func referenceOf(ctx *web.EventContext) histmodels.Hash {
	s := ctx.R.URL.Query().Get(ParamReference)
	if s == "" {
		s = ctx.R.FormValue(ParamReference)
	}
	if s == "" || len(s) > 128 {
		return nil
	}
	h, err := decodeHash(s)
	if err != nil {
		return nil
	}
	return h
}

// referenceListPortal is where the detail of the revision hash opens its
// revisions, it their reference: a portal of the detail, so their dialog
// opens over it (and theirs, the comparisons of a row, over them: the
// listing's Temp).
func referenceListPortal(hash histmodels.Hash) string {
	return "historyReferenceList_" + hash.String()
}

// compareRowEventName is the event comparing a revision of the listing with
// its reference, or with the current one.
func (mh *ModelHistory) compareRowEventName() string { return "history_compare_row_" + mh.table }

// deletion is the revision of the deletion of the record (nil: none
// recorded) and whether the record is deleted: gone from its table, or out
// of its default scope (a soft delete).
func (mh *ModelHistory) deletion(recordKey string) (*histmodels.Revision, bool) {
	if _, err := mh.currentRecord(recordKey); !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, false
	}
	var rev histmodels.Revision
	if err := mh.db.Session(&gorm.Session{}).Table(mh.table).
		Where("record_key = ? AND event = ?", recordKey, histmodels.EventDeleted).
		Order("created_at DESC").Take(&rev).Error; err != nil {
		return nil, true
	}
	return &rev, true
}

// installRevisionView makes the detail of a revision the record as of it:
// its bar (Info), the record (Snapshot), the action Compare.
func (mh *ModelHistory) installRevisionView(child *presets.ModelBuilder) {
	d := child.Detailing()
	d.Field("Info").ComponentFunc(func(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
		return mh.revisionBar(field.Obj.(*histmodels.Revision), ctx)
	})
	d.Field("Snapshot").
		SetI18nLabel(func(c context.Context) string { return getMessages(c).RevisionSnapshot }).
		ComponentFunc(func(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
			comp, err := mh.revisionView(field.Obj.(*histmodels.Revision), ctx)
			if err != nil {
				return v.VAlert(literal(err.Error())).Type(v.TypeError).Variant(v.VariantTonal)
			}
			return comp
		})

	d.Action(ActionCompareRevisions).
		SetI18nLabel(func(c context.Context) string { return getMessages(c).CompareRevisions }).
		Icon("mdi-compare").
		// beside the edit, a click opening the revisions over the detail
		ToolbarButton(nil).
		OnClick(func(ctx *web.EventContext, id string, obj any) string {
			rev := obj.(*histmodels.Revision)
			return web.Plaid().URL(child.Info().ListingHrefCtx(ctx)).EventFunc(actions.OpenListingDialog).
				Query(ParamReference, rev.Hash.String()).
				Query(presets.ParamOverlay, actions.Dialog.String()).
				Query(presets.ParamTargetPortal, referenceListPortal(rev.Hash)).
				Go()
		})

	child.RegisterEventFunc(mh.compareRowEventName(), mh.compareRowEvent)
}

// revisionBar is the bar atop the detail of the revision rev: that it is a
// revision (its hash, when, by whom; the current one told), the record
// deleted when it is; the portal of its revisions' dialog.
func (mh *ModelHistory) revisionBar(rev *histmodels.Revision, ctx *web.EventContext) h.HTMLComponent {
	msgr := getMessages(ctx.Context())
	head := h.HTMLComponents{
		h.Strong(msgr.RevisionDetail),
		h.Code(shortHash(rev.Hash)).Class("ms-2"),
		h.Span(" · " + presets.InTimeLocation(ctx, rev.CreatedAt).Format("02/01/2006 15:04")),
	}
	if rev.Creator != "" {
		head = append(head, literal(" · "+rev.Creator))
	}
	if cur := mh.cachedLatestHash(rev.RecordKey, ctx); len(cur) > 0 && bytes.Equal(cur, rev.Hash) {
		head = append(head, v.VChip(h.Text(msgr.Current)).Color("success").Size(v.SizeXSmall).Variant(v.VariantTonal).Class("ms-2"))
	}
	comps := h.HTMLComponents{
		v.VAlert(h.Div(head...).Class("d-flex align-center flex-wrap")).
			Type(v.TypeInfo).Variant(v.VariantTonal).Density(v.DensityCompact).Class("mb-2").
			Attr("data-history-revision", rev.Hash.String()),
	}
	if del, deleted := mh.deletion(rev.RecordKey); deleted {
		// in the trash: its notices, as its detail there shows them
		if obj, pctx := mh.trashed(rev.RecordKey, ctx); obj != nil {
			if notices := mh.mb.Detailing().Notices(obj, pctx); len(notices) > 0 {
				comps = append(comps, h.Div(notices...).Attr("data-history-record-deleted", true))
				return append(comps, web.Portal().Name(referenceListPortal(rev.Hash)))
			}
		}
		// gone: when and by whom, its revision of the deletion
		text := msgr.RecordDeleted
		if del != nil {
			text = fmt.Sprintf(msgr.RecordDeletedAt,
				presets.InTimeLocation(ctx, del.CreatedAt).Format("02/01/2006 15:04"), del.Creator)
		}
		comps = append(comps, v.VAlert(literal(text)).Type(v.TypeWarning).Variant(v.VariantTonal).
			Density(v.DensityCompact).Class("mb-2").Attr("data-history-record-deleted", true))
	}
	return append(comps, web.Portal().Name(referenceListPortal(rev.Hash)))
}

// trashed is the record recordKey deleted softly — in the trash —, as its
// detail fetches it there (who may see the trash), on the path of its detail
// (pctx); nil: gone, or not the user's to see.
func (mh *ModelHistory) trashed(recordKey string, ctx *web.EventContext) (any, *web.EventContext) {
	id, err := mh.mb.ParseRecordID(recordKey)
	if err != nil {
		return nil, nil
	}
	pctx := detailRequestCtx(ctx, mh.recordHref(recordKey, ctx))
	obj := mh.mb.NewModel()
	id.SetTo(obj)
	if mh.mb.Detailing().GetFetchFunc()(obj, id, pctx) != nil || !mh.mb.IsDeleted(obj) {
		return nil, nil
	}
	return obj, pctx
}

// revisionView is the record as of the revision rev, as the model draws it:
// its versioned fields by its detail (its form, a model with no detail), in
// the mode of a detail; a field neither has, its value as its comparison
// draws a side.
func (mh *ModelHistory) revisionView(rev *histmodels.Revision, ctx *web.EventContext) (h.HTMLComponent, error) {
	obj, err := mh.applied(rev)
	if err != nil {
		return nil, err
	}
	snap, err := fieldMap(rev)
	if err != nil {
		return nil, err
	}
	fb := mh.mb.Editing().FieldsBuilder
	if mh.mb.HasDetailing() {
		fb = mh.mb.Detailing().FieldsBuilder
	}
	msgr := getMessages(ctx.Context())
	var (
		drawn []any
		rest  h.HTMLComponents
	)
	for _, f := range mh.resolved {
		if _, ok := snap[f]; !ok {
			continue
		}
		if !strings.ContainsAny(f, ".[") && fb.HasField(f) {
			drawn = append(drawn, f)
			continue
		}
		value := mh.openedDetail(f, obj, rev.RecordKey, ctx)
		if value == nil {
			_, value, _ = mh.diffField(f, obj, obj, snap, snap, rev.RecordKey, ctx, msgr)
		}
		rest = append(rest, h.Div(
			h.Div(literal(mh.fieldLabelPath(f, ctx))).Class("text-caption text-medium-emphasis mb-1"),
			value,
		).Class("mb-4").Attr("data-history-field", f))
	}
	var form h.HTMLComponent
	if len(drawn) > 0 {
		// as on the record's own path (its URLs, its events), a detail's
		// mode — a rich text drawn as its HTML (SetDiff)
		pctx := detailRequestCtx(ctx, mh.recordHref(rev.RecordKey, ctx))
		presets.SetDiff(pctx)
		only := *fb.Only(drawn...)
		form = only.ToComponent(&presets.ToComponentOptions{}, mh.mb.Info(), obj,
			presets.FieldModeStack{presets.DETAIL}, pctx)
	}
	return h.Div(form, rest).Attr("data-history-revision-view", rev.Hash.String()), nil
}

// openedDetail is the field f of obj, of a form of its own (presets.PathOpener) and
// not in the detail, as that form shows it; nil, it is not such a one.
func (mh *ModelHistory) openedDetail(f string, obj any, recordKey string, ctx *web.EventContext) h.HTMLComponent {
	fb := &mh.mb.Editing().FieldsBuilder
	if field := fb.GetField(f); field == nil || field.GetPathOpener() == nil {
		return nil
	}
	n := mh.recordNode(fb, obj, presets.DETAIL, recordKey, ctx).At(f)
	if n == nil || n.Detail == nil {
		return nil
	}
	return n.Detail()
}

// compareRowEvent compares the revision of a row of the listing ("hash") with
// the reference ("reference"), or — none — with the current revision, in a
// dialog of the listing's ("portal").
func (mh *ModelHistory) compareRowEvent(ctx *web.EventContext) (r web.EventResponse, err error) {
	recordKey, err := mh.requestRecordKey(ctx)
	if err != nil {
		return
	}
	row, err := decodeHash(ctx.R.FormValue("hash"))
	if err != nil {
		return
	}
	other := referenceOf(ctx)
	if len(other) == 0 {
		if other, err = mh.latestHash(recordKey); err != nil {
			return
		}
	}
	comp, err := mh.compare(recordKey, row, other, ctx)
	if err != nil {
		return
	}
	msgr := getMessages(ctx.Context())
	title := msgr.CompareCurrent
	if len(referenceOf(ctx)) > 0 {
		title = msgr.CompareReference
	}
	cb := &presets.ContentComponentBuilder{
		Context: ctx,
		Title:   title,
		Body:    comp,
		Overlay: &presets.ContentComponentBuilderOverlay{Mode: actions.Dialog},
	}
	mh.mb.Builder().Dialog().SetValidWidth("90vw").SetScrollable(true).
		SetValidTargetPortalName(ctx.R.FormValue("portal")).
		Respond(ctx, &r, cb.BuildOverlay())
	return
}

// compareRowButton is the button of the row of the revision rev comparing it
// with the reference of the listing, or with the current revision (none for
// the reference itself, or the current one with no reference).
func (mh *ModelHistory) compareRowButton(child *presets.ModelBuilder, rev *histmodels.Revision, ctx *web.EventContext) h.HTMLComponent {
	msgr := getMessages(ctx.Context())
	ref := referenceOf(ctx)
	title := msgr.CompareReference
	if len(ref) == 0 {
		title = msgr.CompareCurrent
		ref = mh.cachedLatestHash(rev.RecordKey, ctx)
	}
	if len(ref) == 0 || bytes.Equal(ref, rev.Hash) {
		return nil
	}
	// the listing's portal of its dialogs: the comparison over it
	portal := child.Listing().Portals(ctx.R.FormValue(presets.ParamPortalID)).Temp()
	click := web.Plaid().URL(child.Info().ListingHrefCtx(ctx)).EventFunc(mh.compareRowEventName()).
		Query("hash", rev.Hash.String()).
		Query("portal", portal).
		Query(presets.ParamOverlay, actions.Dialog.String())
	if r := referenceOf(ctx); len(r) > 0 {
		click.Query(ParamReference, r.String())
	}
	return v.VBtn("").Icon("mdi-compare").Variant(v.VariantText).Size(v.SizeSmall).Density(v.DensityCompact).
		Class("ms-1").Attr("title", title).Attr("@click.stop", click.Go()).
		Attr("data-history-compare-row", rev.Hash.String())
}
