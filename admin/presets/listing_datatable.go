package presets

import (
	"fmt"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/web"
	. "github.com/go-rvq/rvq/x/ui/vuetify"
	vx "github.com/go-rvq/rvq/x/ui/vuetifyx"
)

func (b *ListingBuilder) DataTableDensity() string {
	return b.dataTableDensity
}

func (b *ListingBuilder) SetDataTableDensity(dataTableDensity string) *ListingBuilder {
	b.dataTableDensity = dataTableDensity
	return b
}

func (b *ListingBuilder) cellComponentFunc(f *FieldBuilder) vx.CellComponentFunc {
	return func(obj interface{}, fieldName string, ctx *web.EventContext) h.HTMLComponent {
		fctx := f.NewContext(b.mb.Info(), ctx, nil, obj)
		fctx.Mode = FieldModeStack{b.requestMode(ctx)}
		f.Setup.Setup(fctx)
		f.ToComponentSetup.Setup(fctx)
		return f.ToComponent(fctx)
	}
}

func (lcb *ListingComponentBuilder) GetTableComponents(ctx *web.EventContext) (
	dataTable h.HTMLComponent,
	datatableAdditions h.HTMLComponent,
	err error,
) {
	// A table re-rendered on its own (ReloadList, UpdateListingDialog) lands in
	// the portal the listing Build rendered, inside the hosts it declared: its
	// rows must open THOSE hosts again. Their names are fixed (see
	// itemFormHosts), so publishing them anew yields the same expressions, and
	// Rebind declares them again in the new content (the portal hands them over,
	// see ItemFormHosts.PortalScope). Without this the rows fall back to the
	// self-hosting event in the Temp portal, which carries none of the listing's
	// refresh hooks — a save there no longer reloads the list.
	if GetItemFormHosts(ctx) == nil {
		hosts := lcb.itemFormHosts(ctx)
		defer func() {
			if err == nil {
				dataTable = hosts.Rebind(dataTable)
			}
		}()
	}

	var sr SearchResult
	if sr, err = lcb.b.search(ctx); err != nil {
		return
	}

	overlayMode := actions.OverlayMode(ctx.R.FormValue(ParamOverlay))
	inDialog := overlayMode.IsDialog()

	// the view of the request (ParamView): the table — the listing's own
	// builder, else the columns —, else the view's component
	view := lcb.b.viewOf(ctx)
	switch {
	case isSelectedView(ctx) && isSelectOrderable(ctx):
		// the marked of a selection put in order: a list dragged
		dataTable = lcb.selectedOrderList(lcb.viewContext(ctx, &sr, overlayMode))
		view = nil
	case view.component != nil:
		if sr.TotalCount == 0 {
			dataTable = listingEmpty(MustGetMessages(ctx.Context()))
		} else if dataTable, err = view.component(lcb.viewContext(ctx, &sr, overlayMode)); err != nil {
			return
		}
	case lcb.tableBuilder != nil:
		if dataTable, err = lcb.tableBuilder(lcb, ctx, &sr, overlayMode); err != nil {
			return
		}
	default:
		if dataTable, err = lcb.BuildTable(ctx, &sr, overlayMode); err != nil {
			return
		}
	}
	// the one a choice replaces, said above
	if rb := lcb.replacingBanner(ctx, MustGetMessages(ctx.Context())); rb != nil {
		dataTable = h.Components(rb, dataTable)
	}
	// the switcher of the views, above them (in the portal of the list: a
	// reload of it redraws it)
	if sw := lcb.viewSwitcher(ctx, view, inDialog); view != nil && sw != nil {
		dataTable = h.Components(sw, dataTable)
	}

	datatableAdditions = lcb.BuildTableAdditions(ctx, &sr, inDialog)
	// the totals of the filter, above the table (the same portal: a reload
	// of the list redoes them)
	if aggs := lcb.b.aggregatesComponent(ctx, sr.Aggregates); aggs != nil && sr.TotalCount > 0 {
		dataTable = h.Components(aggs, dataTable)
	}
	// what the listing puts above it (AboveList), the first on top
	for i := len(lcb.b.aboveList) - 1; i >= 0; i-- {
		if c := lcb.b.aboveList[i](ctx, &sr); c != nil {
			dataTable = h.Components(c, dataTable)
		}
	}
	return
}

