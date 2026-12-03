package workspace

import (
	"fmt"
	"net/http"
	"slices"
	"strings"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/admin/packages/user"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/gorm2op"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/login"
	"github.com/go-rvq/rvq/x/perm"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
	"github.com/google/uuid"
	"github.com/sunfmin/reflectutils"
	"gorm.io/gorm"
)

// The ids of the models.
const (
	// MyModelID is the workspaces of the user of the request: "My
	// workspaces".
	MyModelID = "my_workspaces"
	// GroupsModelID is the workspaces of groups.
	GroupsModelID = "workspaces"
)

// The events of the switcher of the top bar.
const (
	// DefaultsEvent opens the dialog of the defaults of a workspace (ws: its
	// slug, or AdminName).
	DefaultsEvent = "workspace_Defaults"
	// SaveDefaultsEvent saves them (ws, devices, browser).
	SaveDefaultsEvent = "workspace_SaveDefaults"

	defaultsPortal = "workspaceDefaultsPortal"
	switcherPortal = "workspaceSwitcherPortal"
)

// Builder is the workspaces in the admin: the user's own (My workspaces,
// under the profile), the ones of groups, the view of each request
// (presets.MenuView, presets.ViewHome) and the switcher of the top bar.
type Builder struct {
	Store *Store
	// Profile, when set, is the model of the profile of the user
	// (my_profile): My workspaces under it; in the menu when not set.
	Profile *presets.ModelBuilder

	p      *presets.Builder
	my     *presets.ModelBuilder
	groups *presets.ModelBuilder
}

// System registers w, a workspace of the application, every user's
// (Store.System).
func (b *Builder) System(w Workspace) *Workspace { return b.Store.System(w) }

// New is the workspaces of db.
func New(db *gorm.DB) *Builder {
	return &Builder{Store: &Store{DB: db}}
}

// currentUserID is the id of the user of r: its login's.
func currentUserID(r *http.Request) (uuid.UUID, bool) {
	u := login.CurrentUserFromRequest(r)
	if u == nil {
		return uuid.Nil, false
	}
	id, err := reflectutils.Get(u, "ID")
	if err != nil {
		return uuid.Nil, false
	}
	switch t := id.(type) {
	case uuid.UUID:
		return t, t != uuid.Nil
	case model.UUID:
		return uuid.UUID(t), !t.IsZero()
	case string:
		u, err := uuid.Parse(t)
		return u, err == nil
	}
	return uuid.Nil, false
}

// Install registers My workspaces (any user logged in may keep theirs), the
// workspaces of groups, the view of each request and the switcher.
func (b *Builder) Install(p *presets.Builder) error {
	b.p = p
	ConfigureMessages(p.I18n())
	config := func(id string) *presets.ModelBuilderConfig {
		return presets.ModelConfig().SetId(id).SetModuleKey(MessagesKey)
	}

	if b.Profile != nil {
		b.my = presets.NewModelBuilder(p, &Workspace{}, config(MyModelID))
	} else {
		b.my = p.Model(&Workspace{}, config(MyModelID))
	}
	// its labels before it goes under the profile: the item of its menu
	b.my.Label("MyWorkspace").SetPluralLabel("MyWorkspaces").MenuIcon("mdi-view-dashboard-variant-outline")
	if b.Profile != nil {
		b.Profile.AddChild(b.my)
	}
	b.configure(b.my, false)

	b.groups = p.Model(&Workspace{}, config(GroupsModelID)).
		Label("Workspace").SetPluralLabel("Workspaces").MenuIcon("mdi-view-dashboard-variant")
	b.configure(b.groups, true)

	p.MenuView(b.menuView)
	p.ViewHome(b.viewHome)
	p.AddTopBarItem(b.switcher)
	wb := p.GetWebBuilder()
	wb.RegisterEventFunc(DefaultsEvent, b.defaultsDialog)
	wb.RegisterEventFunc(SaveDefaultsEvent, b.saveDefaults)

	// any user may keep their own workspaces
	p.GetPermission().CreatePolicies(
		perm.PolicyFor(perm.Anybody).WhoAre(perm.Allowed).ToDo(perm.Anything).On("admin:" + MyModelID + ":*"),
	)
	return nil
}

