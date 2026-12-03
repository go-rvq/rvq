package workspace

import (
	"net/http"
	"slices"
	"strings"
	"time"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/account"
	"github.com/go-rvq/rvq/x/perm"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
)

// defaultIcon is the icon of a workspace of none, and of the switcher.
const defaultIcon = "mdi-view-dashboard-variant-outline"

// anyDevice is DeviceAny in a form (a value "" is not sent).
const anyDevice = "any"

// switcher is the button of the top bar, in its portal (refresh): the
// workspace of the page, the others the user sees (each by its home) and the
// admin whole, where this one begins (the defaults), its edition, a new one,
// the list of the user's.
func (b *Builder) switcher(ctx *web.EventContext) h.HTMLComponent {
	body := b.switcherBody(ctx)
	if body == nil {
		return nil
	}
	return h.Div(
		web.Portal(body).Name(switcherPortal),
		web.Portal().Name(defaultsPortal),
	).Class("d-flex align-center")
}

// refresh updates the switcher of the page of the event of ctx — a
// workspace made, saved or deleted —, when it has a response (ctx.Resp).
func (b *Builder) refresh(ctx *web.EventContext) {
	if ctx.Resp == nil {
		return
	}
	if body := b.switcherBody(ctx); body != nil {
		ctx.Resp.UpdatePortals = append(ctx.Resp.UpdatePortals, &web.PortalUpdate{Name: switcherPortal, Body: body})
	}
}

func (b *Builder) switcherBody(ctx *web.EventContext) h.HTMLComponent {
	u, ok := currentUserID(ctx.R)
	if !ok {
		return nil
	}
	all, err := b.Store.Visible(u)
	if err != nil {
		return nil
	}
	m := GetMessages(ctx.Context())
	prefix := strings.TrimSuffix(b.p.GetURIPrefix(), "/")
	idx := account.IndexOf(ctx.R)
	url := func(p string) string { return account.URL(prefix, p, idx) }

	name := presets.ViewOf(ctx.R.Context())
	var cur *Workspace
	for _, w := range all {
		if w.Slug == name {
			cur = w
			break
		}
	}

	item := func(icon, title, subtitle, href string, active bool) *v.VListItemBuilder {
		children := []h.HTMLComponent{
			web.Slot(v.VIcon(icon)).Name(v.VSlotPrepend),
			v.VListItemTitle(h.Text(title)),
		}
		if subtitle != "" {
			children = append(children, v.VListItemSubtitle(h.Text(subtitle)))
		}
		return v.VListItem(children...).Href(href).Active(active)
	}
	iconOf := func(w *Workspace) string {
		if w.Icon != "" {
			return w.Icon
		}
		return defaultIcon
	}

	items := []h.HTMLComponent{
		item("mdi-view-grid-outline", m.Admin, "", url(presets.ViewPath(prefix, prefix, AdminName)), cur == nil).
			Attr("data-workspace", AdminName),
	}
	for _, w := range all {
		sub := ""
		switch {
		case w.System:
			sub = m.OfSystem
		case w.OfGroups():
			sub = m.OfGroup
		}
		items = append(items, item(iconOf(w), w.Name, sub, url(b.homeOf(w)), cur != nil && cur.ID == w.ID).
			Attr("data-workspace", w.Slug))
	}
	ws := AdminName
	if cur != nil {
		ws = cur.Slug
	}
	items = append(items,
		v.VDivider(),
		v.VListItem(
			web.Slot(v.VIcon("mdi-home-import-outline")).Name(v.VSlotPrepend),
			v.VListItemTitle(h.Text(m.SetDefault)),
		).Attr("@click", web.Plaid().EventFunc(DefaultsEvent).Query("ws", ws).Go()).
			Attr("data-workspace-set-default", true),
	)
	if cur != nil && !cur.OfGroups() {
		items = append(items, item("mdi-pencil-outline", m.EditThis, "", url(b.my.Info().DetailingHref(cur.ID.String())), false))
	}
	items = append(items, item("mdi-plus", m.NewWorkspace, "", url(b.my.Info().ListingHref()+"/new"), false).
		Attr("data-workspace-new", true))
	items = append(items, item("mdi-format-list-bulleted", m.Manage, "", url(b.my.Info().ListingHref()), false))
	list := v.VList(items...).Density(v.DensityCompact)

	title, icon := m.Admin, "mdi-view-grid-outline"
	if cur != nil {
		title, icon = cur.Name, iconOf(cur)
	}
	return v.VMenu(
		web.Slot(
			v.VBtn("").Variant(v.VariantText).Attr("v-bind", "props").
				Attr("title", m.Switch).Attr("data-workspace-switcher", true).
				Children(v.VIcon(icon).Class("me-sm-1"), h.Span(title).Class("d-none d-sm-inline")),
		).Name("activator").Scope("{ props }"),
		list,
	)
}

// devicesOf are the kinds of device of the form (anyDevice: DeviceAny).
func devicesOf(ctx *web.EventContext) []string {
	return ctx.R.URL.Query()["devices"]
}