func (lcb *ListingComponentBuilder) BuildTable(ctx *web.EventContext, sr *SearchResult, overlayMode actions.OverlayMode) (
	dataTable h.HTMLComponent,
	err error,
) {
	var (
		b        = lcb.b
		msgr     = MustGetMessages(ctx.Context())
		qs       = ctx.R.URL.Query()
		inDialog = overlayMode.IsDialog()
	)

	// opened to choose (the flag, or the request's event: a page of the
	// dialog), one record by a click on it, several by marking them
	selection := lcb.selection || IsListingSelection(ctx)
	many := IsListingSelectMany(ctx)
	haveCheckboxes := (!selection && len(b.availableBulkActions(ctx)) > 0) || many

	tempPortal := lcb.portals.Temp()

	var cellWrapperFunc vx.CellWrapperFunc

	if b.cellWrapperFunc != nil {
		cellWrapperFunc = b.cellWrapperFunc
	} else if many {
		// marking chooses: the click on a row does nothing
		cellWrapperFunc = func(cell h.MutableAttrHTMLComponent, _, _ string, _ interface{}, _ string, _ *web.EventContext) h.HTMLComponent {
			return cell
		}
	} else if selection {
		cellWrapperFunc = func(cell h.MutableAttrHTMLComponent, _, id string, obj interface{}, dataTableID string, ctx *web.EventContext) h.HTMLComponent {
			cell.SetAttr("@click", RowClick(pickExpr(ctx, id)))
			return cell
		}
	} else {
		reloadCb := b.reloadCallback(ctx).Encode()

		cellWrapperFunc = func(cell h.MutableAttrHTMLComponent, _, id string, obj interface{}, dataTableID string, ctx *web.EventContext) (comp h.HTMLComponent) {
			comp = cell
			open, ok := lcb.recordOpen(ctx, id, obj, overlayMode, tempPortal, reloadCb)
			if !ok {
				return
			}
			cell.SetAttr("@click",
				RowClick(open+fmt.Sprintf(`; locals.currEditingListItemID="%s-%s"`, dataTableID, id)))
			// the address of its detail: its own model's (SetDetailingHrefFunc)
			// when it has one, else its detailing's
			info := b.mb.detailing.mb.Info()
			if b.mb.detailingHrefFunc != nil {
				info = b.mb.Info()
			}
			cell.SetAttr("@click.middle",
				RowClick(fmt.Sprintf(`$event.view.window.open(%q, "_blank")`, info.DetailingHrefCtx(ctx, id))))
			return
		}
	}

	if lcb.cellWrap != nil {
		old := cellWrapperFunc
		cellWrapperFunc = func(cell h.MutableAttrHTMLComponent, fieldName, id string, obj interface{}, dataTableID string, ctx *web.EventContext) h.HTMLComponent {
			return lcb.cellWrap(old(cell, fieldName, id, obj, dataTableID, ctx), fieldName, id, obj, dataTableID, ctx)
		}
	}

	var (
		displayFields    []*FieldBuilder
		selectColumnsBtn h.HTMLComponent
		headers          []*vx.DataTableHeaderBuilder
	)

	if b.selectableColumns {
		selectColumnsBtn, displayFields = b.selectColumnsBtn(ctx.R.URL, ctx, inDialog)
		displayFields = append(displayFields, b.enabledTrailingFields(ctx, displayFields)...)
	} else {
		displayFields, headers = b.layoutFields(ctx)
	}

	// opened to choose: a link to the detail of each record before its first
	// column — copied as an address, opened in a dialog over this one
	if selection && len(displayFields) > 0 && b.mb.hasDetailing && !b.mb.detailingDisabled {
		first, old := displayFields[0].name, cellWrapperFunc
		parents := ParentsModelID(ctx.R)
		cellWrapperFunc = func(cell h.MutableAttrHTMLComponent, fieldName, id string, obj interface{}, dataTableID string, ctx *web.EventContext) h.HTMLComponent {
			comp := old(cell, fieldName, id, obj, dataTableID, ctx)
			if tag, ok := comp.(*h.HTMLTagBuilder); ok && fieldName == first {
				tag.PrependChildren(b.mb.DetailingLink(ctx, id, parents, tempPortal, nil).Class("mr-1 rvq-listing-selection__open"))
			}
			return comp
		}
	}

	var (
		recordPortals = make(map[int][]string)
		density       = b.dataTableDensity
	)

	if density == "" {
		density = DensityCompact
	}

	// the columns of a field with its label hidden (SetHiddenLabel): no
	// title — the label read by the screen readers —, as narrow as their
	// cells (an icon)
	hiddenLabels := map[string]string{}
	for _, f := range displayFields {
		if f.hiddenLabel {
			fcb := f.NewContextBuilder(b.mb.Info(), ctx, nil, nil)
			hiddenLabels[f.name] = fcb.ContextLabel(fcb.ContextOptionsFromPath(f.name))
		}
	}
	headCellWrapperFunc := func(cell h.MutableAttrHTMLComponent, rowspan, colspan int, field string, title string, ctx *web.EventContext) h.HTMLComponent {
		if label, ok := hiddenLabels[field]; ok {
			return h.Th("").Attr("aria-label", label).Style("width: 1%")
		}
		if len(field) > 0 {
			if _, ok := sr.orderableFieldMap[field]; ok {
				var orderBy string
				var orderByIdx int
				for i, ob := range sr.OrderBys {
					if ob.FieldName == field {
						orderBy = ob.Asc.String()
						orderByIdx = i + 1
						break
					}
				}
				th := cell.(*h.HTMLTagBuilder).
					Style("cursor: pointer; white-space: nowrap;").
					Children(
						h.Span(title).
							Style("text-decoration: underline;"),
						h.If(orderBy == "ASC",
							VIcon("arrow_drop_up").Size(SizeSmall),
							h.Span(fmt.Sprint(orderByIdx)),
						).ElseIf(orderBy == "DESC",
							VIcon("arrow_drop_down").Size(SizeSmall),
							h.Span(fmt.Sprint(orderByIdx)),
						).Else(
							// take up place
							h.Span("").Style("visibility: hidden;").Children(
								VIcon("arrow_drop_down").Size(SizeSmall),
								h.Span(fmt.Sprint(orderByIdx)),
							),
						),
					)
				qs.Del(web.ExecuteEventParam)
				newQuery := newQueryWithFieldToggleOrderBy(qs, field)
				onclick := web.Plaid().
					Queries(newQuery)
				if inDialog {
					onclick.URL(ctx.R.RequestURI).
						EventFunc(actions.UpdateListingDialog).
						Query(ParamPortalID, ctx.R.FormValue(ParamPortalID))
				} else {
					onclick.PushState(true)
				}
				th.Attr("@click", onclick.Go())
			}
		}

		return cell
	}

	if lcb.headWrap != nil {
		old := headCellWrapperFunc
		headCellWrapperFunc = func(cell h.MutableAttrHTMLComponent, rowspan, colspan int, field string, title string, ctx *web.EventContext) h.HTMLComponent {
			return lcb.headWrap(old(cell, rowspan, colspan, field, title, ctx), rowspan, colspan, field, title, ctx)
		}
	}

	sDataTable := vx.DataTable(sr.Records).
		Headers(headers).
		SetDensity(density).
		CellWrapperFunc(cellWrapperFunc).
		HeadCellWrapperFunc(headCellWrapperFunc).
		RowWrapperFunc(func(row h.MutableAttrHTMLComponent, id string, obj interface{}, dataTableID string, ctx *web.EventContext) h.HTMLComponent {
			row.SetAttr(":class", fmt.Sprintf(`{"vx-list-item--active primary--text": vars.presetsRightDrawer && locals.currEditingListItemID==="%s-%s"}`, dataTableID, id))

			if b.rowWrapperFunc != nil {
				return b.rowWrapperFunc(row, id, obj, dataTableID, ctx)
			}
			return row
		}).
		RowMenuItemFuncs(b.RowMenuOfItems(ctx).ToRowMenuItemFuncs(tempPortal, func(rctx *RecordMenuItemContext, name string) string {
			portalName := tempPortal + "--" + rctx.ID
			recordPortals[rctx.RecordIndex] = append(recordPortals[rctx.RecordIndex], portalName)
			return portalName
		})...).
		RowStarter(func(rowIndex int, id string, obj interface{}, dataTableID string, ctx *web.EventContext) vx.RowEndFunc {
			return func(row *h.HTMLTagBuilder) {
				for _, portal := range recordPortals[rowIndex] {
					row.AppendChildren(web.Portal().Name(portal))
				}
			}
		}).
		Selectable(haveCheckboxes).
		DisabledIDs(queryIDs(ctx, ParamSelectedDisabledIds)...).
		SelectionParamName(ParamSelectedIds).
		SelectedCountLabel(msgr.ListingSelectedCountNotice).
		SelectableColumnsBtn(selectColumnsBtn).
		ClearSelectionLabel(msgr.ListingClearSelection).
		SelectionActions(b.selectionActions(ctx)...)

	// the icons of the rows (the actions Inline), at the left of their menu
	if f := b.RowButtons(ctx, tempPortal); f != nil {
		sDataTable.RowButtonFunc(f)
	}

	targetPortal := ctx.R.FormValue(ParamTargetPortal)

	if inDialog {
		sDataTable.OnSelectAllFunc(func(idsOfPage []string, ctx *web.EventContext) string {
			return web.Plaid().
				URL(ctx.R.RequestURI).
				EventFunc(actions.UpdateListingDialog).
				ValidQuery(ParamTargetPortal, targetPortal).
				Query(ParamPortalID, ctx.R.FormValue(ParamPortalID)).
				Query(ParamSelectedIds,
					web.Var(fmt.Sprintf(`{value: %s, add: $event, remove: !$event}`, h.JSONString(idsOfPage))),
				).
				MergeQuery(true).
				Go()
		})
		sDataTable.OnSelectFunc(func(id string, ctx *web.EventContext) string {
			return web.Plaid().
				URL(ctx.R.RequestURI).
				EventFunc(actions.UpdateListingDialog).
				ValidQuery(ParamTargetPortal, targetPortal).
				Query(ParamPortalID, ctx.R.FormValue(ParamPortalID)).
				Query(ParamSelectedIds,
					web.Var(fmt.Sprintf(`{value: %s, add: $event, remove: !$event}`, h.JSONString(id))),
				).
				MergeQuery(true).
				Go()
		})
		sDataTable.OnClearSelectionFunc(func(ctx *web.EventContext) string {
			return web.Plaid().
				URL(ctx.R.RequestURI).
				EventFunc(actions.UpdateListingDialog).
				MergeQuery(true).
				ValidQuery(ParamTargetPortal, targetPortal).
				Query(ParamPortalID, ctx.R.FormValue(ParamPortalID)).
				Query(ParamSelectedIds, "").
				Go()
		})
	}

	dataTable = sDataTable

	for _, col := range b.columns(ctx, displayFields) {
		dataTable.(*vx.DataTableBuilder).Column(col.Name).
			Title(col.Label).
			CellComponentFunc(col.cell)
	}

	// no record (the filters, the search, the tab as they are): no table —
	// its header over nothing —, the notice alone
	if sr.TotalCount == 0 {
		dataTable = listingEmpty(MustGetMessages(ctx.Context()))
	}
	return
}

