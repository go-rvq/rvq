package presets

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"reflect"
	"strconv"
	"strings"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/web/vue"
	"github.com/go-rvq/rvq/x/perm"
	. "github.com/go-rvq/rvq/x/ui/vuetify"
	vx "github.com/go-rvq/rvq/x/ui/vuetifyx"
	"github.com/sunfmin/reflectutils"
)

type ListingBuilder struct {
	mb *ModelBuilder
	// newFromKeyword: the field the New opened from the listing takes the
	// text searched (NewFromKeyword)
	newFromKeyword string
	// newQuery: the keys of the listing's query its New carries
	// (NewCarriesQuery)
	newQuery []string
	// rowIcon: the icon of a record in the first column of the table
	// (RowIcon)
	rowIcon func(ctx *web.EventContext, obj any) string
	// aboveList: what goes above the list, in its portal (AboveList)
	aboveList          []func(ctx *web.EventContext, sr *SearchResult) h.HTMLComponent
	bulkActions        []*BulkActionBuilder
	footerActions      []*FooterActionBuilder
	actions            []*ActionBuilder
	actionsAsMenu      bool
	filterDataFunc     FilterDataFunc
	filterTabsFunc     FilterTabsFunc
	filterTabsWrappers []FilterTabsWrapper
	trailingFields     []string
	// trailingFieldBuilders are the trailing fields as they were when added:
	// a layout set after (Only) keeps them
	trailingFieldBuilders                 map[string]*FieldBuilder
	relatedDeletionConfig                 RelatedDeletionFunc
	newBtnFunc                            ComponentFunc
	pageFunc                              web.PageFunc
	cellWrapperFunc                       vx.CellWrapperFunc
	rowWrapperFunc                        vx.RowWrapperFunc
	Searcher                              SearchFunc
	Deleter                               DeleteFunc
	showRelatedItensForDeletionActionFunc ShowRelatedItensFormDeletionFunc
	searchColumns                         []string
	itemActions                           []*ActionBuilder
	prependListButtons                    []func(ctx *web.EventContext) h.HTMLComponents
	appendListButtons                     []func(ctx *web.EventContext) h.HTMLComponents
	// inTrashFunc says the listing of a request is of the trash (SetInTrashFunc)
	inTrashFunc func(ctx *web.EventContext) bool
	// aggregates are the totals of the filter (Aggregate, AggregateBase)
	aggregates *listingAggregates
	// the listing opened to choose: its conditions and the filters it hides
	// (SelectionConditionFunc, SelectionHiddenFilters)
	selectionConditionFunc func(ctx *web.EventContext) []*SQLCondition
	selectionHiddenFilters []string

	// title is the title of the listing page.
	// its default value is "Listing ${modelName}".
	title string

	// perPage is the number of records per page.
	// if request query param "per_page" is set, it will be set to that value.
	// if the final value is less than 0, it will be set to 50.
	// if the final value is greater than 1000, it will be set to 1000.
	perPage int64

	// disablePagination is used to disable pagination, its default value is false.
	// if it is true, the following will happen:
	// 1. the pagination component will not display on listing page.
	// 2. the perPage will actually be ignored.
	// 3. all data will be returned in one page.
	disablePagination bool

	orderBy           string
	orderableFields   []*OrderableField
	selectableColumns bool
	// the views of the listing (View) and the default ones
	views              []*ListingView
	defaultView        string
	selectionView      string
	viewSwitcherHidden bool
	// the start of an item of the list view (ListItemIcon, ListItemPrepend)
	listItemIcon           func(ctx *web.EventContext, obj any) string
	listItemPrepend        func(ctx *web.EventContext, obj any) h.HTMLComponent
	conditions             []*SQLCondition
	dialogWidth            string
	dialogHeight           string
	dataTableDensity       string
	recordEncoderFactories map[string]RecordEncoderFactory[any]
	configureComponent     func(lcb *ListingComponentBuilder)

	pages PageHandlers

	pagesRegistrator *PagesRegistrator

	FieldsBuilder
	RowMenuFields

	CreatingRestrictionField[*ListingBuilder]
	EditingRestrictionField[*ListingBuilder]
	DetailingRestrictionField[*ListingBuilder]
	DeletingRestrictionField[*ListingBuilder]
	DeletingWithRelatedRestrictionField[*ListingBuilder]
}

func NewListingBuilder(mb *ModelBuilder, fieldsBuilder FieldsBuilder) *ListingBuilder {
	lb := &ListingBuilder{mb: mb, FieldsBuilder: fieldsBuilder}
	lb.RowMenuFields.init(mb)

	strType := reflect.TypeOf("")
	for _, field := range fieldsBuilder.fields {
		// the text columns (by their gorm column; none of a field gorm
		// leaves out)
		if field.structField != nil && field.structField.Type == strType {
			if c := field.ColumnName(); c != "" {
				lb.searchColumns = append(lb.searchColumns, c)
			}
		}
	}
	lb.CreatingRestriction = NewRestriction(lb, func(r *Restriction[*ListingBuilder]) {
		r.Insert(mb.CreatingRestriction)
	})
	lb.EditingRestriction = NewObjRestriction(lb, func(r *ObjRestriction[*ListingBuilder]) {
		r.Insert(mb.EditingRestriction)
	})
	lb.DetailingRestriction = NewObjRestriction(lb, func(r *ObjRestriction[*ListingBuilder]) {
		r.Insert(mb.DetailingRestriction)
	})
	lb.DeletingRestriction = NewObjRestriction(lb, func(r *ObjRestriction[*ListingBuilder]) {
		r.Insert(mb.DeletingRestriction)
	})
	lb.DeletingWithRelatedRestriction = NewObjRestriction(lb, func(r *ObjRestriction[*ListingBuilder]) {
		r.Insert(mb.DeletingWithRelatedRestriction)
	})
	lb.setupPagesRegistrator()
	return lb
}

func (mb *ModelBuilder) newListing() (lb *ListingBuilder) {
	mb.listing = NewListingBuilder(mb, *mb.NewFieldsBuilder(LIST, mb.listFieldBuilders.HasMode(LIST)...))
	mb.listing.DeleteFunc(mb.Deleter)
	mb.listing.SearchFunc(mb.Searcher)

	rmb := mb.listing.RowMenu()
	// rmb.RowMenuItem("Edit").ComponentFunc(editRowMenuItemFunc(mb.Info(), "", url.Values{}))
	rmb.SetRowMenuItem("Delete").Title(deleteTitle).ComponentFunc(NewDeletingMenuItemBuilder(mb.Info()).
		SetWrapEvent(func(rctx *RecordMenuItemContext, e *web.VueEventTagBuilder) {
			e.Query(ParamPostChangeCallback, web.CallbackScript(mb.listing.reloadURI(rctx.Ctx)).Encode())
		}).
		Build())
	return
}

func (mb *ModelBuilder) Listing(vs ...any) (r *ListingBuilder) {
	r = mb.listing
	if len(vs) == 0 {
		return
	}

	r.Only(vs...)
	return r
}

