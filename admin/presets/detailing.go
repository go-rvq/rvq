package presets

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/perm"
	. "github.com/go-rvq/rvq/x/ui/vuetify"
	vx "github.com/go-rvq/rvq/x/ui/vuetifyx"
	"github.com/sunfmin/reflectutils"
)

type DetailingBuilder struct {
	mb *ModelBuilder
	// fill: its page fills its area (Fill)
	fill               bool
	actions            []*ActionBuilder
	pageFunc           web.PageFunc
	fetcher            FetchFunc
	tabPanels          []TabComponentFunc
	afterTitleCompFunc ObjectComponentFunc
	noticeFuncs        []ObjectComponentFunc
	pageHandlers       PageHandlers
	pagesRegistrator   *PagesRegistrator
	verifiers          perm.PermVerifiers

	SectionsBuilder
	RowMenuFields

	EditingRestrictionField[*DetailingBuilder]
	DeletingRestrictionField[*DetailingBuilder]
	DeletingWithRelatedRestrictionField[*DetailingBuilder]
	// pageTitleFunc is the title of the page of a record (PageTitleFunc)
	pageTitleFunc func(obj any, ctx *web.EventContext) string
	// breadcrumbsFunc adds the breadcrumbs of the page of a record (Breadcrumbs)
	breadcrumbsFunc func(obj any, ctx *web.EventContext, bc *BreadcrumbsBuilder)
}

func NewDetailingBuilder(mb *ModelBuilder, sb SectionsBuilder) *DetailingBuilder {
	d := &DetailingBuilder{mb: mb, SectionsBuilder: sb}
	d.RowMenuFields.init(mb)
	d.EditingRestriction = NewObjRestriction(d, func(r *ObjRestriction[*DetailingBuilder]) {
		r.Insert(mb.EditingRestriction)
	})
	d.DeletingRestriction = NewObjRestriction(d, func(r *ObjRestriction[*DetailingBuilder]) {
		r.Insert(mb.DeletingRestriction)
	})
	d.DeletingWithRelatedRestriction = NewObjRestriction(d, func(r *ObjRestriction[*DetailingBuilder]) {
		r.Insert(mb.DeletingWithRelatedRestriction)
	})
	d.setupPagesRegistrator()
	return d
}

func (mb *ModelBuilder) newDetailing() (r *DetailingBuilder) {
	mb.detailing = NewDetailingBuilder(mb, SectionsBuilder{
		mb:            mb,
		FieldsBuilder: *mb.NewFieldsBuilder(DETAIL, mb.detailFieldBuilders.HasMode(DETAIL)...),
	})

	mb.detailing.FetchFunc(mb.Fetcher)
	return
}

// string / []string / *FieldsSection
func (mb *ModelBuilder) Detailing(vs ...interface{}) (r *DetailingBuilder) {
	r = mb.detailing

	if !mb.hasDetailing {
		if len(vs) == 0 {
			// put audited fields to end

			var end []any
			for _, f := range r.fields {
				if f.audited {
					end = append(end, f.name)
				} else {
					vs = append(vs, f.name)
				}
			}

			vs = append(vs, end...)
		}

		rmb := r.RowMenu()

		rmb.SetRowMenuItem("Delete").Title(deleteTitle).ComponentFunc(
			NewDeletingMenuItemBuilder(mb.Info()).
				SetWrapEvent(func(rctx *RecordMenuItemContext, e *web.VueEventTagBuilder) {
					cb := web.DecodeCallback(rctx.Ctx.R.FormValue(ParamPostChangeCallback))
					mode := GetOverlay(rctx.Ctx)
					if mode.Overlayed() {
						cb.AddScript("closer.show = false")
					} else {
						cb.AddScript(web.Plaid().PushState(true).Location(web.Location(nil).URL(mb.modelInfo.ListingHrefCtx(rctx.Ctx))).Go())
					}
					e.ValidQuery(ParamPostChangeCallback, cb.Encode())
				}).
				Build(),
		)
	}

	mb.hasDetailing = true

	if len(vs) == 0 {
		return
	}

	r.Only(vs...)
	return r
}

func (mb *ModelBuilder) DisableDetailing() *ModelBuilder {
	mb.hasDetailing = false
	return mb
}

func (mb *ModelBuilder) SetDetailingBuilder(dt *DetailingBuilder) *ModelBuilder {
	mb.detailing = dt
	return mb
}

func (b DetailingBuilder) Clone() *DetailingBuilder {
	b.EditingRestriction = b.EditingRestriction.Clone(&b)
	b.DeletingRestriction = b.DeletingRestriction.Clone(&b)
	b.DeletingWithRelatedRestriction = b.DeletingWithRelatedRestriction.Clone(&b)
	return &b
}

func (b *DetailingBuilder) ModelBuilder() *ModelBuilder {
	return b.mb
}

// string / []string / *FieldsSection
func (b *DetailingBuilder) Only(vs ...interface{}) (r *DetailingBuilder) {
	r = b
	r.FieldsBuilder = *r.FieldsBuilder.Only(vs...)
	return
}

func (b *DetailingBuilder) Prepend(vs ...interface{}) (r *DetailingBuilder) {
	r = b
	r.FieldsBuilder = *r.FieldsBuilder.Prepend(vs...)
	return
}

