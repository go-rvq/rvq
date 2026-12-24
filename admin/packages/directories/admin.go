package directories

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/packages/shared"
	"github.com/go-rvq/rvq/admin/packages/user"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/web"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
	"github.com/google/uuid"
)

// The screens of the directories (go-rvq/rvq#48, phase 3): a navigator of
// folders above the listing of a model of a space — the way to the
// directory (?dir=), its directories, then its records —, the dialogs of
// what a user does there, Move to… on a row and on the records marked, and
// dragging records and directories onto a directory or a step of the way.

// ParamDir is the query of the directory a listing shows (empty: the root of
// the user's tree).
const ParamDir = "dir"

// The events of the navigator (of the model of the listing).
const (
	evDialog = "dirs_dialog"
	evDo     = "dirs_do"
	evDrop   = "dirs_drop"
)

// The operations of the dialogs (evDialog, evDo).
const (
	opNew     = "new"
	opRename  = "rename"
	opMove    = "move"
	opLink    = "link"
	opDelete  = "delete"
	opTrash   = "trash"
	opRestore = "restore"
)

// The fields of the dialogs.
const (
	fieldName   = "dirs_name"
	fieldTarget = "dirs_target"
	fieldNew    = "dirs_new"
)

// The actions of the listing.
const (
	ActionMoveTo     = "dirs_move_to"
	BulkActionMoveTo = "dirs_bulk_move_to"
)

// dragType is the type of the data of a drag of the navigator.
const dragType = "text/x-rvq-dirs"

// NavOptions are the navigator of a listing: the space, the model (its name
// in the space: "" the model's id), the column of the record's id in the
// listing's query ("id"), the icon of its records in the table beside the
// folders ("" the model's menu icon) and when it is shown (nil: always, but
// in a dialog); the model of the directories in the admin (Admin: their
// sharing; nil none).
type NavOptions struct {
	Space    string
	Model    string
	IDColumn string
	Icon     string
	When     func(ctx *web.EventContext) bool
	// SharedTab, when it says so, is a listing of what is shared with the
	// user (a tab of it): its root shows the directories shared with them
	// only — no directory of their own, no record left out —, the way from
	// it.
	SharedTab   func(ctx *web.EventContext) bool
	Directories *presets.ModelBuilder
}

// currentUser is the user of the request (zero: none).
func currentUser(r *http.Request) uuid.UUID {
	u := user.GetCurrentUser(r)
	if u == nil || u.Anonymous() {
		return uuid.Nil
	}
	id, _ := uuid.Parse(u.GetID().String())
	return id
}

// dirOfRequest is the directory of the query (zero: the root).
func dirOfRequest(r *http.Request) uuid.UUID {
	id, _ := uuid.Parse(r.FormValue(ParamDir))
	return id
}

// PageDir is the directory of the page the request came from — its
// query's, else the referring page's of the same path (an action's dialog,
// a form saved: their URL the listing's, not the page's) —: where a record
// made there goes (Access.Adopt). Zero: the root, or none.
func PageDir(r *http.Request) uuid.UUID {
	if _ = r.FormValue(ParamDir); r.Form.Has(ParamDir) {
		return dirOfRequest(r)
	}
	if ref, err := url.Parse(r.Referer()); err == nil && ref.Path == r.URL.Path {
		id, _ := uuid.Parse(ref.Query().Get(ParamDir))
		return id
	}
	return uuid.Nil
}

// pre is the text s not read by Vue as a template (a name a user gave: its
// {{ }} shown, never run).
func pre(s string) h.HTMLComponent { return h.Span(s).Attr("v-pre", true) }

// errorText is the message of err in the language of m.
func errorText(m *Messages, err error) string {
	switch {
	case errors.Is(err, ErrName):
		return m.ErrName
	case errors.Is(err, ErrCycle):
		return m.ErrCycle
	case errors.Is(err, ErrNotFound):
		return m.ErrNotFound
	case errors.Is(err, ErrOrganize), errors.Is(err, ErrOwnLink):
		return m.ErrOrganize
	case errors.Is(err, ErrRecord):
		return m.ErrRecord
	}
	return err.Error()
}