// AboveList adds f, what goes above the list — of every view, beside the
// totals and the switcher of the views, above them —: in the portal of the
// list, a reload of it draws it again (a navigator of folders: its level of
// the records). nil from f: nothing.
func (b *ListingBuilder) AboveList(f func(ctx *web.EventContext, sr *SearchResult) h.HTMLComponent) *ListingBuilder {
	b.aboveList = append(b.aboveList, f)
	return b
}

func (b *ListingBuilder) ModelBuilder() *ModelBuilder {
	return b.mb
}

func (b *ListingBuilder) Only(vs ...any) (r *ListingBuilder) {
	r = b
	r.FieldsBuilder = *r.FieldsBuilder.Only(vs...)
	return
}

func (b *ListingBuilder) Except(vs ...string) (r *ListingBuilder) {
	r = b
	r.FieldsBuilder = *r.FieldsBuilder.Except(vs...)
	return
}

func (b *ListingBuilder) PageFunc(pf web.PageFunc) (r *ListingBuilder) {
	b.pageFunc = pf
	return b
}

func (b *ListingBuilder) CellWrapperFunc(cwf vx.CellWrapperFunc) (r *ListingBuilder) {
	b.cellWrapperFunc = cwf
	return b
}

// RowWrapperFunc customizes each listing row's <tr> (e.g. to set a class on a
// particular record's row). It runs after the framework's own row wrapper, so
// the class/attributes it sets are additive.
func (b *ListingBuilder) RowWrapperFunc(rwf vx.RowWrapperFunc) (r *ListingBuilder) {
	b.rowWrapperFunc = rwf
	return b
}

// NewCarriesQuery makes the New opened from the listing carry the keys of
// its query — to its form, then to its save (the form's save carries the
// New's query) —: a record made where the listing is (the directory of a
// navigator: ?dir=).
func (b *ListingBuilder) NewCarriesQuery(keys ...string) *ListingBuilder {
	b.newQuery = append(b.newQuery, keys...)
	return b
}

// RowIcon is the icon of a record at the start of the first column of the
// table (an icon name, as "mdi-file"; "" none): what it is, beside other
// things the listing shows (the folders of a navigator above it).
func (b *ListingBuilder) RowIcon(f func(ctx *web.EventContext, obj any) string) *ListingBuilder {
	b.rowIcon = f
	return b
}

// GetRowWrapperFunc is the RowWrapperFunc set (nil none): to wrap it, as a
// package that adds its attributes to the rows of another's listing.
func (b *ListingBuilder) GetRowWrapperFunc() vx.RowWrapperFunc { return b.rowWrapperFunc }

func (b *ListingBuilder) DisablePagination(v bool) (r *ListingBuilder) {
	b.disablePagination = v
	return b
}

func (b *ListingBuilder) SearchFunc(v SearchFunc) (r *ListingBuilder) {
	b.Searcher = v
	return b
}

func (b *ListingBuilder) WrapSearchFunc(w func(in SearchFunc) SearchFunc) (r *ListingBuilder) {
	b.Searcher = w(b.Searcher)
	return b
}

func (b *ListingBuilder) Title(title string) (r *ListingBuilder) {
	b.title = title
	return b
}

// NewFromKeyword is the field of the form New the text searched in the
// listing fills when its New is opened from it (ParamNewValues): who searched
// "Ana" and found none creates it with the name already in. None, not filled.
func (b *ListingBuilder) NewFromKeyword(field string) (r *ListingBuilder) {
	b.newFromKeyword = field
	return b
}

func (b *ListingBuilder) SearchColumns(vs ...string) (r *ListingBuilder) {
	b.searchColumns = vs
	return b
}

func (b *ListingBuilder) PerPage(v int64) (r *ListingBuilder) {
	b.perPage = v
	return b
}

func (b *ListingBuilder) OrderBy(v string) (r *ListingBuilder) {
	b.orderBy = v
	return b
}

func (b *ListingBuilder) NewButtonFunc(v ComponentFunc) (r *ListingBuilder) {
	b.newBtnFunc = v
	return b
}

func (b *ListingBuilder) ActionsAsMenu(v bool) (r *ListingBuilder) {
	b.actionsAsMenu = v
	return b
}

type OrderableField struct {
	FieldName string
	DBColumn  string
}

func (b *ListingBuilder) OrderableFields(v []*OrderableField) (r *ListingBuilder) {
	b.orderableFields = v
	return b
}

func (b *ListingBuilder) SelectableColumns(v bool) (r *ListingBuilder) {
	b.selectableColumns = v
	return b
}

func (b *ListingBuilder) Conditions(v []*SQLCondition) (r *ListingBuilder) {
	b.conditions = v
	return b
}

func (b *ListingBuilder) DialogWidth(v string) (r *ListingBuilder) {
	b.dialogWidth = v
	return b
}

func (b *ListingBuilder) DialogHeight(v string) (r *ListingBuilder) {
	b.dialogHeight = v
	return b
}

func (b *ListingBuilder) RecordEncoderFactory(name string) RecordEncoderFactory[any] {
	return b.recordEncoderFactories[name]
}

func (b *ListingBuilder) SetRecordEncoderFactory(name string, encoderFactory RecordEncoderFactory[any]) *ListingBuilder {
	if b.recordEncoderFactories == nil {
		b.recordEncoderFactories = make(map[string]RecordEncoderFactory[any])
	}
	b.recordEncoderFactories[name] = encoderFactory
	return b
}

func (b *ListingBuilder) GetPageFunc() web.PageFunc {
	if b.pageFunc != nil {
		return b.pageFunc
	}
	return b.defaultPageFunc
}

func (b *ListingBuilder) RowMenuOfItems(ctx *web.EventContext) (fs RecordMenuItemFuncs) {
	// in the trash, its items available there: the nested models; the
	// actions, filtered (BuildMenuItemCompomentsOfActions); the pages
	inTrash := b.requestMode(ctx).IsTrash()
	fs = b.RowMenu().listingItemFuncsWhere(ctx, func(it *RowMenuItemBuilder) bool { return it.availableIn(inTrash) })
	actions, _ := b.rowActions()

	if len(actions) > 0 {
		fs = append(fs, func(rctx *RecordMenuItemContext) h.HTMLComponent {
			actionsMenus, actionsErrors := BuildMenuItemCompomentsOfActions(rctx.TempPortal, ctx, b.mb, rctx.ID, rctx.Obj, actions...)
			var items h.HTMLComponents

			if len(actionsErrors) > 0 {
				items = append(items, actionsErrors...)
			}

			for _, item := range actionsMenus {
				items = append(items, item)
			}
			return items
		})
	}

	// the pages of its own detail (none with a detail of another address)
	if b.mb.detailingHrefFunc == nil {
		fs = append(fs, func(rctx *RecordMenuItemContext) h.HTMLComponent {
			return b.mb.detailing.pagesRegistrator.MenuItems(ctx, b.mb.Info().DetailingHrefCtx(ctx, rctx.ID))
		})
	}

	return
}

// rowActions are the actions of a record in the listing: of its menu, of its
// icons (Inline).
func (b *ListingBuilder) rowActions() (menu, inline []*ActionBuilder) {
	all := append([]*ActionBuilder{}, b.itemActions...)
	for _, action := range b.mb.detailing.actions {
		if action.showInList {
			all = append(all, action)
		}
	}
	for _, action := range all {
		if action.inline {
			inline = append(inline, action)
		} else {
			menu = append(menu, action)
		}
	}
	return
}

