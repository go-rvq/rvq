package presets

import (
	"context"
	"fmt"
	"path"
	"reflect"
	"slices"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/web"
	. "github.com/go-rvq/rvq/x/ui/vuetify"
	"github.com/sunfmin/reflectutils"
)

// The views of a listing: the ways its page of records is drawn — the table
// (ListingViewTable, the default), a list (ListingViewList, the default of
// the listing opened to choose), and the ones of the model (cards, a
// calendar to choose dates…: View). The request's ParamView draws the one
// it names (one not registered: the default); a switcher at the top of the
// page offers the others (ViewSwitcher). Each view draws the records of the
// search — its page, the filters, the order, the selection as they are —
// with the actions of the listing (ListingViewContext): a record opened, one
// chosen, several marked.

const (
	// ListingViewTable is the table of the listing (its columns): the
	// default view.
	ListingViewTable = "table"
	// ListingViewList is a list of the records (their titles): the default
	// view of the listing opened to choose.
	ListingViewList = "list"
	// ParamView is the view of the listing the request draws.
	ParamView = "view"
)

// ListingView is a view of the listing (View).
type ListingView struct {
	name      string
	title     func(ctx context.Context) string
	icon      string
	component func(vc *ListingViewContext) (h.HTMLComponent, error)
	prepare   func(ctx *web.EventContext, sp *SearchParams)
}

// Name is its name, the value of ParamView that draws it.
func (v *ListingView) Name() string { return v.name }

// Title is its title (the switcher's tooltip).
func (v *ListingView) Title(f func(ctx context.Context) string) *ListingView {
	v.title = f
	return v
}

// Icon is its icon in the switcher.
func (v *ListingView) Icon(icon string) *ListingView {
	v.icon = icon
	return v
}

// Component draws the page of records (vc.Records) — its actions those of
// vc: Open, Pick, Mark.
func (v *ListingView) Component(f func(vc *ListingViewContext) (h.HTMLComponent, error)) *ListingView {
	v.component = f
	return v
}

// Prepare adjusts the search of the view before it is done: a calendar, the
// records of its month (no pages).
func (v *ListingView) Prepare(f func(ctx *web.EventContext, sp *SearchParams)) *ListingView {
	v.prepare = f
	return v
}

// View is the view name of the listing, registered when new: the table and
// the list are there already (their components may be replaced).
func (b *ListingBuilder) View(name string) *ListingView {
	b.ensureViews()
	for _, v := range b.views {
		if v.name == name {
			return v
		}
	}
	v := &ListingView{name: name, icon: "mdi-view-grid-outline"}
	b.views = append(b.views, v)
	return v
}

// Views are the views of the listing, in the order registered.
func (b *ListingBuilder) Views() []*ListingView {
	b.ensureViews()
	return b.views
}

// DefaultView is the view the listing draws when the request names none
// (ListingViewTable by default).
func (b *ListingBuilder) DefaultView(name string) *ListingBuilder {
	b.defaultView = name
	return b
}

// SelectionView is the view of the listing opened to choose when the
// request names none (ListingViewList by default).
func (b *ListingBuilder) SelectionView(name string) *ListingBuilder {
	b.selectionView = name
	return b
}

// ViewSwitcher shows (or hides) the switcher of the views at the top of
// the page — shown when there is more than one view.
func (b *ListingBuilder) ViewSwitcher(v bool) *ListingBuilder {
	b.viewSwitcherHidden = !v
	return b
}

// ListItemIcon is the icon at the start of a record's item in the list view
// (an icon name, as "mdi-file"; "" none) — by default the model's menu icon.
func (b *ListingBuilder) ListItemIcon(f func(ctx *web.EventContext, obj any) string) *ListingBuilder {
	b.listItemIcon = f
	return b
}

// ListItemPrepend is the start of a record's item in the list view (an
// avatar, an image; nil none), in place of its icon (ListItemIcon).
func (b *ListingBuilder) ListItemPrepend(f func(ctx *web.EventContext, obj any) h.HTMLComponent) *ListingBuilder {
	b.listItemPrepend = f
	return b
}

func (b *ListingBuilder) ensureViews() {
	if b.views != nil {
		return
	}
	b.views = []*ListingView{
		{name: ListingViewTable, icon: "mdi-table", title: func(ctx context.Context) string { return MustGetMessages(ctx).ListingViewTable }},
		{name: ListingViewList, icon: "mdi-format-list-bulleted", title: func(ctx context.Context) string { return MustGetMessages(ctx).ListingViewList },
			component: listView},
	}
}