// Navigator puts the navigator of the directories of the space o.Space above
// the listing of mb: the records of the directory of the query, its
// directories, the dialogs, Move to… (a row, the records marked) and the
// dragging. Register the space before (Register).
func (a *Access) Navigator(mb *presets.ModelBuilder, o NavOptions) {
	RegisterMessages(mb.Builder().I18n())
	if o.Model == "" {
		o.Model = mb.Info().URIName()
	}
	if o.IDColumn == "" {
		o.IDColumn = "id"
	}
	// may: the user's actions (its events, Move to…: their dialogs too); on:
	// the navigator shown (not in a dialog)
	may := func(ctx *web.EventContext) bool {
		return currentUser(ctx.R) != uuid.Nil && (o.When == nil || o.When(ctx))
	}
	on := func(ctx *web.EventContext) bool { return !presets.IsInDialog(ctx) && may(ctx) }
	n := &nav{a: a, mb: mb, o: o, on: may}
	l := mb.Listing()

	// the records of the level: of the directory (with a search, of its
	// subdirectories too); at the root, the ones of no directory of the
	// user's tree (with a search, all)
	l.WrapSearchFunc(func(in presets.SearchFunc) presets.SearchFunc {
		return func(model any, params *presets.SearchParams, ctx *web.EventContext) (any, int, error) {
			if on(ctx) {
				if err := n.scope(params, ctx); err != nil {
					return nil, 0, err
				}
			}
			return in(model, params, ctx)
		}
	})
	// a record made from the listing: the directory with it (PageDir)
	l.NewCarriesQuery(ParamDir)
	// its records an icon of their own in the table, beside the folders
	icon := o.Icon
	if icon == "" {
		icon = cmp.Or(mb.GetMenuIcon(), "mdi-file-outline")
	}
	l.RowIcon(func(ctx *web.EventContext, _ any) string {
		if on(ctx) {
			return icon
		}
		return ""
	})
	l.AboveList(func(ctx *web.EventContext, _ *presets.SearchResult) h.HTMLComponent {
		if !on(ctx) {
			return nil
		}
		return n.component(ctx)
	})
	// a row dragged onto a directory
	old := l.GetRowWrapperFunc()
	l.RowWrapperFunc(func(row h.MutableAttrHTMLComponent, id string, obj any, dataTableID string, ctx *web.EventContext) h.HTMLComponent {
		if on(ctx) {
			row.SetAttr("draggable", "true")
			row.SetAttr("@dragstart", dragStart("r", id))
		}
		if old != nil {
			return old(row, id, obj, dataTableID, ctx)
		}
		return row
	})

	mb.RegisterEventFunc(evDialog, n.dialog)
	mb.RegisterEventFunc(evDo, n.do)
	mb.RegisterEventFunc(evDrop, n.drop)

	// Move to…: a row, the records marked
	l.ItemAction(ActionMoveTo).Icon("mdi-folder-move-outline").NoPerm().
		SetI18nLabel(func(c context.Context) string { return msgs(c).MoveTo }).
		SetEnabled(func(_ string, ctx *web.EventContext) (bool, error) { return may(ctx), nil }).
		ComponentFunc(func(_ string, ctx *web.EventContext) (h.HTMLComponent, error) {
			return n.targets(ctx, PageDir(ctx.R), uuid.Nil, true)
		}).
		UpdateFunc(func(id string, ctx *web.EventContext) error {
			return n.moveRecords(ctx, []string{n.recordOf(id)})
		})
	l.BulkAction(BulkActionMoveTo).Icon("mdi-folder-move-outline").
		SetI18nLabel(func(c context.Context) string { return msgs(c).MoveTo }).
		ComponentFunc(func(_ []string, ctx *web.EventContext) (h.HTMLComponent, error) {
			if !may(ctx) {
				return nil, ErrOrganize
			}
			return n.targets(ctx, PageDir(ctx.R), uuid.Nil, true)
		}).
		UpdateFunc(func(ids []string, ctx *web.EventContext, _ *web.EventResponse) error {
			rs := make([]string, 0, len(ids))
			for _, id := range ids {
				rs = append(rs, n.recordOf(id))
			}
			return n.moveRecords(ctx, rs)
		})
}