// RowButtons are the icons of the rows (the actions Inline), nil when none.
func (b *ListingBuilder) RowButtons(ctx *web.EventContext, sharedPortal string) vx.RowMenuItemFunc {
	_, inline := b.rowActions()
	if len(inline) == 0 {
		return nil
	}
	return func(_ int, obj any, id string, _ *web.EventContext) h.HTMLComponent {
		btns := buildInlineButtonsOfActions(sharedPortal, ctx, b.mb, id, obj, inline...)
		if len(btns) == 0 {
			return nil
		}
		return btns
	}
}

func (b *ListingBuilder) PrependListAction(f func(ctx *web.EventContext) h.HTMLComponents) *ListingBuilder {
	b.prependListButtons = append(b.prependListButtons, f)
	return b
}

func (b *ListingBuilder) AppendListAction(f func(ctx *web.EventContext) h.HTMLComponents) *ListingBuilder {
	b.appendListButtons = append(b.appendListButtons, f)
	return b
}

func (b *ListingBuilder) ConfigureComponent() func(lcb *ListingComponentBuilder) {
	return b.configureComponent
}

func (b *ListingBuilder) SetConfigureComponent(configureComponent func(lcb *ListingComponentBuilder)) *ListingBuilder {
	b.configureComponent = configureComponent
	return b
}

const (
	bulkPanelOpenParamName  = "bulkOpen"
	DeleteConfirmPortalName = "deleteConfirm"

	SelectedEventParamName       = "selectedEvent"
	SelectedEventConfigParamName = "selectedEventConfig"
)

func (b *ListingBuilder) TTitle(ctx context.Context) string {
	if b.title != "" {
		return b.title
	}
	return MustGetMessages(ctx).ListingObjectTitle(b.mb.TTitlePlural(ctx))
}

func (b *ListingBuilder) RelatedDelete(f RelatedDeletionFunc) *ListingBuilder {
	b.relatedDeletionConfig = f
	return b
}

func (b *ListingBuilder) defaultPageFunc(ctx *web.EventContext) (r web.PageResponse, err error) {
	if b.mb.permissioner.ReqLister(ctx.R).Denied() {
		err = perm.PermissionDenied
		return
	}
	title := b.TTitle(ctx.R.Context())
	r.PageTitle = title

	// the page of an action of the listing (".../action:<name>")
	if ok, aerr := actionPage(ctx, &r, b.mb, b.actions, "", func(a *ActionBuilder) bool {
		return !b.mb.permissioner.ReqListActioner(ctx.R, a.PermName()).Denied()
	}); ok {
		if errors.Is(aerr, errNoActionPage) {
			return b.mb.p.DefaultNotFoundPageFunc(ctx)
		}
		return r, aerr
	}

	r.Body, err = b.listingComponent(ctx)
	r.Wrap(func(comp h.HTMLComponent) h.HTMLComponent {
		// return comp
		return b.wrapComp(ctx, comp)
	})
	return
}

func (b *ListingBuilder) EncodeRecords(ctx *web.EventContext, encoderName string, records any) (r []any, err error) {
	encFacory, ok := b.recordEncoderFactories[encoderName]
	if !ok {
		err = fmt.Errorf("%s: %q not found", ParamListingEncoder, encoderName)
		return
	}

	r = make([]any, reflect.ValueOf(records).Len())
	if len(r) == 0 {
		return
	}

	enc := encFacory(ctx)
	var i int
	reflectutils.ForEach(records, func(v interface{}) {
		r[i] = enc(v)
		i++
	})
	return
}

func (b *ListingBuilder) records(ctx *web.EventContext) (r web.EventResponse, err error) {
	if b.mb.permissioner.ReqLister(ctx.R).Denied() {
		err = perm.PermissionDenied
		return
	}

	var sr SearchResult

	if sr, err = b.search(ctx); err != nil {
		return
	}

	if ctx.R.FormValue(ParamMustResult) == "true" {
		r.Data = sr.Records
		return
	}

	if encName := ctx.R.FormValue(ParamListingEncoder); encName != "" {
		if sr.Records, err = b.EncodeRecords(ctx, encName, sr.Records); err != nil {
			return
		}
	} else if sr.Records != nil {
		if key := ctx.R.FormValue(ParamsItemTextKey); key != "" {
			items := sr.Records
			sr.Records = h.JSONEncodeFunc(func() ([]byte, error) {
				return JSONEncodeItemsWithStringer(key, items)
			})
		}
	}

	r.Data = &sr
	return
}

type SearchResult struct {
	Records    any           `json:"Records,omitempty"`
	TotalCount int           `json:"TotalCount,omitempty"`
	Page       int64         `json:"Page,omitempty"`
	PerPage    int64         `json:"PerPage,omitempty"`
	OrderBys   []*ColOrderBy `json:"OrderBys,omitempty"`
	// Aggregates are the values of the aggregates of the filter (Aggregate)
	Aggregates        AggregateValues   `json:"Aggregates,omitempty"`
	orderableFieldMap map[string]string // map[FieldName]DBColumn
}

func (b *ListingBuilder) GetConditions() []*SQLCondition {
	return b.conditions
}

func (b *ListingBuilder) BuildOrderBySQL(orderBys ...*ColOrderBy) (fieldMap map[string]string, sql string) {
	// map[FieldName]DBColumn
	fieldMap = make(map[string]string)
	for _, v := range b.orderableFields {
		fieldMap[v.FieldName] = v.DBColumn
	}
	for _, ob := range orderBys {
		dbCol, ok := fieldMap[ob.FieldName]
		if !ok {
			continue
		}
		sql += fmt.Sprintf("%s %s,", dbCol, ob.Asc)
	}
	// remove the last ","
	if sql != "" {
		sql = sql[:len(sql)-1]
	}
	if sql == "" {
		if b.orderBy != "" {
			sql = b.orderBy
		} else if fields := b.mb.Schema().PrimaryFields(); len(fields) > 0 {
			sql = fmt.Sprintf("%s DESC", strings.Join(fields.QuotedFullDBNames(), ", "))
		}
	}
	return
}