// menuView is the view of the workspace of the request (its name in the
// address); nil — the whole menu — for none, the admin whole or one the user
// does not see.
func (b *Builder) menuView(ctx *web.EventContext) *presets.MenuView {
	w := b.current(ctx.R)
	if w == nil {
		return nil
	}
	return &presets.MenuView{ID: w.ID.String(), Items: w.ItemKeys(), Menu: presets.MenuState(w.Menu), Home: w.Home}
}

// current is the workspace of the request r: of its view, the user's; nil
// when none.
func (b *Builder) current(r *http.Request) *Workspace {
	name := presets.ViewOf(r.Context())
	if name == "" || name == AdminName {
		return nil
	}
	u, ok := currentUserID(r)
	if !ok {
		return nil
	}
	w, _ := b.Store.ByName(u, name)
	return w
}

// viewHome is where the home of the admin goes: the home of the default of
// the user on this browser, this device (DefaultOf); "" none.
func (b *Builder) viewHome(r *http.Request) string {
	u, ok := currentUserID(r)
	if !ok {
		return ""
	}
	w, err := b.Store.DefaultOf(r, u)
	if err != nil || w == nil {
		return ""
	}
	return b.homeOf(w)
}

// homeOf is the address of the home of w (the admin's, the account's /u/N
// put by the caller): its Home, else the panel, in its view.
func (b *Builder) homeOf(w *Workspace) string {
	prefix := strings.TrimSuffix(b.p.GetURIPrefix(), "/")
	home := w.Home
	if home == "" {
		home = prefix
	}
	return presets.ViewPath(prefix, home, w.Slug)
}

// scope scopes the reads of mb: the workspaces of the user of the request,
// or the ones of groups.
func (b *Builder) scope(mb *presets.ModelBuilder, ofGroups bool) {
	mb.UpdateDataOperator(func(do presets.DataOperator) presets.DataOperator {
		return do.(*gorm2op.DataOperatorBuilder).
			WithReadCallbacks(func(cb *gorm2op.Callbacks[*gorm2op.DataOperatorBuilder]) {
				cb.Pre(func(state *gorm2op.CallbackState) error {
					if ofGroups {
						state.DB = state.DB.Where("owner_id IS NULL")
						return nil
					}
					id, ok := currentUserID(state.Ctx.R)
					if !ok {
						// no owner, no record
						state.DB = state.DB.Where("1 = 0")
						return nil
					}
					state.DB = state.DB.Where("owner_id = ?", id)
					return nil
				})
			})
	})
}