func (b *DetailingBuilder) Except(vs ...string) (r *DetailingBuilder) {
	r = b
	r.FieldsBuilder = *r.FieldsBuilder.Except(vs...)
	return
}

func (b *DetailingBuilder) PageFunc(pf web.PageFunc) (r *DetailingBuilder) {
	b.pageFunc = pf
	return b
}

func (b *DetailingBuilder) FetchFunc(v FetchFunc) (r *DetailingBuilder) {
	b.fetcher = v
	return b
}

func (b *DetailingBuilder) WrapFetchFunc(w func(in FetchFunc) FetchFunc) (r *DetailingBuilder) {
	b.fetcher = w(b.fetcher)
	return b
}

func (b *DetailingBuilder) GetFetchFunc() FetchFunc {
	return b.fetcher
}

func (b *DetailingBuilder) AfterTitleCompFunc(v ObjectComponentFunc) (r *DetailingBuilder) {
	if v == nil {
		panic("value required")
	}
	b.afterTitleCompFunc = v
	return b
}

// AppendNoticeFunc adds a notice at the top of the detail's body — what the
// record is in, as deleted —: f's component for the record, nothing when nil.
// Every notice added is shown, in the order they were added.
func (b *DetailingBuilder) AppendNoticeFunc(f ObjectComponentFunc) *DetailingBuilder {
	b.noticeFuncs = append(b.noticeFuncs, f)
	return b
}

// Notices are the notices of the record obj (AppendNoticeFunc), as atop its
// detail — for a page that shows the record otherwise (one of its revisions).
func (b *DetailingBuilder) Notices(obj any, ctx *web.EventContext) (notices h.HTMLComponents) {
	for _, nf := range b.noticeFuncs {
		if c := nf(obj, ctx); c != nil {
			notices = append(notices, c)
		}
	}
	return
}

func (b *DetailingBuilder) GetPageFunc() web.PageFunc {
	if b.pageFunc != nil {
		return b.pageFunc
	}
	return b.defaultPageFunc
}

func (b *DetailingBuilder) AppendTabsPanelFunc(v TabComponentFunc) (r *DetailingBuilder) {
	b.tabPanels = append(b.tabPanels, v)
	return b
}

func (b *DetailingBuilder) TabsPanelFunc() (r []TabComponentFunc) {
	return b.tabPanels
}

func (b *DetailingBuilder) TabsPanels(vs ...TabComponentFunc) (r *DetailingBuilder) {
	b.tabPanels = vs
	return b
}

func (b *DetailingBuilder) Verifier(vf ...*perm.PermVerifierBuilder) (r *DetailingBuilder) {
	b.verifiers.Add(vf...)
	return b
}

func (b *DetailingBuilder) GetVerifiers() perm.PermVerifiers {
	return b.verifiers
}

func (b *DetailingBuilder) defaultPageFunc(ctx *web.EventContext) (r web.PageResponse, err error) {
	if b.mb.detailingDisabled {
		err = ErrReadRecordNotAllowed
		return
	}

	id := ctx.Param(ParamID)

	var (
		mid  ID
		obj  = b.mb.NewModel()
		msgr = MustGetMessages(ctx.Context())
	)

	if !b.mb.singleton {
		if id == "" {
			err = msgr.ErrEmptyParamID
			return
		}

		r.Body = VContainer(h.Text(id))

		if mid, err = b.mb.ParseRecordID(id); err != nil {
			return
		}
	}

	if b.mb.permissioner.Reader(ctx.R, mid, ParentsModelID(ctx.R)...).Denied() {
		r.Body = h.Div(h.Text(MustGetMessages(ctx.Context()).ErrPermissionDenied.Error()))
		return
	}

	err = b.GetFetchFunc()(obj, mid, ctx)
	if err != nil {
		if errors.Is(err, ErrRecordNotFound) {
			if b.mb.singleton {
				return b.mb.editing.CreatingBuilder().DefaultPageFuncMode(true, ctx)
			}
			return b.mb.p.DefaultNotFoundPageFunc(ctx)
		}
		return
	}

	if b.breadcrumbsFunc != nil && !IsSkipAutoBreadcrumb(ctx) {
		b.breadcrumbsFunc(obj, ctx, GetOrInitBreadcrumbs(ctx.R))
	}
	r.PageTitle = b.pageTitle(obj, ctx)

	// The body lives in a portal so a save can bring the page up to date without
	// reloading it: ReloadDetail re-renders THIS portal and answers with the new
	// page title, which the client puts straight into <title>.
	// the page of an action of the record (".../action:<name>")
	if ok, aerr := actionPage(ctx, &r, b.mb, b.actions, id, func(a *ActionBuilder) bool {
		return !b.mb.permissioner.ObjectReadActioner(ctx.R, a.PermName(), mid, ParentsModelID(ctx.R)...).Denied()
	}); ok {
		if errors.Is(aerr, errNoActionPage) {
			return b.mb.p.DefaultNotFoundPageFunc(ctx)
		}
		return r, aerr
	}

	r.Body = web.Portal(b.pageComponent(ctx, id, obj)).Name(DetailPagePortalName)
	return
}

