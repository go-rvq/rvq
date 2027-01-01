package presets

import (
	"fmt"
	"strings"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/web/datafield"
	"github.com/go-rvq/rvq/web/js"
	"github.com/go-rvq/rvq/web/vue"
	. "github.com/go-rvq/rvq/x/ui/vuetify"
	vx "github.com/go-rvq/rvq/x/ui/vuetifyx"
)

type ListingTableBuilder func(lcb *ListingComponentBuilder, ctx *web.EventContext, sr *SearchResult, overlayMode actions.OverlayMode) (
	comp h.HTMLComponent,
	err error,
)

type ListingPreBuild func(lcb *ListingComponentBuilder, ctx *web.EventContext) (err error)

type ListingFilterComponentsBuilder func(lcb *ListingComponentBuilder, ctx *web.EventContext) h.HTMLComponent

type ListingComponentBuilder struct {
	b                     *ListingBuilder
	portals               *ListingPortals
	selection             bool
	configureComponent    func(cb *ContentComponentBuilder)
	tableBuilder          ListingTableBuilder
	preBuild              ListingPreBuild
	componentWrap         func(ctx *web.EventContext, comp h.HTMLComponent) h.HTMLComponent
	headWrap              func(cell h.HTMLComponent, rowspan, colspan int, field string, dataTableID string, ctx *web.EventContext) h.HTMLComponent
	cellWrap              func(cell h.HTMLComponent, field string, id string, obj interface{}, dataTableID string, ctx *web.EventContext) h.HTMLComponent
	filterComponentsBuild ListingFilterComponentsBuilder
	SearchbarDisabled     bool
	FilterDisabled        bool
	datafield.DataField[*ListingComponentBuilder]
}

func (lcb *ListingComponentBuilder) FilterComponentsBuild() ListingFilterComponentsBuilder {
	return lcb.filterComponentsBuild
}

func (lcb *ListingComponentBuilder) SetFilterComponentsBuild(filterComponentsBuild ListingFilterComponentsBuilder) *ListingComponentBuilder {
	lcb.filterComponentsBuild = filterComponentsBuild
	return lcb
}

func (lcb *ListingComponentBuilder) ComponentWrap(f func(ctx *web.EventContext, comp h.HTMLComponent) h.HTMLComponent) *ListingComponentBuilder {
	lcb.componentWrap = f
	return lcb
}

func (lcb *ListingComponentBuilder) CellWrap(f func(cell h.HTMLComponent, field string, id string, obj interface{}, dataTableID string, ctx *web.EventContext) h.HTMLComponent) *ListingComponentBuilder {
	lcb.cellWrap = f
	return lcb
}

func (lcb *ListingComponentBuilder) HeadWrap(f func(cell h.HTMLComponent, rowspan, colspan int, field string, dataTableID string, ctx *web.EventContext) h.HTMLComponent) *ListingComponentBuilder {
	lcb.headWrap = f
	return lcb
}

func NewListingComponentBuilder(b *ListingBuilder, portals *ListingPortals) *ListingComponentBuilder {
	return datafield.New(&ListingComponentBuilder{b: b, portals: portals})
}

func (b *ListingBuilder) listingComponentBuilder(
	portals *ListingPortals,
) *ListingComponentBuilder {
	lcb := NewListingComponentBuilder(b, portals)
	if b.configureComponent != nil {
		b.configureComponent(lcb)
	}
	return lcb
}

func (b *ListingBuilder) ListingComponentBuilderCtx(
	ctx *web.EventContext,
) *ListingComponentBuilder {
	ctx.R.Form.Set(ParamPortalID, GetOrNewPortalID(ctx.R))
	return b.listingComponentBuilder(b.Portals(ctx.R.FormValue(ParamPortalID)))
}

func (b *ListingBuilder) listingComponent(
	ctx *web.EventContext,
) (h.HTMLComponent, error) {
	return b.ListingComponentBuilderCtx(ctx).
		Build(ctx)
}

func (lcb *ListingComponentBuilder) Portals() *ListingPortals {
	return lcb.portals
}