func (b *Builder) configure(mb *presets.ModelBuilder, ofGroups bool) {
	b.scope(mb, ofGroups)

	listing := []any{"Name", "Slug", "Menu", "Position"}
	fields := []any{"Name", "Icon", "Menu", "Home", "Items", "Position"}
	if ofGroups {
		listing = append(listing, "Groups")
		fields = append(fields, "Groups", "DefaultFor")
	}
	mb.Listing(listing...).SearchColumns("name")
	mb.Detailing(append([]any{"Slug"}, fields...)...)
	ed := mb.Editing(fields...)

	ed.Field("Name").Required(true)
	ed.Field("Icon").AsIcon()
	mb.Detailing().Field("Icon").AsIcon()

	// how the menu opens
	menuLabel := func(ctx *web.EventContext, state string) string {
		m := GetMessages(ctx.Context())
		switch presets.MenuState(state) {
		case presets.MenuVisible:
			return m.MenuVisible
		case presets.MenuHidden:
			return m.MenuHidden
		case presets.MenuRail:
			return m.MenuRail
		}
		return m.MenuAsBrowser
	}
	mb.Listing().Field("Menu").ComponentFunc(func(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
		return h.Td(h.Text(menuLabel(ctx, field.StringValue())))
	})
	mb.Detailing().Field("Menu").ComponentFunc(func(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
		field.ValueOverride = menuLabel(ctx, field.StringValue())
		return presets.ReadonlyComponentFunc(field, ctx)
	})
	ed.Field("Menu").ComponentFunc(func(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
		var items []v.DefaultOptionItem
		for _, s := range []presets.MenuState{"", presets.MenuVisible, presets.MenuHidden, presets.MenuRail} {
			items = append(items, v.DefaultOptionItem{Text: menuLabel(ctx, string(s)), Value: string(s)})
		}
		return v.VSelect().Label(field.Label).Items(items).ItemTitle("text").ItemValue("value").
			Attr(web.VField(field.FormKey, field.StringValue())...).ErrorMessages(field.Errors...)
	})

	// the home: a page of the menu (of what the user may see)
	ed.Field("Home").ComponentFunc(func(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
		m := GetMessages(ctx.Context())
		items := append([]v.DefaultOptionItem{{Text: m.HomeFirst, Value: ""}}, homeChoices(b.p.MenuChoices(ctx), "")...)
		return v.VAutocomplete().Label(field.Label).Items(items).ItemTitle("text").ItemValue("value").
			Attr(web.VField(field.FormKey, field.StringValue())...).ErrorMessages(field.Errors...).
			Attr("data-workspace-home", true)
	})
	mb.Detailing().Field("Home").ComponentFunc(func(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
		home := field.StringValue()
		for _, c := range homeChoices(b.p.MenuChoices(ctx), "") {
			if c.Value == home {
				home = c.Text
				break
			}
		}
		field.ValueOverride = home
		return presets.ReadonlyComponentFunc(field, ctx)
	})

	// the items of the menu: the tree of the menu (of what the user may
	// see), each item checked on its own — a group checked whole
	ed.Field("Items").ComponentFunc(func(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
		w := field.Obj.(*Workspace)
		keys := w.ItemKeys()
		if keys == nil {
			keys = []string{}
		}
		desc := GetMessages(ctx.Context()).MyWorkspaceItems_Desc
		if ofGroups {
			desc = GetMessages(ctx.Context()).WorkspaceItems_Desc
		}
		return h.Div(
			h.Div(h.Text(field.Label)).Class("text-subtitle-2"),
			h.Div(h.Text(desc)).Class("text-caption text-medium-emphasis mb-2"),
			v.VTreeview().Items(itemChoices(b.p.MenuChoices(ctx))).
				ItemTitle("title").ItemValue("key").ItemChildren("children").
				Selectable(true).SelectStrategy("independent").OpenAll(true).
				Density(v.DensityCompact).
				Attr("v-model:selected", fmt.Sprintf("form[%s]", h.JSONString(field.FormKey))).
				Attr(web.VAssign("form", map[string]any{field.FormKey: keys})...),
			h.Div(h.Text(strings.Join(field.Errors, " "))).Class("text-error text-caption").
				Attr("v-if", h.JSONString(len(field.Errors) > 0)),
		).Class("mb-4").Attr("data-workspace-items", true)
	}).SetterFunc(func(obj any, field *presets.FieldContext, ctx *web.EventContext) error {
		obj.(*Workspace).SetItemKeys(ctx.FormSliceValues(field.FormKey))
		return nil
	})
	mb.Detailing().Field("Items").ComponentFunc(func(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
		titles := menuTitles(b.p.MenuChoices(ctx))
		var names []string
		for _, k := range field.Obj.(*Workspace).ItemKeys() {
			if t, ok := titles[k]; ok {
				names = append(names, t)
			}
		}
		field.ValueOverride = strings.Join(names, ", ")
		return presets.ReadonlyComponentFunc(field, ctx)
	})

	if ofGroups {
		b.configureGroups(mb, ed)
	}

	ed.Validators.AppendFunc(func(obj any, _ presets.FieldModeStack, ctx *web.EventContext) (errs web.ValidationErrors) {
		w := obj.(*Workspace)
		w.Name = strings.TrimSpace(w.Name)
		if w.Home != "" {
			ok := false
			for _, c := range homeChoices(b.p.MenuChoices(ctx), "") {
				ok = ok || c.Value == w.Home
			}
			if !ok {
				w.Home = ""
			}
		}
		return
	})

	// made or saved: its owner (the user's), its slug, its groups and their
	// defaults
	prepare := func(w *Workspace, ctx *web.EventContext) (err error) {
		if !ofGroups {
			u, ok := currentUserID(ctx.R)
			if !ok {
				return perm.PermissionDenied
			}
			w.OwnerID = model.UUID(u)
		}
		if w.Slug == "" || !strings.HasPrefix(w.Slug, SlugOf(w.Name)) {
			w.Slug, err = b.Store.UniqueSlug(w)
		}
		return
	}
	done := func(w *Workspace, ctx *web.EventContext) (err error) {
		if ofGroups {
			err = b.Store.setGroups(w, parseIDs(ctx.FormSliceValues("Groups")), ctx.FormSliceValues("DefaultFor"))
		}
		if err == nil {
			b.refresh(ctx)
		}
		return
	}
	ed.WrapCreateFunc(func(in presets.CreateFunc) presets.CreateFunc {
		return func(obj any, ctx *web.EventContext) (err error) {
			w := obj.(*Workspace)
			if err = prepare(w, ctx); err != nil {
				return
			}
			if err = in(obj, ctx); err != nil {
				return
			}
			return done(w, ctx)
		}
	})
	ed.WrapSaveFunc(func(in presets.SaveFunc) presets.SaveFunc {
		return func(obj any, id model.ID, ctx *web.EventContext) (err error) {
			w := obj.(*Workspace)
			if err = prepare(w, ctx); err != nil {
				return
			}
			if err = in(obj, id, ctx); err != nil {
				return
			}
			return done(w, ctx)
		}
	})

	// deleted: its groups and the defaults that are it with it
	mb.Listing().WrapDeleteFunc(func(in presets.DeleteFunc) presets.DeleteFunc {
		return func(obj any, id model.ID, cascade bool, ctx *web.EventContext) error {
			if err := in(obj, id, cascade, ctx); err != nil {
				return err
			}
			wid, err := uuid.Parse(id.String())
			if err != nil {
				return err
			}
			if err = b.Store.forget(wid); err == nil {
				b.refresh(ctx)
			}
			return err
		}
	})
}