// listingEmpty is what a listing without a record shows in place of its
// table.
func listingEmpty(msgr *Messages) h.HTMLComponent {
	return h.Div(
		VIcon("mdi-inbox-outline").Size(48).Class("mb-2").Style("opacity: .45"),
		h.Div(h.Text(msgr.ListingNoRecordToShow)).Class("text-body-1 text-medium-emphasis"),
	).Class("rvq-listing-empty d-flex flex-column align-center justify-center text-center py-12").
		Attr("data-listing-empty", true)
}

// columnDenied says the request may not read the column name of the listing
// (its field, "#name", of the model).
func (b *ListingBuilder) columnDenied(ctx *web.EventContext, name string) bool {
	return b.mb.permissioner.ReqLister(ctx.R).On(FieldPerm(name)).Denied()
}

// layoutFields are the fields the listing's current layout shows, in order, and
// the table headers for them (a field tree becomes grouped headers).
func (b *ListingBuilder) layoutFields(ctx *web.EventContext) (displayFields []*FieldBuilder, headers []*vx.DataTableHeaderBuilder) {
	nodes := b.fields.FieldTreeLayout(b.fields.FilterLayout(b.CurrentLayout(), FieldRenderable()))
	var nodes2Headers func(node FieldBuilderTreeNodes) []*vx.DataTableHeaderBuilder
	nodes2Headers = func(nodes FieldBuilderTreeNodes) (r []*vx.DataTableHeaderBuilder) {
		for _, node := range nodes {
			t := &vx.DataTableHeaderBuilder{}

			if node.IsTree {
				t.Name(node.Tree.Name)
				if node.Tree.Title != nil {
					t.Title(node.Tree.Title(ctx.Context()))
				}
				t.Children = nodes2Headers(node.Tree.Nodes)
				if len(t.Children) > 0 {
					r = append(r, t)
				}
			} else {
				fcb := node.Field.NewContext(b.mb.Info(), ctx, nil, nil)
				fcb.Mode = FieldModeStack{b.requestMode(ctx)}
				// the header of a column the request may not read is not
				// drawn (as its cells: columns)
				if !fcb.Disabled && node.Field.IsEnabled(fcb) && !b.columnDenied(ctx, node.Field.name) {
					displayFields = append(displayFields, node.Field)
					t.Name(node.Field.name)
					t.Title(fcb.Label)
					r = append(r, t)
				}
			}
		}
		return
	}

	headers = nodes2Headers(nodes)
	for _, f := range b.enabledTrailingFields(ctx, displayFields) {
		if b.columnDenied(ctx, f.name) {
			continue
		}
		displayFields = append(displayFields, f)
		headers = append(headers, (&vx.DataTableHeaderBuilder{}).Name(f.name).Title(f.NewContext(b.mb.Info(), ctx, nil, nil).Label))
	}
	return
}

