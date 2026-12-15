package vuetifyx

import (
	"fmt"
	"slices"
	"strings"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/web"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
	"github.com/moisespsena-go/tree2html"
	"github.com/sunfmin/reflectutils"
)

type (
	CellComponentFunc    func(obj interface{}, fieldName string, ctx *web.EventContext) h.HTMLComponent
	CellWrapperFunc      func(cell h.MutableAttrHTMLComponent, field string, id string, obj interface{}, dataTableID string, ctx *web.EventContext) h.HTMLComponent
	HeadCellWrapperFunc  func(cell h.MutableAttrHTMLComponent, rowspan, colspan int, field string, title string, ctx *web.EventContext) h.HTMLComponent
	RowWrapperFunc       func(row h.MutableAttrHTMLComponent, id string, obj interface{}, dataTableID string, ctx *web.EventContext) h.HTMLComponent
	RowMenuItemFunc      func(recordIndex int, obj interface{}, id string, ctx *web.EventContext) h.HTMLComponent
	RowComponentFunc     func(obj interface{}, ctx *web.EventContext) h.HTMLComponent
	OnSelectFunc         func(id string, ctx *web.EventContext) string
	OnSelectAllFunc      func(idsOfPage []string, ctx *web.EventContext) string
	OnClearSelectionFunc func(ctx *web.EventContext) string
	RowStartFunc         func(rowIndex int, id string, obj interface{}, dataTableID string, ctx *web.EventContext) RowEndFunc
	RowEndFunc           func(row *h.HTMLTagBuilder)
)

type dataTableCell struct {
	FieldName string
	h.HTMLComponent
}

type DataTableBuilder struct {
	data               interface{}
	selectable         bool
	withoutHeaders     bool
	selectionParamName string
	cellWrapper        CellWrapperFunc
	headCellWrapper    HeadCellWrapperFunc
	rowWrapper         RowWrapperFunc
	rowStart           RowStartFunc
	rowMenuItemFuncs   []RowMenuItemFunc
	rowButtonFuncs     []RowMenuItemFunc
	rowExpandFunc      RowComponentFunc
	headers            []*DataTableHeaderBuilder
	columns            []*DataTableColumnBuilder
	loadMoreCount      int
	loadMoreLabel      string
	loadMoreURL        string
	// e.g. {count} records are selected.
	selectedCountLabel  string
	clearSelectionLabel string
	// selectionActions are the actions on the records marked (the bulk
	// actions): in the bar of the selection, shown only with one marked
	selectionActions     []h.HTMLComponent
	onClearSelectionFunc OnClearSelectionFunc
	tfootChildren        []h.HTMLComponent
	selectableColumnsBtn h.HTMLComponent
	onSelectFunc         OnSelectFunc
	onSelectAllFunc      OnSelectAllFunc
	density              string
	// disabledIDs are the records whose selection is fixed: checked and
	// disabled (already chosen, say)
	disabledIDs []string
}

func DataTable(data interface{}) (r *DataTableBuilder) {
	r = &DataTableBuilder{
		data:                data,
		selectionParamName:  "selected_ids",
		selectedCountLabel:  "{count} records are selected.",
		clearSelectionLabel: "clear selection",
	}
	return
}

func (b *DataTableBuilder) LoadMoreAt(count int, label string) (r *DataTableBuilder) {
	b.loadMoreCount = count
	b.loadMoreLabel = label
	return b
}

func (b *DataTableBuilder) LoadMoreURL(url string) (r *DataTableBuilder) {
	b.loadMoreURL = url
	return b
}

func (b *DataTableBuilder) Tfoot(children ...h.HTMLComponent) (r *DataTableBuilder) {
	b.tfootChildren = children
	return b
}

func (b *DataTableBuilder) Selectable(v bool) (r *DataTableBuilder) {
	b.selectable = v
	return b
}

// DisabledIDs fixes the selection of the records ids: checked, disabled.
func (b *DataTableBuilder) DisabledIDs(ids ...string) (r *DataTableBuilder) {
	b.disabledIDs = ids
	return b
}