// configureGroups is the groups of a workspace of groups and where it is
// their default.
func (b *Builder) configureGroups(mb *presets.ModelBuilder, ed *presets.EditingBuilder) {
	db := b.Store.DB
	groupNames := func(w *Workspace) (names []string) {
		var groups []*user.Group
		db.Where("id IN (?)", db.Model(&WorkspaceGroup{}).Select("group_id").Where("workspace_id = ?", w.ID)).
			Order("name").Find(&groups)
		for _, g := range groups {
			names = append(names, g.Name)
		}
		return
	}
	mb.Listing().Field("Groups").ComponentFunc(func(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
		return h.Td(h.Text(strings.Join(groupNames(field.Obj.(*Workspace)), ", ")))
	})
	mb.Detailing().Field("Groups").ComponentFunc(func(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
		field.ValueOverride = strings.Join(groupNames(field.Obj.(*Workspace)), ", ")
		return presets.ReadonlyComponentFunc(field, ctx)
	})
	ed.Field("Groups").ComponentFunc(func(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
		w := field.Obj.(*Workspace)
		values := w.Groups
		if values == nil && w.ID != uuid.Nil {
			var ids []uuid.UUID
			db.Model(&WorkspaceGroup{}).Where("workspace_id = ?", w.ID).Pluck("group_id", &ids)
			for _, id := range ids {
				values = append(values, id.String())
			}
		}
		if values == nil {
			values = []string{}
		}
		var all []*user.Group
		db.Order("name").Find(&all)
		items := []v.DefaultOptionItem{}
		for _, g := range all {
			items = append(items, v.DefaultOptionItem{Text: g.Name, Value: g.ID.String()})
		}
		return v.VAutocomplete().Label(field.Label).Multiple(true).Chips(true).ClosableChips(true).
			Items(items).ItemTitle("text").ItemValue("value").
			Attr(web.VField(field.FormKey, values)...).ErrorMessages(field.Errors...).
			Attr("data-workspace-groups", true)
	}).SetterFunc(func(obj any, field *presets.FieldContext, ctx *web.EventContext) error {
		obj.(*Workspace).Groups = ctx.FormSliceValues(field.FormKey)
		return nil
	})

	devices := func(ctx *web.EventContext) []v.DefaultOptionItem {
		m := GetMessages(ctx.Context())
		return []v.DefaultOptionItem{
			{Text: m.DeviceAny, Value: "any"},
			{Text: m.DevicePhone, Value: DevicePhone},
			{Text: m.DeviceTablet, Value: DeviceTablet},
			{Text: m.DeviceComputer, Value: DeviceComputer},
		}
	}
	defaultsOf := func(w *Workspace) []string {
		var devs []string
		db.Model(&WorkspaceDefault{}).Distinct("device").
			Where("owner_kind = ? AND workspace_id = ?", OwnerGroup, w.ID).Pluck("device", &devs)
		for i, d := range devs {
			if d == DeviceAny {
				devs[i] = "any"
			}
		}
		return devs
	}
	mb.Detailing().Field("DefaultFor").ComponentFunc(func(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
		var names []string
		have := defaultsOf(field.Obj.(*Workspace))
		for _, d := range devices(ctx) {
			if slices.Contains(have, d.Value) {
				names = append(names, d.Text)
			}
		}
		field.ValueOverride = strings.Join(names, ", ")
		return presets.ReadonlyComponentFunc(field, ctx)
	})
	ed.Field("DefaultFor").ComponentFunc(func(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
		w := field.Obj.(*Workspace)
		values := w.DefaultFor
		if values == nil && w.ID != uuid.Nil {
			values = defaultsOf(w)
		}
		if values == nil {
			values = []string{}
		}
		return v.VSelect().Label(field.Label).Multiple(true).Chips(true).ClosableChips(true).
			Items(devices(ctx)).ItemTitle("text").ItemValue("value").
			Attr(web.VField(field.FormKey, values)...).ErrorMessages(field.Errors...).
			Attr("data-workspace-default-for", true)
	}).SetterFunc(func(obj any, field *presets.FieldContext, ctx *web.EventContext) error {
		obj.(*Workspace).DefaultFor = ctx.FormSliceValues(field.FormKey)
		return nil
	})
}

