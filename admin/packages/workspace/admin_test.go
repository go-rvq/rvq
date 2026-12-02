package workspace

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/admin/packages/user"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/admin/presets/gorm2op"
	"github.com/go-rvq/rvq/web/multipartestutils"
	"github.com/go-rvq/rvq/x/i18n"
	"github.com/go-rvq/rvq/x/login"
	"github.com/go-rvq/rvq/x/perm"
	"github.com/google/uuid"
)

type wsUser struct {
	ID   uuid.UUID `gorm:"type:uuid;primaryKey"`
	Name string
}

// wsApp is an admin with users and the workspaces; requests as a user.
func wsApp(t *testing.T) (*Store, *presets.Builder, func(u uuid.UUID, r *http.Request) *httptest.ResponseRecorder) {
	t.Helper()
	s := testStore(t)
	if err := s.DB.AutoMigrate(&wsUser{}); err != nil {
		t.Fatal(err)
	}
	p := presets.New(i18n.New()).URIPrefix("/admin")
	p.DataOperator(gorm2op.DataOperator(s.DB))
	p.Permission(perm.New().AllowAll().SubjectsFunc(func(*http.Request) []string { return []string{"admin"} }))
	p.Model(&wsUser{}, presets.ModelWithID("users"))
	b := New(s.DB)
	if err := b.Install(p); err != nil {
		t.Fatal(err)
	}
	p.Build()
	return s, p, func(u uuid.UUID, r *http.Request) *httptest.ResponseRecorder {
		r = r.WithContext(context.WithValue(r.Context(), login.UserKey, &wsUser{ID: u}))
		w := httptest.NewRecorder()
		p.ServeHTTP(w, r)
		return w
	}
}

func create(href string, form ...[2]string) *http.Request {
	mb := multipartestutils.NewMultipartBuilder().PageURL(href).EventFunc(actions.Create)
	for _, f := range form {
		mb = mb.AddField(f[0], f[1])
	}
	return mb.BuildEventFuncRequest()
}

// My workspaces: a user makes theirs — its slug of its name, its items, its
// menu —, sees only theirs; its view in the address narrows the menu, the
// switcher says it; the home of the admin goes to their default, set by the
// dialog (of any device, this browser).
func TestMyWorkspaces(t *testing.T) {
	s, p, do := wsApp(t)
	ana, bob := uuid.New(), uuid.New()
	my := p.GetModelByID(MyModelID).Info().ListingHref()

	w := do(ana, create(my, [2]string{"Name", "Site"}, [2]string{"Icon", "mdi-web"},
		[2]string{"Menu", "hidden"}, [2]string{"Items[0]", presets.MenuModelKey("users")}))
	if w.Code != http.StatusOK {
		t.Fatalf("creating: %d %.300s", w.Code, w.Body.String())
	}
	var all []*Workspace
	s.DB.Find(&all)
	if len(all) != 1 {
		t.Fatalf("workspaces: %+v\n%.500s", all, w.Body.String())
	}
	site := all[0]
	// the switcher of the page updated: the new one in it
	if body := w.Body.String(); !strings.Contains(body, switcherPortal) || !strings.Contains(body, "data-workspace-new") {
		t.Errorf("the switcher not updated: %.500s", body)
	}
	if site.OwnerID != model.UUID(ana) || site.Slug != "site" || site.Menu != "hidden" || site.Icon != "mdi-web" ||
		strings.Join(site.ItemKeys(), ",") != presets.MenuModelKey("users") {
		t.Errorf("the workspace: %+v", site)
	}
	// a name refused: none made
	do(ana, create(my, [2]string{"Name", " "}))
	if s.DB.Find(&all); len(all) != 1 {
		t.Errorf("a workspace of no name made")
	}
	// an icon that is no icon's name: refused
	do(ana, create(my, [2]string{"Name", "Bad"}, [2]string{"Icon", "{{ x }}"}))
	if s.DB.Find(&all); len(all) != 1 {
		t.Errorf("a workspace of a bad icon made")
	}

	do(bob, create(my, [2]string{"Name", "Bobs"}))
	if body := do(ana, httptest.NewRequest("GET", my, nil)).Body.String(); strings.Contains(body, "Bobs") || !strings.Contains(body, "Site") {
		t.Errorf("ana's workspaces:\n%.500s", body)
	}

	// in its view: the switcher says it, the menu narrowed — the view's state
	// once (__menuView)
	body := do(ana, httptest.NewRequest("GET", "/admin/@site/my-workspaces", nil)).Body.String()
	for _, want := range []string{"data-workspace-switcher", `data-workspace=&#39;site&#39;`, site.ID.String() + `|hidden`} {
		if !strings.Contains(body, want) {
			t.Errorf("no %s in the view", want)
		}
	}
	// bob's view of the name of ana's: none (the whole menu)
	if body := do(bob, httptest.NewRequest("GET", "/admin/@site/my-workspaces", nil)).Body.String(); strings.Contains(body, site.ID.String()) {
		t.Errorf("bob in ana's view")
	}

	// no default: the home as it is
	if w := do(ana, httptest.NewRequest("GET", "/admin", nil)); w.Code != http.StatusOK {
		t.Errorf("the home of none: %d %s", w.Code, w.Header().Get("Location"))
	}
	// the dialog of the defaults, then saved: of any device, this browser
	ev := func(id string, q ...string) *http.Request {
		mb := multipartestutils.NewMultipartBuilder().PageURL("/admin/@site/my-workspaces").EventFunc(id)
		for i := 0; i+1 < len(q); i += 2 {
			mb = mb.Query(q[i], q[i+1])
		}
		return mb.BuildEventFuncRequest()
	}
	if body := do(ana, ev(DefaultsEvent, "ws", "site")).Body.String(); !strings.Contains(body, "data-workspace-save-defaults") {
		t.Errorf("the dialog: %.500s", body)
	}
	w = do(ana, ev(SaveDefaultsEvent, "ws", "site", "devices", anyDevice, "browser", "1"))
	if devs, _ := s.DefaultsOf(ana, site.ID); len(devs) != 1 || devs[0] != DeviceAny {
		t.Errorf("the defaults: %v %.300s", devs, w.Body.String())
	}
	if c := w.Result().Cookies(); len(c) != 1 || c[0].Name != BrowserCookie || c[0].Value != "site" {
		t.Errorf("the cookie of this browser: %v", c)
	}
	home := do(ana, httptest.NewRequest("GET", "/admin", nil))
	if loc := home.Header().Get("Location"); home.Code != http.StatusFound || loc != "/admin/@site" {
		t.Errorf("the home: %d %q", home.Code, loc)
	}
	// bob's not of ana's
	if loc := do(bob, httptest.NewRequest("GET", "/admin", nil)).Header().Get("Location"); loc != "" {
		t.Errorf("bob's home: %q", loc)
	}
	// the admin whole of any device: the default undone
	do(ana, ev(SaveDefaultsEvent, "ws", AdminName, "devices", anyDevice))
	if devs, _ := s.DefaultsOf(ana, site.ID); len(devs) != 0 {
		t.Errorf("the defaults of the admin whole: %v", devs)
	}
	// unknown: refused
	do(bob, ev(SaveDefaultsEvent, "ws", "site", "devices", anyDevice))
	var n int64
	s.DB.Model(&WorkspaceDefault{}).Where("owner_id = ?", bob).Count(&n)
	if n != 0 {
		t.Errorf("bob's default of ana's workspace")
	}
}