// Breadcrumbs sets f to add the breadcrumbs of the page of a record — after
// the ones of its model, before the page's title, the last —: where in the
// record the page is (a TreePage's node).
func (b *DetailingBuilder) Breadcrumbs(f func(obj any, ctx *web.EventContext, bc *BreadcrumbsBuilder)) *DetailingBuilder {
	b.breadcrumbsFunc = f
	return b
}

// PageTitleFunc sets the title of the page of a record — the last of its
// breadcrumbs, the title of the window —: the model's (a singleton), or the
// record's, when not set.
func (b *DetailingBuilder) PageTitleFunc(f func(obj any, ctx *web.EventContext) string) *DetailingBuilder {
	b.pageTitleFunc = f
	return b
}

func (b *DetailingBuilder) pageTitle(obj any, ctx *web.EventContext) string {
	if b.pageTitleFunc != nil {
		if t := b.pageTitleFunc(obj, ctx); t != "" {
			return t
		}
	}
	if b.mb.singleton {
		return b.mb.TTitle(ctx.Context())
	}
	return b.mb.RecordTitle(obj, ctx)
}

func (b *DetailingBuilder) pageComponent(ctx *web.EventContext, id string, obj any) h.HTMLComponent {
	form := NewFormBuilder(ctx, b.mb, &b.FieldsBuilder, obj)
	// DETAIL, with TRASH for a deleted record: in the context, for what the
	// detail offers (configureForm), and its fields
	form.mode = b.mb.detailMode(obj)
	WithFieldMode(ctx, form.mode)
	return b.hostedComponent(ctx, id, form)
}

// reloadDetail re-renders the detailing PAGE body in place (see
// DetailPagePortalName) and returns the current title with it. It is what the
// page's edit host runs after a successful save: the record's data and the
// document title reflect the change, and the page itself is never reloaded.
func (b *DetailingBuilder) reloadDetail(ctx *web.EventContext) (r web.EventResponse, err error) {
	if b.mb.detailingDisabled {
		err = ErrReadRecordNotAllowed
		return
	}

	var (
		id  = ctx.Param(ParamID)
		mid ID
		obj = b.mb.NewModel()
	)

	if !b.mb.singleton {
		if mid, err = b.mb.ParseRecordID(id); err != nil {
			return
		}
	}

	if b.mb.permissioner.Reader(ctx.R, mid, ParentsModelID(ctx.R)...).Denied() {
		err = perm.PermissionDenied
		return
	}

	if err = b.GetFetchFunc()(obj, mid, ctx); err != nil {
		return
	}

	r.PageTitle = b.pageTitle(obj, ctx)
	r.UpdatePortal(DetailPagePortalName, b.pageComponent(ctx, id, obj))
	return
}

// hostedComponent renders the detailing inside its edit-form host: the
// DetailingEditScope var is the edit overlay's closer, so the Edit button (see
// configureForm) — or any other button on the page — opens the form with
// `<scope>.show = true`, loading it straight into the host portal (one request),
// and turning it off destroys the form completely.
func (b *DetailingBuilder) hostedComponent(ctx *web.EventContext, id string, form *FormBuilder) h.HTMLComponent {
	editPortal := ctx.UID()
	overlayMode := form.overlayMode

	host := FormHost(DetailingEditScope, editPortal,
		web.Plaid().
			URL(b.mb.Info().ListingHrefCtx(ctx)).
			EventFunc(actions.Edit).
			Query(ParamID, id).
			ValidQuery(ParamTargetPortal, editPortal).
			ValidQuery(ParamOverlay, overlayMode.Up().String()))

	// the edit form of THIS record is also a page — while the overlay is open,
	// that page's address is the one in the address bar
	if !b.mb.editingDisabled {
		host.URL(b.mb.Info().EditingHrefCtx(ctx, id))
	}

	// What a successful edit refreshes. Both branches keep the page as it is —
	// nothing is reloaded but the detail itself.
	if overlayMode.Overlayed() {
		// An overlayed detailing renders itself again, in the portal it already
		// occupies — it does not depend on who opened it, which may not be a form
		// host at all. Whoever DID open it (the listing showing this record) has
		// its own hook in onSaveCallbacks, so it refreshes too.
		host.OnSave(web.Plaid().
			URL(ctx.R.RequestURI).
			EventFunc(actions.Detailing).
			StringQuery(ctx.Queries().Encode()).
			Go())
	} else {
		// A detailing PAGE has no host above it, so it refreshes its own body —
		// and its title — through its portal.
		host.OnSave(web.Plaid().
			URL(b.mb.Info().ListingHrefCtx(ctx)).
			EventFunc(actions.ReloadDetail).
			ValidQuery(ParamID, id).
			Go())
	}

	// On a PAGE the Edit button is rendered by the layout into the app bar, far
	// from the body this host wraps — so the state goes to `vars`, which both
	// sides can reach. That also gives the overlay an address to bind to from
	// the layout's own portal, which is where a drawer sizes itself against the
	// window (see ParamCloserRef); hosted in an overlay it stays a slot variable.
	host.InVars(!overlayMode.Overlayed())

	// published BEFORE the form is built, so the button can address it
	WithDetailingEditHost(ctx, host)

	return host.Children(b.configureForm(form.Build()).Component()).Component()
}

