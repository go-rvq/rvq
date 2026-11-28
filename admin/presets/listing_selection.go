package presets

import (
	"strconv"
	"strings"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/web"
	. "github.com/go-rvq/rvq/x/ui/vuetify"
	vx "github.com/go-rvq/rvq/x/ui/vuetifyx"
)

// The selection of several records: the listing opened to choose
// (OpenListingDialogForSelection) with ParamSelectMany=1 marks the records
// — the marks kept across the pages and the filters (ParamSelectedIds) —,
// in two tabs: "Selected (n)", the marked ones (in the order of the
// listing, unmarked there; ParamSelectedView=1) — of a selection put in
// order (ParamSelectOrderable=1), a list dragged into it, their order the
// one given —, and "Choose", the listing; "Done" gives them to who opened
// it: its event (SelectedEventParamName), with the ids (ParamSelectedIds, in
// their order) and its config (SelectedEventConfigParamName). The records
// already chosen (ParamSelectedDisabledIds) are marked and fixed. On a phone
// the dialog takes the whole screen.
// The listing of the selection has no aggregates; SelectionConditionFunc
// restricts it and SelectionHiddenFilters hides the filters it fixes.
const (
	ParamSelectMany          = "selectMany"
	ParamSelectedView        = "selectedView"
	ParamSelectedDisabledIds = "selectedDisabledIds"
	// ParamSelectOrderable: the marked are put in order (their tab, a list
	// dragged)
	ParamSelectOrderable = "selectOrderable"
	// ParamSelectReplacing is the id of the one a choice of one replaces (an
	// item of several): its title said at its top (read here, with the
	// permission of reading it — never a text of the client's), with its
	// cancel
	ParamSelectReplacing = "selectReplacing"
)

// IsListingSelection says the request is of the listing opened to choose
// (it has the event to give the choice to).
func IsListingSelection(ctx *web.EventContext) bool {
	return ctx.R.URL.Query().Get(SelectedEventParamName) != ""
}

// IsListingSelectMany says the request is of the listing opened to choose
// several records.
func IsListingSelectMany(ctx *web.EventContext) bool {
	return IsListingSelection(ctx) && ctx.R.URL.Query().Get(ParamSelectMany) == "1"
}

// isSelectOrderable says the marked of the selection are put in order.
func isSelectOrderable(ctx *web.EventContext) bool {
	return IsListingSelectMany(ctx) && ctx.R.URL.Query().Get(ParamSelectOrderable) == "1"
}

// isSelectedView says the listing of the selection shows only the marked.
func isSelectedView(ctx *web.EventContext) bool {
	return IsListingSelectMany(ctx) && ctx.R.URL.Query().Get(ParamSelectedView) == "1"
}

func queryIDs(ctx *web.EventContext, name string) (ids []string) {
	// each once, in its first place (a page marked all again, its marked
	// ones already there)
	// (a set: linear, however many come)
	seen := map[string]struct{}{}
	for _, id := range strings.Split(ctx.R.URL.Query().Get(name), ",") {
		if id = strings.TrimSpace(id); id == "" {
			continue
		}
		if _, ok := seen[id]; !ok {
			seen[id] = struct{}{}
			ids = append(ids, id)
		}
	}
	return
}

// SelectionConditionFunc restricts the listing opened to choose: its
// conditions, only there (the context of who opened it in
// SelectedEventConfigParamName, say).
func (b *ListingBuilder) SelectionConditionFunc(f func(ctx *web.EventContext) []*SQLCondition) *ListingBuilder {
	b.selectionConditionFunc = f
	return b
}

// SelectionHiddenFilters hides the filter items keys (as the FilterDataFunc
// declares them) in the listing opened to choose: the ones its condition
// fixes.
func (b *ListingBuilder) SelectionHiddenFilters(keys ...string) *ListingBuilder {
	b.selectionHiddenFilters = append(b.selectionHiddenFilters, keys...)
	return b
}

