package directories

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/go-rvq/rvq/admin/packages/shared"
	"github.com/go-rvq/rvq/admin/packages/shared/sharedtest"
	"github.com/go-rvq/rvq/x/nestedset"
	"github.com/google/uuid"
)

// transfer asks the directory id of from for to by mode (keep: the role the
// former keeps; "" none), confirms it and accepts it.
func (f *shareFixture) transfer(id uuid.UUID, from, to uuid.UUID, keep, mode string) {
	f.t.Helper()
	if _, err := f.acc.Sharing.TransferOwner(f.ctx, Resource, id.String(), to.String(), f.roles[Resource][keep], from.String(),
		shared.Origin{}, shared.TransferMode(mode)); err != nil {
		f.t.Fatal(err)
	}
	tok := sharedtest.Token(f.mail.Last().Body())
	if err := f.acc.Sharing.Confirm(f.ctx, tok, from.String(), shared.Origin{}); err != nil {
		f.t.Fatal(err)
	}
	invs, err := f.acc.Sharing.Invites(f.ctx, to.String())
	if err != nil {
		f.t.Fatal(err)
	}
	for _, inv := range invs {
		if err := f.acc.Sharing.Accept(f.ctx, inv.ID, to.String(), shared.Origin{}); err != nil {
			f.t.Fatal(err)
		}
	}
}

// valid says whether the intervals of the tree k are its parents': each
// node within its parent's, the bounds 1..2n each once, the depths.
func (f *shareFixture) valid(k Key) error {
	ns, err := tree.All(f.db, k.String())
	if err != nil {
		return err
	}
	by := map[string]nestedset.Node{}
	seen := map[int]bool{}
	for _, n := range ns {
		by[n.ID] = n
		seen[n.Left], seen[n.Right] = true, true
	}
	for i := 1; i <= 2*len(ns); i++ {
		if !seen[i] {
			return fmt.Errorf("bound %d missing", i)
		}
	}
	for _, n := range ns {
		if n.Parent == "" {
			if n.Depth != 0 {
				return fmt.Errorf("%s: a root at depth %d", n.ID, n.Depth)
			}
			continue
		}
		p, ok := by[n.Parent]
		if !ok || n.Left <= p.Left || n.Right >= p.Right || n.Depth != p.Depth+1 {
			return fmt.Errorf("%s: not within its parent %s", n.ID, n.Parent)
		}
	}
	return nil
}

func (f *shareFixture) dir(id uuid.UUID) Directory {
	f.t.Helper()
	var d Directory
	if err := f.db.First(&d, "id = ?", id).Error; err != nil {
		f.t.Fatal(err)
	}
	return d
}

func (f *shareFixture) names(k Key, parent uuid.UUID) []string {
	f.t.Helper()
	ds, err := f.st.Children(k, parent)
	if err != nil {
		f.t.Fatal(err)
	}
	var out []string
	for _, d := range ds {
		out = append(out, d.Name)
	}
	return out
}

func (f *shareFixture) bookOwner(id string) string {
	f.t.Helper()
	var b book
	if err := f.db.First(&b, "id = ?", id).Error; err != nil {
		f.t.Fatal(err)
	}
	return b.OwnerID
}