func (b *DetailingBuilder) buildPage(vf *perm.PermVerifierBuilder, builder func(ctx *web.EventContext, obj any, mid model.ID, r *web.PageResponse) (err error)) func(ctx *web.EventContext) (r web.PageResponse, err error) {
	if vf == nil {
		vf = perm.PermVerifier()
	}
	return b.mb.BindPageFunc(func(ctx *web.EventContext) (r web.PageResponse, err error) {
		var mid ID

		obj := b.mb.NewModel()
		msgr := MustGetMessages(ctx.Context())

		if !b.mb.singleton {
			id := ctx.Param(ParamID)
			if id == "" {
				err = msgr.ErrEmptyParamID
				return
			}

			if mid, err = b.mb.ParseRecordID(id); err != nil {
				return
			}
		}

		v := vf.Build(b.mb.permissioner.Reader(ctx.R, mid, ParentsModelID(ctx.R)...))

		if v.Denied() {
			r.Body = h.Div(h.Text(MustGetMessages(ctx.Context()).ErrPermissionDenied.Error()))
			return
		}

		err = b.GetFetchFunc()(obj, mid, ctx)
		if err != nil {
			if errors.Is(err, ErrRecordNotFound) {
				return b.mb.p.DefaultNotFoundPageFunc(ctx)
			}
			return
		}

		r.PageTitle = b.mb.RecordTitle(obj, ctx)

		err = builder(ctx, obj, mid, &r)
		return
	})
}

func (d *DetailingBuilder) AddPageFunc(vf *perm.PermVerifierBuilder, pth string, handler func(ctx *web.EventContext, obj any, mid model.ID, r *web.PageResponse) (err error), methods ...string) (ph *PageHandler) {
	if vf != nil {
		if !vf.Valid() {
			vf.Path(pth)
		}
		d.verifiers.Add(vf)
	}
	ph = NewPageHandler(pth, d.mb.p.Wrap(d.mb.p.GetDetailLayoutFunc()(d.buildPage(vf, handler), d.mb.GetLayoutConfig())), methods...)
	d.pageHandlers.Add(ph)
	return
}

func (d *DetailingBuilder) AddRawPageFunc(path string, f web.PageFunc, methods ...string) (ph *PageHandler) {
	ph = NewPageHandler(path, d.mb.p.Wrap(f), methods...)
	d.pageHandlers.Add(ph)
	return
}

func (b *DetailingBuilder) detailingEvent(ctx *web.EventContext) (r web.EventResponse, err error) {
	if b.mb.detailingDisabled {
		err = ErrReadRecordNotAllowed
		return
	}

	id := ctx.Param(ParamID)
	obj := b.mb.NewModel()
	msgr := MustGetMessages(ctx.Context())
	targetPortal := ctx.R.FormValue(ParamTargetPortal)

	if id == "" && !b.mb.singleton {
		err = msgr.ErrEmptyParamID
		return
	}

	var mid ID
	if mid, err = b.mb.ParseRecordID(id); err != nil {
		return
	}

	if b.mb.permissioner.Reader(ctx.R, mid, ParentsModelID(ctx.R)...).Denied() {
		err = perm.PermissionDenied
		return
	}

	if err = b.GetFetchFunc()(obj, mid, ctx); err != nil {
		return
	}

	form := NewFormBuilder(ctx, b.mb, &b.FieldsBuilder, obj)
	// DETAIL, with TRASH for a deleted record: in the context, for what the
	// detail offers (configureForm), and its fields
	form.mode = b.mb.detailMode(obj)
	WithFieldMode(ctx, form.mode)

	f := b.hostedComponent(ctx, id, form)

	mode := GetOverlay(ctx)
	if mode.IsDrawer() {
		// o portal do layout é o único lugar onde um drawer se dimensiona contra a
		// janela; ir para lá só é possível quando o closer de quem abriu tem
		// endereço global (ver ParamCloserRef)
		if CloserIsGlobal(ctx) {
			targetPortal = mode.PortalName()
		}
		b.mb.p.Drawer(mode).
			SetHelpURI(HelpURI(ctx)).
			SetValidPortalName(targetPortal).
			SetScrollable(true).
			SetCloserProvided(CloserProvided(ctx)).
			SetCloserRef(CloserRef(ctx)).
			Respond(&r, f)
	} else {
		// the model's width, when it has one (RightDrawerWidth), as its form's
		b.mb.p.Dialog(b.mb.rightDrawerWidth).
			SetScrollable(true).
			SetTargetPortal(targetPortal).
			Respond(ctx, &r, f)
	}
	return
}

// RegisterEventFunc registers the event id of the page of a record: builder runs
// with the record of the param ParamID, read by the detailing (FetchFunc) by who
// may read it — a record out of the listing's scope, or not read, is refused
// before it. What builder returns is as EventBuilder's; a data event sets r.Data
// and returns none.
func (b *DetailingBuilder) RegisterEventFunc(id string, builder func(ctx *web.EventContext, obj any, mid model.ID, r *web.EventResponse) (comp h.HTMLComponent, err error)) string {
	return b.mb.RegisterEventFunc(id, b.EventBuilder(builder))
}