// shared says the listing of the request is of what is shared with the user
// (NavOptions.SharedTab).
func (n *nav) shared(ctx *web.EventContext) bool { return n.o.SharedTab != nil && n.o.SharedTab(ctx) }

// nav is the navigator of a listing; on: the user may act in it.
type nav struct {
	a  *Access
	mb *presets.ModelBuilder
	o  NavOptions
	on func(ctx *web.EventContext) bool
}

// recordOf is the record id of the id of the listing (its key's values).
func (n *nav) recordOf(id string) string {
	rid, err := n.mb.ParseRecordID(id)
	if err != nil || rid.IsZero() {
		return id
	}
	return strings.Join(rid.StringValues(), "_")
}

// scope limits params to the records of the level of the request.
func (n *nav) scope(params *presets.SearchParams, ctx *web.EventContext) error {
	u, dir := currentUser(ctx.R), dirOfRequest(ctx.R)
	kw := strings.TrimSpace(ctx.R.FormValue("keyword"))
	col := "CAST(" + n.o.IDColumn + " AS TEXT)"
	items := "SELECT record_id FROM dirs_items WHERE tree = ? AND model = ?"
	if dir == uuid.Nil {
		// the root of the user's tree: the records of none of its
		// directories (of what is shared with them: all)
		if kw == "" && !n.shared(ctx) {
			params.Where(col+" NOT IN ("+items+" AND directory_id IS NOT NULL)", Key{Space: n.o.Space, Owner: u}.String(), n.o.Model)
		}
		return nil
	}
	d, err := n.a.dirOf(ctx.R.Context(), u, n.o.Space, dir)
	if err != nil {
		// not reached: nothing
		params.Where("1 = 0")
		return nil
	}
	k := keyOf(*d)
	if kw == "" {
		params.Where(col+" IN ("+items+" AND directory_id = ?)", k.String(), n.o.Model, dir)
		return nil
	}
	ids, err := subtreeIDs(n.a.Store.DB.WithContext(ctx.R.Context()), k, dir)
	if err != nil {
		return err
	}
	params.Where(col+" IN ("+items+" AND directory_id IN ?)", k.String(), n.o.Model, ids)
	return nil
}

// goDir is the script that shows the directory id (zero: the root).
func goDir(id uuid.UUID) string {
	val := ""
	if id != uuid.Nil {
		val = id.String()
	}
	return web.Plaid().PushState(true).MergeQuery(true).Query(ParamDir, val).Query("keyword", "").
		ClearMergeQuery([]string{"page"}).Go()
}

// dragStart is the script that starts the drag of a record ("r") or a
// directory ("d") id.
func dragStart(kind, id string) string {
	data, _ := json.Marshal(map[string]string{"k": kind, "id": id})
	return fmt.Sprintf(`$event.dataTransfer.setData(%q, %q); $event.dataTransfer.effectAllowed = "move"`, dragType, string(data))
}

// dropOn are the attributes of a place things are dropped on: the
// directory target (zero: the root of the user's tree).
func dropOn(target uuid.UUID) []any {
	t := ""
	if target != uuid.Nil {
		t = target.String()
	}
	do := web.Plaid().EventFunc(evDrop).Query("kind", web.Var("x.k")).Query("id", web.Var("x.id")).
		Query("target", t).MergeQuery(true).Go()
	return []any{
		"@dragover.prevent", `$event.dataTransfer.dropEffect = "move"; $event.currentTarget.classList.add("rvq-dirs-over")`,
		"@dragleave", `$event.currentTarget.classList.remove("rvq-dirs-over")`,
		"@drop.prevent", fmt.Sprintf(`(e => { e.currentTarget.classList.remove("rvq-dirs-over"); const d = e.dataTransfer.getData(%q); if (!d) return; const x = JSON.parse(d); %s })($event)`,
			dragType, do),
	}
}

// dialogPortal is the portal of the dialogs of the navigator.
const dialogPortal = "dirs-dialog"

