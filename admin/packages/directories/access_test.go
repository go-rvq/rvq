package directories

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/go-rvq/rvq/admin/packages/mail-sender/mailtest"
	"github.com/go-rvq/rvq/admin/packages/shared"
	"github.com/go-rvq/rvq/admin/packages/shared/sharedtest"
	"github.com/go-rvq/rvq/x/dbtest"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// book is a record of the tests: of an owner, by its author, shared.
type book struct {
	ID          string `gorm:"primaryKey"`
	OwnerID     string
	CreatedByID string
	CreatedAt   time.Time
}

func (book) TableName() string { return "dirs_test_books" }

type shareFixture struct {
	t     *testing.T
	ctx   context.Context
	db    *gorm.DB
	st    *Store
	acc   *Access
	roles map[string]map[string]uuid.UUID
	mail  *mailtest.Server
}

func newShareFixture(t *testing.T, users ...uuid.UUID) *shareFixture {
	t.Helper()
	db := dbtest.Open(t)
	if sqlDB, err := db.DB(); err == nil && !dbtest.IsPostgres(db) {
		sqlDB.SetMaxOpenConns(1)
	}
	if err := AutoMigrate(db); err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&book{}); err != nil {
		t.Fatal(err)
	}
	us := sharedtest.NewUsers()
	for _, u := range users {
		us.Add(&sharedtest.User{ID: u.String(), Name: u.String()[:4], Email: u.String()[:8] + "@x.test"})
	}
	ms, err := mailtest.Start(mailtest.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ms.Close() })
	sh, err := shared.New(shared.Options{DB: db, Users: us, Sender: ms.Sender(), ConfirmURL: sharedtest.ConfirmURL})
	if err != nil {
		t.Fatal(err)
	}
	sh.Register(shared.Resource{Name: "books", Table: "dirs_test_books", OwnerColumn: "owner_id", ByColumn: "created_by_id"})
	if err := shared.SeedRoles(db, uuid.Nil, "books",
		shared.RoleSeed{Name: "Leitor", Actions: []string{"get"}},
		shared.RoleSeed{Name: "Divulgador", Actions: []string{"get", "!share"}},
		shared.RoleSeed{Name: "Revisor", Actions: []string{"get", "!review"}},
		shared.RoleSeed{Name: "Editor", Actions: []string{"get", "!review", "!edit"}},
		shared.RoleSeed{Name: "Gestor", Actions: []string{"get", "!review", "!edit", "!share"}}); err != nil {
		t.Fatal(err)
	}
	Register(Space{Name: "books", Models: []string{"books"}})
	f := &shareFixture{t: t, ctx: context.Background(), db: db, st: &Store{DB: db}, roles: map[string]map[string]uuid.UUID{}, mail: ms}
	f.acc = &Access{Store: f.st, Sharing: sh}
	if err := f.acc.Install(); err != nil {
		t.Fatal(err)
	}
	for _, res := range []string{"books", Resource} {
		rs, err := shared.RolesOf(db, uuid.Nil, res)
		if err != nil {
			t.Fatal(err)
		}
		f.roles[res] = map[string]uuid.UUID{}
		for _, r := range rs {
			f.roles[res][r.Name] = r.ID
		}
	}
	return f
}

func (f *shareFixture) grant(res, id string, to uuid.UUID, role string, by uuid.UUID) {
	f.t.Helper()
	if err := f.acc.Sharing.Grant(f.ctx, res, id, shared.UserSubject(to.String()), f.roles[res][role], by.String(), shared.Origin{}); err != nil {
		f.t.Fatal(err)
	}
}

func (f *shareFixture) role(u uuid.UUID, id string) string {
	f.t.Helper()
	e, err := f.acc.Sharing.RoleOf(f.ctx, u.String(), "books", id)
	if err != nil {
		f.t.Fatal(err)
	}
	switch {
	case e.Owner:
		return "owner"
	case e.Role == nil || e.Role.None:
		return ""
	}
	return e.Role.Name
}

func (f *shareFixture) reached(u uuid.UUID) []string {
	f.t.Helper()
	ids, err := f.acc.Sharing.AccessibleIDs(f.ctx, u.String(), "books")
	if err != nil {
		f.t.Fatal(err)
	}
	slices.Sort(ids)
	return ids
}