func (b *DetailingBuilder) EventBuilder(builder func(ctx *web.EventContext, obj any, mid model.ID, r *web.EventResponse) (comp h.HTMLComponent, err error)) web.EventFunc {
	return func(ctx *web.EventContext) (r web.EventResponse, err error) {
		id := ctx.Param(ParamID)
		obj := b.mb.NewModel()
		msgr := MustGetMessages(ctx.Context())

		if id == "" {
			err = msgr.ErrEmptyParamID
			return
		}
		var mid ID
		if mid, err = b.mb.ParseRecordID(id); err != nil {
			return
		}

		if b.mb.permissioner.Reader(ctx.R, mid, ParentsModelID(ctx.R)...).Denied() {
			err = perm.PermissionDenied
			return
		}

		if err = b.GetFetchFunc()(obj, mid, ctx); err != nil {
			return
		}

		var comp h.HTMLComponent
		if comp, err = builder(ctx, obj, mid, &r); err != nil {
			return
		}

		if comp == nil {
			return
		}

		targetPortal := ctx.R.FormValue(ParamTargetPortal)

		if targetPortal == "" {
			r.Body = comp
			return
		}

		r.UpdatePortal(targetPortal, comp)

		return
	}

}

func (b *DetailingBuilder) configureForm(f *Form) *Form {
	var (
		ctx        = f.b.ctx
		obj        = f.Obj
		portalName = ctx.R.FormValue(ParamTargetPortal)
	)

	if b.afterTitleCompFunc != nil {
		ctx.WithContextValue(ctxDetailingAfterTitleComponent, b.afterTitleCompFunc(obj, ctx))
	}

	if msg, ok := ctx.Flash.(string); ok {
		f.Notice = VSnackbar(h.Text(msg)).ModelValue(true).Location("top").Color("success")
	}

	f.Portal = portalName

	// a deleted record (DETAIL | TRASH) is read only
	inTrash := b.mb.IsDeleted(obj)

	if !b.mb.editingDisabled && b.EditingRestriction.CanObj(obj, ctx) {
		// The edit form is hosted HERE, around the button: the host declares the
		// scope variable and renders the guarded block next to it, so clicking
		// only turns the variable on — which mounts the block and loads the form.
		host := GetDetailingEditHost(ctx)
		editBtn := h.HTMLComponents{
			// the edit: the action in evidence of the bar
			PageBarIconButton("mdi-pencil", MustGetMessages(ctx.Context()).Edit, true).
				Attr(":disabled", "isFetching").
				Attr(":loading", "isFetching").
				Attr("data-event", "edit").
				Attr("@click", host.ShowExprOr(DetailingEditScope)).
				Attr("@click.middle",
					fmt.Sprintf(`(e) => e.view.window.open(%q, "_blank")`, b.mb.Info().EditingHrefCtx(ctx, f.b.id))),
		}

		if host.OpenerWrapped() {
			// (kept for a host that still wraps its opener)
			f.PrimaryAction = h.HTMLComponents{host.Children(editBtn...).Component()}
		} else {
			f.PrimaryAction = editBtn
		}
	}

	f.Tabs = b.tabPanels

	if v, ok := GetComponentFromContext(ctx, ctxDetailingAfterTitleComponent); ok {
		f.TopRightActions = append(f.TopRightActions, v)
	}

	f.Title = MustGetMessages(ctx.Context()).DetailingObjectTitle(
		b.mb.TTitle(ctx.Context()),
		b.mb.RecordTitle(obj, ctx))
	sharedPortal := ctx.UID()
	f.MainPortals = append(f.MainPortals, web.Portal().Name(sharedPortal))

	var menus h.HTMLComponents
	b.RowMenu().listingItemFuncsWhere(ctx, func(it *RowMenuItemBuilder) bool { return it.availableIn(inTrash) }).
		ForEachRowMenuItemFunc(sharedPortal, func(rctx *RecordMenuItemContext, name string) string {
			name = sharedPortal + "--" + name
			f.MainPortals = append(f.MainPortals, web.Portal().Name(name))
			return name
		}, func(i int, m vx.RowMenuItemFunc) {
			c := m(0, f.Obj, f.b.id, ctx)
			if c != nil {
				menus = append(menus, c)
			}
		})

	// the actions of the toolbar (ActionBuilder.ToolbarButton): buttons beside
	// the edit; the others, of the menu
	var menuActions []*ActionBuilder
	for _, a := range b.actions {
		if a.toolbar {
			if btn := b.toolbarActionButton(a, f.b.id, obj, inTrash, ctx); btn != nil {
				f.TopRightActions = append(f.TopRightActions, btn)
			}
			continue
		}
		menuActions = append(menuActions, a)
	}

	// an action of the menu of a detail that is a page: the page shown again
	// once done (ParamToolbarAction "page"), as by a button of the toolbar —
	// its own dialog is no overlay of the detail
	var pageQuery func(*web.VueEventTagBuilder)
	if !actions.OverlayMode(ctx.R.FormValue(ParamOverlay)).Overlayed() {
		pageQuery = func(e *web.VueEventTagBuilder) { e.Query(ParamToolbarAction, "page") }
	}
	actionsMenus, actionsErrors := buildMenuItemsOfActions(sharedPortal, ctx, f.b.mb, f.b.id, obj, pageQuery, menuActions...)

	if len(actionsErrors) > 0 {
		f.Body = append(actionsErrors, f.Body)
	}

	if notices := b.Notices(obj, ctx); len(notices) > 0 {
		f.Body = append(notices, f.Body)
	}

	if len(actionsMenus) > 0 {
		if len(menus) > 0 {
			menus = append(menus, VDivider())
		}
		for _, menuItem := range actionsMenus {
			menus = append(menus, menuItem)
		}
	}

	if pages := b.pagesRegistrator.MenuItems(ctx, b.mb.Info().DetailingHrefCtx(ctx, f.b.id)); len(pages) > 0 {
		if len(menus) > 0 {
			menus = append(menus, VDivider())
		}
		menus = append(menus, pages...)
	}

	if len(menus) > 0 {
		f.Menu = append(
			f.Menu,
			VList(menus...).Class("record-menu").
				OpenStrategy("single").
				Class("primary--text").
				Density(DensityCompact),
		)
	}

	return f
}