func (b *ListingBuilder) NewSearchParams(ctx *web.EventContext, qs url.Values, paginate bool) (orderBys []*ColOrderBy, orderableFieldMap map[string]string, params *SearchParams, err error) {
	var perPage int64 = 0

	if paginate {
		var requestPerPage int64
		qPerPageStr := qs.Get("per_page")
		qPerPage, _ := strconv.ParseInt(qPerPageStr, 10, 64)
		if qPerPage != 0 {
			setLocalPerPage(ctx, b.mb, qPerPage)
			requestPerPage = qPerPage
		} else if cPerPage := getLocalPerPage(ctx, b.mb); cPerPage != 0 {
			requestPerPage = cPerPage
		}

		perPage = b.perPage
		if requestPerPage != 0 {
			perPage = requestPerPage
		}
		if perPage == 0 {
			perPage = 50
		}
		if perPage > 1000 {
			perPage = 1000
		}
	}

	var orderBySQL string
	orderBys = GetOrderBysFromQuery(qs)
	orderableFieldMap, orderBySQL = b.BuildOrderBySQL(orderBys...)

	params = &SearchParams{
		KeywordColumns: b.searchColumns,
		Keyword:        qs.Get("keyword"),
		PerPage:        perPage,
		OrderBy:        orderBySQL,
		Query:          web.Query(qs),
		SQLConditions:  b.conditions,
	}

	params.Page, _ = strconv.ParseInt(qs.Get("page"), 10, 64)
	if params.Page == 0 {
		params.Page = 1
	}

	if b.filterDataFunc != nil {
		fd := b.filterDataFunc(ctx)
		cond, args := fd.SetByQueryStringIn(b.filterQuery(ctx), TimeLocationOf(ctx))

		params.SQLConditions = append(params.SQLConditions, &SQLCondition{
			Query: cond,
			Args:  args,
		})
	}

	// opened to choose: its conditions, and the marked ones when it shows
	// only them
	params.SQLConditions = append(params.SQLConditions, b.selectionConditions(ctx)...)

	if b.Searcher == nil || b.mb.CurrentDataOperator() == nil {
		err = errors.New("presets.New().DataOperator(...) required")
		return
	}

	return
}

func (b *ListingBuilder) search(ctx *web.EventContext) (r SearchResult, err error) {
	var searchParams *SearchParams
	if r.OrderBys, r.orderableFieldMap, searchParams, err = b.NewSearchParams(ctx, ctx.R.Form, !b.disablePagination); err != nil {
		return
	}

	// the marked of a selection put in order: all of them, on one page
	if isSelectedView(ctx) && isSelectOrderable(ctx) {
		searchParams.PerPage = int64(len(queryIDs(ctx, ParamSelectedIds)) + 1)
		searchParams.Page = 1
	}
	// the view drawn adjusts its search (a calendar, its month)
	if v := b.viewOf(ctx); v.prepare != nil {
		v.prepare(ctx, searchParams)
	}
	r.PerPage = searchParams.PerPage
	r.Page = searchParams.Page
	// no aggregate for the records alone, nor in the listing opened to choose
	if ctx.R.FormValue(ParamMustResult) != "true" && !IsListingSelection(ctx) {
		searchParams.Aggregates = b.aggregateQuery(ctx, ctx.R.Form)
	}
	if r.Records, r.TotalCount, err = b.Searcher(b.mb.NewModelSlice(), searchParams, ctx); err != nil {
		return
	}
	r.Aggregates = b.aggregateValues(ctx, searchParams.AggregateRows)
	return
}

func getSelectedIds(ctx *web.EventContext) (selected []string) {
	selectedValue := ctx.R.URL.Query().Get(ParamSelectedIds)
	if len(selectedValue) > 0 {
		selected = strings.Split(selectedValue, ",")
	}
	return selected
}

func (b *ListingBuilder) bulkPanel(
	bulk *BulkActionBuilder,
	selectedIds []string,
	processedSelectedIds []string,
	ctx *web.EventContext,
) (r h.HTMLComponent) {
	msgr := MustGetMessages(ctx.Context())

	var errComp h.HTMLComponent
	if vErr, ok := ctx.Flash.(*web.ValidationErrors); ok {
		if gErr := vErr.GetGlobalError(); gErr != "" {
			flashShown(ctx)
			errComp = VAlert(h.Text(gErr)).
				Border("left").
				Type("error").
				Elevation(2)
		}
	}
	var processSelectedIdsNotice h.HTMLComponent
	if len(processedSelectedIds) < len(selectedIds) {
		unactionables := make([]string, 0, len(selectedIds))
		{
			processedSelectedIdsM := make(map[string]struct{})
			for _, v := range processedSelectedIds {
				processedSelectedIdsM[v] = struct{}{}
			}
			for _, v := range selectedIds {
				if _, ok := processedSelectedIdsM[v]; !ok {
					unactionables = append(unactionables, v)
				}
			}
		}

		if len(unactionables) > 0 {
			var noticeText string
			if bulk.selectedIdsProcessorNoticeFunc != nil {
				noticeText = bulk.selectedIdsProcessorNoticeFunc(selectedIds, processedSelectedIds, unactionables)
			} else {
				var idsText string
				if len(unactionables) <= 10 {
					idsText = strings.Join(unactionables, ", ")
				} else {
					idsText = fmt.Sprintf("%s...(+%d)", strings.Join(unactionables[:10], ", "), len(unactionables)-10)
				}
				noticeText = msgr.BulkActionSelectedIdsProcessNotice(idsText)
			}
			processSelectedIdsNotice = VAlert(h.Text(noticeText)).
				Type("warning")
		}
	}

	onOK := web.Plaid().EventFunc(actions.DoBulkAction).
		Query(ParamBulkActionName, bulk.name).
		MergeQuery(true)
	if isInDialogFromQuery(ctx) {
		onOK.URL(ctx.R.RequestURI)
	}

	var err error
	r, err = bulk.compFunc(selectedIds, ctx)

	if err != nil {
		return VCard(
			VCardTitle(
				h.Text(bulk.NameLabel.label),
			),
			VCardText(
				VAlert(h.RawHTML(err.Error())).
					Type(ColorError).
					Variant(VariantTonal).
					Density(DensityCompact),
			),
		)
	}

	return VCard(
		VCardTitle(
			h.Text(bulk.NameLabel.label),
		),
		VCardText(
			errComp,
			processSelectedIdsNotice,
			r,
		),
		VCardActions(
			VSpacer(),
			VBtn(msgr.Cancel).
				Variant(VariantFlat).
				Class("ml-2").
				Attr("@click", closeDialogVarScript),

			VBtn(msgr.OK).
				Color("primary").
				Variant(VariantFlat).
				Theme(ThemeDark).
				Attr("@click", onOK.Go()),
		),
	)
}

func (b *ListingBuilder) openBulkActionDialog(ctx *web.EventContext) (r web.EventResponse, err error) {
	msgr := MustGetMessages(ctx.Context())
	selected := getSelectedIds(ctx)
	bulkName := ctx.R.URL.Query().Get(bulkPanelOpenParamName)
	a := getBulkAction(b.bulkActions, bulkName)

	if a == nil {
		err = errors.New("cannot find requested action")
		return
	}

	if a.Verifier(b.mb.permissioner.ReqList(ctx.R)).Denied() {
		err = perm.PermissionDenied
		return
	}

	if len(selected) == 0 && !a.allowEmpty {
		ctx.ShowMessage(msgr.PleaseSelectRecord, "warning")
		return
	}

	// If selectedIdsProcessorFunc is not nil, process the request in it and skip the confirmation dialog
	var processedSelectedIds []string
	if a.selectedIdsProcessorFunc != nil {
		processedSelectedIds, err = a.selectedIdsProcessorFunc(selected, ctx)
		if err != nil {
			return
		}
		if len(processedSelectedIds) == 0 {
			if a.selectedIdsProcessorNoticeFunc != nil {
				ctx.ShowMessage(a.selectedIdsProcessorNoticeFunc(selected, processedSelectedIds, selected), "warning")
			} else {
				ctx.ShowMessage(msgr.BulkActionNoAvailableRecords, "warning")
			}
			return
		}
	} else {
		processedSelectedIds = selected
	}

	err = a.View(b.mb, processedSelectedIds, ctx, &r)
	return
}