// A directory made another's, alone: to the new owner's tree with the
// records placed in it (their owners the same), its subdirectories up in
// its place in the former's tree; the former sees it by a link where it was;
// its author and dates never change.
func TestTransferItem(t *testing.T) {
	ana, bia := uuid.New(), uuid.New()
	f := newShareFixture(t, ana, bia)
	ka, kb := Key{Space: "books", Owner: ana}, Key{Space: "books", Owner: bia}
	f.db.Create(&book{ID: "b1", OwnerID: ana.String(), CreatedByID: ana.String()})
	f.db.Create(&book{ID: "b2", OwnerID: ana.String(), CreatedByID: ana.String()})
	teo, _ := f.st.Create(ka, uuid.Nil, "Teologia", ana)
	sis, _ := f.st.Create(ka, teo.ID, "Sistemática", ana)
	_ = f.st.Place(ka, "books", "b1", teo.ID, ana)
	_ = f.st.Place(ka, "books", "b2", sis.ID, ana)
	_, _ = f.st.Create(kb, uuid.Nil, "Minha", bia)
	// bia's own place of b1 (shared with her before) gives way to the one moved
	f.grant("books", "b1", bia, "Leitor", ana)
	_ = f.st.Place(kb, "books", "b1", uuid.Nil, bia)
	before := f.dir(teo.ID)

	f.transfer(teo.ID, ana, bia, RoleReader, TransferItem)

	d := f.dir(teo.ID)
	if d.OwnerID.UUID() != bia || d.Tree != kb.String() || !d.ParentID.IsZero() {
		t.Fatalf("the directory: owner %v tree %q parent %v", d.OwnerID, d.Tree, d.ParentID)
	}
	if d.CreatedByID.UUID() != ana || !d.CreatedAt.Equal(before.CreatedAt) || !d.OwnedAt.After(before.OwnedAt) {
		t.Errorf("author %v, created %v (was %v), owned %v (was %v)", d.CreatedByID, d.CreatedAt, before.CreatedAt, d.OwnedAt, before.OwnedAt)
	}
	if got := f.names(kb, uuid.Nil); !slices.Equal(got, []string{"Minha", "Teologia"}) {
		t.Errorf("bia's roots: %v", got)
	}
	if got := f.names(ka, uuid.Nil); !slices.Equal(got, []string{"Sistemática"}) {
		t.Errorf("ana's roots: %v", got)
	}
	if s := f.dir(sis.ID); s.OwnerID.UUID() != ana || s.Tree != ka.String() {
		t.Errorf("the subdirectory: %v %q", s.OwnerID, s.Tree)
	}
	if p, _ := f.st.PlaceOf(kb, "books", "b1"); p != teo.ID {
		t.Errorf("b1 in bia's tree at %v", p)
	}
	if p, _ := f.st.PlaceOf(kb, "books", "b2"); p != uuid.Nil {
		t.Errorf("b2 went with it: %v", p)
	}
	if f.bookOwner("b1") != ana.String() {
		t.Error("a record's owner changed alone")
	}
	var link Item
	if f.db.Limit(1).Find(&link, "tree = ? AND model = ? AND record_id = ?", ka.String(), LinkModel, teo.ID.String()).RowsAffected == 0 {
		t.Error("no link of the former owner")
	}
	if on, _ := f.acc.RoleOn(f.ctx, ana, teo.ID); on.Role == nil || on.Role.Name != RoleReader {
		t.Errorf("the former's role: %+v", on)
	}
	if on, _ := f.acc.RoleOn(f.ctx, bia, teo.ID); !on.Owner {
		t.Error("the new owner")
	}
	if err := f.valid(ka); err != nil {
		t.Errorf("ana's tree: %v", err)
	}
	if err := f.valid(kb); err != nil {
		t.Errorf("bia's tree: %v", err)
	}
}

// A directory made another's with all in it: its subdirectories and the
// records the former owned in them the new owner's (another's record, its
// owner the same), a link of the new owner to it no more; the authors never
// change.
func TestTransferRecursive(t *testing.T) {
	ana, bia, caio := uuid.New(), uuid.New(), uuid.New()
	f := newShareFixture(t, ana, bia, caio)
	ka, kb := Key{Space: "books", Owner: ana}, Key{Space: "books", Owner: bia}
	f.db.Create(&book{ID: "b1", OwnerID: ana.String(), CreatedByID: ana.String()})
	f.db.Create(&book{ID: "b2", OwnerID: ana.String(), CreatedByID: caio.String()})
	f.db.Create(&book{ID: "c1", OwnerID: caio.String(), CreatedByID: caio.String()})
	teo, _ := f.st.Create(ka, uuid.Nil, "Teologia", ana)
	sis, _ := f.st.Create(ka, teo.ID, "Sistemática", ana)
	dog, _ := f.st.Create(ka, sis.ID, "Dogmática", caio)
	_ = f.st.Place(ka, "books", "b1", teo.ID, ana)
	_ = f.st.Place(ka, "books", "b2", dog.ID, ana)
	_ = f.st.Place(ka, "books", "c1", sis.ID, ana)
	// bia had it shared and a link to it
	f.grant(Resource, teo.ID.String(), bia, RoleEditor, ana)
	f.grant(Resource, sis.ID.String(), bia, RoleReader, ana)
	if err := f.st.Link(kb, uuid.Nil, teo.ID, bia); err != nil {
		t.Fatal(err)
	}

	f.transfer(teo.ID, ana, bia, "", TransferRecursive)

	for _, id := range []uuid.UUID{teo.ID, sis.ID, dog.ID} {
		if d := f.dir(id); d.OwnerID.UUID() != bia || d.Tree != kb.String() {
			t.Errorf("%s: owner %v tree %q", d.Name, d.OwnerID, d.Tree)
		}
	}
	if d := f.dir(dog.ID); d.CreatedByID.UUID() != caio {
		t.Errorf("the author of Dogmática: %v", d.CreatedByID)
	}
	if got := f.names(kb, sis.ID); !slices.Equal(got, []string{"Dogmática"}) {
		t.Errorf("under Sistemática: %v", got)
	}
	if got := f.names(ka, uuid.Nil); len(got) != 0 {
		t.Errorf("ana's roots: %v", got)
	}
	if f.bookOwner("b1") != bia.String() || f.bookOwner("b2") != bia.String() || f.bookOwner("c1") != caio.String() {
		t.Errorf("owners: b1 %s b2 %s c1 %s", f.bookOwner("b1"), f.bookOwner("b2"), f.bookOwner("c1"))
	}
	if by, _ := f.acc.Sharing.Author(f.ctx, "books", "b2"); by != caio.String() {
		t.Errorf("b2's author: %q", by)
	}
	if p, _ := f.st.PlaceOf(kb, "books", "b2"); p != dog.ID {
		t.Errorf("b2 at %v", p)
	}
	var n int64
	f.db.Model(&Item{}).Where("model = ? AND record_id = ?", LinkModel, teo.ID.String()).Count(&n)
	if n != 0 {
		t.Errorf("links to it: %d (bia's, and none kept by ana)", n)
	}
	f.db.Model(&shared.Access{}).Where("resource = ? AND subject = ?", Resource, shared.UserSubject(bia.String())).Count(&n)
	if n != 0 {
		t.Errorf("bia's accesses left: %d", n)
	}
	var revoked int64
	f.db.Model(&shared.Event{}).Where("resource = ? AND record_id = ? AND event = ?", Resource, sis.ID.String(), shared.EventRevoked).Count(&revoked)
	if revoked != 1 {
		t.Errorf("the revocation of bia's access of Sistemática in the history: %d", revoked)
	}
	if on, _ := f.acc.RoleOn(f.ctx, ana, sis.ID); on.Visible() {
		t.Error("ana kept no role")
	}
	if err := f.valid(kb); err != nil {
		t.Errorf("bia's tree: %v", err)
	}
}