// openDialog is the script that opens the dialog of op on the directory id.
func openDialog(op string, id, dir uuid.UUID) string {
	b := web.Plaid().EventFunc(evDialog).Query("op", op).MergeQuery(true)
	if id != uuid.Nil {
		b.Query("id", id.String())
	}
	_ = dir
	return b.Go()
}

// shareAction is the script that opens the dialog of the sharing action of
// the directory id (o.Directories').
func (n *nav) shareAction(ctx *web.EventContext, action string, id uuid.UUID) string {
	return web.Plaid().EventFunc(actions.Action).
		Query(presets.ParamID, id.String()).
		Query(presets.ParamAction, action).
		Query(presets.ParamOverlay, actions.Dialog).
		URL(n.o.Directories.Info().ListingHrefCtx(ctx)).Go()
}

// component is the navigator of the level of the request.
func (n *nav) component(ctx *web.EventContext) h.HTMLComponent {
	m := msgs(ctx.Context())
	u, dir := currentUser(ctx.R), dirOfRequest(ctx.R)
	sharedTab := n.shared(ctx)
	l, err := n.a.levelOf(ctx.R.Context(), u, n.o.Space, dir, !sharedTab)
	if err != nil {
		// gone or not reached: the root
		if l, err = n.a.levelOf(ctx.R.Context(), u, n.o.Space, uuid.Nil, !sharedTab); err != nil {
			return h.Div(h.Text(errorText(m, err))).Class("text-error pa-2")
		}
	}
	if sharedTab && l.Dir == nil {
		// what is shared with them: its directories only, nothing made here
		l.Dirs, l.Organize, l.Owned = nil, false, false
	}
	// the way: each step opens it, things are dropped on it
	var crumbs []h.HTMLComponent
	for i, c := range l.Path {
		name := c.Name
		if c.ID == uuid.Nil {
			name = m.Root
			if sharedTab {
				name = m.SharedWithMe
			}
		}
		if i > 0 {
			crumbs = append(crumbs, v.VIcon("mdi-chevron-right").Size(v.SizeSmall).Class("text-medium-emphasis"))
		}
		btn := v.VBtn("").Children(pre(name)).Variant(v.VariantText).Size(v.SizeSmall).Class("text-none px-2").
			Attr("@click", goDir(c.ID)).Attr("data-dirs-crumb", c.ID.String())
		if i == len(l.Path)-1 {
			btn.Attr("aria-current", "page").Class("font-weight-bold")
		}
		if (l.Owned || c.ID != uuid.Nil) && !(sharedTab && c.ID == uuid.Nil) {
			btn.Attr(dropOn(c.ID)...)
		}
		crumbs = append(crumbs, btn)
	}
	var tools []h.HTMLComponent
	if l.Organize {
		tools = append(tools, v.VBtn(m.NewDirectory).PrependIcon("mdi-folder-plus-outline").Variant(v.VariantTonal).
			Size(v.SizeSmall).Class("text-none").Attr("@click", openDialog(opNew, uuid.Nil, dir)).Attr("data-dirs-new", true))
	}
	if l.Owned {
		tools = append(tools, v.VBtn("").Icon("mdi-delete-restore").Variant(v.VariantText).Size(v.SizeSmall).
			Attr("title", m.Trash).Attr("@click", openDialog(opTrash, uuid.Nil, uuid.Nil)).Attr("data-dirs-trash", true))
	}
	head := h.Div(
		h.Div(crumbs...).Class("d-flex align-center flex-wrap").Attr("data-dirs-path", true),
		v.VSpacer(),
		h.Div(tools...).Class("d-flex align-center ga-1"),
	).Class("d-flex align-center flex-wrap ga-2 mb-2")

	body := h.Components(head)
	if kw := strings.TrimSpace(ctx.R.FormValue("keyword")); kw != "" && l.Dir != nil {
		body = append(body, h.Div(h.Text(m.SearchIn)).Class("text-caption text-medium-emphasis mb-2").Attr("data-dirs-search-in", true))
	}
	if len(l.Dirs) > 0 {
		body = append(body, n.grid(ctx, m, l.Dirs, l))
	}
	if len(l.Shared) > 0 {
		if !sharedTab {
			body = append(body, h.Div(h.Text(m.SharedWithMe)).Class("text-subtitle-2 mt-3 mb-1"))
		}
		body = append(body, h.Div(n.grid(ctx, m, l.Shared, l)).Attr("data-dirs-shared", true))
	}
	if len(l.Dirs) > 0 || len(l.Shared) > 0 {
		body = append(body, h.Div(h.Text(m.DropHint)).Class("text-caption text-disabled mt-1"))
	}
	body = append(body,
		h.Style(`.rvq-dirs-over { outline: 2px dashed rgb(var(--v-theme-primary)); outline-offset: -2px; }
.rvq-dirs-card { cursor: pointer; }`),
		web.Portal().Name(dialogPortal),
		v.VDivider().Class("my-2"),
	)
	return h.Div(body...).Class("rvq-dirs").Attr("data-dirs-nav", true)
}