func (b *DataTableBuilder) Data(v interface{}) (r *DataTableBuilder) {
	b.data = v
	return b
}

func (b *DataTableBuilder) SelectionParamName(v string) (r *DataTableBuilder) {
	b.selectionParamName = v
	return b
}

func (b *DataTableBuilder) WithoutHeader(v bool) (r *DataTableBuilder) {
	b.withoutHeaders = v
	return b
}

func (b *DataTableBuilder) CellWrapperFunc(v CellWrapperFunc) (r *DataTableBuilder) {
	b.cellWrapper = v
	return b
}

func (b *DataTableBuilder) HeadCellWrapperFunc(v HeadCellWrapperFunc) (r *DataTableBuilder) {
	b.headCellWrapper = v
	return b
}

func (b *DataTableBuilder) RowWrapperFunc(v RowWrapperFunc) (r *DataTableBuilder) {
	b.rowWrapper = v
	return b
}

func (b *DataTableBuilder) RowStarter(v RowStartFunc) *DataTableBuilder {
	b.rowStart = v
	return b
}

func (b *DataTableBuilder) RowMenuItemFuncs(vs ...RowMenuItemFunc) (r *DataTableBuilder) {
	b.rowMenuItemFuncs = vs
	return b
}

func (b *DataTableBuilder) RowMenuItemFunc(v RowMenuItemFunc) (r *DataTableBuilder) {
	b.rowMenuItemFuncs = append(b.rowMenuItemFuncs, v)
	return b
}

// RowButtonFunc adds buttons of a row, in its column of actions at the left of
// its menu (nil: none for the row).
func (b *DataTableBuilder) RowButtonFunc(v RowMenuItemFunc) (r *DataTableBuilder) {
	b.rowButtonFuncs = append(b.rowButtonFuncs, v)
	return b
}

func (b *DataTableBuilder) RowExpandFunc(v RowComponentFunc) (r *DataTableBuilder) {
	b.rowExpandFunc = v
	return b
}

func (b *DataTableBuilder) SelectedCountLabel(v string) (r *DataTableBuilder) {
	b.selectedCountLabel = v
	return b
}

// SelectionActions sets the actions on the records marked — the bulk
// actions —: drawn in the bar of the selection, over the table, shown only
// while one is marked; the first three as buttons, the others in its menu.
func (b *DataTableBuilder) SelectionActions(v ...h.HTMLComponent) (r *DataTableBuilder) {
	b.selectionActions = v
	return b
}

// selectionActionsMax are the actions of the bar of the selection shown as
// buttons; the others go in its menu.
const selectionActionsMax = 3

func (b *DataTableBuilder) ClearSelectionLabel(v string) (r *DataTableBuilder) {
	b.clearSelectionLabel = v
	return b
}

func (b *DataTableBuilder) OnClearSelectionFunc(v OnClearSelectionFunc) (r *DataTableBuilder) {
	b.onClearSelectionFunc = v
	return b
}

func (b *DataTableBuilder) SelectableColumnsBtn(v h.HTMLComponent) (r *DataTableBuilder) {
	b.selectableColumnsBtn = v
	return b
}

func (b *DataTableBuilder) OnSelectAllFunc(v OnSelectAllFunc) (r *DataTableBuilder) {
	b.onSelectAllFunc = v
	return b
}

func (b *DataTableBuilder) OnSelectFunc(v OnSelectFunc) (r *DataTableBuilder) {
	b.onSelectFunc = v
	return b
}

func (b *DataTableBuilder) Density() string {
	return b.density
}

func (b *DataTableBuilder) SetDensity(density string) *DataTableBuilder {
	b.density = density
	return b
}

type primarySlugger interface {
	PrimarySlug() string
}