func (b *ListingBuilder) doBulkAction(ctx *web.EventContext) (r web.EventResponse, err error) {
	a := getBulkAction(b.bulkActions, ctx.R.FormValue(ParamBulkActionName))
	if a == nil {
		panic("bulk required")
	}

	if a.Verifier(b.mb.permissioner.ReqList(ctx.R)).Denied() {
		err = perm.PermissionDenied
		return
	}

	selectedIds := getSelectedIds(ctx)

	var err1 error
	var processedSelectedIds []string
	if a.selectedIdsProcessorFunc != nil {
		processedSelectedIds, err1 = a.selectedIdsProcessorFunc(selectedIds, ctx)
	} else {
		processedSelectedIds = selectedIds
	}

	opts := &ListingDoBulkActionOptions{}

	if err1 == nil {
		reset := ctx.WithData(opts)
		err1 = a.Do(processedSelectedIds, ctx, &r)
		reset()
		if err1 == nil && IsErrorFlash(ctx.Flash) {
			// it says it failed: as an error it returns
			err1 = flashError(ctx.Flash)
		}
	}

	if err1 != nil {
		// shown in the dialog, which stays open: a validation error as it
		// is, any other as its global error
		var vErr *web.ValidationErrors
		if !errors.As(err1, &vErr) {
			vErr = &web.ValidationErrors{}
			vErr.GlobalError(err1.Error())
		}
		ctx.Flash = vErr

		err = a.View(b.mb, processedSelectedIds, ctx, &r)
		return
	}

	switch ctx.Flash.(type) {
	case nil:
		ctx.ShowMessage(MustGetMessages(ctx.Context()).SuccessfullyUpdated)
	case string, *FlashMessage, FlashMessages:
		// said by it, in place of the default
	default:
		r.UpdatePortal(actions.Dialog.ContentPortalName(), b.bulkPanel(a, selectedIds, processedSelectedIds, ctx))
		return
	}

	web.AppendRunScripts(&r, "closer.show = false")

	if opts.ListReloadDisabled {
		return
	}

	if isInDialogFromQuery(ctx) {
		qs := ctx.Queries()
		qs.Del(bulkPanelOpenParamName)
		qs.Del(ParamBulkActionName)
		web.AppendRunScripts(&r,
			web.Plaid().
				URL(ctx.R.RequestURI).
				EventFunc(actions.UpdateListingDialog).
				Queries(qs).
				Go(),
		)
	} else {
		r.PushState = web.Location(url.Values{bulkPanelOpenParamName: []string{}}).MergeQuery(true)
	}

	return
}

func (b *ListingBuilder) openItemActionDialog(ctx *web.EventContext) (r web.EventResponse, err error) {
	return b.openActionDialogInternal(b.itemActions, ctx)
}

func (b *ListingBuilder) openActionDialog(ctx *web.EventContext) (r web.EventResponse, err error) {
	return b.openActionDialogInternal(b.actions, ctx)
}

func (b *ListingBuilder) openActionDialogInternal(actionList []*ActionBuilder, ctx *web.EventContext) (r web.EventResponse, err error) {
	actionName := ctx.R.URL.Query().Get(ParamAction)
	action := getAction(actionList, actionName)
	if action == nil {
		err = errors.New("cannot find requested action")
		return
	}

	if b.mb.permissioner.ReqListActioner(ctx.R, action.PermName()).Denied() {
		err = perm.PermissionDenied
		return
	}

	ctx.Resp = &r
	err = action.View(b.mb, ctx.R.Form.Get(ParamID), ctx)
	return
}

func (b *ListingBuilder) doListingItemAction(ctx *web.EventContext) (r web.EventResponse, err error) {
	return b.doListingActionInternal(b.itemActions, ctx)
}

func (b *ListingBuilder) doListingAction(ctx *web.EventContext) (r web.EventResponse, err error) {
	return b.doListingActionInternal(b.actions, ctx)
}

func (b *ListingBuilder) doListingActionInternal(actionList []*ActionBuilder, ctx *web.EventContext) (r web.EventResponse, err error) {
	action := getAction(actionList, ctx.R.FormValue(ParamAction))
	if action == nil {
		err = errors.New("cannot find requested action")
		return
	}

	if b.mb.permissioner.ReqListActioner(ctx.R, action.PermName()).Denied() {
		err = perm.PermissionDenied
		return
	}

	ctx.Resp = &r

	// the record of an action of the rows (none of the listing's own)
	_, err = action.Do(b.mb, ctx.R.FormValue(ParamID), ctx)
	return
}

const ActiveFilterTabQueryKey = "active_filter_tab"

// activeFilterTab is the tab the request is in: the one active_filter_tab
// names; else the Default one, when the query carries no filter of any tab
// either. nil otherwise.
func activeFilterTab(ctx *web.EventContext, tabs []*FilterTab) *FilterTab {
	qs, _, _, _ := listingQuery(ctx)
	if id := qs.Get(ActiveFilterTabQueryKey); id != "" {
		for _, tab := range tabs {
			if tab.ID == id {
				return tab
			}
		}
		return nil
	}
	return defaultFilterTab(ctx, tabs)
}

// defaultFilterTab is the tab a request that picks none is in: the Default
// one, when the query carries neither a tab (active_filter_tab) nor a filter
// of any tab. nil otherwise.
func defaultFilterTab(ctx *web.EventContext, tabs []*FilterTab) *FilterTab {
	qs, _, _, _ := listingQuery(ctx)
	if qs.Has(ActiveFilterTabQueryKey) {
		return nil
	}
	var def *FilterTab
	for _, tab := range tabs {
		for k := range tab.Query {
			if qs.Has(k) {
				return nil
			}
		}
		if tab.Default {
			def = tab
		}
	}
	return def
}

// filterQuery is the query the listing's filters read: the request's, plus
// the filters of the tab it is in (activeFilterTab) — a tab with an ID goes
// in the URL by its name alone (active_filter_tab=<ID>), its filters applied
// here, never written in the URL.
//
// A filter fixed by the URL (f_!key, f_!!key: filter_fixed.go) is applied
// over the request's and the tab's values of its key.
func (b *ListingBuilder) filterQuery(ctx *web.EventContext) string {
	q, fixed, _, _ := listingQuery(ctx)
	tab := activeFilterTab(ctx, b.allFilterTabs(ctx))
	if tab == nil {
		return q.Encode()
	}
	out := url.Values{}
	for k, v := range q {
		out[k] = v
	}
	for k, v := range tab.Query {
		if _, ok := fixed[strings.SplitN(k, ".", 2)[0]]; !ok {
			out[k] = v
		}
	}
	return out.Encode()
}