// grid is the cards of the directories es.
func (n *nav) grid(ctx *web.EventContext, m *Messages, es []Entry, l *Level) h.HTMLComponent {
	var cards []h.HTMLComponent
	for _, e := range es {
		icon := "mdi-folder-outline"
		switch {
		case e.Link:
			icon = "mdi-folder-account-outline"
		case !e.Owned:
			icon = "mdi-folder-account-outline"
		case e.Shared:
			icon = "mdi-folder-network-outline"
		}
		count := strconv.Itoa(e.Count) + " " + m.Items
		if e.Count == 1 {
			count = "1 " + m.Item
		}
		sub := count
		if !e.Owned {
			sub += " · " + m.Of + " " + n.a.Sharing.UserName(ctx.R.Context(), e.Owner.String())
		}
		var marks []h.HTMLComponent
		if e.Link {
			marks = append(marks, v.VIcon("mdi-arrow-top-right").Size(v.SizeXSmall).Attr("title", m.Shortcut))
		}
		if e.Shared && e.Owned {
			marks = append(marks, v.VIcon("mdi-account-multiple-outline").Size(v.SizeXSmall).Attr("title", m.SharedIcon))
		}
		card := v.VCard(
			h.Div(
				v.VIcon(icon).Class("me-2"),
				h.Div(
					h.Div(pre(e.Name), h.Span("").Children(marks...).Class("ms-1")).Class("text-body-2 text-truncate"),
					h.Div(pre(sub)).Class("text-caption text-medium-emphasis text-truncate"),
				).Class("flex-grow-1").Style("min-width: 0"),
				n.menu(ctx, m, e, l),
			).Class("d-flex align-center pa-2"),
		).Variant(v.VariantTonal).Class("rvq-dirs-card").
			Attr("@click", goDir(e.ID)).
			Attr("data-dirs-dir", e.ID.String())
		if e.Owned || e.Link || e.Organize {
			card.Attr("draggable", "true").Attr("@dragstart", dragStart("d", e.ID.String()))
		}
		if e.Organize {
			card.Attr(dropOn(e.ID)...)
		}
		cards = append(cards, h.Div(card).Class("rvq-dirs-cell"))
	}
	return h.Div(cards...).Style("display: grid; grid-template-columns: repeat(auto-fill, minmax(220px, 1fr)); gap: 8px")
}