// A record made by an editor in another's directory: of the directory's
// owner, its author who made it (never changed); one who may not organize
// it, refused.
func TestAdopt(t *testing.T) {
	ana, bia, caio := uuid.New(), uuid.New(), uuid.New()
	f := newShareFixture(t, ana, bia, caio)
	ka := Key{Space: "books", Owner: ana}
	teo, _ := f.st.Create(ka, uuid.Nil, "Teologia", ana)
	sis, _ := f.st.Create(ka, teo.ID, "Sistemática", ana)
	f.grant(Resource, teo.ID.String(), bia, RoleEditor, ana)
	f.grant(Resource, teo.ID.String(), caio, RoleReader, ana)
	made := time.Now().Add(-time.Hour).Truncate(time.Second)
	f.db.Create(&book{ID: "n1", OwnerID: bia.String(), CreatedByID: bia.String(), CreatedAt: made})
	f.db.Create(&book{ID: "n2", OwnerID: caio.String(), CreatedByID: caio.String()})

	if err := f.acc.Adopt(f.ctx, bia, sis.ID, "books", "n1", shared.Origin{}); err != nil {
		t.Fatal(err)
	}
	var b book
	f.db.First(&b, "id = ?", "n1")
	if b.OwnerID != ana.String() || b.CreatedByID != bia.String() || !b.CreatedAt.Equal(made) {
		t.Errorf("n1: owner %s author %s made %v", b.OwnerID, b.CreatedByID, b.CreatedAt)
	}
	if p, _ := f.st.PlaceOf(ka, "books", "n1"); p != sis.ID {
		t.Errorf("n1 at %v", p)
	}
	if f.role(bia, "n1") != "Editor" || f.role(ana, "n1") != "owner" {
		t.Errorf("roles: bia %q ana %q", f.role(bia, "n1"), f.role(ana, "n1"))
	}
	// another's record (bia an editor: c9 is caio's), never taken
	f.db.Create(&book{ID: "c9", OwnerID: caio.String(), CreatedByID: caio.String()})
	if err := f.acc.Adopt(f.ctx, bia, sis.ID, "books", "c9", shared.Origin{}); err != ErrNotYours {
		t.Errorf("another's record: %v", err)
	}
	if f.bookOwner("c9") != caio.String() {
		t.Error("c9 taken")
	}
	// the directory owner's record, by an editor: refused (theirs only)
	f.db.Create(&book{ID: "a1", OwnerID: ana.String(), CreatedByID: ana.String()})
	if err := f.acc.Adopt(f.ctx, bia, sis.ID, "books", "a1", shared.Origin{}); err != ErrNotYours {
		t.Errorf("the owner's record by an editor: %v", err)
	}
	if p, _ := f.st.PlaceOf(ka, "books", "a1"); p != uuid.Nil {
		t.Errorf("a1 placed: %v", p)
	}
	if err := f.acc.Adopt(f.ctx, caio, sis.ID, "books", "n2", shared.Origin{}); err != ErrOrganize {
		t.Errorf("a reader: %v", err)
	}
	if f.bookOwner("n2") != caio.String() {
		t.Error("n2 taken")
	}
}
