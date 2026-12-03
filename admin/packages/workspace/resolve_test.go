package workspace

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/admin/packages/user"
	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func testStore(t *testing.T) *Store {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		t.Fatal(err)
	}
	if err := user.AutoMigrateGroups(db); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	return &Store{DB: db}
}

func (s *Store) mustCreate(t *testing.T, w *Workspace, groups ...uuid.UUID) *Workspace {
	t.Helper()
	slug, err := s.UniqueSlug(w)
	if err != nil {
		t.Fatal(err)
	}
	w.Slug = slug
	if err := s.DB.Create(w).Error; err != nil {
		t.Fatal(err)
	}
	for _, g := range groups {
		if err := s.DB.Create(&WorkspaceGroup{WorkspaceID: w.ID, GroupID: g}).Error; err != nil {
			t.Fatal(err)
		}
	}
	return w
}

func slugs(ws []*Workspace) (out []string) {
	for _, w := range ws {
		out = append(out, w.Slug)
	}
	return
}

// The name of a workspace in the address: its letters and digits, no
// accents, hyphens between; never "admin", never empty.
func TestSlugOf(t *testing.T) {
	for name, want := range map[string]string{
		"Site":                "site",
		"Revisão de Conteúdo": "revisao-de-conteudo",
		"  --Ação!! ":         "acao",
		"Admin":               "admin-2",
		"???":                 "espaco",
	} {
		if got := SlugOf(name); got != want {
			t.Errorf("%q: %q, want %q", name, got, want)
		}
	}
}

// The workspaces a user sees: theirs, then the ones of their groups; by
// name, theirs before a group's of the same; the slug unique among its
// owner's (-2…).
func TestVisibleAndByName(t *testing.T) {
	s := testStore(t)
	alice, bob := uuid.New(), uuid.New()
	editors, _ := user.CreateGroup(s.DB, "Editors", "")
	_ = user.AddMember(s.DB, editors.ID, alice, "test")

	mine := s.mustCreate(t, &Workspace{Name: "Site", OwnerID: model.UUID(alice)})
	again := s.mustCreate(t, &Workspace{Name: "Site", OwnerID: model.UUID(alice)})
	if again.Slug != "site-2" {
		t.Errorf("the second Site of alice: %q", again.Slug)
	}
	shared := s.mustCreate(t, &Workspace{Name: "Site"}, editors.ID)
	review := s.mustCreate(t, &Workspace{Name: "Review"}, editors.ID)
	s.mustCreate(t, &Workspace{Name: "Bob's", OwnerID: model.UUID(bob)})

	all, err := s.Visible(alice)
	if err != nil {
		t.Fatal(err)
	}
	if got := slugs(all); len(got) != 4 || got[0] != "site" || got[1] != "site-2" {
		t.Errorf("alice sees %v", got)
	}
	if w, _ := s.ByName(alice, "site"); w == nil || w.ID != mine.ID {
		t.Errorf("site: theirs first, got %v", w)
	}
	if w, _ := s.ByName(alice, "review"); w == nil || w.ID != review.ID {
		t.Errorf("review: the group's, got %v", w)
	}
	if w, _ := s.ByName(bob, "review"); w != nil {
		t.Errorf("bob sees the editors' review")
	}
	if w, _ := s.ByID(bob, shared.ID); w != nil {
		t.Errorf("bob sees the editors' site by its id")
	}
}

// The kind of device: the Client Hints, else the User-Agent.
func TestDeviceKind(t *testing.T) {
	r := func(h map[string]string) *http.Request {
		r := httptest.NewRequest("GET", "/admin", nil)
		for k, v := range h {
			r.Header.Set(k, v)
		}
		return r
	}
	for name, c := range map[string]struct {
		h    map[string]string
		want string
	}{
		"hint mobile":      {map[string]string{"Sec-CH-UA-Mobile": "?1"}, DevicePhone},
		"form factor":      {map[string]string{"Sec-CH-UA-Form-Factors": `"Tablet"`}, DeviceTablet},
		"an iPhone":        {map[string]string{"User-Agent": "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0) Mobile/15E148"}, DevicePhone},
		"an Android tab":   {map[string]string{"User-Agent": "Mozilla/5.0 (Linux; Android 14; SM-X710)"}, DeviceTablet},
		"an Android phone": {map[string]string{"User-Agent": "Mozilla/5.0 (Linux; Android 14; Pixel 8) Mobile Safari"}, DevicePhone},
		"a desktop":        {map[string]string{"User-Agent": "Mozilla/5.0 (X11; Linux x86_64) Chrome/130"}, DeviceComputer},
	} {
		if got := DeviceKind(r(c.h)); got != c.want {
			t.Errorf("%s: %s, want %s", name, got, c.want)
		}
	}
}

