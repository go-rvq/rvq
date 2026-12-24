package directories

import (
	"slices"
	"testing"

	"github.com/go-rvq/rvq/admin/packages/shared"

	"github.com/google/uuid"
)

func entryNames(es []Entry) []string {
	var out []string
	for _, e := range es {
		out = append(out, e.Name)
	}
	return out
}

func crumbs(cs []Crumb) []string {
	var out []string
	for _, c := range cs {
		out = append(out, c.Name)
	}
	return out
}

// A level of the navigator: the root of the user's tree, its directories
// (counts, shared), the ones shared with them (not linked yet), a link of
// theirs among their directories, the way to another's directory under the
// place of their link; what they may do there.
func TestLevels(t *testing.T) {
	ana, bia := uuid.New(), uuid.New()
	f := newShareFixture(t, ana, bia)
	ka, kb := Key{Space: "books", Owner: ana}, Key{Space: "books", Owner: bia}
	f.db.Create(&book{ID: "b1", OwnerID: ana.String()})
	teo, _ := f.st.Create(ka, uuid.Nil, "Teologia", ana)
	sis, _ := f.st.Create(ka, teo.ID, "Sistemática", ana)
	_ = f.st.Place(ka, "books", "b1", teo.ID, ana)
	cur, _ := f.st.Create(kb, uuid.Nil, "Cursos", bia)
	f.grant(Resource, teo.ID.String(), bia, RoleReader, ana)

	l, err := f.acc.LevelOf(f.ctx, ana, "books", uuid.Nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := entryNames(l.Dirs); !slices.Equal(got, []string{"Teologia"}) || l.Dirs[0].Count != 2 || !l.Dirs[0].Shared || len(l.Shared) != 0 {
		t.Errorf("ana's root: %v %+v, shared %v", got, l.Dirs, entryNames(l.Shared))
	}
	// bia: Teologia shared with her, not linked yet
	l, _ = f.acc.LevelOf(f.ctx, bia, "books", uuid.Nil)
	if !slices.Equal(entryNames(l.Dirs), []string{"Cursos"}) || !slices.Equal(entryNames(l.Shared), []string{"Teologia"}) {
		t.Errorf("bia's root: %v, shared %v", entryNames(l.Dirs), entryNames(l.Shared))
	}
	if e := l.Shared[0]; e.Owned || e.Organize || e.Share {
		t.Errorf("a reader's: %+v", e)
	}
	// linked in Cursos (and named apart): among her directories there, no
	// more in the shared
	if err := f.acc.LinkDir(f.ctx, bia, "books", teo.ID, cur.ID); err != nil {
		t.Fatal(err)
	}
	_ = f.acc.RenameDir(f.ctx, bia, "books", teo.ID, "Da Ana")
	l, _ = f.acc.LevelOf(f.ctx, bia, "books", uuid.Nil)
	if len(l.Shared) != 0 {
		t.Errorf("linked, still shared: %v", entryNames(l.Shared))
	}
	l, _ = f.acc.LevelOf(f.ctx, bia, "books", cur.ID)
	if len(l.Dirs) != 1 || !l.Dirs[0].Link || l.Dirs[0].Name != "Da Ana" || l.Dirs[0].Original != "Teologia" {
		t.Errorf("in Cursos: %+v", l.Dirs)
	}
	if f.dir(teo.ID).Name != "Teologia" {
		t.Error("the original renamed by another")
	}
	// in ana's subdirectory: the way under her link, a reader's
	l, err = f.acc.LevelOf(f.ctx, bia, "books", sis.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got := crumbs(l.Path); !slices.Equal(got, []string{"", "Cursos", "Da Ana", "Sistemática"}) || l.Owned || l.Organize {
		t.Errorf("the way: %v, owned %v organize %v", got, l.Owned, l.Organize)
	}
	// the way to a record's place: ana's b1 in Teologia; none in bia's tree
	if p, _ := f.acc.PathOf(f.ctx, ana, "books", "books", "b1"); !slices.Equal(crumbs(p), []string{"", "Teologia"}) {
		t.Errorf("the way to b1: %v", crumbs(p))
	}
	if p, _ := f.acc.PathOf(f.ctx, bia, "books", "books", "b1"); p != nil {
		t.Errorf("b1 in bia's tree: %v", crumbs(p))
	}
	// a subdirectory taken out of what bia reaches (None): not shown
	dog, _ := f.st.Create(ka, teo.ID, "Dogmática", ana)
	f.grant(Resource, dog.ID.String(), bia, shared.RoleNone, ana)
	l, _ = f.acc.LevelOf(f.ctx, bia, "books", teo.ID)
	if got := entryNames(l.Dirs); !slices.Equal(got, []string{"Sistemática"}) {
		t.Errorf("in Teologia, bia sees: %v", got)
	}
	// another's not shared: not reached
	ras, _ := f.st.Create(ka, uuid.Nil, "Rascunhos", ana)
	if _, err := f.acc.LevelOf(f.ctx, bia, "books", ras.ID); err != ErrNotFound {
		t.Errorf("not shared: %v", err)
	}
}

// What a user does by the rules: a reader neither makes nor moves in
// another's directory; an editor makes there (the owner's, they its
// author), moves records and directories within it, never out of it nor
// deletes it; a link removed, the directory stays; the targets of a move,
// never into itself.
func TestOps(t *testing.T) {
	ana, bia, caio := uuid.New(), uuid.New(), uuid.New()
	f := newShareFixture(t, ana, bia, caio)
	ka, kb := Key{Space: "books", Owner: ana}, Key{Space: "books", Owner: bia}
	f.db.Create(&book{ID: "b1", OwnerID: ana.String()})
	teo, _ := f.st.Create(ka, uuid.Nil, "Teologia", ana)
	sis, _ := f.st.Create(ka, teo.ID, "Sistemática", ana)
	f.grant(Resource, teo.ID.String(), caio, RoleReader, ana)
	f.grant(Resource, teo.ID.String(), bia, RoleEditor, ana)

	if _, err := f.acc.NewDir(f.ctx, caio, "books", teo.ID, "X"); err != ErrOrganize {
		t.Errorf("a reader makes: %v", err)
	}
	d, err := f.acc.NewDir(f.ctx, bia, "books", teo.ID, "Dogmática")
	if err != nil {
		t.Fatal(err)
	}
	if d.OwnerID.UUID() != ana || d.CreatedByID.UUID() != bia || d.Tree != ka.String() {
		t.Errorf("made in another's: owner %v author %v tree %q", d.OwnerID, d.CreatedByID, d.Tree)
	}
	// a directory moved by an editor: others may reach it under another
	// parent — a manager's only
	if err := f.acc.MoveDir(f.ctx, bia, "books", d.ID, sis.ID); err != ErrOrganize {
		t.Errorf("an editor moves a directory: %v", err)
	}
	f.grant(Resource, d.ID.String(), bia, RoleManager, ana)
	if err := f.acc.MoveDir(f.ctx, bia, "books", d.ID, sis.ID); err != nil {
		t.Errorf("a manager of it, within: %v", err)
	}
	if err := f.acc.MoveDir(f.ctx, bia, "books", sis.ID, uuid.Nil); err != ErrOrganize {
		t.Errorf("out of it: %v", err)
	}
	if err := f.acc.MoveDir(f.ctx, ana, "books", teo.ID, sis.ID); err != ErrCycle {
		t.Errorf("into itself: %v", err)
	}
	if err := f.acc.DeleteDir(f.ctx, bia, "books", sis.ID); err != ErrOrganize {
		t.Errorf("another's deleted: %v", err)
	}
	// records: ana's b1 (in Teologia: bia, its editor, reaches it) moved by
	// bia to another directory — who reaches it there, maybe others —: who
	// may share it only
	_ = f.st.Place(ka, "books", "b1", teo.ID, ana)
	if err := f.acc.MoveRecords(f.ctx, bia, "books", "books", []string{"b1"}, sis.ID); err != ErrRecord {
		t.Errorf("moved by who may not share it: %v", err)
	}
	f.grant("books", "b1", bia, "Gestor", ana)
	if err := f.acc.MoveRecords(f.ctx, bia, "books", "books", []string{"b1"}, sis.ID); err != nil {
		t.Fatal(err)
	}
	if p, _ := f.st.PlaceOf(ka, "books", "b1"); p != sis.ID {
		t.Errorf("b1 at %v", p)
	}
	// a record of ana's bia reads (not shares), from out of the tree: refused
	f.db.Create(&book{ID: "r1", OwnerID: ana.String()})
	f.grant("books", "r1", bia, "Leitor", ana)
	if err := f.acc.MoveRecords(f.ctx, bia, "books", "books", []string{"r1"}, sis.ID); err != ErrRecord {
		t.Errorf("brought in by a reader of it: %v", err)
	}
	f.db.Create(&book{ID: "x1", OwnerID: uuid.NewString()})
	if err := f.acc.MoveRecords(f.ctx, bia, "books", "books", []string{"x1"}, sis.ID); err != ErrRecord {
		t.Errorf("a record not reached: %v", err)
	}
	// the targets: of ana's tree, organized by bia; Teologia moved, not
	// into itself
	ts, _ := f.acc.Targets(f.ctx, ana, "books", uuid.Nil, teo.ID)
	if len(ts) != 1 || ts[0].ID != uuid.Nil {
		t.Errorf("targets of Teologia: %+v", ts)
	}
	ts, _ = f.acc.Targets(f.ctx, bia, "books", teo.ID, uuid.Nil)
	if len(ts) != 3 || ts[0].ID != teo.ID {
		t.Errorf("bia's targets in ana's tree: %+v", ts)
	}
	// a link: moved in bia's tree, removed (the directory stays)
	cur, _ := f.st.Create(kb, uuid.Nil, "Cursos", bia)
	if err := f.acc.LinkDir(f.ctx, bia, "books", teo.ID, uuid.Nil); err != nil {
		t.Fatal(err)
	}
	if err := f.acc.MoveDir(f.ctx, bia, "books", teo.ID, cur.ID); err != nil {
		t.Fatal(err)
	}
	if p, _ := f.st.PlaceOf(kb, LinkModel, teo.ID.String()); p != cur.ID {
		t.Errorf("the link at %v", p)
	}
	if err := f.acc.DeleteDir(f.ctx, bia, "books", teo.ID); err != nil {
		t.Fatal(err)
	}
	if ok, _ := f.acc.linkOf(f.ctx, kb, teo.ID); ok || f.dir(teo.ID).DeletedAt.Valid {
		t.Error("the link removed, the directory deleted")
	}
	// the owner deletes: to the trash
	if err := f.acc.DeleteDir(f.ctx, ana, "books", sis.ID); err != nil {
		t.Fatal(err)
	}
	if tr, _ := f.st.Trash(ka); len(tr) != 1 || tr[0].ID != sis.ID {
		t.Errorf("the trash: %v", tr)
	}
}