// defaultsDialog is the dialog where the workspace ws (or the admin whole)
// begins: the kinds of device of the user's defaults, this browser.
func (b *Builder) defaultsDialog(ctx *web.EventContext) (r web.EventResponse, err error) {
	u, ok := currentUserID(ctx.R)
	if !ok {
		return refused(r), nil
	}
	m := GetMessages(ctx.Context())
	ws := ctx.R.FormValue("ws")
	title := m.Admin
	checked := []string{}
	if ws != AdminName {
		w, err := b.Store.ByName(u, ws)
		if err != nil || w == nil {
			return refused(r), err
		}
		title = w.Name
		devs, err := b.Store.DefaultsOf(u, w.ID)
		if err != nil {
			return r, err
		}
		for _, d := range devs {
			if d == DeviceAny {
				d = anyDevice
			}
			checked = append(checked, d)
		}
	}
	browser := false
	if c, err := ctx.R.Cookie(account.CookieName(BrowserCookie, account.IndexOf(ctx.R))); err == nil {
		browser = c.Value == ws
	}

	box := func(label, value string) h.HTMLComponent {
		return v.VCheckbox().Label(label).Attr("value", value).Attr("v-model", "locals.devices").
			HideDetails(true).Density(v.DensityCompact).Attr("data-device", value)
	}
	save := web.Plaid().EventFunc(SaveDefaultsEvent).Query("ws", ws).
		Query("devices", web.Var("locals.devices")).
		Query("browser", web.Var("locals.browser ? '1' : ''")).Go()
	body := web.Scope(
		v.VDialog(
			v.VCard(
				v.VCardTitle(h.Text(strings.ReplaceAll(m.DefaultsTitle, "{name}", title))),
				v.VCardText(
					h.P(h.Text(m.DefaultsHint)).Class("mb-2"),
					box(m.DeviceAny, anyDevice),
					box(m.DevicePhone, DevicePhone),
					box(m.DeviceTablet, DeviceTablet),
					box(m.DeviceComputer, DeviceComputer),
					v.VDivider().Class("my-2"),
					v.VCheckbox().Label(m.ThisBrowser).Attr("v-model", "locals.browser").
						HideDetails(true).Density(v.DensityCompact).Attr("data-device", "browser"),
				),
				v.VCardActions(
					v.VSpacer(),
					v.VBtn(m.Cancel).Variant(v.VariantText).Attr("@click", "locals.show = false"),
					v.VBtn(m.Save).Color("primary").Variant(v.VariantFlat).
						Attr("@click", save+"; locals.show = false").Attr("data-workspace-save-defaults", true),
				),
			),
		).Attr("v-model", "locals.show").MaxWidth("420"),
	).Slot("{ locals }").LocalsInit(map[string]any{"show": true, "devices": checked, "browser": browser})
	r.UpdatePortals = append(r.UpdatePortals, &web.PortalUpdate{Name: defaultsPortal, Body: body})
	return
}

// saveDefaults saves where the workspace ws (or the admin whole) begins: the
// user's defaults of the devices checked it — of the ones unchecked that
// were it, undone; the admin whole: the user's of the devices checked undone
// —, this browser's cookie.
func (b *Builder) saveDefaults(ctx *web.EventContext) (r web.EventResponse, err error) {
	u, ok := currentUserID(ctx.R)
	if !ok {
		return refused(r), nil
	}
	ws := ctx.R.URL.Query().Get("ws")
	var w *Workspace
	if ws != AdminName {
		if w, err = b.Store.ByName(u, ws); err != nil {
			return
		}
		if w == nil {
			return refused(r), nil
		}
	}
	want := map[string]bool{}
	for _, d := range devicesOf(ctx) {
		if d == anyDevice {
			d = DeviceAny
		}
		if slices.Contains(Devices, d) {
			want[d] = true
		}
	}
	var had []string
	if w != nil {
		if had, err = b.Store.DefaultsOf(u, w.ID); err != nil {
			return
		}
	}
	for _, d := range Devices {
		switch {
		case want[d]:
			err = b.Store.SetDefault(OwnerUser, u, d, w)
		case slices.Contains(had, d):
			err = b.Store.SetDefault(OwnerUser, u, d, nil)
		}
		if err != nil {
			return
		}
	}

	cookie := &http.Cookie{Name: account.CookieName(BrowserCookie, account.IndexOf(ctx.R)), Path: "/",
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: ctx.R.TLS != nil}
	switch {
	case ctx.R.URL.Query().Get("browser") != "":
		cookie.Value, cookie.Expires = ws, time.Now().AddDate(1, 0, 0)
		http.SetCookie(ctx.W, cookie)
	default:
		if c, err := ctx.R.Cookie(cookie.Name); err == nil && c.Value == ws {
			cookie.MaxAge = -1
			http.SetCookie(ctx.W, cookie)
		}
	}
	presets.ShowMessage(&r, GetMessages(ctx.Context()).DefaultsSaved, "")
	return
}

// refused is r saying the request was refused: a workspace the user does not
// see.
func refused(r web.EventResponse) web.EventResponse {
	presets.ShowMessage(&r, perm.PermissionDenied.Error(), "error")
	return r
}