func (lcb *ListingComponentBuilder) SetPortals(portals *ListingPortals) {
	lcb.portals = portals
}

func (lcb *ListingComponentBuilder) Selection() bool {
	return lcb.selection
}

func (lcb *ListingComponentBuilder) SetSelection(selection bool) *ListingComponentBuilder {
	lcb.selection = selection
	return lcb
}

func (lcb *ListingComponentBuilder) PreBuild() ListingPreBuild {
	return lcb.preBuild
}

func (lcb *ListingComponentBuilder) SetPreBuild(preBuild ListingPreBuild) *ListingComponentBuilder {
	lcb.preBuild = preBuild
	return lcb
}

func (lcb *ListingComponentBuilder) ConfigureComponent() func(cb *ContentComponentBuilder) {
	return lcb.configureComponent
}

func (lcb *ListingComponentBuilder) SetConfigureComponent(configureComponent func(cb *ContentComponentBuilder)) *ListingComponentBuilder {
	lcb.configureComponent = configureComponent
	return lcb
}

func (lcb *ListingComponentBuilder) TableBuilder() ListingTableBuilder {
	return lcb.tableBuilder
}

func (lcb *ListingComponentBuilder) SetTableBuilder(tableBuilder ListingTableBuilder) *ListingComponentBuilder {
	lcb.tableBuilder = tableBuilder
	return lcb
}