// Where a user begins: this browser's, the user's of the device, the
// user's of any, the first of their groups that has one (its device's, then
// any), a default the user sees no more skipped; none: nil.
func TestDefaultOf(t *testing.T) {
	s := testStore(t)
	alice := uuid.New()
	first, _ := user.CreateGroup(s.DB, "First", "")
	second, _ := user.CreateGroup(s.DB, "Second", "")
	_ = user.AddMember(s.DB, first.ID, alice, "test")
	_ = user.AddMember(s.DB, second.ID, alice, "test")
	_ = user.SetGroupPositions(s.DB, alice, []uuid.UUID{first.ID, second.ID})

	a := s.mustCreate(t, &Workspace{Name: "A", OwnerID: model.UUID(alice)})
	b := s.mustCreate(t, &Workspace{Name: "B", OwnerID: model.UUID(alice)})
	g1 := s.mustCreate(t, &Workspace{Name: "G1"}, first.ID)
	g2 := s.mustCreate(t, &Workspace{Name: "G2"}, second.ID)
	gone := s.mustCreate(t, &Workspace{Name: "Gone"}) // of no group alice is in

	phone := func() *http.Request {
		r := httptest.NewRequest("GET", "/admin", nil)
		r.Header.Set("Sec-CH-UA-Mobile", "?1")
		return r
	}
	desk := func() *http.Request { return httptest.NewRequest("GET", "/admin", nil) }
	got := func(r *http.Request) string {
		w, err := s.DefaultOf(r, alice)
		if err != nil {
			t.Fatal(err)
		}
		if w == nil {
			return ""
		}
		return w.Slug
	}

	if g := got(desk()); g != "" {
		t.Errorf("none: %q", g)
	}
	must(t, s.SetDefault(OwnerGroup, second.ID, DeviceAny, g2))
	if g := got(desk()); g != "g2" {
		t.Errorf("a group's: %q", g)
	}
	must(t, s.SetDefault(OwnerGroup, first.ID, DeviceAny, g1))
	if g := got(desk()); g != "g1" {
		t.Errorf("the first group's: %q", g)
	}
	must(t, s.SetDefault(OwnerGroup, second.ID, DevicePhone, g2))
	if g := got(phone()); g != "g1" {
		t.Errorf("the first group's of any before the second's of the device: %q", g)
	}
	must(t, s.SetDefault(OwnerUser, alice, DeviceAny, a))
	if g := got(desk()); g != "a" {
		t.Errorf("the user's: %q", g)
	}
	must(t, s.SetDefault(OwnerUser, alice, DevicePhone, b))
	if g := got(phone()); g != "b" {
		t.Errorf("the user's of the phone: %q", g)
	}
	if g := got(desk()); g != "a" {
		t.Errorf("the user's of any, on a desk: %q", g)
	}
	r := desk()
	r.AddCookie(&http.Cookie{Name: BrowserCookie, Value: "g2"})
	if g := got(r); g != "g2" {
		t.Errorf("this browser's: %q", g)
	}
	r = desk()
	r.AddCookie(&http.Cookie{Name: BrowserCookie, Value: AdminName})
	if g := got(r); g != "" {
		t.Errorf("this browser's, the admin whole: %q", g)
	}
	// one the user sees no more: skipped
	must(t, s.SetDefault(OwnerUser, alice, DeviceAny, gone))
	if g := got(desk()); g != "g1" {
		t.Errorf("a default not seen skipped: %q", g)
	}
	// undone
	must(t, s.SetDefault(OwnerUser, alice, DevicePhone, nil))
	if devs, _ := s.DefaultsOf(alice, b.ID); len(devs) != 0 {
		t.Errorf("undone: %v", devs)
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// A workspace of the application (System): every user sees it — after
// theirs —, by its name too; its id of its slug, the same at every start;
// none of a user named as it (its slug taken).
func TestSystem(t *testing.T) {
	s := testStore(t)
	w := s.System(Workspace{Name: "Tarefas", Menu: "hidden", Home: "/admin/tasks"})
	if w.Slug != "tarefas" || !w.System || w.ID != uuid.NewSHA1(systemNS, []byte("tarefas")) {
		t.Fatalf("registered: %+v", w)
	}
	ana, bob := uuid.New(), uuid.New()
	for _, u := range []uuid.UUID{ana, bob} {
		got, err := s.ByName(u, "tarefas")
		if err != nil || got == nil || got.ID != w.ID || got.Home != "/admin/tasks" {
			t.Errorf("seen by %s: %+v %v", u, got, err)
		}
	}
	own := s.mustCreate(t, &Workspace{Name: "Tarefas", OwnerID: model.UUID(ana)})
	if own.Slug == "tarefas" {
		t.Error("a user's took the slug of the application's")
	}
	all, _ := s.Visible(ana)
	if len(all) != 2 || all[0].ID != own.ID || all[1].ID != w.ID {
		t.Errorf("ana's, then the application's: %+v", all)
	}
}
