package directories

import (
	"errors"
	"strings"
	"testing"

	"github.com/go-rvq/rvq/x/dbtest"
	"github.com/google/uuid"
)

// testStore is a store of a database of the test's own (dbtest.Open:
// SQLite, or PostgreSQL of RVQ_TEST_DB).
func testStore(t *testing.T) *Store {
	t.Helper()
	db := dbtest.Open(t)
	if err := AutoMigrate(db); err != nil {
		t.Fatal(err)
	}
	Register(Space{Name: "books", Models: []string{"books"}})
	return &Store{DB: db}
}

func names(ds []*Directory) string {
	var out []string
	for _, d := range ds {
		out = append(out, d.Name)
	}
	return strings.Join(out, ",")
}

// A tree of a user: directories made under others (a parent of another's
// tree, a name empty: refused), renamed, moved — never under itself or one
// of its own —; its children in order, its path.
func TestTree(t *testing.T) {
	s := testStore(t)
	ana, bia := uuid.New(), uuid.New()
	k := Key{Space: "books", Owner: ana}
	teo, err := s.Create(k, uuid.Nil, "Teologia", ana)
	if err != nil {
		t.Fatal(err)
	}
	sis, _ := s.Create(k, teo.ID, "Sistemática", ana)
	bib, _ := s.Create(k, sis.ID, "Bibliologia", ana)
	ras, _ := s.Create(k, uuid.Nil, "Rascunhos", ana)
	if _, err := s.Create(Key{Space: "books", Owner: bia}, teo.ID, "De bia", bia); !errors.Is(err, ErrNotFound) {
		t.Errorf("a parent of another's tree: %v", err)
	}
	if _, err := s.Create(k, uuid.Nil, "  ", ana); !errors.Is(err, ErrName) {
		t.Errorf("a name empty: %v", err)
	}
	if _, err := s.Create(Key{Space: "none", Owner: ana}, uuid.Nil, "X", ana); !errors.Is(err, ErrSpace) {
		t.Errorf("a space not registered: %v", err)
	}
	if roots, _ := s.Children(k, uuid.Nil); names(roots) != "Teologia,Rascunhos" {
		t.Errorf("the roots: %s", names(roots))
	}
	if p, _ := s.Path(k, bib.ID); names(p) != "Teologia,Sistemática,Bibliologia" {
		t.Errorf("the path: %s", names(p))
	}
	if err := s.Rename(k, ras.ID, "Ideias"); err != nil {
		t.Fatal(err)
	}
	if err := s.Move(k, teo.ID, bib.ID, -1); !errors.Is(err, ErrCycle) {
		t.Errorf("under one of its own: %v", err)
	}
	if err := s.Move(k, sis.ID, ras.ID, -1); err != nil {
		t.Fatal(err)
	}
	if p, _ := s.Path(k, bib.ID); names(p) != "Ideias,Sistemática,Bibliologia" {
		t.Errorf("moved: %s", names(p))
	}
	if kids, _ := s.Children(k, teo.ID); len(kids) != 0 {
		t.Errorf("Teologia's children: %s", names(kids))
	}
	if err := s.Move(Key{Space: "books", Owner: bia}, sis.ID, uuid.Nil, -1); !errors.Is(err, ErrNotFound) {
		t.Errorf("moved in another's tree: %v", err)
	}
}

// A record: one place in each tree (placed again, moved there), the trees
// apart (bia's place never ana's); a model not of the space refused; out of
// a tree, at its root. The records under a directory (its subtree).
func TestPlaces(t *testing.T) {
	s := testStore(t)
	ana, bia := uuid.New(), uuid.New()
	ka, kb := Key{Space: "books", Owner: ana}, Key{Space: "books", Owner: bia}
	teo, _ := s.Create(ka, uuid.Nil, "Teologia", ana)
	sis, _ := s.Create(ka, teo.ID, "Sistemática", ana)
	rev, _ := s.Create(kb, uuid.Nil, "Revisões", bia)
	if err := s.Place(ka, "books", "b1", teo.ID, ana); err != nil {
		t.Fatal(err)
	}
	if err := s.Place(ka, "books", "b1", sis.ID, ana); err != nil {
		t.Fatal(err)
	}
	_ = s.Place(ka, "books", "b2", teo.ID, ana)
	_ = s.Place(kb, "books", "b1", rev.ID, bia)
	if d, _ := s.PlaceOf(ka, "books", "b1"); d != sis.ID {
		t.Errorf("ana's place: %v", d)
	}
	if d, _ := s.PlaceOf(kb, "books", "b1"); d != rev.ID {
		t.Errorf("bia's place: %v", d)
	}
	if items, _ := s.Items(ka, teo.ID); len(items) != 1 || items[0].RecordID != "b2" {
		t.Errorf("Teologia's items: %+v", items)
	}
	if under, _ := s.RecordsUnder(ka, "books", teo.ID); strings.Join(sorted(under), ",") != "b1,b2" {
		t.Errorf("under Teologia: %v", under)
	}
	if err := s.Place(ka, "other", "x", teo.ID, ana); !errors.Is(err, ErrModel) {
		t.Errorf("a model not of the space: %v", err)
	}
	if err := s.Place(ka, "books", "b3", rev.ID, ana); !errors.Is(err, ErrNotFound) {
		t.Errorf("a directory of another's tree: %v", err)
	}
	_ = s.Unplace(ka, "books", "b1")
	if d, _ := s.PlaceOf(ka, "books", "b1"); d != uuid.Nil {
		t.Errorf("out: %v", d)
	}
}