// AppendTrailingFields shows the fields of names after the listing's, whatever
// its layout — set before or after —, when they are enabled (FieldBuilder
// SetEnabled): the columns of every listing of a kind, as the trash's who and
// from where of a deletion, in its tab only.
func (b *ListingBuilder) AppendTrailingFields(names ...string) *ListingBuilder {
	b.trailingFields = append(b.trailingFields, names...)
	for _, name := range names {
		if f := b.fields.Get(name); f != nil {
			if b.trailingFieldBuilders == nil {
				b.trailingFieldBuilders = map[string]*FieldBuilder{}
			}
			b.trailingFieldBuilders[name] = f
		}
	}
	return b
}

// enabledTrailingFields are the trailing fields enabled for the request, not
// shown already.
func (b *ListingBuilder) enabledTrailingFields(ctx *web.EventContext, shown []*FieldBuilder) (r []*FieldBuilder) {
names:
	for _, name := range b.trailingFields {
		for _, f := range shown {
			if f.name == name {
				continue names
			}
		}
		f := b.fields.Get(name)
		if f == nil {
			// left out by a layout set after it (Only): as it was added
			if f = b.trailingFieldBuilders[name]; f == nil {
				continue
			}
		}
		fcb := f.NewContext(b.mb.Info(), ctx, nil, nil)
		fcb.Mode = FieldModeStack{b.requestMode(ctx)}
		if !fcb.Disabled && f.IsEnabled(fcb) {
			r = append(r, f)
		}
	}
	return
}