func (lcb *ListingComponentBuilder) Build(ctx *web.EventContext) (comp h.HTMLComponent, err error) {
	b := lcb.b
	inDialog := IsInDialog(ctx)
	msgr := MustGetMessages(ctx.Context())
	portalID := GetPortalID(ctx.R)

	// publish the per-item hosts before anything renders a row, so the rows open
	// the listing's shared overlays instead of carrying their own plaid.
	itemHosts := lcb.itemFormHosts(ctx)

	filterTabs := b.filterTabs(lcb.portals, ctx, inDialog)

	actionsComponent := lcb.actionsComponent(msgr, ctx, inDialog)
	// if v := ; v != nil {
	//	actionsComponent = append(actionsComponent, v)
	// }
	// || len(actionsComponent) > 0

	if !inDialog {
		WithActionsComponent(ctx, actionsComponent)
	} else {
		// In a dialog, the top-right actions hold the bulk-action buttons, whose
		// click carries the selected_ids. Selection changes go through
		// updateListingDialog, which re-renders this portal so those buttons pick
		// up the current selection (otherwise they keep the initial, empty one).
		// a bar of its own in the portal (vx-action-bar), the room the head of
		// the dialog leaves it (Grow)
		actionsComponent = vx.VXActionBarItem(web.Portal(vx.VXActionBar(actionsComponent).MoreLabel(msgr.MoreActions)).
			Name(lcb.portals.Actions())).Grow(true)
	}

	var filterBar h.HTMLComponent
	// filtersApplied: the filters applied the bar shows (its button's count,
	// the bar closed)
	var filtersApplied int
	if !lcb.FilterDisabled && b.filterDataFunc != nil {
		fd := b.selectionFilterData(ctx, b.filterDataFunc(ctx))
		fd.SetByQueryStringIn(b.filterQuery(ctx), TimeLocationOf(ctx))
		// the ones fixed by the URL: locked, or hidden
		_, fixed, _, _ := listingQuery(ctx)
		for _, it := range fd {
			if hidden, ok := fixed[it.Key]; ok {
				it.Locked = true
				it.Invisible = it.Invisible || hidden
			}
		}
		for _, it := range fd {
			if it.Selected && !it.Invisible {
				filtersApplied++
			}
		}
		filterBar = b.filterBar(ctx, msgr, fd, inDialog)
	}

	var searchBoxDefault h.HTMLComponent
	if !lcb.SearchbarDisabled && (b.mb.layoutConfig == nil || !b.mb.layoutConfig.SearchBoxInvisible) {
		// the field takes the room there is — up to a width, at the start —,
		// the buttons beside it: on a narrow screen it is not squeezed
		// between two spacers
		searchBoxDefault = VResponsive(
			web.Scope(
				h.Div(
					VTextField(
						web.Slot(VIcon("mdi-magnify")).Name("append-inner"),
					).Density(DensityCompact).
						Variant(FieldVariantOutlined).
						Label(msgr.Search).
						Flat(true).
						Clearable(true).
						HideDetails(true).
						SingleLine(true).
						ModelValue(ctx.R.URL.Query().Get("keyword")).
						Attr(listingSearchAttr, GetPortalID(ctx.R)).
						Attr("@update:model-value", listingSearchKeep(GetPortalID(ctx.R))).
						Attr("@keyup.enter", web.Plaid().
							ClearMergeQuery("page").
							Query("keyword", web.Var("[$event.target.value]")).
							MergeQuery(true).
							PushState(true).
							Go()).
						Attr("@click:clear", web.Plaid().
							Query("keyword", "").
							PushState(true).
							Go()).
						Class("flex-grow-1").
						Style("max-width: 420px; min-width: 0"),
					// beside it, as the actions of the bar of the page
					PageBarIconButton("mdi-reload", msgr.Reload, false).
						Attr("@click", web.Plaid().
							PushState(true).
							Go()),
					// the bar of the filters opened and closed; closed, the count
					// of the filters applied on its top right
					h.If(filterBar != nil, func() h.HTMLComponent {
						btn := PageBarIconButton("mdi-filter-variant", msgr.Filter, false).
							Attr("@click", "filterBarVisible.value = !filterBarVisible.value").
							Attr(":color", `filterBarVisible.value ? "primary": ""`).
							Attr("data-listing-filters-toggle", true)
						if filtersApplied == 0 {
							return btn
						}
						return VBadge(btn).Content(filtersApplied).Color("primary").Location("top end").
							Attr(":model-value", "!filterBarVisible.value").
							Attr("data-listing-filters-count", filtersApplied)
					}()),
				).Class("d-flex align-center ga-1 rvq-listing-search"),
			).Slot("{ locals }").LocalsInit(`{isFocus: false}`),
			// the count on the button of the filters over its edge: not cut
		).Style("overflow: visible")
	}

	var (
		dataTable          h.HTMLComponent
		dataTableAdditions h.HTMLComponent
	)

	if lcb.preBuild != nil {
		if err = lcb.preBuild(lcb, ctx); err != nil {
			return
		}
	}

	if dataTable, dataTableAdditions, err = lcb.GetTableComponents(ctx); err != nil {
		return
	}

	var footerActions h.HTMLComponents

	if len(b.footerActions) > 0 {
		footerActions = append(footerActions, VSpacer())
		for _, action := range b.footerActions {
			footerActions = append(footerActions, action.buttonCompFunc(ctx))
		}
	}

	cb := &ContentComponentBuilder{
		Context: ctx,
		Overlay: &ContentComponentBuilderOverlay{
			Mode: actions.Dialog,
		},
		TopRightActions: h.HTMLComponents{actionsComponent},
		Scope:           web.Scope().Slot("{ locals, closer, form }").LocalsInit(`{currEditingListItemID: ""}`),
	}

	if filterTabs != nil {
		cb.PreBody = append(cb.PreBody, filterTabs)
	}

	if inDialog {
		cb.Title = b.title
		if cb.Title == "" {
			cb.Title = msgr.ListingObjectTitle(b.mb.TTitlePlural(ctx.Context()))
		}

		if len(footerActions) > 0 {
			cb.BottomActions = append(cb.BottomActions, VCardActions(footerActions...))
		}

		// opened to choose several: its done at the bottom
		if IsListingSelectMany(ctx) {
			cb.BottomActions = append(cb.BottomActions,
				web.Portal(lcb.selectionDone(ctx, msgr)).Name(lcb.portals.SelectionDone()))
		}

		if !lcb.SearchbarDisabled && (b.mb.layoutConfig == nil || !b.mb.layoutConfig.SearchBoxInvisible) {
			searchBoxDefault = VResponsive(
				web.Scope(
					VRow(
						VCol(
							VTextField(
								web.Slot(VIcon("mdi-magnify")).Name("append-inner"),
							).Density(DensityCompact).
								Variant(FieldVariantOutlined).
								Label(msgr.Search).
								Flat(true).
								Clearable(true).
								HideDetails(true).
								SingleLine(true).
								ModelValue(ctx.R.URL.Query().Get("keyword")).
								Attr(listingSearchAttr, GetPortalID(ctx.R)).
								Attr("@update:model-value", listingSearchKeep(GetPortalID(ctx.R))).
								Attr("@keyup.enter", web.Plaid().
									URL(ctx.R.RequestURI).
									Query("keyword", web.Var("[$event.target.value]")).
									Scope(vue.Var("{presetsListing: presetsListing}")).
									MergeQuery(true).
									Query(ParamPortalID, portalID).
									EventFunc(actions.UpdateListingDialog).
									Go()).
								Attr("@click:clear", web.Plaid().
									URL(ctx.R.RequestURI).
									Query("keyword", "").
									Scope(vue.Var("{presetsListing: presetsListing}")).
									MergeQuery(true).
									Query(ParamPortalID, portalID).
									EventFunc(actions.UpdateListingDialog).
									Go()).
								Class("ma-0 pa-0"),
						),
						VCol(
							VBtn("").
								// Size(SizeSmall).
								Attr("@click", web.Plaid().
									URL(ctx.R.RequestURI).
									MergeQuery(true).
									Query(ParamPortalID, portalID).
									EventFunc(actions.UpdateListingDialog).
									Go()).
								Icon(true).
								Variant(VariantFlat).
								Density(DensityCompact).
								Children(VIcon("mdi-reload")),
						).Attr("style", "flex-grow: 0;padding-left:0"),
					),
				).Slot("{ locals }").LocalsInit(`{isFocus: false}`),
			).Width("100%")
		}

		if searchBoxDefault != nil || filterBar != nil {
			cb.TopBar = h.HTMLComponents{
				VDivider(),
				// the search and the filters wrap: in a narrow dialog the filters
				// go below the search, which keeps a width to be typed in
				VToolbar(
					h.Div(
						h.If(searchBoxDefault != nil, h.Div(searchBoxDefault).
							Class("rvq-listing-dialog-search").Style("flex: 1 1 260px; min-width: 260px")),
						h.If(filterBar != nil, h.Div(filterBar).Style("flex: 1 1 auto; min-width: 0")),
					).Class("d-flex flex-wrap align-center ga-2 w-100"),
				).Flat(true).Color("surface").AutoHeight(true).Class("pa-2"),
			}
		}

		cb.BottomBar = VCardActions(web.Portal(dataTableAdditions).Name(lcb.portals.DataTableAdditions()))

		cb.Body = h.HTMLComponents{
			lcb.tempPortal(),
			itemHosts.PortalScope(web.Portal(dataTable).Name(lcb.portals.DataTable())),
		}

		if lcb.configureComponent != nil {
			lcb.configureComponent(cb)
		}

		comp := cb.BuildOverlay()

		if lcb.componentWrap != nil {
			comp = lcb.componentWrap(ctx, comp)
		}

		comp = vue.UserComponent(comp).ScopeVar("filterBarVisible", "{value: false}")

		return lcb.hostForms(ctx, comp, itemHosts), nil
	}

	if lcb.configureComponent != nil {
		lcb.configureComponent(cb)
	}

	var preContent h.HTMLComponent
	if lcb.filterComponentsBuild != nil {
		preContent = lcb.filterComponentsBuild(lcb, ctx)
	}

	cb.PreBody = append(cb.PreBody,
		preContent,
	)

	if searchBoxDefault != nil {
		cb.PreBody = append(cb.PreBody, h.Div(searchBoxDefault))
	}

	if filterBar != nil {
		cb.PreBody = append(cb.PreBody,
			// the bar of the filters: the whole width, a shade of the theme's
			// (light or dark), rounded
			// (hidden by a box of its own: the d-flex of the bar, display flex
			// !important, would win over a display none on it)
			h.Div(
				h.Div(filterBar.(*vx.VXFilterBuilder).Attr("@data", `data => filterBarVisible.value = true`)).
					Class("d-flex px-2 py-1 mb-2 rounded-lg").
					Style("background: rgba(var(--v-theme-on-surface), 0.04)"),
			).Attr("v-show", "filterBarVisible.value").Attr("data-listing-filter-bar", true),
		)
	}

	cb.PreBody = append(cb.PreBody, VDivider().Class("mb-2"))

	cb.Body = h.HTMLComponents{
		lcb.tempPortal(),
		itemHosts.PortalScope(web.Portal(dataTable).Name(lcb.portals.DataTable())),
		web.Portal(dataTableAdditions).Name(lcb.portals.DataTableAdditions()),
	}

	cb.BottomActions = append(cb.BottomActions, footerActions...)

	comp = cb.BuildPage()

	if lcb.componentWrap != nil {
		comp = lcb.componentWrap(ctx, comp)
	}

	comp = vue.UserComponent(web.Scope(
		comp,
	).Slot("{ locals }").LocalsInit(`{currEditingListItemID: ""}`),
	).ScopeVar("filterBarVisible", "{value: false}")

	return lcb.hostForms(ctx, comp, itemHosts), nil
}