// toolbarActionButton is the button of the action a of the toolbar
// (ActionBuilder.ToolbarButton) of the record obj: nil where it is not to be
// done (its permission, the trash, its enabled).
func (b *DetailingBuilder) toolbarActionButton(a *ActionBuilder, id string, obj any, inTrash bool, ctx *web.EventContext) h.HTMLComponent {
	if b.mb.permissioner.ReqObjectActioner(ctx.R, obj, a.PermName()).Denied() || !a.trash.Available(inTrash) {
		return nil
	}
	if ok, err := a.enabledFor(obj, id, ctx); err != nil || !ok {
		return nil
	}
	icon, title := a.icon, a.RequestTitle(b.mb, ctx.Context())
	if a.toolbarLook != nil {
		icon, title = a.toolbarLook(obj, ctx)
	}
	onclick := web.Plaid().
		EventFunc(actions.DoAction).
		Query(ParamID, id).
		Query(ParamAction, a.name).
		URL(b.mb.Info().ListingHrefCtx(ctx))
	if actions.OverlayMode(ctx.R.FormValue(ParamOverlay)).Overlayed() {
		// in an overlay: it stays open, the detail shown again in it
		onclick.Query(ParamToolbarAction, "overlay").ThenScript(b.reloadOverlayScript(ctx))
	} else {
		// in a page: the page shown again (the response's)
		onclick.Query(ParamToolbarAction, "page")
	}
	return a.BuildButton(func(ctx *web.EventContext, onclick *OnClick) h.HTMLComponent {
		return PageBarIconButton(icon, title, false).
			Attr(":disabled", "isFetching").
			Attr("data-action", a.name).
			Attr("@click", onclick.String())
	}, onclick, id, obj, ctx)
}

// reloadOverlayScript shows the detail of an overlay again, in it: the
// request of the overlay again — what an edit saved does (hostedComponent).
func (b *DetailingBuilder) reloadOverlayScript(ctx *web.EventContext) string {
	return web.Plaid().
		URL(ctx.R.RequestURI).
		EventFunc(actions.Detailing).
		StringQuery(ctx.Queries().Encode()).
		Go()
}

func (b *DetailingBuilder) doAction(ctx *web.EventContext) (r web.EventResponse, err error) {
	var (
		action *ActionBuilder
		id     string
	)
	if id, action, err = b.parseRequestAction(ctx); err != nil {
		return
	}

	var mid ID
	if !b.mb.singleton {
		if mid, err = b.mb.ParseRecordID(id); err != nil {
			return
		}
	}

	if b.mb.permissioner.ObjectReadActioner(ctx.R, action.PermName(), mid, ParentsModelID(ctx.R)...).Denied() {
		err = perm.PermissionDenied
		return
	}

	ctx.Resp = &r
	_, err = action.Do(b.mb, id, ctx)
	return
}

func (b *DetailingBuilder) formAction(ctx *web.EventContext) (r web.EventResponse, err error) {
	var (
		action *ActionBuilder
		id     string
	)
	if id, action, err = b.parseRequestAction(ctx); err != nil {
		return
	}

	var mid ID
	if !b.mb.singleton {
		if mid, err = b.mb.ParseRecordID(id); err != nil {
			return
		}
	}

	if b.mb.permissioner.ObjectReadActioner(ctx.R, action.PermName(), mid, ParentsModelID(ctx.R)...).Denied() {
		err = perm.PermissionDenied
		return
	}

	ctx.Resp = &r
	err = action.View(b.mb, id, ctx)
	return
}

func (b *DetailingBuilder) Fetch(id string, ctx *web.EventContext) (obj any, err error) {
	obj = b.mb.NewModel()
	var mid ID
	if !b.mb.singleton {
		if mid, err = b.mb.ParseRecordID(id); err != nil {
			return
		}
	}

	if err = b.GetFetchFunc()(obj, mid, ctx); err != nil {
		return
	}
	return
}