// The workspaces of groups: its groups, where it is their default; its
// members see it, the others not; deleted, its groups and defaults with it.
func TestGroupWorkspaces(t *testing.T) {
	s, p, do := wsApp(t)
	ana, bob := uuid.New(), uuid.New()
	editors, _ := user.CreateGroup(s.DB, "Editors", "")
	_ = user.AddMember(s.DB, editors.ID, ana, "test")
	href := p.GetModelByID(GroupsModelID).Info().ListingHref()

	w := do(ana, create(href, [2]string{"Name", "Review"}, [2]string{"Groups[0]", editors.ID.String()},
		[2]string{"DefaultFor[0]", DevicePhone}))
	var all []*Workspace
	s.DB.Find(&all)
	if len(all) != 1 || !all[0].OfGroups() || all[0].Slug != "review" {
		t.Fatalf("workspaces: %+v\n%.500s", all, w.Body.String())
	}
	review := all[0]
	if got, _ := s.ByName(ana, "review"); got == nil {
		t.Error("ana does not see the editors' review")
	}
	if got, _ := s.ByName(bob, "review"); got != nil {
		t.Error("bob sees the editors' review")
	}
	phone := httptest.NewRequest("GET", "/admin", nil)
	phone.Header.Set("Sec-CH-UA-Mobile", "?1")
	if got, _ := s.DefaultOf(phone, ana); got == nil || got.ID != review.ID {
		t.Errorf("the default of the editors on the phone: %v", got)
	}
	if got, _ := s.DefaultOf(httptest.NewRequest("GET", "/admin", nil), ana); got != nil {
		t.Errorf("the default of the editors on a computer: %v", got)
	}

	// deleted: its groups and defaults with it
	mb := multipartestutils.NewMultipartBuilder().PageURL(href).EventFunc(actions.DoDelete).Query("id", review.ID.String())
	if body := do(ana, mb.BuildEventFuncRequest()).Body.String(); !strings.Contains(body, switcherPortal) {
		t.Errorf("the switcher not updated on the delete: %.500s", body)
	}
	var n int64
	s.DB.Model(&WorkspaceGroup{}).Count(&n)
	var d int64
	s.DB.Model(&WorkspaceDefault{}).Count(&d)
	if n != 0 || d != 0 {
		t.Errorf("after the delete: %d groups, %d defaults", n, d)
	}
}

// The choices of a workspace: the items of a key (a record's out), the
// pages of an address titled by the way to them.
func TestChoices(t *testing.T) {
	nodes := []*presets.MenuNode{
		{Title: "Content", Key: presets.MenuGroupKey("Content"), Children: []*presets.MenuNode{
			{Title: "Posts", Key: presets.MenuModelKey("posts"), Props: map[string]any{"href": "/admin/posts"},
				Children: []*presets.MenuNode{{Title: "a record", Props: map[string]any{"href": "/admin/posts/1"}}}},
		}},
		{Title: "Org", Props: map[string]any{"href": "/admin/orgs/1"}},
	}
	items := itemChoices(nodes)
	if len(items) != 1 || items[0].Key != presets.MenuGroupKey("Content") || len(items[0].Children) != 1 ||
		len(items[0].Children[0].Children) != 0 {
		t.Errorf("items: %+v", items)
	}
	homes := homeChoices(nodes, "")
	if len(homes) != 1 || homes[0].Text != "Content › Posts" || homes[0].Value != "/admin/posts" {
		t.Errorf("homes: %+v", homes)
	}
}