// ListingColumn is one column of a listing as its table draws it: the field,
// its label, and the cell it draws for a record.
type ListingColumn struct {
	Name  string
	Label string
	Field *FieldBuilder
	cell  vx.CellComponentFunc
	ctx   *web.EventContext
}

// Cell is what the listing's table draws for obj in this column — the field's
// LIST component, a <td> as the table wants it.
func (c *ListingColumn) Cell(obj any) h.HTMLComponent {
	return c.cell(obj, c.Name, c.ctx)
}

// Columns are the columns the listing's table shows for this request: the same
// fields, in the same order, with the same permission checks and the same
// cells. A view that is not the table (a tree, a board) shows a listing's
// columns through them.
func (b *ListingBuilder) Columns(ctx *web.EventContext) []*ListingColumn {
	var fields []*FieldBuilder
	if b.selectableColumns {
		_, fields = b.selectColumnsBtn(ctx.R.URL, ctx, IsInDialog(ctx))
		fields = append(fields, b.enabledTrailingFields(ctx, fields)...)
	} else {
		fields, _ = b.layoutFields(ctx)
	}
	return b.columns(ctx, fields)
}

// columns are the enabled, permitted columns of fields.
func (b *ListingBuilder) columns(ctx *web.EventContext, fields []*FieldBuilder) (cols []*ListingColumn) {
	for _, f := range fields {
		fctx := f.NewContext(b.mb.Info(), ctx, nil, nil)
		fctx.Mode = FieldModeStack{b.requestMode(ctx)}

		if !f.IsEnabled(fctx) {
			continue
		}
		if b.columnDenied(ctx, f.name) {
			continue
		}
		if f.compFunc == nil {
			// fill in empty compFunc and setter func with default; a field
			// with its own (a trailing one a layout left out) keeps it
			f = b.GetFieldOrDefault(f.name)
		}
		cell := b.cellComponentFunc(f)
		// the first column: the record's icon at its start (RowIcon)
		if len(cols) == 0 && b.rowIcon != nil {
			inner := cell
			cell = func(obj interface{}, fieldName string, ctx *web.EventContext) h.HTMLComponent {
				c := inner(obj, fieldName, ctx)
				if icon := b.rowIcon(ctx, obj); icon != "" {
					if td, ok := c.(*h.HTMLTagBuilder); ok {
						td.PrependChildren(VIcon(icon).Size(SizeSmall).Class("me-2 text-medium-emphasis").
							Attr("data-listing-row-icon", icon))
					}
				}
				return c
			}
		}
		cols = append(cols, &ListingColumn{
			Name:  f.name,
			Label: fctx.Label,
			Field: f,
			cell:  cell,
			ctx:   ctx,
		})
	}
	return
}