// viewOf is the view the request draws: the one it names, registered; else
// the default (of the listing opened to choose, its own).
func (b *ListingBuilder) viewOf(ctx *web.EventContext) *ListingView {
	b.ensureViews()
	name := ctx.R.FormValue(ParamView)
	if name == "" || !slices.ContainsFunc(b.views, func(v *ListingView) bool { return v.name == name }) {
		name = b.defaultView
		if IsListingSelection(ctx) {
			name = b.selectionView
			if name == "" {
				name = ListingViewList
			}
		}
		if name == "" {
			name = ListingViewTable
		}
	}
	for _, v := range b.views {
		if v.name == name {
			return v
		}
	}
	return b.views[0]
}

// ListingViewContext is what a view draws: the page of records of the
// search, and the actions of the listing on one.
type ListingViewContext struct {
	LCB     *ListingComponentBuilder
	Ctx     *web.EventContext
	Result  *SearchResult
	Overlay actions.OverlayMode
	// Selection: the listing opened to choose — one by a click (Pick),
	// several by marking them (Many: Mark)
	Selection, Many bool

	tempPortal string
	reloadCb   string
	marked     []string
	fixed      []string
}

func (lcb *ListingComponentBuilder) viewContext(ctx *web.EventContext, sr *SearchResult, overlayMode actions.OverlayMode) *ListingViewContext {
	return &ListingViewContext{
		LCB: lcb, Ctx: ctx, Result: sr, Overlay: overlayMode,
		Selection:  lcb.selection || IsListingSelection(ctx),
		Many:       IsListingSelectMany(ctx),
		tempPortal: lcb.portals.Temp(),
		reloadCb:   lcb.b.reloadCallback(ctx).Encode(),
		marked:     queryIDs(ctx, ParamSelectedIds),
		fixed:      queryIDs(ctx, ParamSelectedDisabledIds),
	}
}