func (b *ListingBuilder) filterTabs(portals *ListingPortals,
	ctx *web.EventContext,
	inDialog bool,
) (r h.HTMLComponent) {
	tabsData := b.allFilterTabs(ctx)
	if len(tabsData) == 0 {
		return
	}

	tabs := VTabs().
		ShowArrows(true).
		Color("primary").
		Density(DensityCompact)
	defaults := 0
	for _, tab := range tabsData {
		if tab.Default {
			defaults++
		}
	}
	if defaults > 1 {
		return VAlert(h.RawHTML("Many filter tabs with <b>Default</b> flag.")).Color("error")
	}
	activeTab := activeFilterTab(ctx, tabsData)
	// fixed by the URL (active_filter_tab=!id): its tab alone, not clicked;
	// hidden (!!id), none
	if _, _, tabFixed, tabHidden := listingQuery(ctx); tabHidden && activeTab != nil {
		return nil
	} else if tabFixed && activeTab != nil {
		tabsData = []*FilterTab{activeTab}
	}
	tabFixed := func() bool { _, _, f, _ := listingQuery(ctx); return f && activeTab != nil }()
	value := -1
	// the tabs of the end (FilterTab.End), apart
	type endTab struct {
		index   int
		content h.HTMLComponent
		onclick string
	}
	var endTabs []endTab
	for i, td := range tabsData {
		// the selected tab: the one active_filter_tab=xx names, or the
		// default one when the query picked none
		if td == activeTab {
			value = i
		}

		tabContent := h.Text(td.Label)
		if td.AdvancedLabel != nil {
			tabContent = td.AdvancedLabel
		} else if td.Icon != "" {
			// the icon, its label a tooltip (and what a screen reader says)
			tabContent = h.Components(
				VIcon(td.Icon).Attr("aria-label", td.Label),
				VTooltip(h.Text(td.Label)).Activator("parent").Location("bottom"),
			)
		}

		// the Default tab is the listing's own URL, no tab named; a tab with
		// an ID, by its name alone — the filters of both applied by
		// filterQuery —; one with none, by its filters in the URL
		totalQuery := url.Values{}
		switch {
		case td.Default:
		case td.ID != "":
			totalQuery.Set(ActiveFilterTabQueryKey, td.ID)
		default:
			for k, v := range td.Query {
				totalQuery[k] = v
			}
		}

		// the view stays: a tab chooses the records, not how they are drawn
		if view := ctx.R.FormValue(ParamView); view != "" {
			totalQuery.Set(ParamView, view)
		}

		onclick := web.Plaid().Queries(totalQuery)
		portalID := ctx.R.FormValue(ParamPortalID)
		if inDialog {
			onclick.URL(ctx.R.RequestURI).
				EventFunc(actions.UpdateListingDialog).
				ValidQuery(ParamPortalID, portalID)
		} else {
			onclick.PushState(true)
		}
		if td.End {
			endTabs = append(endTabs, endTab{i, tabContent, onclick.Go()})
			continue
		}
		tab := VTab(tabContent).Value(i)
		if !tabFixed {
			tab.Attr("@click", onclick.Go())
		}
		tabs.AppendChild(tab)
	}

	if value == -1 {
	loop:
		for i, td := range tabsData {
			if td.ID == "" {
				if len(td.Query) > 0 {
					for k := range td.Query {
						if ctx.R.FormValue(k) != td.Query.Get(k) {
							continue loop
						}
					}
					value = i
					break loop
				}
			}
		}
	}

	if len(endTabs) == 0 {
		// on a line of their own, apart from the content (fix-layout.css)
		return h.Div(tabs.ModelValue(value)).Class("rvq-listing-tabs-bar")
	}
	if value == -1 {
		// none chosen: the first, as a bar alone forces it
		for i, td := range tabsData {
			if !td.End {
				value = i
				break
			}
		}
	}
	// the tabs of the end, in a bar of their own on the right: in sight
	// when the others do not fit and scroll
	// the tabs of the end: buttons that look like tabs — a bar of tabs forces
	// one of its own chosen —, the chosen one in the colour and underlined
	var ends []h.HTMLComponent
	for _, t := range endTabs {
		btn := VBtn("").Children(t.content).
			Variant(VariantText).
			Rounded(false).
			Height(36).
			MinWidth(48).
			Attr("@click", t.onclick)
		if t.index == value {
			btn.Color("primary").Style("border-bottom: 2px solid currentColor")
		}
		ends = append(ends, btn)
	}
	return h.Div(
		tabs.ModelValue(value).Mandatory(false).Class("flex-grow-1").Style("min-width: 0"),
		h.Div(ends...).Class("d-flex flex-shrink-0"),
	).Class("d-flex align-end rvq-listing-tabs-bar")
}

type selectColumns struct {
	DisplayColumns []string       `json:"displayColumns,omitempty"`
	SortedColumns  []sortedColumn `json:"sortedColumns,omitempty"`
}
type sortedColumn struct {
	Name  string `json:"name"`
	Label string `json:"label"`
}