func (lcb *ListingComponentBuilder) BuildTableAdditions(ctx *web.EventContext, sr *SearchResult, inDialog bool) (comp h.HTMLComponent) {
	if lcb.b.disablePagination {
		// if disable pagination, we don't need to add
		// the pagination component and the no-record message to page.
		return
	}
	if isSelectedView(ctx) && isSelectOrderable(ctx) {
		// the marked put in order: all of them on one page, none to turn
		return
	}

	msgr := MustGetMessages(ctx.Context())

	if sr.TotalCount > 0 {
		tpb := vx.VXTablePagination().
			Total(int64(sr.TotalCount)).
			CurrPage(sr.Page).
			PerPage(sr.PerPage).
			CustomPerPages([]int64{lcb.b.perPage}).
			PerPageText(msgr.PaginationRowsPerPage).
			PageInfoText(msgr.PaginationPageInfo).
			PageText(msgr.PaginationPage).
			OfPageText(msgr.PaginationOfPage)

		if inDialog {
			tpb.OnSelectPerPage(web.Plaid().
				URL(ctx.R.RequestURI).
				Query("per_page", web.Var("[$event]")).
				MergeQuery(true).
				Query(ParamPortalID, ctx.R.FormValue(ParamPortalID)).
				EventFunc(actions.UpdateListingDialog).
				Go())
			tpb.OnPrevPage(web.Plaid().
				URL(ctx.R.RequestURI).
				Query("page", sr.Page-1).
				MergeQuery(true).
				Query(ParamPortalID, ctx.R.FormValue(ParamPortalID)).
				EventFunc(actions.UpdateListingDialog).
				Go())
			tpb.OnNextPage(web.Plaid().
				URL(ctx.R.RequestURI).
				Query("page", sr.Page+1).
				MergeQuery(true).
				Query(ParamPortalID, ctx.R.FormValue(ParamPortalID)).
				EventFunc(actions.UpdateListingDialog).
				Go())
		}

		return tpb
	}
	// no record: the notice is in place of the table (listingEmpty)
	return nil
}