// selectionConditions are the conditions of the listing opened to choose: its
// own (SelectionConditionFunc) and, showing only the marked, the ids of them.
func (b *ListingBuilder) selectionConditions(ctx *web.EventContext) (conds []*SQLCondition) {
	if !IsListingSelection(ctx) {
		return nil
	}
	if b.selectionConditionFunc != nil {
		conds = append(conds, b.selectionConditionFunc(ctx)...)
	}
	if isSelectedView(ctx) {
		ids := queryIDs(ctx, ParamSelectedIds)
		pks := b.mb.Schema().PrimaryFields().QuotedFullDBNames()
		switch {
		case len(ids) == 0 || len(pks) != 1:
			conds = append(conds, &SQLCondition{Query: "1 = 0"})
		default:
			conds = append(conds, &SQLCondition{Query: pks[0] + " IN ?", Args: []any{ids}})
		}
	}
	return
}

// selectionFilterData is fd without the filters the listing opened to choose
// hides (SelectionHiddenFilters).
func (b *ListingBuilder) selectionFilterData(ctx *web.EventContext, fd vx.FilterData) vx.FilterData {
	if len(b.selectionHiddenFilters) == 0 || !IsListingSelection(ctx) {
		return fd
	}
	var r vx.FilterData
	for _, it := range fd {
		hidden := false
		for _, k := range b.selectionHiddenFilters {
			if it.Key == k || it.Key == FilterKeyPrefix+k {
				hidden = true
				break
			}
		}
		if !hidden {
			r = append(r, it)
		}
	}
	return r
}

// selectionActions are the bar of the listing opened to choose several: its
// tabs — the marked ones (their count), the listing —; the button that
// gives the marked to who opened it is at the bottom (selectionDone).
func (lcb *ListingComponentBuilder) selectionActions(ctx *web.EventContext, msgr *Messages) h.HTMLComponent {
	var (
		selected = queryIDs(ctx, ParamSelectedIds)
		portalID = ctx.R.FormValue(ParamPortalID)
		target   = ctx.R.FormValue(ParamTargetPortal)
		// the tabs' values never empty: a tab of the value "" is not one —
		// the tabs (mandatory) would take the first, again and again
		tab = "choose"
	)
	if isSelectedView(ctx) {
		tab = "selected"
	}
	tabs := VTabs(
		VTab(h.Text(strings.ReplaceAll(msgr.ListingSelectionSelected, "{count}", strconv.Itoa(len(selected))))).
			Value("selected").Attr("data-listing-selection-tab", "selected"),
		VTab(h.Text(msgr.ListingSelectionChoose)).Value("choose").Attr("data-listing-selection-tab", "choose"),
	).ModelValue(tab).Density(DensityCompact).Color(ColorPrimary).
		Attr("@update:model-value", web.Plaid().
			URL(ctx.R.RequestURI).
			EventFunc(actions.UpdateListingDialog).
			ValidQuery(ParamTargetPortal, target).
			Query(ParamPortalID, portalID).
			Query(ParamSelectedView, web.Var(`$event === 'selected' ? '1' : ''`)).
			Query("page", "1").
			MergeQuery(true).
			Go()).
		Class("rvq-listing-selection__tabs flex-grow-1")
	return h.Div(tabs).Class("d-flex align-center w-100")
}

// selectionDone are the bottom actions of the listing opened to choose
// several: its done (the marked given back, the dialog closed), at the end.
func (lcb *ListingComponentBuilder) selectionDone(ctx *web.EventContext, msgr *Messages) h.HTMLComponent {
	qs := ctx.R.URL.Query()
	return VCardActions(
		VSpacer(),
		VBtn(msgr.ListingSelectionDone).
			Color("primary").Variant(VariantFlat).PrependIcon("mdi-check").
			Attr("@click", web.Plaid().
				EventFunc(qs.Get(SelectedEventParamName)).
				Query(ParamSelectedIds, strings.Join(queryIDs(ctx, ParamSelectedIds), ",")).
				Query(SelectedEventConfigParamName, qs.Get(SelectedEventConfigParamName)).
				Go()+`;closer.show = false`).
			Class("rvq-listing-selection__done"),
	)
}