func (b *DetailingBuilder) parseRequestAction(ctx *web.EventContext) (id string, action *ActionBuilder, err error) {
	action = getAction(b.actions, ctx.R.FormValue(ParamAction))
	if action == nil {
		err = errors.New("action required")
		return
	}

	if !b.mb.singleton {
		if id = ctx.R.FormValue(ParamID); id == "" {
			err = errors.New("id required")
		}
		return
	}

	var enabled bool
	if enabled, err = action.IsEnabled(id, ctx); err != nil {
		return
	}
	if !enabled {
		err = errors.New("action disabled")
		return
	}
	return
}

// EditDetailField EventFunc: click detail field component edit button
// ErrUnknownSection is a section event naming no section of the detail page.
var ErrUnknownSection = errors.New("presets: unknown section")

// fetchForSectionEdit fetches the record a section event edits, and refuses it
// — perm.PermissionDenied — to whom may not edit it: editing a section in
// place changes the record as the edit form does, so it asks what the form's
// save asks (the editing restriction: the update permission by the model's
// route, and any restriction the model adds).
//
// The section itself is asked too: editing it ($NAME) — see SectionPerm.
func (b *DetailingBuilder) fetchForSectionEdit(obj any, mid ID, section *SectionBuilder, ctx *web.EventContext) error {
	if err := b.GetFetchFunc()(obj, mid, ctx); err != nil {
		return err
	}
	if !section.canWrite(obj, ctx) {
		return perm.PermissionDenied
	}
	return nil
}

func (b *DetailingBuilder) EditDetailField(ctx *web.EventContext) (r web.EventResponse, err error) {
	key := ctx.Queries().Get(SectionFieldName)

	f := b.LookupSection(key)
	if f == nil {
		return r, ErrUnknownSection
	}

	obj := b.mb.NewModel()
	var mid ID
	if mid, err = b.mb.ParseRecordID(ctx.Queries().Get(ParamID)); err != nil {
		return
	}

	if err = b.fetchForSectionEdit(obj, mid, f, ctx); err != nil {
		return
	}
	if f.setter != nil {
		f.setter(obj, ctx)
	}

	r.UpdatePortal(f.FieldPortalName(), f.editComponent(obj, &FieldContext{
		ToComponentOptions: &ToComponentOptions{},
		EventContext:       ctx,
		Obj:                obj,
		ModelInfo:          b.mb.Info(),
		FormKey:            f.name,
		Path:               FieldPath{f.name},
		Name:               f.name,
	}, ctx))
	return r, nil
}

// SaveDetailField EventFunc: click save button
func (b *DetailingBuilder) SaveDetailField(ctx *web.EventContext) (r web.EventResponse, err error) {
	key := ctx.Queries().Get(SectionFieldName)

	f := b.LookupSection(key)
	if f == nil {
		return r, ErrUnknownSection
	}

	obj := b.mb.NewModel()

	var mid ID
	if mid, err = b.mb.ParseRecordID(ctx.Queries().Get(ParamID)); err != nil {
		return
	}

	if err = b.fetchForSectionEdit(obj, mid, f, ctx); err != nil {
		return
	}
	if f.setter != nil {
		f.setter(obj, ctx)
	}

	err = f.saver(obj, mid, ctx)
	if err != nil {
		ShowMessage(&r, err.Error(), "warning")
		return r, nil
	}

	r.UpdatePortal(
		f.FieldPortalName(),
		f.viewComponent(&FieldContext{
			ToComponentOptions: &ToComponentOptions{},
			EventContext:       ctx,
			Obj:                obj,
			ModelInfo:          b.mb.Info(),
			FormKey:            f.name,
			Path:               FieldPath{f.name},
			Name:               f.name,
		}, ctx))
	return r, nil
}

// EditDetailListField Event: click detail list field element edit button
func (b *DetailingBuilder) EditDetailListField(ctx *web.EventContext) (r web.EventResponse, err error) {
	var (
		fieldName          string
		index, deleteIndex int64
	)

	fieldName = ctx.Queries().Get(SectionFieldName)
	f := b.LookupSection(fieldName)
	if f == nil {
		return r, ErrUnknownSection
	}

	index, err = strconv.ParseInt(ctx.Queries().Get(f.EditBtnKey()), 10, 64)
	if err != nil {
		return
	}
	deleteIndex = -1
	if ctx.Queries().Get(f.DeleteBtnKey()) != "" {
		deleteIndex, err = strconv.ParseInt(ctx.Queries().Get(f.EditBtnKey()), 10, 64)
		if err != nil {
			return
		}
	}

	var mid ID
	if mid, err = b.mb.ParseRecordID(ctx.Queries().Get(ParamID)); err != nil {
		return
	}
	obj := b.mb.NewModel()
	if err = b.fetchForSectionEdit(obj, mid, f, ctx); err != nil {
		return
	}
	if f.setter != nil {
		f.setter(obj, ctx)
	}

	r.UpdatePortal(
		f.FieldPortalName(),
		f.listComponent(&FieldContext{
			ToComponentOptions: &ToComponentOptions{},
			EventContext:       ctx,
			Obj:                obj,
			Mode:               FieldModeStack{DETAIL},
		}, ctx, int(deleteIndex), int(index), -1))

	return
}