func (b *ListingBuilder) selectColumnsBtn(
	pageURL *url.URL,
	ctx *web.EventContext,
	inDialog bool,
) (btn h.HTMLComponent, displaySortedFields FieldBuilders) {
	var (
		_, respath         = path.Split(pageURL.Path)
		displayColumnsName = fmt.Sprintf("%s_display_columns", respath)
		sortedColumnsName  = fmt.Sprintf("%s_sorted_columns", respath)
		originalColumns    []string
		displayColumns     []string
		sortedColumns      []string
	)

	// the columns the request may read
	b.fields.EachHavesComponent(func(f *FieldBuilder) bool {
		if !b.columnDenied(ctx, f.name) {
			originalColumns = append(originalColumns, f.name)
		}
		return true
	})

	// get the columns setting from url params or cookie data
	if urldata := pageURL.Query().Get(displayColumnsName); urldata != "" {
		if urlColumns := strings.Split(urldata, ","); len(urlColumns) > 0 {
			displayColumns = urlColumns
		}
	}

	if urldata := pageURL.Query().Get(sortedColumnsName); urldata != "" {
		if urlColumns := strings.Split(urldata, ","); len(urlColumns) > 0 {
			sortedColumns = urlColumns
		}
	}

	// get the columns setting from  cookie data
	if len(displayColumns) == 0 {
		cookiedata, err := ctx.R.Cookie(displayColumnsName)
		if err == nil {
			if cookieColumns := strings.Split(cookiedata.Value, ","); len(cookieColumns) > 0 {
				displayColumns = cookieColumns
			}
		}
	}

	if len(sortedColumns) == 0 {
		cookiedata, err := ctx.R.Cookie(sortedColumnsName)
		if err == nil {
			if cookieColumns := strings.Split(cookiedata.Value, ","); len(cookieColumns) > 0 {
				sortedColumns = cookieColumns
			}
		}
	}

	// check if listing fileds is changed. if yes, use the original columns
	var originalFiledsChanged bool

	if len(sortedColumns) > 0 && len(originalColumns) != len(sortedColumns) {
		originalFiledsChanged = true
	}

	if len(sortedColumns) > 0 && !originalFiledsChanged {
		for _, sortedColumn := range sortedColumns {
			var find bool
			for _, originalColumn := range originalColumns {
				if sortedColumn == originalColumn {
					find = true
					break
				}
			}
			if !find {
				originalFiledsChanged = true
				break
			}
		}
	}

	if len(displayColumns) > 0 && !originalFiledsChanged {
		for _, displayColumn := range displayColumns {
			var find bool
			for _, originalColumn := range originalColumns {
				if displayColumn == originalColumn {
					find = true
					break
				}
			}
			if !find {
				originalFiledsChanged = true
				break
			}
		}
	}

	// save display columns setting on cookie
	if !originalFiledsChanged && len(displayColumns) > 0 {
		http.SetCookie(ctx.W, &http.Cookie{
			Name:  displayColumnsName,
			Value: strings.Join(displayColumns, ","),
		})
	}

	// save sorted columns setting on cookie
	if !originalFiledsChanged && len(sortedColumns) > 0 {
		http.SetCookie(ctx.W, &http.Cookie{
			Name:  sortedColumnsName,
			Value: strings.Join(sortedColumns, ","),
		})
	}

	// set the data for displaySortedFields on data table
	if originalFiledsChanged || (len(sortedColumns) == 0 && len(displayColumns) == 0) {
		displaySortedFields = b.fields.FieldsFromLayout(b.CurrentLayout(), FieldRenderable())
	}

	if originalFiledsChanged || len(displayColumns) == 0 {
		displayColumns = originalColumns
	}

	if originalFiledsChanged || len(sortedColumns) == 0 {
		sortedColumns = originalColumns
	}

	if len(displaySortedFields) == 0 {
		for _, sortedColumn := range sortedColumns {
			for _, displayColumn := range displayColumns {
				if sortedColumn == displayColumn {
					displaySortedFields = append(displaySortedFields, b.Field(sortedColumn))
					break
				}
			}
		}
	}

	// set the data for selected columns on toolbar
	selectColumns := selectColumns{
		DisplayColumns: displayColumns,
	}

	for _, sc := range sortedColumns {
		selectColumns.SortedColumns = append(selectColumns.SortedColumns, sortedColumn{
			Name:  sc,
			Label: b.FieldsBuilder.GetField(sc).ContextLabel(b.mb.Info(), ctx.Context()),
		})
	}

	msgr := MustGetMessages(ctx.Context())
	onOK := web.Plaid().
		Query(displayColumnsName, web.Var("locals.displayColumns")).
		Query(sortedColumnsName, web.Var("locals.sortedColumns.map(column => column.name )")).
		MergeQuery(true)
	if inDialog {
		onOK.URL(ctx.R.RequestURI).
			EventFunc(actions.UpdateListingDialog).
			Query(ParamPortalID, ctx.R.FormValue(ParamPortalID))
	}
	// add the HTML component of columns setting into toolbar
	btn = web.Scope(VMenu(
		web.Slot(
			VBtn("").Icon("mdi-cog").Attr("v-bind", "props").Variant(VariantText).Size(SizeSmall),
		).Name("activator").Scope("{ props }"),
		VList(
			h.Tag("vx-draggable").Attr("item-key", "name").Attr("v-model", "locals.sortedColumns", "handle", ".handle", "animation", "300").Children(
				h.Template(
					VListItem(
						VListItemTitle(
							VSwitch().Density(DensityCompact).Attr("v-model", "locals.displayColumns", ":value",
								"element.name",
								":label", "element.label").Color("primary").Class(" mt-2 "),
							VIcon("mdi-reorder-vertical").Class("handle cursor-grab mt-4"),
						).Class("d-flex justify-space-between "),
						VDivider(),
					),
				).Attr("#item", " { element } "),
			),
			VListItem(
				VBtn(msgr.Cancel).Elevation(0).Attr("@click", `locals.selectColumnsMenu = false`),
				VBtn(msgr.OK).Elevation(0).Color("primary").Attr("@click", `locals.selectColumnsMenu = false ; `+onOK.Go()),
			).Class("d-flex justify-space-between"),
		).Density(DensityCompact),
	).CloseOnContentClick(false).Width(240).
		Attr("v-model", "locals.selectColumnsMenu")).
		Slot("{ locals }").LocalsInit(fmt.Sprintf(`{selectColumnsMenu: false,...%s}`, h.JSONString(selectColumns)))
	return
}

func (b *ListingBuilder) filterBar(
	ctx *web.EventContext,
	msgr *Messages,
	fd vx.FilterData,
	inDialog bool,
) (filterBar h.HTMLComponent) {
	if fd == nil {
		return nil
	}
	noVisiableItem := true
	for _, d := range fd {
		if !d.Invisible {
			noVisiableItem = false
			break
		}
	}
	if noVisiableItem {
		return nil
	}

	// the filter's words are the page's vue-i18n's (vx: the layout merges
	// them once a page), not given at each render
	filter := vx.VXFilter(fd).Attr("v-model:visibility", "filterBarVisible.value")
	if inDialog {
		filter.UpdateModelValue(web.Plaid().
			URL(ctx.R.RequestURI).
			StringQuery(web.Var("$event.encodedFilterData")).
			Query("page", 1).
			ClearMergeQuery(web.Var("$event.filterKeys")).
			EventFunc(actions.UpdateListingDialog).
			Query(ParamPortalID, ctx.R.FormValue(ParamPortalID)).
			Go())
	}
	return filter
}

func getLocalPerPage(
	ctx *web.EventContext,
	mb *ModelBuilder,
) int64 {
	// c is the cookie value of a serials of per page value, split by "$".
	// each value is split by "#".
	// the first part is the uri name of the model builder.
	// the second part is the per page value.
	c, err := ctx.R.Cookie("_perPage")
	if err != nil {
		return 0
	}
	vals := strings.Split(c.Value, "$")
	for _, v := range vals {
		vvs := strings.Split(v, "#")
		if len(vvs) != 2 {
			continue
		}
		if vvs[0] == mb.uriName {
			r, _ := strconv.ParseInt(vvs[1], 10, 64)
			return r
		}
	}

	return 0
}

// setLocalPerPage set the per page value to cookie.
// v is the per page value to set.
func setLocalPerPage(
	ctx *web.EventContext,
	mb *ModelBuilder,
	v int64,
) {
	var oldVals []string
	{
		c, err := ctx.R.Cookie("_perPage")
		if err == nil {
			oldVals = strings.Split(c.Value, "$")
		}
	}
	newVals := []string{fmt.Sprintf("%s#%d", mb.uriName, v)}
	for _, v := range oldVals {
		vvs := strings.Split(v, "#")
		if len(vvs) != 2 {
			continue
		}
		if vvs[0] == mb.uriName {
			continue
		}
		newVals = append(newVals, v)
	}
	http.SetCookie(ctx.W, &http.Cookie{
		Name:  "_perPage",
		Value: strings.Join(newVals, "$"),
	})
}

type OrderMode bool

const (
	OrderDesc OrderMode = false
	OrderAsc  OrderMode = true
)

func (m OrderMode) String() string {
	if m {
		return "ASC"
	}
	return "DESC"
}

type ColOrderBy struct {
	FieldName string
	// ASC, DESC
	Asc OrderMode
}