// itemFormHosts builds the listing's per-item hosts (edit and detail) and
// publishes them on the context, so every row rendered afterwards can open them
// with `<scope>.id = "<id>"; <scope>.show = true` instead of carrying its own
// overlay plaid. There is ONE host for the whole listing, keyed by the id var.
func (lcb *ListingComponentBuilder) itemFormHosts(ctx *web.EventContext) *ItemFormHosts {
	var (
		b       = lcb.b
		overlay = OverlayMode(ctx).Up().String()
		reload  = b.reloadURI(ctx)
		hosts   = &ItemFormHosts{}
		// this listing's own address, and the addresses of the PAGES its
		// overlays stand for. Which record it is, is only known when a row opens
		// the host, so the address is a function of the closer's `id`.
		listingHref = b.mb.Info().ListingHrefCtx(ctx)
		itemURL     = func(suffix string) string {
			s := fmt.Sprintf(`(closer) => %s + "/" + closer.id`, h.JSONString(listingHref))
			if suffix != "" {
				s += " + " + h.JSONString(suffix)
			}
			return s
		}
		// Numa PÁGINA o estado dos hosts vai para `vars`: é o que dá a eles um
		// endereço alcançável de qualquer lugar, e sem isso o overlay tem de ser
		// renderizado dentro do portal do host — onde um drawer se dimensiona
		// contra a caixa que o contém e abre abaixo do app bar.
		// Só a listagem da página faz isso; uma listagem em diálogo continua em
		// variável de escopo, que é o que impede dois níveis vivos de brigarem
		// pelo mesmo nome.
		inVars = !IsInDialog(ctx)
		host   = func(scope, event string) *FormHostBuilder {
			portal := ctx.UID()
			// whatever this host opens — a detail, an edit form — a successful save
			// inside it changes a row of THIS listing, so the listing reloads.
			hb := FormHost(scope, portal, nil).Var("id", "null").OnSave(reload).InVars(inVars)
			// the id comes from the host's own state, whose reference depends on
			// where it lives (`vars` on a page, a slot variable elsewhere).
			hb.load = web.Plaid().
				URL(listingHref).
				EventFunc(event).
				Query(ParamID, web.Var(hb.ScopeVarExpr("id"))).
				Query(ParamTargetPortal, portal).
				Query(ParamOverlay, overlay)
			return hb
		}
	)

	if !b.mb.editingDisabled {
		hosts.Edit = host(ListingItemEditScope, actions.Edit).URLExpr(itemURL("/edit"))
	}
	if b.mb.hasDetailing && !b.mb.detailingDisabled {
		hosts.Detail = host(ListingItemDetailScope, actions.Detailing).URLExpr(itemURL(""))
	}

	newPortal := ctx.UID()
	newLoad := web.Plaid().
		URL(ctx.R.RequestURI).
		EventFunc(actions.New).
		Query(ParamTargetPortal, newPortal).
		Query(ParamOverlay, overlay)
	// the keys of the listing's query it carries (NewCarriesQuery)
	for _, k := range b.mb.listing.newQuery {
		if v := ctx.R.FormValue(k); v != "" {
			newLoad.Query(k, v)
		}
	}
	// the text searched, in the field it fills (NewFromKeyword): the one in
	// the search box when the New is opened — typed and not searched yet too
	// —, else the address' (the last search)
	if field := b.mb.listing.newFromKeyword; field != "" {
		newLoad.Query(ParamNewValues, web.Var(newFromKeywordJS(field, GetPortalID(ctx.R),
			strings.TrimSpace(ctx.R.URL.Query().Get("keyword")))))
	}
	hosts.New = FormHost(ListingNewScope, newPortal, newLoad).
		OnSave(reload)

	if !b.mb.creatingDisabled {
		hosts.New.URL(listingHref + "/new")
	}

	// Numa PÁGINA o botão "+" é renderizado pelo layout na barra de ações, longe
	// da listagem. Guardando o estado em `vars`, o botão lá e o bloco aqui falam
	// do mesmo host — e o formulário abre no MESMO portal do detalhe, dentro do
	// conteúdo da página, que é onde um drawer se posiciona direito.
	hosts.New.InVars(inVars)

	WithItemFormHosts(ctx, hosts)
	return hosts
}