// SaveDetailListField Event: click detail list field element Save button
func (b *DetailingBuilder) SaveDetailListField(ctx *web.EventContext) (r web.EventResponse, err error) {
	var (
		fieldName string
		index     int64
	)

	fieldName = ctx.Queries().Get(SectionFieldName)
	f := b.LookupSection(fieldName)
	if f == nil {
		return r, ErrUnknownSection
	}

	index, err = strconv.ParseInt(ctx.Queries().Get(f.SaveBtnKey()), 10, 64)
	if err != nil {
		return
	}

	var mid ID
	if mid, err = b.mb.ParseRecordID(ctx.Queries().Get(ParamID)); err != nil {
		return
	}
	obj := b.mb.NewModel()
	if err = b.fetchForSectionEdit(obj, mid, f, ctx); err != nil {
		return
	}
	if f.setter != nil {
		f.setter(obj, ctx)
	}

	err = f.saver(obj, mid, ctx)
	if err != nil {
		ShowMessage(&r, err.Error(), "warning")
		return r, nil
	}

	r.UpdatePortal(
		f.FieldPortalName(),
		f.listComponent(&FieldContext{
			ToComponentOptions: &ToComponentOptions{},
			EventContext:       ctx,
			Obj:                obj,
			Mode:               FieldModeStack{DETAIL},
		}, ctx, -1, -1, int(index)))

	return
}

// DeleteDetailListField Event: click detail list field element Delete button
func (b *DetailingBuilder) DeleteDetailListField(ctx *web.EventContext) (r web.EventResponse, err error) {
	var (
		fieldName string
		index     int64
	)

	fieldName = ctx.Queries().Get(SectionFieldName)
	f := b.LookupSection(fieldName)
	if f == nil {
		return r, ErrUnknownSection
	}

	index, err = strconv.ParseInt(ctx.Queries().Get(f.DeleteBtnKey()), 10, 64)
	if err != nil {
		return
	}

	var mid ID
	if mid, err = b.mb.ParseRecordID(ctx.Queries().Get(ParamID)); err != nil {
		return
	}

	obj := b.mb.NewModel()
	if err = b.fetchForSectionEdit(obj, mid, f, ctx); err != nil {
		return
	}
	if f.setter != nil {
		f.setter(obj, ctx)
	}

	// delete from slice
	var list any
	if list, err = reflectutils.Get(obj, f.name); err != nil {
		return
	}
	listValue := reflect.ValueOf(list)
	if listValue.Kind() != reflect.Slice {
		err = errors.New("field is not a slice")
		return
	}
	newList := reflect.MakeSlice(reflect.TypeOf(list), 0, 0)
	for i := 0; i < listValue.Len(); i++ {
		if i != int(index) {
			newList = reflect.Append(newList, listValue.Index(i))
		}
	}
	if err = reflectutils.Set(obj, f.name, newList.Interface()); err != nil {
		return
	}

	err = f.saver(obj, mid, ctx)
	if err != nil {
		ShowMessage(&r, err.Error(), "warning")
		return r, nil
	}

	r.UpdatePortal(f.FieldPortalName(),
		f.listComponent(&FieldContext{
			ToComponentOptions: &ToComponentOptions{},
			EventContext:       ctx,
			Obj:                obj,
			Mode:               FieldModeStack{DETAIL},
		}, ctx, int(index), -1, -1))

	return
}

// CreateDetailListField Event: click detail list field element Add row button
func (b *DetailingBuilder) CreateDetailListField(ctx *web.EventContext) (r web.EventResponse, err error) {
	fieldName := ctx.Queries().Get(SectionFieldName)
	f := b.LookupSection(fieldName)
	if f == nil {
		return r, ErrUnknownSection
	}

	var mid ID
	if mid, err = b.mb.ParseRecordID(ctx.Queries().Get(ParamID)); err != nil {
		return
	}

	obj := b.mb.NewModel()
	if err = b.fetchForSectionEdit(obj, mid, f, ctx); err != nil {
		return
	}
	if f.setter != nil {
		f.setter(obj, ctx)
	}

	var list any
	if list, err = reflectutils.Get(obj, f.name); err != nil {
		return
	}

	listLen := 0
	if list != nil {
		listValue := reflect.ValueOf(list)
		if listValue.Kind() != reflect.Slice {
			err = fmt.Errorf("the kind of list field is %s, not slice", listValue.Kind())
			return
		}
		listLen = listValue.Len()
	}

	if err = reflectutils.Set(obj, f.name+"[]", f.editingFB.model); err != nil {
		return
	}

	if err = f.saver(obj, mid, ctx); err != nil {
		ShowMessage(&r, err.Error(), "warning")
		return r, nil
	}

	r.UpdatePortal(f.FieldPortalName(),
		f.listComponent(&FieldContext{
			ToComponentOptions: &ToComponentOptions{},
			EventContext:       ctx,
			Obj:                obj,
			Mode:               FieldModeStack{DETAIL},
		}, ctx, -1, listLen, -1))

	return
}

func (b *DetailingBuilder) HiddenField(f ...string) *DetailingBuilder {
	b.FieldsBuilder.HiddenField(f...)
	return b
}

// Fill makes the page of a record fill its area, as EditingBuilder.Fill
// does a form: its fields marked (FieldBuilder.Fill) take the room left.
func (b *DetailingBuilder) Fill(v bool) *DetailingBuilder {
	b.fill = v
	return b
}