// setGroups makes groups the groups of the workspace of groups w, and it
// their default on devices ("any": of any) — the defaults of the groups out
// of it, or of the devices out of it, that were it, undone.
func (s *Store) setGroups(w *Workspace, groups []uuid.UUID, devices []string) error {
	if err := s.DB.Where("workspace_id = ?", w.ID).Delete(&WorkspaceGroup{}).Error; err != nil {
		return err
	}
	if err := s.DB.Where("owner_kind = ? AND workspace_id = ?", OwnerGroup, w.ID).Delete(&WorkspaceDefault{}).Error; err != nil {
		return err
	}
	for _, g := range groups {
		if err := s.DB.Create(&WorkspaceGroup{WorkspaceID: w.ID, GroupID: g}).Error; err != nil {
			return err
		}
		for _, d := range devices {
			if d == "any" {
				d = DeviceAny
			}
			if !slices.Contains(Devices, d) {
				continue
			}
			if err := s.SetDefault(OwnerGroup, g, d, w); err != nil {
				return err
			}
		}
	}
	return nil
}

// forget takes out what is of the workspace id: its groups, the defaults
// that are it.
func (s *Store) forget(id uuid.UUID) error {
	if err := s.DB.Where("workspace_id = ?", id).Delete(&WorkspaceGroup{}).Error; err != nil {
		return err
	}
	return s.DB.Where("workspace_id = ?", id).Delete(&WorkspaceDefault{}).Error
}

// parseIDs are the ids of vs, each once, in order (the invalid left out).
func parseIDs(vs []string) (out []uuid.UUID) {
	for _, s := range vs {
		id, err := uuid.Parse(strings.TrimSpace(s))
		if err != nil || slices.Contains(out, id) {
			continue
		}
		out = append(out, id)
	}
	return
}

// homeChoices are the pages of nodes a workspace may begin in: each item
// with an address (its href), titled by the way to it.
func homeChoices(nodes []*presets.MenuNode, parent string) (out []v.DefaultOptionItem) {
	for _, n := range nodes {
		if n.Key == "" {
			continue
		}
		title := n.Title
		if parent != "" {
			title = parent + " › " + title
		}
		if href, _ := n.Props["href"].(string); href != "" {
			out = append(out, v.DefaultOptionItem{Text: title, Value: href})
		}
		out = append(out, homeChoices(n.Children, title)...)
	}
	return
}

// choiceNode is an item of the tree of the items of a workspace.
type choiceNode struct {
	Title    string        `json:"title"`
	Key      string        `json:"key"`
	Children []*choiceNode `json:"children,omitempty"`
}

// itemChoices is the tree of the items of the menu a workspace chooses
// from: the ones of a key (a record's left out).
func itemChoices(nodes []*presets.MenuNode) (out []*choiceNode) {
	for _, n := range nodes {
		if n.Key == "" {
			continue
		}
		out = append(out, &choiceNode{Title: n.Title, Key: n.Key, Children: itemChoices(n.Children)})
	}
	return
}

// menuTitles are the titles of the items of nodes by their keys.
func menuTitles(nodes []*presets.MenuNode) map[string]string {
	out := map[string]string{}
	var walk func(nodes []*presets.MenuNode)
	walk = func(nodes []*presets.MenuNode) {
		for _, n := range nodes {
			if n.Key != "" {
				out[n.Key] = n.Title
			}
			walk(n.Children)
		}
	}
	walk(nodes)
	return out
}