func (b *DataTableBuilder) Write(c *h.Context) (err error) {
	ctx := web.MustGetEventContext(c.Context)

	selected := getSelectedIds(ctx, b.selectionParamName)

	loadMoreVarName := "loadmore"
	expandVarName := "expand"
	selectedCountVarName := "selected_count"

	initContextLocalsMap := map[string]interface{}{
		selectedCountVarName: len(selected),
	}
	// map[obj_id]{rowMenus}
	objRowMenusMap := make(map[string][]h.HTMLComponent)
	// map[obj_id]{the buttons at the left of the menu}
	objRowButtonsMap := make(map[string]h.HTMLComponents)
	var i int
	reflectutils.ForEach(b.data, func(obj interface{}) {
		id := ObjectID(obj)
		var opMenuItems []h.HTMLComponent
		for _, f := range b.rowMenuItemFuncs {
			item := f(i, obj, id, ctx)
			if item == nil {
				continue
			}

			if comps, ok := item.(h.HTMLComponents); ok {
				opMenuItems = append(opMenuItems, comps...)
			} else {
				opMenuItems = append(opMenuItems, item)
			}
		}
		if len(opMenuItems) > 0 {
			objRowMenusMap[id] = opMenuItems
		}
		var btns h.HTMLComponents
		for _, f := range b.rowButtonFuncs {
			if c := f(i, obj, id, ctx); c != nil {
				btns = append(btns, c)
			}
		}
		if len(btns) > 0 {
			objRowButtonsMap[id] = btns
		}
		i++
	})

	hasRowMenuCol := len(objRowMenusMap) > 0 || len(objRowButtonsMap) > 0 || b.selectableColumnsBtn != nil

	var rows []h.HTMLComponent
	var idsOfPage []string

	inPlaceLoadMore := b.loadMoreCount > 0 && b.loadMoreURL == ""

	hasExpand := b.rowExpandFunc != nil

	i = 0
	tdCount := 0
	haveMoreRecord := false
	reflectutils.ForEach(b.data, func(obj interface{}) {
		id := ObjectID(obj)
		idsOfPage = append(idsOfPage, id)

		inputValue := ""
		if slices.Contains(selected, id) {
			inputValue = id
		}
		var (
			row *h.HTMLTagBuilder
			tds []h.HTMLComponent
			end RowEndFunc
		)

		if b.rowStart != nil {
			end = b.rowStart(i, id, obj, "", ctx)
		}

		if hasExpand {
			initContextLocalsMap[fmt.Sprintf("%s_%d", expandVarName, i)] = false
			localsExpandVarName := fmt.Sprintf("locals.%s_%d", expandVarName, i)
			tds = append(tds, h.Td(
				v.VIcon("").
					Attr(":icon", fmt.Sprintf(`%s?"mdi-chevron-up-circle":"mdi-chevron-down"`, localsExpandVarName)).
					Attr(":class", fmt.Sprintf(`{"v-data-table__expand-icon--active": locals.%s_%d, "v-data-table__expand-icon": true}`, expandVarName, i)).
					On("click", fmt.Sprintf("locals.%s_%d = !locals.%s_%d", expandVarName, i, expandVarName, i)),
			).Class("pr-0").Style("width: 40px; min-width: 40px;"))
		}

		if b.selectable && slices.Contains(b.disabledIDs, id) {
			tds = append(tds, h.Td(
				v.VCheckbox().
					Density(v.DensityCompact).
					Class("mt-0").
					HideDetails(true).
					Attr("style", "min-height: auto").
					Attr(":model-value", "true").
					Disabled(true),
			).Class("pr-0 item-selector").Style("width: 48px; min-width: 48px;"))
		} else if b.selectable {
			onChange := web.Plaid().
				PushState(true).
				MergeQuery(true).
				Query(b.selectionParamName,
					web.Var(fmt.Sprintf(`{value: %s, add: $event, remove: !$event}`, h.JSONString(id))),
				).RunPushState()
			if b.onSelectFunc != nil {
				onChange = b.onSelectFunc(id, ctx)
			}

			tds = append(tds, h.Td(
				web.Scope(
					v.VCheckbox().
						Density(v.DensityCompact).
						Class("mt-0").
						TrueValue(id).
						FalseValue("").
						HideDetails(true).
						Attr("style", "min-height: auto").
						Attr("v-model", "itemLocals.inputValue").
						Attr("@update:model-value", onChange+";locals.selected_count+=($event?1:-1);"),
				).Slot("{ locals: itemLocals }").LocalsInit(fmt.Sprintf(`{ inputValue :"%v"} `, inputValue)),
			).Class("pr-0 item-selector").Style("width: 48px; min-width: 48px;"))
		}

		for _, f := range b.columns {
			tds = append(tds, &dataTableCell{f.name, f.cellComponentFunc(obj, f.name, ctx)})
		}

		var bindTds []h.HTMLComponent
		for _, td := range tds {
			var (
				cell, _   = td.(*dataTableCell)
				std       h.MutableAttrHTMLComponent
				fieldName string
			)
			if cell == nil {
				std = td.(h.MutableAttrHTMLComponent)
			} else {
				fieldName = cell.FieldName
				td = cell.HTMLComponent
				std, _ = td.(h.MutableAttrHTMLComponent)
			}
			if std == nil {
				bindTds = append(bindTds, td)
				continue
			}

			var tdWrapped h.HTMLComponent = std
			if b.cellWrapper != nil {
				tdWrapped = b.cellWrapper(std, fieldName, id, obj, "", ctx)
			}

			bindTds = append(bindTds, tdWrapped)
		}

		if hasRowMenuCol {
			var td h.HTMLComponent
			rowMenus, ok := objRowMenusMap[id]
			if btns := objRowButtonsMap[id]; len(btns) > 0 {
				var menu h.HTMLComponent
				if ok {
					menu = v.VMenu(
						web.Slot(
							v.VBtn("", v.VIcon("mdi-dots-horizontal")).
								Attr("v-bind", "props").Variant("text").Size("small"),
						).Name("activator").Scope("{ props }"),
						v.VList(rowMenus...).Density("compact").Attr("slim", true),
					).ZIndex("50000")
				}
				td = h.Td(h.Div(append(btns, menu)...).Class("d-flex align-center justify-end flex-nowrap")).
					Style("min-width: 64px; white-space: nowrap").Class("pl-0 noprint")
			} else if ok {
				td = h.Td(
					v.VMenu(
						web.Slot(
							v.VBtn("", v.VIcon("mdi-dots-horizontal")).
								Attr("v-bind", "props").Variant("text").Size("small"),
						).Name("activator").Scope("{ props }"),

						v.VList(
							rowMenus...,
						).Density("compact").
							Attr("slim", true),
					).ZIndex("50000"),
				).Style("width: 64px; min-width: 64px;").Class("pl-0 noprint")
			} else {
				td = h.Td().Style("width: 64px; min-width: 64px;").Class("pl-0 noprint")
			}
			bindTds = append(bindTds, td)
		}

		tdCount = len(bindTds)
		row = h.Tr(bindTds...)
		if b.loadMoreCount > 0 && i >= b.loadMoreCount {
			if len(b.loadMoreURL) > 0 {
				return
			} else {
				row.Attr("v-if", "locals.loadmore")
			}
			haveMoreRecord = true
		}

		if end != nil {
			end(row)
		}

		if b.rowWrapper != nil {
			rows = append(rows, b.rowWrapper(row, id, obj, "", ctx))
		} else {
			rows = append(rows, row)
		}

		if hasExpand {
			rows = append(rows,
				h.Tr(
					h.Td(
						v.VExpandTransition(
							h.Div(
								b.rowExpandFunc(obj, ctx),
								v.VDivider(),
							).Attr("v-if", fmt.Sprintf("locals.%s_%d", expandVarName, i)).
								// a light shade of the theme's (light or dark)
								Style(themeShade),
						),
					).Attr("colspan", fmt.Sprint(tdCount)).Class("pa-0").Style("height: auto; border-bottom: none"),
				).Class("v-data-table__expand-row"),
			)
		}
		i++
	})

	var thead h.HTMLComponent

	if !b.withoutHeaders {
		var heads []h.HTMLComponent

		if hasExpand {
			heads = append(heads, h.Th(" "))
		}

		if b.selectable {
			allInputValue := ""
			idsOfPageComma := strings.Join(idsOfPage, ",")
			if allSelected(selected, idsOfPage) {
				allInputValue = idsOfPageComma
			}

			onChange := web.Plaid().
				PushState(true).
				MergeQuery(true).
				Query(b.selectionParamName,
					web.Var(fmt.Sprintf(`{value: %s, add: $event, remove: !$event}`,
						h.JSONString(idsOfPage))),
				).Go()
			if b.onSelectAllFunc != nil {
				onChange = b.onSelectAllFunc(idsOfPage, ctx)
			}
			// no record: nothing to select — its value, empty, would be the
			// checked one, and an empty list would show all selected
			var selectAll h.HTMLComponent
			if len(idsOfPage) > 0 {
				selectAll = web.Scope(
					v.VCheckbox().
						Density(v.DensityCompact).
						Class("mt-0").
						TrueValue(idsOfPageComma).
						HideDetails(true).
						Attr("v-model", "itemLocals.allInputValue").
						Attr("style", "min-height: auto").
						Attr("@update:model-value", onChange),
				).Slot("{ locals: itemLocals }").LocalsInit(fmt.Sprintf(`{ allInputValue :"%v"} `, allInputValue))
			}
			heads = append(heads, h.Th("").Children(selectAll).
				Style("width: 48px; min-width: 48px;").Class("pr-0"))
		}

		{
			var trows []h.HTMLComponents

			if len(b.headers) > 0 {
				var nodes2Tree func(node []*DataTableHeaderBuilder) []*tree2html.Tree
				nodes2Tree = func(nodes []*DataTableHeaderBuilder) (r []*tree2html.Tree) {
					r = make([]*tree2html.Tree, len(nodes))
					for i, node := range nodes {
						if len(node.Children) > 0 {
							t := tree2html.New(nodes2Tree(node.Children)...)
							t.Value = node
							r[i] = t
						} else {
							t := tree2html.New()
							t.Value = node
							r[i] = t
						}
					}
					return
				}
				tree := tree2html.New(nodes2Tree(b.headers)...)
				tb := tree.VTable()
				for _, row := range tb {
					var heads h.HTMLComponents
					for _, cell := range row {
						f := cell.Node.Value.(*DataTableHeaderBuilder)
						var head h.HTMLComponent
						th := h.Th(f.title).
							AttrIf("rowspan", cell.Rowspan, cell.Rowspan > 0).
							AttrIf("colspan", cell.Colspan, cell.Colspan > 0)
						head = th

						if len(cell.Node.Children) > 0 {
							th.Class("text-center")
						}

						if b.headCellWrapper != nil {
							head = b.headCellWrapper(
								(h.MutableAttrHTMLComponent)(th),
								cell.Rowspan,
								cell.Colspan,
								f.name,
								f.title,
								ctx,
							)
						}
						heads = append(heads, head)
					}
					trows = append(trows, heads)
				}
			} else {
				var heads h.HTMLComponents
				for _, f := range b.columns {
					var head h.HTMLComponent
					th := h.Th(f.title)
					head = th
					if b.headCellWrapper != nil {
						head = b.headCellWrapper(
							(h.MutableAttrHTMLComponent)(th),
							0,
							0,
							f.name,
							f.title,
							ctx,
						)
					}
					heads = append(heads, head)
				}
				trows = append(trows, heads)
			}

			if hasRowMenuCol {
				trows[0] = append(trows[0], h.Th("").
					Children(b.selectableColumnsBtn).
					Style("width: 64px; min-width: 64px;").
					Class("pl-0 noprint").
					AttrIf("rowspan", len(trows), len(trows) > 1)) // Edit, Delete menu
			}

			for _, head := range heads {
				comp, _ := head.(h.MutableAttrHTMLComponent)
				if len(trows) > 1 {
					comp.SetAttr("rowspan", len(trows))
				}
			}

			trows[0] = append(heads, trows[0]...)
			heads = nil

			for _, trow := range trows {
				heads = append(heads, h.Tr(trow...))
			}

			// its shade: the cells' (VTable's style)
			thead = h.Thead(
				heads...,
			)
		}
	}

	var tfoot h.HTMLComponent
	if len(b.tfootChildren) > 0 {
		tfoot = h.Tfoot(b.tfootChildren...)
	}
	if b.loadMoreCount > 0 && haveMoreRecord {
		var btn h.HTMLComponent

		if inPlaceLoadMore {
			btn = v.VBtn(b.loadMoreLabel).
				Variant("text").
				Size("small").
				Class("mt-2").
				On("click", "locals.loadmore = !locals.loadmore")
		} else {
			btn = v.VBtn(b.loadMoreLabel).
				Variant("text").
				Size("small").
				Class("mt-2").
				Href(b.loadMoreURL)
		}

		tfoot = h.Tfoot(
			h.Tr(
				h.Td(
					h.If(!hasExpand, v.VDivider()),
					btn,
				).Class("text-center pa-0").Attr("colspan", fmt.Sprint(tdCount)),
			),
		).Attr("v-if", "!locals.loadmore")
	}

	var selectedCountNotice h.HTMLComponents
	onClearSelection := web.Plaid().
		MergeQuery(true).
		Query(b.selectionParamName, "").
		PushState(true).
		Go()
	if b.onClearSelectionFunc != nil {
		onClearSelection = b.onClearSelectionFunc(ctx)
	}
	{
		ss := strings.Split(b.selectedCountLabel, "{count}")
		if len(ss) == 1 {
			selectedCountNotice = append(selectedCountNotice, h.Text(ss[0]))
		} else {
			selectedCountNotice = append(selectedCountNotice,
				h.Text(ss[0]),
				h.Strong("{{locals.selected_count}}"),
				h.Text(ss[1]),
			)
		}
	}
	vtable := v.VTable(
		thead,
		h.Tbody(rows...),
		tfoot,
	)

	if b.density != "" {
		vtable.Density(b.density)
	}

	// the bar of the selection: the count, the actions on the records
	// marked (the first as buttons, the others in a menu), the clear; over
	// the table, kept in sight scrolling, only while one is marked
	bar := h.Div(h.Span("").Children(selectedCountNotice...).Class("rvq-selection-bar__count text-body-2 me-2"))
	shown := b.selectionActions
	if len(shown) > selectionActionsMax {
		shown = shown[:selectionActionsMax]
	}
	for _, a := range shown {
		bar.AppendChildren(a)
	}
	if more := b.selectionActions[len(shown):]; len(more) > 0 {
		var items []h.HTMLComponent
		for _, a := range more {
			items = append(items, v.VListItem(a))
		}
		bar.AppendChildren(v.VMenu(
			web.Slot(
				v.VBtn("").Icon("mdi-dots-vertical").Variant(v.VariantText).Size(v.SizeSmall).Attr("v-bind", "props"),
			).Name("activator").Scope("{ props }"),
			v.VList(items...).Density(v.DensityCompact),
		))
	}
	bar.AppendChildren(
		v.VSpacer(),
		v.VBtn(b.clearSelectionLabel).
			Variant("plain").
			Size("small").
			On("click", onClearSelection),
	)
	// (v-show on a wrapper: the d-flex of the bar, !important, would win
	// over its display: none)
	bar.Class("d-flex flex-wrap align-center ga-1 px-3 py-1 bg-blue-lighten-5 rounded")

	table := web.Scope(
		h.Div(bar).Class("rvq-selection-bar").
			Style("position: sticky; top: 0; z-index: 2").
			Attr("v-show", "locals.selected_count > 0"),
		vtable,
	).Slot("{ locals }").LocalsInit(fmt.Sprintf(` { selected_count : %v , loadmore : false }`, len(selected)))

	if inPlaceLoadMore {
		initContextLocalsMap[loadMoreVarName] = false
	}

	// if len(initContextLocalsMap) > 0 {
	//	table.AppendChildren(web.ObjectAssignTag("vars", initContextLocalsMap))
	// }

	return table.Write(c)
}