// hostForms wraps the listing in the hosts its ROWS open: the per-item edit and
// detail overlays. Each host owns its overlay's closer, so turning its variable
// off destroys the overlay and turning it on loads a fresh one — one request.
//
// The create host joins them only when the New button stays inline (in a
// dialog); on a page that button is rendered by the layout into the app bar, so
// the host travels WITH the button instead (see actionsComponent).
//
// They are declared by a SINGLE component: each host renders a
// `<template v-slot>`, and one nested in another is not compiled by the runtime
// template parser — the listing inside would render inert.
func (lcb *ListingComponentBuilder) hostForms(ctx *web.EventContext, comp h.HTMLComponent, hosts *ItemFormHosts) h.HTMLComponent {
	// Os três juntos: o de criação também, mesmo numa página, onde o botão dele
	// mora na barra de ações — ele guarda o estado em `vars` justamente para
	// isso (ver itemFormHosts), e assim o formulário abre no mesmo portal do
	// detalhe, dentro do conteúdo.
	return FormHosts(h.HTMLComponents{comp}, hosts.Detail, hosts.Edit, hosts.New)
}

// listingSearchAttr marks the search box of a listing (its portal's id).
const listingSearchAttr = "data-listing-search"

// listingSearchVar is the key in `vars` of the text typed in the search box
// of the listing of the portal portalID (listingSearchKeep): the New of the
// listing reads it (newFromKeywordJS) — a template reaches `vars`, not the
// page.
func listingSearchVar(portalID string) string {
	return "presetsListingSearch" + portalID
}