func (b *ListingBuilder) reloadList(ctx *web.EventContext) (r web.EventResponse, err error) {
	var (
		lcb                = b.ListingComponentBuilderCtx(ctx)
		dataTable          h.HTMLComponent
		dataTableAdditions h.HTMLComponent
	)

	if dataTable, dataTableAdditions, err = lcb.GetTableComponents(ctx); err != nil {
		return
	}

	r.UpdatePortal(
		lcb.portals.DataTable(),
		dataTable,
	).UpdatePortal(
		lcb.portals.DataTableAdditions(),
		dataTableAdditions,
	)

	return
}

func (lcb *ListingComponentBuilder) actionsComponent(
	msgr *Messages,
	ctx *web.EventContext,
	inDialog bool,
) h.HTMLComponent {
	var (
		b          = lcb.b
		actionBtns h.HTMLComponents
	)

	// opened to choose several: the marked only (or all), add — and its New,
	// one made there to be marked too
	if IsListingSelectMany(ctx) {
		if nb := lcb.newButton(ctx); nb != nil {
			return h.HTMLComponents{lcb.selectionActions(ctx, msgr), nb}
		}
		return lcb.selectionActions(ctx, msgr)
	}

	// in the trash (LIST | TRASH) the bar has only the actions available
	// there: none of the buttons added to it, its pages, its new button
	inTrash := b.requestMode(ctx).IsTrash()

	if !inTrash {
		for _, f := range b.prependListButtons {
			if c := f(ctx); len(c) > 0 {
				actionBtns = append(actionBtns, c...)
			}
		}
	}

	// the bulk actions are of the records marked: in the bar of the
	// selection (selectionActions), not here — but one that runs with none
	// marked (AllowEmpty), of the listing
	for _, ba := range b.availableBulkActions(ctx) {
		if ba.AllowEmpty() {
			actionBtns = append(actionBtns, ba.Button(ctx))
		}
	}

	// Render actions
	for _, a := range b.actions {
		if b.mb.permissioner.ReqListActioner(ctx.R, a.PermName()).Denied() || !a.trash.Available(inTrash) {
			continue
		}
		// one off (SetEnabled) is not offered
		if ok, err := a.IsEnabled("", ctx); err != nil || !ok {
			continue
		}

		var (
			onclick = web.Plaid().EventFunc(actions.OpenActionDialog).
				Query(ParamTargetPortal, lcb.portals.Temp()).
				Query(ParamAction, a.name).
				PreFetch(`(data) => { console.log(presetsListing) }`).
				MergeQuery(true)
		)

		if inDialog {
			onclick.URL(ctx.R.URL.EscapedPath()).
				Query(ParamOverlay, actions.Dialog)
		}

		actionBtns = append(actionBtns,
			a.BuildButton(func(ctx *web.EventContext, onclick *OnClick) h.HTMLComponent {
				// as the other actions of the bar of the page (PageBarButton)
				return pageBarColor(PageBarButton(a.RequestTitle(lcb.b.mb, ctx.Context()), a.icon), a.buttonColor).
					Attr("@click", onclick.String())
			}, onclick, "", nil, ctx))
	}

	if inTrash {
		return actionBtns
	}

	for _, f := range b.appendListButtons {
		if c := f(ctx); len(c) > 0 {
			actionBtns = append(actionBtns, c...)
		}
	}

	if pages := b.pagesRegistrator.MenuItems(ctx, b.mb.Info().ListingHrefCtx(ctx)); len(pages) > 0 {
		actionBtns = append(actionBtns, pages...)
	}

	// if len(actionBtns) == 0 {
	//	return nil
	// }

	if b.actionsAsMenu {
		var listItems []h.HTMLComponent
		for _, btn := range actionBtns {
			listItems = append(listItems, VListItem(btn))
		}
		return h.Components(VMenu(
			web.Slot(
				VBtn("Actions").
					Attr("v-bind", "props").
					Attr("v-on", "on").
					Size(SizeSmall),
			).Name("activator").Scope("{ on, props }"),
			VList(listItems...),
		).OpenOnHover(true))
	}

	if nb := lcb.newButton(ctx); nb != nil {
		actionBtns = append(actionBtns, nb)
	}

	// Fora de um diálogo estas ações vão para a barra do layout, longe da
	// listagem — e não precisam levar o host junto: o de criação guarda o estado
	// em `vars` (ver itemFormHosts), então o botão daqui e o bloco lá falam do
	// mesmo objeto.
	return actionBtns
}