// menu is the menu of the directory e.
func (n *nav) menu(ctx *web.EventContext, m *Messages, e Entry, l *Level) h.HTMLComponent {
	item := func(title, icon, click, data string) h.HTMLComponent {
		return v.VListItem(v.VListItemTitle(h.Text(title))).PrependIcon(icon).Attr("@click", click).Attr("data-dirs-action", data)
	}
	var items []h.HTMLComponent
	inShared := l.Shared != nil && !e.Owned && !e.Link
	for _, x := range l.Shared {
		if x.ID == e.ID {
			inShared = true
		}
	}
	items = append(items, item(m.Rename, "mdi-rename-outline", openDialog(opRename, e.ID, uuid.Nil), opRename))
	if e.Owned || e.Link || e.Organize {
		items = append(items, item(m.MoveTo, "mdi-folder-move-outline", openDialog(opMove, e.ID, uuid.Nil), opMove))
	}
	if inShared || (!e.Owned && !e.Link) {
		items = append(items, item(m.AddToMine, "mdi-folder-plus-outline", openDialog(opLink, e.ID, uuid.Nil), opLink))
	}
	if n.o.Directories != nil && e.Share {
		items = append(items,
			item(m.Share, "mdi-account-multiple-plus", n.shareAction(ctx, shared.ActionShare, e.ID), "share"),
			item(m.Accesses, "mdi-account-key-outline", n.shareAction(ctx, shared.ActionAccesses, e.ID), "accesses"))
	}
	if n.o.Directories != nil && e.Owned {
		items = append(items, item(m.TransferOwner, "mdi-account-switch-outline", n.shareAction(ctx, shared.ActionTransferOwner, e.ID), "transfer"))
	}
	switch {
	case e.Link:
		items = append(items, item(m.RemoveLink, "mdi-link-off", openDialog(opDelete, e.ID, uuid.Nil), opDelete))
	case e.Owned:
		items = append(items, item(m.Delete, "mdi-delete-outline", openDialog(opDelete, e.ID, uuid.Nil), opDelete))
	}
	return v.VMenu(
		web.Slot(
			v.VBtn("").Icon("mdi-dots-vertical").Variant(v.VariantText).Size(v.SizeSmall).
				Attr("v-bind", "props").Attr("@click.stop", "").Attr("data-dirs-menu", e.ID.String()),
		).Name("activator").Scope("{ props }"),
		v.VList(items...).Density(v.DensityCompact),
	)
}

// dialogOf is a dialog of the navigator: its title, its body and the
// operation its button does (op "": none: a list of its own buttons).
func dialogOf(m *Messages, title string, body h.HTMLComponent, op string, id uuid.UUID, color string) h.HTMLComponent {
	actionsBar := []h.HTMLComponent{v.VSpacer(),
		v.VBtn(m.Cancel).Variant(v.VariantText).Attr("@click", "locals.open = false")}
	if op != "" {
		label := m.Save
		if op == opDelete {
			label = m.Delete
		}
		do := web.Plaid().EventFunc(evDo).Query("op", op).Query("id", id.String()).MergeQuery(true).Go()
		actionsBar = append(actionsBar, v.VBtn(label).Color(color).Variant(v.VariantFlat).Attr("@click", do).
			Attr("data-dirs-do", op))
	}
	return web.Scope(
		v.VDialog(
			v.VCard(
				v.VCardTitle(h.Text(title)),
				v.VCardText(body),
				v.VCardActions(actionsBar...),
			),
		).Attr("v-model", "locals.open").Width("520").Attr("data-dirs-dialog", op),
	).LocalsInit(`{open: true}`).Slot("{ locals, form }").FormInit()
}