// Records are the records of the page.
func (vc *ListingViewContext) Records() (out []any) {
	rv := reflect.ValueOf(vc.Result.Records)
	for rv.Kind() == reflect.Pointer {
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Slice {
		return nil
	}
	for i := 0; i < rv.Len(); i++ {
		out = append(out, rv.Index(i).Interface())
	}
	return
}

// ID is the id of the record obj.
func (vc *ListingViewContext) ID(obj any) string { return vc.LCB.b.mb.MustRecordID(obj).String() }

// Title is the title of the record obj: its own (a titler, a stringer),
// else the first text of the fields of the listing (but its key), else the
// model's default ("‹Model› id").
func (vc *ListingViewContext) Title(obj any) string {
	mb := vc.LCB.b.mb
	switch obj.(type) {
	case ContextTitler, ContextStringer, PageTitle, fmt.Stringer:
		return mb.RecordTitle(obj, vc.Ctx)
	}
	fields, _ := vc.LCB.b.layoutFields(vc.Ctx)
	for _, f := range fields {
		if f.name == "ID" {
			continue
		}
		if v, err := reflectutils.Get(obj, f.name); err == nil {
			if s, ok := v.(string); ok && s != "" {
				return s
			}
		}
	}
	return mb.RecordTitle(obj, vc.Ctx)
}

// Open is the script that opens the record id (obj) as a click on it does
// in the listing — its detail, else its form —; "" none (no permission).
func (vc *ListingViewContext) Open(id string, obj any) string {
	open, _ := vc.LCB.recordOpen(vc.Ctx, id, obj, vc.Overlay, vc.tempPortal, vc.reloadCb)
	return open
}

// Pick is the script that chooses the record id (the listing opened to
// choose one): given to who opened it, the dialog closed.
func (vc *ListingViewContext) Pick(id string) string { return pickExpr(vc.Ctx, id) }

// Mark is the script that marks the record id ($event: true) or unmarks it
// (the listing opened to choose several).
func (vc *ListingViewContext) Mark(id string) string { return markExpr(vc.Ctx, id) }

// IsMarked says the record id is marked; IsFixed, it is marked and may not
// be unmarked (ParamSelectedDisabledIds).
func (vc *ListingViewContext) IsMarked(id string) bool {
	return slices.Contains(vc.marked, id) || vc.IsFixed(id)
}

func (vc *ListingViewContext) IsFixed(id string) bool { return slices.Contains(vc.fixed, id) }

// Click is the script of a click on the record id (obj) as the view's: of
// the listing opened to choose one, Pick; of several, none (Mark is the
// box's); else Open.
func (vc *ListingViewContext) Click(id string, obj any) string {
	switch {
	case vc.Many:
		return ""
	case vc.Selection:
		return vc.Pick(id)
	default:
		return vc.Open(id, obj)
	}
}

// pickExpr is the script that gives the record id to who opened the listing
// to choose one (its event), closing the dialog.
func pickExpr(ctx *web.EventContext, id string) string {
	return web.Plaid().
		EventFunc(ctx.R.URL.Query().Get(SelectedEventParamName)).
		Query(ParamSelectedID, id).
		Query(SelectedEventConfigParamName, ctx.R.URL.Query().Get(SelectedEventConfigParamName)).
		Go() + `;closer.show = false`
}

// markExpr is the script that marks ($event true) or unmarks the record id
// of the listing opened to choose several: the marks of the dialog's
// address, updated.
func markExpr(ctx *web.EventContext, id string) string {
	return web.Plaid().
		URL(ctx.R.RequestURI).
		EventFunc(actions.UpdateListingDialog).
		ValidQuery(ParamTargetPortal, ctx.R.FormValue(ParamTargetPortal)).
		Query(ParamPortalID, ctx.R.FormValue(ParamPortalID)).
		Query(ParamSelectedIds, web.Var(fmt.Sprintf(`{value: %s, add: $event, remove: !$event}`, h.JSONString(id)))).
		MergeQuery(true).
		Go()
}

// markToExpr is the script that marks the record id (mark) or unmarks it:
// markExpr of a value given, not the event's.
func markToExpr(ctx *web.EventContext, id string, mark bool) string {
	return marksToExpr(ctx, id, mark)
}

// marksToExpr is markToExpr of the id or the ids ([]string) given.
func marksToExpr(ctx *web.EventContext, ids any, mark bool) string {
	return web.Plaid().
		URL(ctx.R.RequestURI).
		EventFunc(actions.UpdateListingDialog).
		ValidQuery(ParamTargetPortal, ctx.R.FormValue(ParamTargetPortal)).
		Query(ParamPortalID, ctx.R.FormValue(ParamPortalID)).
		Query(ParamSelectedIds, web.Var(fmt.Sprintf(`{value: %s, add: %t, remove: %t}`, h.JSONString(ids), mark, !mark))).
		MergeQuery(true).
		Go()
}

// selectAllItem is the top of the list opened to choose several: its box
// marks all of the page (but the fixed ones) — or unmarks them, all marked;
// some, indeterminate —, as the head of the table; nil, none to mark.
func selectAllItem(vc *ListingViewContext) h.HTMLComponent {
	// the free ones (not fixed): the marked, the unmarked
	var marked, unmarked []string
	for _, obj := range vc.Records() {
		switch id := vc.ID(obj); {
		case vc.IsFixed(id):
		case vc.IsMarked(id):
			marked = append(marked, id)
		default:
			unmarked = append(unmarked, id)
		}
	}
	if len(marked)+len(unmarked) == 0 {
		return nil
	}
	// all marked: unmarked all; else the unmarked marked (the marked not
	// added again)
	all := len(unmarked) == 0
	toggle := marksToExpr(vc.Ctx, unmarked, true)
	if all {
		toggle = marksToExpr(vc.Ctx, marked, false)
	}
	box := VCheckboxBtn().ModelValue(all).Indeterminate(len(marked) > 0 && !all).Density(DensityCompact).
		Attr("@click.stop", "").Attr("@update:model-value", toggle)
	msgr := MustGetMessages(vc.Ctx.Context())
	return h.HTMLComponents{
		VListItem(web.Slot(box).Name("prepend"), VListItemTitle(h.Text(msgr.ListingSelectAll))).
			Link(true).Attr("@click", toggle).
			Attr("data-listing-select-all", true),
		VDivider(),
	}
}

// recordOpen is the script that opens the record id (obj) of the listing —
// its detail, else its form, in the overlay of the listing (its hosts:
// itemFormHosts) —; ok false when it may not be opened.
func (lcb *ListingComponentBuilder) recordOpen(ctx *web.EventContext, id string, obj any, overlayMode actions.OverlayMode, tempPortal, reloadCb string) (open string, ok bool) {
	b := lcb.b
	// a detail of another address (SetDetailingHrefFunc): that detail, in
	// the overlay of the listing as its own would be
	if b.mb.detailingHrefFunc != nil {
		return detailingHrefOpen(b.mb.Info().DetailingHrefCtx(ctx, id), overlayMode, tempPortal, reloadCb)
	}
	onclick := web.Plaid().
		Query(ParamID, id).
		URL(b.mb.detailing.mb.Info().ListingHrefCtx(ctx)).
		Query(ParamPostChangeCallback, reloadCb)

	// The listing hosts one shared overlay per action (see itemFormHosts):
	// a row just points it at its record and turns it on — no per-row plaid,
	// one request, and closing destroys the overlay.
	hosts := GetItemFormHosts(ctx)

	if b.mb.detailing.mb.hasDetailing {
		if b.mb.detailingDisabled || !b.mb.detailing.mb.CanDetailObj(obj, ctx) {
			return "", false
		}
		open = hosts.OpenDetailExpr(id)
		onclick.EventFunc(actions.Detailing)
	} else {
		if b.mb.editingDisabled || !b.mb.editing.mb.CanEditObj(obj, ctx) {
			return "", false
		}
		open = hosts.OpenEditExpr(id)
		onclick.EventFunc(actions.EditForm)
	}

	onclick.Query(ParamOverlay, overlayMode.Up())

	if overlayMode.Overlayed() {
		onclick.Query(ParamTargetPortal, tempPortal)
	}

	if open == "" {
		// no host around (component rendered outside a listing): fall back to
		// the self-hosting event.
		open = onclick.Go()
	}
	return open, true
}

// listView is the view ListingViewList: a list of the records — their
// titles, the model's icon —, a click on one opening (or choosing) it, a
// box marking it (choosing several).
func listView(vc *ListingViewContext) (h.HTMLComponent, error) {
	mb := vc.LCB.b.mb
	var items h.HTMLComponents
	if vc.Many {
		if all := selectAllItem(vc); all != nil {
			items = append(items, all)
		}
	}
	lb := vc.LCB.b
	for i, obj := range vc.Records() {
		id := vc.ID(obj)
		item := VListItem(VListItemTitle(titleText(vc.Title(obj)))).
			Attr("data-listing-item", id)
		switch {
		case vc.Many:
			// its box marks it; the line too (but a fixed one)
			marked := vc.IsMarked(id)
			box := VCheckboxBtn().ModelValue(marked).Disabled(vc.IsFixed(id)).Density(DensityCompact).
				Attr("@update:model-value", vc.Mark(id)).Attr("@click.stop", "")
			item.Children(web.Slot(box).Name("prepend"), VListItemTitle(titleText(vc.Title(obj))))
			if !vc.IsFixed(id) {
				// a statement (no function called at once: Vue takes a text
				// that begins as one for the handler itself, and calls it as
				// it draws)
				item.Link(true).Attr("@click", markToExpr(vc.Ctx, id, !marked))
			}
		default:
			// its start: the one configured, else its icon (the model's)
			icon := mb.menuIcon
			if lb.listItemIcon != nil {
				icon = lb.listItemIcon(vc.Ctx, obj)
			}
			// the title and the slots (its start, its end) given together:
			// Children puts them in place of the ones there
			children := h.HTMLComponents{VListItemTitle(titleText(vc.Title(obj)))}
			if lb.listItemPrepend != nil {
				if c := lb.listItemPrepend(vc.Ctx, obj); c != nil {
					children = append(children, web.Slot(c).Name("prepend"))
				}
			} else if icon != "" {
				item.PrependIcon(icon)
			}
			// its actions at the end, as the table's (not to choose)
			if !vc.Selection {
				if acts := vc.Actions(i, id, obj); acts != nil {
					children = append(children, web.Slot(acts).Name("append"))
				}
			}
			item.Children(children...)
			if vc.Selection && vc.IsFixed(id) {
				// chosen already (another place of the selection): not again
				item.Disabled(true)
			} else if click := vc.Click(id, obj); click != "" {
				item.Link(true).Attr("@click", click)
			}
			if vc.Selection && vc.IsMarked(id) {
				item.Active(true).Color("primary").AppendIcon("mdi-check")
			}
		}
		// a line between the items
		if i > 0 {
			items = append(items, VDivider())
		}
		items = append(items, item)
	}
	return VList(items...).Density(DensityCompact).Attr("data-listing-view", ListingViewList), nil
}

// Actions are the actions of the record id (obj, its index i in the page),
// as the end of the table's row: its icons (the actions Inline) and its
// menu (the row menu), its portals with them; nil none.
func (vc *ListingViewContext) Actions(i int, id string, obj any) h.HTMLComponent {
	b := vc.LCB.b
	var (
		out     h.HTMLComponents
		items   h.HTMLComponents
		portals []string
	)
	addPortal := func(rctx *RecordMenuItemContext, _ string) string {
		name := vc.tempPortal + "--" + rctx.ID
		portals = append(portals, name)
		return name
	}
	for _, f := range b.RowMenuOfItems(vc.Ctx).ToRowMenuItemFuncs(vc.tempPortal, addPortal) {
		switch c := f(i, obj, id, vc.Ctx).(type) {
		case nil:
		case h.HTMLComponents:
			items = append(items, c...)
		default:
			items = append(items, c)
		}
	}
	if f := b.RowButtons(vc.Ctx, vc.tempPortal); f != nil {
		if c := f(i, obj, id, vc.Ctx); c != nil {
			out = append(out, c)
		}
	}
	if len(items) > 0 {
		out = append(out, VMenu(
			web.Slot(
				VBtn("").Icon(true).Variant(VariantText).Size(SizeSmall).
					Children(VIcon("mdi-dots-horizontal")).Attr("v-bind", "props"),
			).Name("activator").Scope("{ props }"),
			VList(items...).Density(DensityCompact).Attr("slim", true),
		).ZIndex(50000))
	}
	for _, p := range portals {
		out = append(out, web.Portal().Name(p))
	}
	if len(out) == 0 {
		return nil
	}
	// a click there is its own, not the item's (its open)
	return h.Div(out...).Class("d-flex align-center flex-nowrap noprint").
		Attr("@click.stop", "").Attr("data-listing-item-actions", id)
}

// titleText is the title of a record as text: never a Vue template (v-pre —
// a record named "{{ … }}" is not evaluated).
func titleText(title string) h.HTMLComponent {
	return h.Span(title).Attr("v-pre", true)
}

// viewSwitcher is the switcher of the views of the listing at the top of
// its page: a button each, the one drawn marked; nil, one view.
func (lcb *ListingComponentBuilder) viewSwitcher(ctx *web.EventContext, cur *ListingView, inDialog bool) h.HTMLComponent {
	b := lcb.b
	if b.viewSwitcherHidden || len(b.views) < 2 {
		return nil
	}
	var btns h.HTMLComponents
	for _, v := range b.views {
		ev := web.Plaid().Query(ParamView, v.name).Query("page", "1").MergeQuery(true)
		if inDialog {
			ev.URL(ctx.R.RequestURI).EventFunc(actions.UpdateListingDialog).
				ValidQuery(ParamTargetPortal, ctx.R.FormValue(ParamTargetPortal)).
				Query(ParamPortalID, ctx.R.FormValue(ParamPortalID))
		} else {
			ev.PushState(true)
		}
		title := v.name
		if v.title != nil {
			title = v.title(ctx.Context())
		}
		// its icon a child of its own: a tooltip in the button's slot takes
		// the place of its icon prop
		btn := VBtn("").Icon(true).Size(SizeSmall).Density(DensityComfortable).
			Variant(VariantText).Attr("@click", ev.Go()).
			Attr("aria-label", title).Attr("data-listing-view-switch", v.name).
			Children(VIcon(v.icon), VTooltip(h.Text(title)).Activator("parent").Location("top"))
		if v == cur {
			btn.Color(ColorPrimary).Variant(VariantTonal)
		}
		btns = append(btns, btn)
	}
	return h.Div(btns...).Class("d-flex justify-end ga-1 mb-1").Attr("data-listing-views", true)
}

// detailingHrefOpen is the click of a row whose detail is the address href
// (ModelBuilder.SetDetailingHrefFunc): the detail there — the listing of its
// model and the id, the address of a detail's being "<listing>/<id>" —
// opened in the overlay of the listing (its Up: a drawer, a dialog), as the
// row's own would be; with Ctrl or Cmd, the address in a new tab. href "",
// none: the row opens nothing.
func detailingHrefOpen(href string, overlayMode actions.OverlayMode, tempPortal, reloadCb string) (open string, ok bool) {
	if href == "" {
		return "", false
	}
	onclick := web.Plaid().
		URL(path.Dir(href)).
		EventFunc(actions.Detailing).
		Query(ParamID, path.Base(href)).
		Query(ParamPostChangeCallback, reloadCb).
		Query(ParamOverlay, overlayMode.Up())
	if overlayMode.Overlayed() {
		onclick.Query(ParamTargetPortal, tempPortal)
	}
	return fmt.Sprintf(`($event.ctrlKey || $event.metaKey) ? $event.view.window.open(%s, "_blank") : %s`,
		h.JSONString(href), onclick.Go()), true
}