func ObjectID(obj interface{}) (id string) {
	if slugger, ok := obj.(primarySlugger); ok {
		id = slugger.PrimarySlug()
	} else {
		defer func() {
			if r := recover(); r != nil {
				id = ""
				return
			}
		}()
		id = fmt.Sprint(reflectutils.MustGet(obj, "ID"))
	}
	if id == "0" {
		id = ""
	}
	return id
}

func getSelectedIds(ctx *web.EventContext, selectedParamName string) (selected []string) {
	selectedValue := ctx.R.URL.Query().Get(selectedParamName)
	if len(selectedValue) > 0 {
		selected = strings.Split(selectedValue, ",")
	}
	return selected
}

func allSelected(selectedInURL []string, pageSelected []string) bool {
	for _, ps := range pageSelected {
		if !slices.Contains(selectedInURL, ps) {
			return false
		}
	}
	return true
}

func (b *DataTableBuilder) Column(name string) (r *DataTableColumnBuilder) {
	r = &DataTableColumnBuilder{}
	for _, c := range b.columns {
		if c.name == name {
			return c
		}
	}

	r.Name(name).CellComponentFunc(defaultCellComponentFunc)
	b.columns = append(b.columns, r)
	return
}

func (b *DataTableBuilder) Header(name string) (r *DataTableHeaderBuilder) {
	r = &DataTableHeaderBuilder{}
	for _, c := range b.headers {
		if c.name == name {
			return c
		}
	}

	r.Name(name).CellComponentFunc(defaultCellComponentFunc)
	b.headers = append(b.headers, r)
	return
}

