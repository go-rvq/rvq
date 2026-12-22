package presets

import (
	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/web"
	vx "github.com/go-rvq/rvq/x/ui/vuetifyx"
)

// A page of a layout of the presets (Layout, RecordLayout, RecordIDLayout)
// drawn in a dialog over another (presets_PageDialog, go-rvq/rvq#46): the
// same chain of its page — its record, its parents, its permission, its
// title —, its content without the layout around it, in a portal nested in
// the portal the dialog goes to (<target_portal>--page). That name is the
// base of the page (portal_id): its portals are nested in it (PortalsOf), and
// its events of no address of their own go to the page with it
// (web.EventBase).

type pageDialogKey struct{}

// PageDialogPortalName is the portal of the layout a page is drawn in a
// dialog in (presets_PageDialog): its own, the dialogs it opens (an action,
// a confirmation: the layout's dialog portal) over it, not in its place.
const PageDialogPortalName = "presetsPageDialog"

// IsPageDialog says the request draws a page in a dialog
// (presets_PageDialog): DefaultLayout gives its content, no layout.
func IsPageDialog(ctx web.ContextValuer) bool {
	v, _ := ctx.ContextValue(pageDialogKey{}).(bool)
	return v
}

// PagePortals are the names of the portals of a content: nested in its base
// (portal_id) — <base>--<name> —; with no base (the page opened as a page),
// the name itself.
type PagePortals struct {
	base string
}

// PortalsOf are the names of the portals of the content of the request: its
// base, the portal_id of its address (the page drawn in a dialog, its
// events: web.EventBase) — not the one of its form, which a listing in it
// sets (GetOrNewPortalID).
func PortalsOf(ctx *web.EventContext) *PagePortals {
	return &PagePortals{base: ctx.R.URL.Query().Get(ParamPortalID)}
}

// Base is the base of the names (portal_id), "" with none.
func (p *PagePortals) Base() string { return p.base }

// New is the name of the portal name of the content: nested in its base.
func (p *PagePortals) New(name string) string {
	if p.base == "" {
		return name
	}
	return p.base + "--" + name
}

// PageDialogClick is the JavaScript that opens the page href in a dialog of
// its own (presets_PageDialog) — a page of HttpPageBuilder.HasDialog.
func PageDialogClick(href string) string {
	// the query of href kept (a query of an event in place of the
	// address's otherwise)
	return web.Plaid().
		URL(href).
		EventFunc(actions.PageDialog).
		MergeQuery(true).
		Query(ParamTargetPortal, PageDialogPortalName).
		Query(ParamOverlay, actions.Dialog.String()).
		Go()
}

// registerDialog registers presets_PageDialog of the page, page the chain of
// its page (its layout), when it is drawn in a dialog (Build: dialog).
func (b *PageBuilder) registerDialog(page web.PageFunc) {
	if !b.page.dialog {
		return
	}
	b.EventFunc(actions.PageDialog, func(ctx *web.EventContext) (r web.EventResponse, err error) {
		target := ctx.R.FormValue(ParamTargetPortal)
		if target == "" {
			target = PageDialogPortalName
		}
		base := target + "--page"

		// the address of the page, as its own: no event, no target, its base
		q := ctx.R.URL.Query()
		q.Del(web.EventFuncIDName)
		q.Del(ParamTargetPortal)
		q.Del(ParamOverlay)
		q.Del(ParamPortalID)
		href := ctx.R.URL.Path
		if len(q) > 0 {
			href += "?" + q.Encode()
		}
		q.Set(ParamPortalID, base)
		ctx.R.URL.RawQuery = q.Encode()
		ctx.R.Form.Set(ParamPortalID, base)
		ctx.WithContextValue(pageDialogKey{}, true)

		var pr web.PageResponse
		if pr, err = page(ctx); err != nil {
			return
		}
		var body h.HTMLComponent = pr.Body
		if scope := GetScope(ctx); scope != nil {
			body = scope.Children(body)
		}
		card := vx.VXAdvancedExpandCloseCard("",
			// its events to it, its base with them; a reload in it, the
			// dialog drawn again (its query the reload's)
			web.Portal(web.EventBase(href, body).
				Query(map[string]string{ParamPortalID: base}).
				Reload(actions.PageDialog, map[string]string{ParamTargetPortal: target, ParamOverlay: actions.Dialog.String()})).
				Name(base),
		).Density("compact").Title(pr.PageTitle).Closable(true).Expandable(true).
			Attr("data-presets-page-dialog", href)
		// the actions of the bar of the page
		if bar := h.SimplifyItems(append(pr.Actions, GetActionsComponent(ctx)...)); len(bar) > 0 {
			card.SlotAppendToolbar(bar...)
		}
		b.r.b.Dialog("90%").
			SetTargetPortal(target).
			SetScrollable(true).
			SetMobileFullscreen(true).
			Respond(ctx, &r, card)
		return
	})
}

// pageClick is the click of a step of a trail to the page at href, label
// its title: its dialog (PageDialogClick) when it has one, else an iframe
// (FrameDialogClick: Raw, a handler, Dialog(false), unknown).
func pageClick(page *HttpPageBuilder, href, label string) string {
	if page != nil && page.HasDialog() {
		return PageDialogClick(href)
	}
	return FrameDialogClick(href, label)
}