// A directory shared whole: its subdirectories and their records reached
// (by the role of the model the directory's role gives), the ones placed
// later too, a record taken out no more; another's records in it, never
// more than its owner has (the strongest role within both); an access of the
// record itself, stronger, decides; the tops shared listed, the role of a
// subdirectory inherited; a record reached by a directory is not shared on
// by placing it in one's own (no way through another), and two directories
// shared each way never loop.
func TestShareDirectory(t *testing.T) {
	ana, bia, caio, dani := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	f := newShareFixture(t, ana, bia, caio, dani)
	ka, kb := Key{Space: "books", Owner: ana}, Key{Space: "books", Owner: bia}
	for id, owner := range map[string]uuid.UUID{"b1": ana, "b2": ana, "b3": ana, "c1": caio} {
		f.db.Create(&book{ID: id, OwnerID: owner.String()})
	}
	teo, _ := f.st.Create(ka, uuid.Nil, "Teologia", ana)
	sis, _ := f.st.Create(ka, teo.ID, "Sistemática", ana)
	ras, _ := f.st.Create(ka, uuid.Nil, "Rascunhos", ana)
	_ = f.st.Place(ka, "books", "b1", teo.ID, ana)
	_ = f.st.Place(ka, "books", "b2", sis.ID, ana)
	_ = f.st.Place(ka, "books", "b3", ras.ID, ana)
	f.grant(Resource, teo.ID.String(), bia, RoleEditor, ana)

	if r1, r2, r3 := f.role(bia, "b1"), f.role(bia, "b2"), f.role(bia, "b3"); r1 != "Editor" || r2 != "Editor" || r3 != "" {
		t.Errorf("by the directory: b1 %q, b2 %q, b3 %q", r1, r2, r3)
	}
	if got := f.reached(bia); !slices.Equal(got, []string{"b1", "b2"}) {
		t.Errorf("reached: %v", got)
	}
	if on, _ := f.acc.RoleOn(f.ctx, bia, sis.ID); on.Role == nil || on.Role.Name != RoleEditor {
		t.Errorf("its subdirectory: %+v", on)
	}
	if tops, _ := f.acc.Shared(f.ctx, bia, "books"); len(tops) != 1 || tops[0].ID != teo.ID {
		t.Errorf("the tops shared: %+v", tops)
	}
	// the directories reached: the one shared and the ones under it (a tree
	// of the resource itself in the sharing)
	dirs, err := f.acc.Sharing.AccessibleIDs(f.ctx, bia.String(), Resource)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(dirs, teo.ID.String()) || !slices.Contains(dirs, sis.ID.String()) || slices.Contains(dirs, ras.ID.String()) {
		t.Errorf("the directories reached: %v", dirs)
	}
	// a subdirectory taken out (None): it and its records no more
	f.grant(Resource, sis.ID.String(), bia, shared.RoleNone, ana)
	if r := f.role(bia, "b2"); r != "" {
		t.Errorf("b2, its directory taken out: %q", r)
	}
	if dirs, _ := f.acc.Sharing.AccessibleIDs(f.ctx, bia.String(), Resource); slices.Contains(dirs, sis.ID.String()) {
		t.Errorf("a directory taken out reached: %v", dirs)
	}
	if err := f.acc.Sharing.Revoke(f.ctx, Resource, sis.ID.String(), shared.UserSubject(bia.String()), ana.String(), shared.Origin{}); err != nil {
		t.Fatal(err)
	}
	// placed later: reached; taken out: no more
	_ = f.st.Place(ka, "books", "b3", teo.ID, ana)
	_ = f.st.Unplace(ka, "books", "b1")
	if got := f.reached(bia); !slices.Equal(got, []string{"b2", "b3"}) {
		t.Errorf("placed, taken out: %v", got)
	}
	// another's record in it: none when its owner may not share it (ana
	// reads c1); else never more than they have (ana reads and shares c2:
	// bia, an editor of the directory, reads it)
	f.grant("books", "c1", ana, "Leitor", caio)
	_ = f.st.Place(ka, "books", "c1", teo.ID, ana)
	if r := f.role(bia, "c1"); r != "" {
		t.Errorf("c1, ana a reader of it: %q", r)
	}
	f.db.Create(&book{ID: "c2", OwnerID: caio.String()})
	f.grant("books", "c2", ana, "Divulgador", caio)
	_ = f.st.Place(ka, "books", "c2", teo.ID, ana)
	if r := f.role(bia, "c2"); r != "Leitor" {
		t.Errorf("c2, ana its sharer: %q", r)
	}
	// an access of the record itself, stronger, decides
	f.grant("books", "b2", bia, "Gestor", ana)
	if r := f.role(bia, "b2"); r != "Gestor" {
		t.Errorf("b2, bia its manager: %q", r)
	}
	// a reader of the directory: a reader of its records
	f.grant(Resource, teo.ID.String(), dani, RoleReader, ana)
	if r := f.role(dani, "b3"); r != "Leitor" {
		t.Errorf("dani, a reader of the directory: %q", r)
	}
	// not shared on: bia places b3 (reached by ana's directory) in her own,
	// shared with caio
	cur, _ := f.st.Create(kb, uuid.Nil, "Cursos", bia)
	_ = f.st.Place(kb, "books", "b3", cur.ID, bia)
	f.grant(Resource, cur.ID.String(), caio, RoleManager, bia)
	if r := f.role(caio, "b3"); r != "" {
		t.Errorf("shared on through another directory: %q", r)
	}
	// each way shared: no loop
	f.grant(Resource, cur.ID.String(), ana, RoleEditor, bia)
	_ = f.st.Place(kb, "books", "b2", cur.ID, bia)
	if r := f.role(ana, "b2"); r != "owner" {
		t.Errorf("ana's own: %q", r)
	}
	if got := f.reached(caio); slices.Contains(got, "b3") {
		t.Errorf("caio reached: %v", got)
	}
}