// dialog opens the dialog of the operation of the request.
func (n *nav) dialog(ctx *web.EventContext) (r web.EventResponse, err error) {
	m := msgs(ctx.Context())
	c := ctx.R.Context()
	u := currentUser(ctx.R)
	if u == uuid.Nil || !n.on(ctx) {
		return r, ErrOrganize
	}
	id, _ := uuid.Parse(ctx.R.FormValue("id"))
	dir := dirOfRequest(ctx.R)
	op := ctx.R.FormValue("op")
	var body h.HTMLComponent
	title := ""
	switch op {
	case opNew:
		title = m.NewDirectory
		body = v.VTextField().Label(m.Name).Autofocus(true).Attr(web.VField(fieldName, "")...).Attr("data-dirs-name", true)
	case opRename:
		d, e := n.a.dirOf(c, u, n.o.Space, id)
		if e != nil {
			presets.ShowMessage(&r, errorText(m, e), "error")
			return r, nil
		}
		names, _ := n.a.Store.NamesOf(u, []*Directory{d})
		title = m.Rename
		f := v.VTextField().Label(m.Name).Autofocus(true).Attr(web.VField(fieldName, names[d.ID])...).Attr("data-dirs-name", true)
		if d.OwnerID.UUID() != u {
			f.Hint(m.RenameLocal).PersistentHint(true)
		}
		body = f
	case opMove:
		title = m.MoveTo
		if body, err = n.dirTargets(ctx, id); err != nil {
			presets.ShowMessage(&r, errorText(m, err), "error")
			return r, nil
		}
	case opLink:
		title = m.AddToMine
		if body, err = n.targets(ctx, uuid.Nil, uuid.Nil, false); err != nil {
			presets.ShowMessage(&r, errorText(m, err), "error")
			return r, nil
		}
	case opDelete:
		title, body = m.Delete, h.Div(h.Text(m.DeleteConfirm))
		if ok, _ := n.a.linkOf(c, Key{Space: n.o.Space, Owner: u}, id); ok {
			title, body = m.RemoveLink, h.Div(h.Text(m.RemoveLinkConfirm))
		}
	case opTrash:
		ds, e := n.a.Store.Trash(Key{Space: n.o.Space, Owner: u})
		if e != nil {
			return r, e
		}
		var rows []h.HTMLComponent
		for _, d := range ds {
			do := web.Plaid().EventFunc(evDo).Query("op", opRestore).Query("id", d.ID.String()).MergeQuery(true).Go()
			rows = append(rows, v.VListItem(
				v.VListItemTitle(pre(d.Name)),
				v.VListItemSubtitle(h.Text(d.DeletedAt.Time.Format("2006-01-02 15:04"))),
				web.Slot(v.VBtn(m.Restore).Size(v.SizeSmall).Variant(v.VariantTonal).Attr("@click", do).
					Attr("data-dirs-restore", d.ID.String())).Name("append"),
			))
		}
		if len(rows) == 0 {
			rows = append(rows, h.Div(h.Text(m.TrashEmpty)).Class("text-medium-emphasis"))
		}
		r.UpdatePortals = append(r.UpdatePortals, &web.PortalUpdate{Name: dialogPortal,
			Body: dialogOf(m, m.Trash, v.VList(rows...).Density(v.DensityCompact), "", uuid.Nil, "")})
		return r, nil
	default:
		return r, ErrNotFound
	}
	color := "primary"
	if op == opDelete {
		color = "error"
	}
	_ = dir
	r.UpdatePortals = append(r.UpdatePortals, &web.PortalUpdate{Name: dialogPortal, Body: dialogOf(m, title, body, op, id, color)})
	return r, nil
}

// targets is the choice of a destination in the tree of dir (zero: the
// user's own) — but the subtree of except —, with a new subdirectory
// (sub).
func (n *nav) targets(ctx *web.EventContext, dir, except uuid.UUID, sub bool) (h.HTMLComponent, error) {
	m := msgs(ctx.Context())
	ts, err := n.a.Targets(ctx.R.Context(), currentUser(ctx.R), n.o.Space, dir, except)
	if err != nil {
		return nil, err
	}
	var radios []h.HTMLComponent
	first := ""
	for _, t := range ts {
		val, name := t.ID.String(), t.Name
		if t.ID == uuid.Nil {
			val, name = "", m.Root
		}
		if first == "" && t.ID == dir {
			first = val
		}
		radios = append(radios, v.VRadio().Label(name).Value(val).Density(v.DensityCompact).
			Style(fmt.Sprintf("padding-left: %dpx", 16*t.Depth)).Attr("data-dirs-target", val))
	}
	body := h.Div(
		v.VRadioGroup(radios...).Label(m.Destination).Attr(web.VField(fieldTarget, first)...).
			Attr("data-dirs-targets", true).Class("overflow-y-auto").Style("max-height: 50vh"),
	)
	if sub {
		body.AppendChildren(v.VTextField().Label(m.NewSubdirectory).Density(v.DensityCompact).
			Attr(web.VField(fieldNew, "")...).Attr("data-dirs-new-sub", true))
	}
	return body, nil
}

// dirTargets is the choice of where the directory id goes: in its own tree
// (a link of the user's: in theirs).
func (n *nav) dirTargets(ctx *web.EventContext, id uuid.UUID) (h.HTMLComponent, error) {
	u := currentUser(ctx.R)
	if ok, _ := n.a.linkOf(ctx.R.Context(), Key{Space: n.o.Space, Owner: u}, id); ok {
		return n.targets(ctx, uuid.Nil, uuid.Nil, false)
	}
	d, err := n.a.dirOf(ctx.R.Context(), u, n.o.Space, id)
	if err != nil {
		return nil, err
	}
	return n.targets(ctx, d.ID, d.ID, false)
}