// GetOrderBysFromQuery gets order bys from query string.
func GetOrderBysFromQuery(query url.Values) []*ColOrderBy {
	r := make([]*ColOrderBy, 0)
	// qs is like "field1_ASC,field2_DESC"
	qs := strings.Split(query.Get("order_by"), ",")
	for _, q := range qs {
		ss := strings.Split(q, "_")
		ssl := len(ss)
		if ssl == 1 {
			continue
		}
		if ss[ssl-1] != "ASC" && ss[ssl-1] != "DESC" {
			continue
		}
		r = append(r, &ColOrderBy{
			FieldName: strings.Join(ss[:ssl-1], "_"),
			Asc:       ss[ssl-1] == "ASC",
		})
	}

	return r
}

func newQueryWithFieldToggleOrderBy(query url.Values, fieldName string) url.Values {
	oldOrderBys := GetOrderBysFromQuery(query)
	var newOrderBysQueryValue []string
	existed := false
	for _, oob := range oldOrderBys {
		if oob.FieldName == fieldName {
			existed = true
			if oob.Asc {
				newOrderBysQueryValue = append(newOrderBysQueryValue, oob.FieldName+"_DESC")
			}
			continue
		}
		newOrderBysQueryValue = append(newOrderBysQueryValue, oob.FieldName+"_"+oob.Asc.String())
	}
	if !existed {
		newOrderBysQueryValue = append(newOrderBysQueryValue, fieldName+"_ASC")
	}

	newQuery := make(url.Values)
	for k, v := range query {
		newQuery[k] = v
	}
	newQuery.Set("order_by", strings.Join(newOrderBysQueryValue, ","))
	return newQuery
}

func (b *ListingBuilder) openListingDialogForSelection(ctx *web.EventContext) (r web.EventResponse, err error) {
	// a selection is opened from a form — one in the dialog of an action,
	// often —: in a portal of its own (ListingDialogPortalName), not the
	// dialog's, which it would take the place of
	if ctx.R.FormValue(ParamTargetPortal) == "" {
		ctx.R.Form.Set(ParamTargetPortal, ListingDialogPortalName)
	}
	lcb := b.ListingComponentBuilderCtx(ctx).SetSelection(true)
	ctx.R.Form.Set(ParamOverlay, actions.Dialog.String())
	var body h.HTMLComponent
	if body, err = lcb.Build(ctx); err != nil {
		return
	}
	targetPortal := ctx.R.FormValue(ParamTargetPortal)
	// the scope of a listing in a dialog (wrapComp): its loader keeps the
	// address of the dialog — the marks of a selection of several, its page,
	// its filters — for the next update (updateListingDialog)
	b.mb.p.DialogPortal(targetPortal).
		SetValidWidth(b.dialogWidth).
		SetValidHeight(b.dialogHeight).
		SetContentPortalName(lcb.portals.Main()).
		SetScrollable(true).
		// on a phone, the whole screen
		SetMobileFullscreen(true).
		Respond(ctx, &r, b.wrapComp(ctx, body))
	return
}

func (b *ListingBuilder) openListingDialog(ctx *web.EventContext) (r web.EventResponse, err error) {
	lcb := b.ListingComponentBuilderCtx(ctx)
	ctx.R.Form.Set(ParamOverlay, actions.Dialog.String())

	targetPortal := ctx.R.FormValue(ParamTargetPortal)

	var body h.HTMLComponent
	if body, err = lcb.Build(ctx); err != nil {
		return
	}

	b.mb.p.DialogPortal(targetPortal).
		SetValidWidth(b.dialogWidth).
		SetValidHeight(b.dialogHeight).
		SetContentPortalName(lcb.portals.Main()).
		SetScrollable(true).
		Respond(ctx, &r, b.wrapComp(ctx, body))
	return
}

func (b *ListingBuilder) wrapComp(ctx *web.EventContext, comp h.HTMLComponent) h.HTMLComponent {
	var (
		plaid  = web.POST().NoCache()
		onLoad string
	)
	if IsInDialog(ctx) {
		plaid.ParseURL(ctx.R.URL.EscapedPath() + "?" + ctx.R.Form.Encode()).
			EventFunc(actions.UpdateListingDialog)
	} else {
		plaid.EventFunc("__reload__")
		// reset page scroll
		onLoad = `window.setTimeout(() => window.document.querySelector(".rvq-page").scrollIntoView({behavior: 'smooth', block: 'start'}),0)`
	}
	return vue.UserComponent(web.Scope(comp).Slot("{ form}")).
		ScopeVar("parentPresetsListing", "presetsListing").
		ScopeVar("presetsListing", "{}").
		Setup(fmt.Sprintf(`({scope, window }) => {
	scope.presetsListing.parent = scope.parentPresetsListing;
	const presetsListing = scope.presetsListing;
	scope.presetsListing.uri = %q
	scope.presetsListing.loader = %s
	%s
}`,
			ctx.R.URL.EscapedPath(),
			plaid.String(),
			onLoad,
		))
}

func (b *ListingBuilder) updateListingDialog(ctx *web.EventContext) (r web.EventResponse, err error) {
	lcb := b.ListingComponentBuilderCtx(ctx)
	ctx.R.Form.Set(ParamOverlay, actions.Dialog.String())
	var dataTable, dataTableAdditions h.HTMLComponent

	if dataTable, dataTableAdditions, err = lcb.GetTableComponents(ctx); err != nil {
		return
	}

	r.
		UpdatePortal(
			lcb.portals.DataTable(),
			dataTable,
			func(opts *web.PortalUpdateOptions) {
				opts.ResetScroll = true
			}).
		UpdatePortal(
			lcb.portals.DataTableAdditions(),
			dataTableAdditions,
		).
		// Refresh the top-right actions too, so bulk-action buttons pick up the
		// current selected_ids (their click carries the selection) — with the
		// host of the New: the bar drawn in its portal alone lost the content's
		// (its scope), and its New did nothing; this one opens by the address
		// as it is now (the text searched: NewFromKeyword)
		UpdatePortal(
			lcb.portals.Actions(),
			lcb.actionsWithNewHost(ctx),
		)
	if IsListingSelectMany(ctx) {
		// the done at the bottom, with the current selected_ids
		r.UpdatePortal(lcb.portals.SelectionDone(), lcb.selectionDone(ctx, MustGetMessages(ctx.Context())))
	}
	r.RunScript = fmt.Sprintf(`presetsListing.loader.parseUrl(%q)`, ctx.R.RequestURI)
	return
}

// actionsWithNewHost is the bar of the actions of a listing in a dialog drawn
// again, with the host of its New around it (its own scope): its New button
// reaches it — a portal drawn apart reaches no scope of the content.
func (lcb *ListingComponentBuilder) actionsWithNewHost(ctx *web.EventContext) h.HTMLComponent {
	msgr := MustGetMessages(ctx.Context())
	hosts := lcb.itemFormHosts(ctx)
	bar := vx.VXActionBar(lcb.actionsComponent(msgr, ctx, true)).MoreLabel(msgr.MoreActions)
	if hosts == nil || hosts.New == nil {
		return bar
	}
	return FormHosts(h.HTMLComponents{bar}, hosts.New)
}