func (b *DataTableBuilder) Headers(h []*DataTableHeaderBuilder) *DataTableBuilder {
	b.headers = h
	return b
}

func defaultCellComponentFunc(obj interface{}, fieldName string, ctx *web.EventContext) h.HTMLComponent {
	return h.Td(h.Text(fmt.Sprint(reflectutils.MustGet(obj, fieldName))))
}

type DataTableColumnBuilder struct {
	name              string
	title             string
	cellComponentFunc CellComponentFunc
}

func (b *DataTableColumnBuilder) Name(v string) (r *DataTableColumnBuilder) {
	b.name = v
	return b
}

func (b *DataTableColumnBuilder) Title(v string) (r *DataTableColumnBuilder) {
	b.title = v
	return b
}

func (b *DataTableColumnBuilder) CellComponentFunc(v CellComponentFunc) (r *DataTableColumnBuilder) {
	b.cellComponentFunc = v
	return b
}

type DataTableHeaderBuilder struct {
	name              string
	title             string
	cellComponentFunc CellComponentFunc
	Children          []*DataTableHeaderBuilder
}

func (b *DataTableHeaderBuilder) Name(v string) (r *DataTableHeaderBuilder) {
	b.name = v
	return b
}

func (b *DataTableHeaderBuilder) Title(v string) (r *DataTableHeaderBuilder) {
	b.title = v
	return b
}

func (b *DataTableHeaderBuilder) CellComponentFunc(v CellComponentFunc) (r *DataTableHeaderBuilder) {
	b.cellComponentFunc = v
	return b
}

// themeShade is a background a shade off the surface, in the theme of the
// page — light or dark —, the text its own (not a fixed light grey: white
// on white in the dark theme).
const themeShade = "background: rgba(var(--v-theme-on-surface), 0.04)"