func sorted(s []string) []string {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j-1] > s[j]; j-- {
			s[j-1], s[j] = s[j], s[j-1]
		}
	}
	return s
}

// Deleted: to the trash with its subdirectories, never a record — the
// records of its subtree up to its parent —; restored under its parent
// (gone: at the root), its subdirectories with it, its records back (one
// moved since, where it is).
func TestDeleteRestore(t *testing.T) {
	s := testStore(t)
	ana := uuid.New()
	k := Key{Space: "books", Owner: ana}
	teo, _ := s.Create(k, uuid.Nil, "Teologia", ana)
	sis, _ := s.Create(k, teo.ID, "Sistemática", ana)
	bib, _ := s.Create(k, sis.ID, "Bibliologia", ana)
	other, _ := s.Create(k, uuid.Nil, "Outro", ana)
	_ = s.Place(k, "books", "b1", sis.ID, ana)
	_ = s.Place(k, "books", "b2", bib.ID, ana)
	_ = s.Place(k, "books", "b3", bib.ID, ana)
	if err := s.Delete(k, sis.ID, nil); err != nil {
		t.Fatal(err)
	}
	if kids, _ := s.Children(k, teo.ID); len(kids) != 0 {
		t.Errorf("deleted: %s", names(kids))
	}
	if _, err := s.Get(k, bib.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("its subdirectory: %v", err)
	}
	for _, r := range []string{"b1", "b2", "b3"} {
		if d, _ := s.PlaceOf(k, "books", r); d != teo.ID {
			t.Errorf("%s up to Teologia: %v", r, d)
		}
	}
	if tr, _ := s.Trash(k); names(tr) != "Sistemática" {
		t.Errorf("the trash: %s", names(tr))
	}
	// b3 moved since: where it is
	_ = s.Place(k, "books", "b3", other.ID, ana)
	if err := s.Restore(k, sis.ID); err != nil {
		t.Fatal(err)
	}
	if p, _ := s.Path(k, bib.ID); names(p) != "Teologia,Sistemática,Bibliologia" {
		t.Errorf("restored: %s", names(p))
	}
	got := map[string]uuid.UUID{}
	for _, r := range []string{"b1", "b2", "b3"} {
		got[r], _ = s.PlaceOf(k, "books", r)
	}
	if got["b1"] != sis.ID || got["b2"] != bib.ID || got["b3"] != other.ID {
		t.Errorf("its records back: %v", got)
	}
	if tr, _ := s.Trash(k); len(tr) != 0 {
		t.Errorf("the trash after: %s", names(tr))
	}
	// its parent gone: at the root
	_ = s.Delete(k, sis.ID, nil)
	_ = s.Delete(k, teo.ID, nil)
	if err := s.Restore(k, sis.ID); err != nil {
		t.Fatal(err)
	}
	if roots, _ := s.Children(k, uuid.Nil); names(roots) != "Outro,Sistemática" {
		t.Errorf("at the root: %s", names(roots))
	}
	if p, _ := s.Path(k, bib.ID); names(p) != "Sistemática,Bibliologia" {
		t.Errorf("its subdirectory with it: %s", names(p))
	}
}

// A link to a directory of another's tree: one in the tree (moved when put
// again), never to one of the tree itself; the name a user gives a
// directory, the user's alone (the original, everyone else's).
func TestLinksNames(t *testing.T) {
	s := testStore(t)
	ana, bia := uuid.New(), uuid.New()
	ka, kb := Key{Space: "books", Owner: ana}, Key{Space: "books", Owner: bia}
	teo, _ := s.Create(ka, uuid.Nil, "Teologia", ana)
	cur, _ := s.Create(kb, uuid.Nil, "Cursos", bia)
	if err := s.Link(kb, cur.ID, teo.ID, bia); err != nil {
		t.Fatal(err)
	}
	if err := s.Link(kb, uuid.Nil, teo.ID, bia); err != nil {
		t.Fatal(err)
	}
	if items, _ := s.Items(kb, uuid.Nil); len(items) != 1 || !items[0].IsLink() || items[0].RecordID != teo.ID.String() {
		t.Errorf("one link, moved: %+v", items)
	}
	if err := s.Link(ka, uuid.Nil, teo.ID, ana); !errors.Is(err, ErrOwnLink) {
		t.Errorf("a link of the tree itself: %v", err)
	}
	if err := s.SetName(bia, teo.ID, "Teo da Ana"); err != nil {
		t.Fatal(err)
	}
	nb, _ := s.NamesOf(bia, []*Directory{teo})
	na, _ := s.NamesOf(ana, []*Directory{teo})
	if nb[teo.ID] != "Teo da Ana" || na[teo.ID] != "Teologia" {
		t.Errorf("the names: bia %q, ana %q", nb[teo.ID], na[teo.ID])
	}
	if d, _ := s.Get(ka, teo.ID); d.Name != "Teologia" {
		t.Errorf("the original: %q", d.Name)
	}
	_ = s.SetName(bia, teo.ID, "")
	if nb, _ = s.NamesOf(bia, []*Directory{teo}); nb[teo.ID] != "Teologia" {
		t.Errorf("the original again: %q", nb[teo.ID])
	}
	_ = s.Unlink(kb, teo.ID)
	if items, _ := s.Items(kb, uuid.Nil); len(items) != 0 {
		t.Errorf("unlinked: %+v", items)
	}
}