// target is the destination of the form: the directory chosen (zero: the
// root), and the new subdirectory asked under it, made.
func (n *nav) target(ctx *web.EventContext) (uuid.UUID, error) {
	t, _ := uuid.Parse(ctx.R.FormValue(fieldTarget))
	if name := strings.TrimSpace(ctx.R.FormValue(fieldNew)); name != "" {
		d, err := n.a.NewDir(ctx.R.Context(), currentUser(ctx.R), n.o.Space, t, name)
		if err != nil {
			return uuid.Nil, err
		}
		t = d.ID
	}
	return t, nil
}

// moveRecords moves the records ids to the destination of the form.
func (n *nav) moveRecords(ctx *web.EventContext, ids []string) error {
	m := msgs(ctx.Context())
	if !n.on(ctx) {
		return errors.New(m.ErrOrganize)
	}
	t, err := n.target(ctx)
	if err == nil {
		err = n.a.MoveRecords(ctx.R.Context(), currentUser(ctx.R), n.o.Space, n.o.Model, ids, t)
	}
	if err != nil {
		return errors.New(errorText(m, err))
	}
	return nil
}

// do does the operation of a dialog.
func (n *nav) do(ctx *web.EventContext) (r web.EventResponse, err error) {
	m := msgs(ctx.Context())
	c := ctx.R.Context()
	u := currentUser(ctx.R)
	if u == uuid.Nil || !n.on(ctx) {
		return r, ErrOrganize
	}
	id, _ := uuid.Parse(ctx.R.FormValue("id"))
	name := ctx.R.FormValue(fieldName)
	switch ctx.R.FormValue("op") {
	case opNew:
		_, err = n.a.NewDir(c, u, n.o.Space, dirOfRequest(ctx.R), name)
	case opRename:
		err = n.a.RenameDir(c, u, n.o.Space, id, name)
	case opMove:
		var t uuid.UUID
		if t, err = n.target(ctx); err == nil {
			err = n.a.MoveDir(c, u, n.o.Space, id, t)
		}
	case opLink:
		var t uuid.UUID
		if t, err = n.target(ctx); err == nil {
			err = n.a.LinkDir(c, u, n.o.Space, id, t)
		}
	case opDelete:
		err = n.a.DeleteDir(c, u, n.o.Space, id)
	case opRestore:
		err = n.a.Store.Restore(Key{Space: n.o.Space, Owner: u}, id)
	default:
		err = ErrNotFound
	}
	if err != nil {
		presets.ShowMessage(&r, errorText(m, err), "error")
		return r, nil
	}
	presets.ShowMessage(&r, m.Done)
	r.UpdatePortals = append(r.UpdatePortals, &web.PortalUpdate{Name: dialogPortal, Body: h.Div()})
	web.AppendRunScripts(&r, "presetsListing?.loader?.go()")
	return r, nil
}

// drop moves what was dragged (a record "r", a directory "d") onto the
// directory target (zero: the root of the user's tree).
func (n *nav) drop(ctx *web.EventContext) (r web.EventResponse, err error) {
	m := msgs(ctx.Context())
	c := ctx.R.Context()
	u := currentUser(ctx.R)
	if u == uuid.Nil || !n.on(ctx) {
		return r, ErrOrganize
	}
	t, _ := uuid.Parse(ctx.R.FormValue("target"))
	id := ctx.R.FormValue("id")
	switch ctx.R.FormValue("kind") {
	case "r":
		err = n.a.MoveRecords(c, u, n.o.Space, n.o.Model, []string{n.recordOf(id)}, t)
	case "d":
		did, e := uuid.Parse(id)
		if e != nil || did == t {
			return r, nil
		}
		err = n.a.MoveDir(c, u, n.o.Space, did, t)
	default:
		err = ErrNotFound
	}
	if err != nil {
		presets.ShowMessage(&r, errorText(m, err), "error")
		return r, nil
	}
	presets.ShowMessage(&r, m.Done)
	web.AppendRunScripts(&r, "presetsListing?.loader?.go()")
	return r, nil
}