// listingSearchKeep is the handler of the search box that keeps what is
// typed in it in `vars` (listingSearchVar).
func listingSearchKeep(portalID string) string {
	return fmt.Sprintf("vars[%s] = $event", h.JSONString(listingSearchVar(portalID)))
}

// newFromKeywordJS is the JS of the values of the New of a listing whose
// search fills field (NewFromKeyword): the text typed in its search box —
// searched or not yet —, else searched (the address'); none, "".
func newFromKeywordJS(field, portalID, searched string) string {
	k := h.JSONString(listingSearchVar(portalID))
	return fmt.Sprintf(`(((%s in vars) ? vars[%s] : %s) || "").trim() ? JSON.stringify({[%s]: (((%s in vars) ? vars[%s] : %s) || "").trim()}) : ""`,
		k, k, h.JSONString(searched), h.JSONString(field), k, k, h.JSONString(searched))
}

// tempPortal is where what the menu of a row opens is drawn: a form saved
// there — of this model or another — loads the listing again.
func (lcb *ListingComponentBuilder) tempPortal() h.HTMLComponent {
	return web.Portal().Name(lcb.portals.Temp()).
		Scope("onSaveCallbacks", js.Raw("[...(onSaveCallbacks || []), () => presetsListing?.loader?.go()]"))
}