// newButton is the New of the bar of the listing (its button, or the
// model's newBtnFunc): never in the bar's menu; nil, none (creating off, not
// allowed).
func (lcb *ListingComponentBuilder) newButton(ctx *web.EventContext) h.HTMLComponent {
	b := lcb.b
	if b.mb.creatingDisabled || !b.CanCreate(ctx) {
		return nil
	}
	if b.newBtnFunc != nil {
		if btn := b.newBtnFunc(ctx); btn != nil {
			// never in the bar's menu, as the default one
			return vx.VXActionBarItem(btn).Pinned(true)
		}
		return nil
	}
	if !b.mb.permissioner.ReqCreator(ctx.R).Allowed() {
		return nil
	}
	// The create form is hosted by the listing (see FormHost there): this
	// button only turns the host's variable on, which mounts the guarded
	// block and loads the form. Any other button under the same host can
	// do the same.
	openNew := GetItemFormHosts(ctx).OpenNewExpr()
	if openNew == "" {
		openNew = ListingNewScope + ".show = true"
	}
	// the new record: the action in evidence of the bar, its icon alone (its
	// title the tooltip), never in the bar's menu
	return vx.VXActionBarItem(PageBarIconButton("mdi-plus", MustGetMessages(ctx.Context()).New, true).
		Attr("data-event", "new").
		Attr("@click", openNew)).Pinned(true)
}

func (b *ListingBuilder) reloadURI(ctx *web.EventContext) string {
	mode := OverlayMode(ctx)
	portalID := GetPortalID(ctx.R)
	return web.Plaid().
		URL(ctx.R.RequestURI).
		EventFunc(actions.ReloadList).
		ValidQuery(ParamOverlay, mode.String()).
		Query(ParamPortalID, portalID).
		StringQuery(ctx.Queries().Encode()).
		Go()
}

// ReloadScript is the JS that reloads this listing's records in place — what
// its own form hosts run after a save. A view that replaces the table (see
// ListingComponentBuilder.SetTableBuilder) hands it to the forms it opens.
func (b *ListingBuilder) ReloadScript(ctx *web.EventContext) string {
	return b.reloadURI(ctx)
}

func (b *ListingBuilder) reloadCallback(ctx *web.EventContext) (cb *web.Callback) {
	cb = new(web.Callback)
	cb.AddScript(b.reloadURI(ctx))
	return
}

// selectionActions are the buttons of the bulk actions of the records marked
// — every one but those that run with none marked (AllowEmpty): in the bar
// of the selection of the table, shown only while one is marked.
func (b *ListingBuilder) selectionActions(ctx *web.EventContext) (out []h.HTMLComponent) {
	if IsListingSelectMany(ctx) {
		return nil
	}
	for _, ba := range b.availableBulkActions(ctx) {
		if !ba.AllowEmpty() {
			out = append(out, ba.Button(ctx))
		}
	}
	return
}

// RowClickIgnore are the elements of a cell of a listing whose click is
// theirs, not the row's (RowClick): links, buttons, inputs, chips, and
// whatever is marked data-row-click-ignore.
const RowClickIgnore = `a, button, input, textarea, select, label, [role="button"], .v-chip, .v-btn, [data-row-click-ignore]`

// RowClick is the handler of the click of a cell of a listing: js, unless
// the click was on an element of the cell that has a click of its own
// (RowClickIgnore) — any other content of the cell (an icon, a text in a
// span) is the row's.
func RowClick(js string) string {
	// an expression (a statement — if — is not taken where a cell's handler
	// is compiled): the condition, then js in a function of its own
	return fmt.Sprintf(`(!$event.target.closest(%s) || $event.target.closest(%s) === $event.currentTarget) && (() => { %s })()`,
		h.JSONString(RowClickIgnore), h.JSONString(RowClickIgnore), js)
}