// replacingBanner is the top of the listing opened to choose the one that
// replaces another (ParamSelectReplacing: its id): "Replacing: X" — its
// title read here (the permission of reading it, its fetch in the model's
// scope), drawn as text (v-pre: no Vue template of it) —, its cancel
// (closing it, nothing changed); nil none, or one the user does not read.
func (lcb *ListingComponentBuilder) replacingBanner(ctx *web.EventContext, msgr *Messages) h.HTMLComponent {
	key := ctx.R.URL.Query().Get(ParamSelectReplacing)
	if key == "" || !IsListingSelection(ctx) {
		return nil
	}
	mb := lcb.b.mb
	id, err := mb.ParseRecordID(key)
	if err != nil || mb.Permissioner().Reader(ctx.R, id, ParentsModelID(ctx.R)...).Denied() {
		return nil
	}
	rec := mb.NewModel()
	if fetch := mb.Detailing().GetFetchFunc(); fetch == nil || fetch(rec, id, ctx) != nil {
		return nil
	}
	text := strings.ReplaceAll(msgr.ListingSelectionReplacing, "{title}", mb.RecordTitle(rec, ctx))
	return VAlert(
		h.Div(
			h.Span(text).Attr("v-pre", true).Class("flex-grow-1"),
			VBtn(msgr.Cancel).Variant(VariantText).Size(SizeSmall).Attr("@click", "closer.show = false").
				Class("rvq-listing-selection__cancel"),
		).Class("d-flex align-center"),
	).Type("info").Variant(VariantTonal).Density(DensityCompact).Class("mb-2").Attr("data-listing-selection-replacing", true)
}

// selectedOrderList is the tab of the marked of a selection put in order: a
// list dragged, in the order given (ParamSelectedIds) — a drop, the marks in
// the new order —, each with its removal.
func (lcb *ListingComponentBuilder) selectedOrderList(vc *ListingViewContext) h.HTMLComponent {
	ctx := vc.Ctx
	byID := map[string]any{}
	for _, obj := range vc.Records() {
		byID[vc.ID(obj)] = obj
	}
	var items []map[string]string
	for _, id := range queryIDs(ctx, ParamSelectedIds) {
		if obj, ok := byID[id]; ok {
			items = append(items, map[string]string{"id": id, "title": vc.Title(obj)})
		}
	}
	reorder := web.Plaid().
		URL(ctx.R.RequestURI).
		EventFunc(actions.UpdateListingDialog).
		ValidQuery(ParamTargetPortal, ctx.R.FormValue(ParamTargetPortal)).
		Query(ParamPortalID, ctx.R.FormValue(ParamPortalID)).
		Query(ParamSelectedIds, web.Var("$event.join(',')")).
		MergeQuery(true).
		Go()
	return vx.VXSortableList(
		web.Slot(
			h.Div(
				h.Span("{{ item.title }}").Class("flex-grow-1"),
				VBtn("").Icon(true).Variant(VariantText).Density(DensityCompact).
					Children(VIcon("mdi-close").Color("error")).
					Attr("@click", "$event.stopPropagation(); "+web.Plaid().
						URL(ctx.R.RequestURI).
						EventFunc(actions.UpdateListingDialog).
						ValidQuery(ParamTargetPortal, ctx.R.FormValue(ParamTargetPortal)).
						Query(ParamPortalID, ctx.R.FormValue(ParamPortalID)).
						Query(ParamSelectedIds, web.Var(`{value: item.id, add: false, remove: true}`)).
						MergeQuery(true).
						Go()),
			).Class("d-flex align-center"),
		).Name("item").Scope("{ item }"),
	).Items(items).Divided(true).Attr("@change", reorder).Attr("data-listing-selection-order", true)
}
