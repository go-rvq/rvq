package nestedset

import (
	"errors"
	"strings"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type node struct {
	ID       string `gorm:"primaryKey"`
	Scope    string
	ParentID *string
	Lft      int
	Rgt      int
	Depth    int
	Pos      int
	Title    string
}

var tree = Tree{Table: "nodes", Scope: "scope"}

func testDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&node{}); err != nil {
		t.Fatal(err)
	}
	return db
}

// add makes the row id of scope and appends it under parent.
func add(t *testing.T, db *gorm.DB, scope, id, parent string) {
	t.Helper()
	if err := db.Create(&node{ID: id, Scope: scope}).Error; err != nil {
		t.Fatal(err)
	}
	if err := tree.Append(db, scope, id, parent); err != nil {
		t.Fatal(err)
	}
}

// draw is the tree of scope as "a(b,c(d)),e", its intervals checked: each
// node's inside its parent's, its depth its parent's +1.
func draw(t *testing.T, db *gorm.DB, scope string) string {
	t.Helper()
	ns, err := tree.All(db, scope)
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]Node{}
	for _, n := range ns {
		byID[n.ID] = n
	}
	for _, n := range ns {
		if n.Left >= n.Right {
			t.Fatalf("%s: interval %d-%d", n.ID, n.Left, n.Right)
		}
		if n.Parent != "" {
			p := byID[n.Parent]
			if !(p.Left < n.Left && n.Right < p.Right) || n.Depth != p.Depth+1 {
				t.Fatalf("%s outside %s: %+v %+v", n.ID, p.ID, n, p)
			}
		} else if n.Depth != 0 {
			t.Fatalf("root %s at depth %d", n.ID, n.Depth)
		}
	}
	var out func(parent string) string
	out = func(parent string) string {
		var parts []string
		for _, n := range ns {
			if n.Parent == parent {
				s := n.ID
				if sub := out(n.ID); sub != "" {
					s += "(" + sub + ")"
				}
				parts = append(parts, s)
			}
		}
		return strings.Join(parts, ",")
	}
	return out("")
}

func ids(ns []Node) string {
	var out []string
	for _, n := range ns {
		out = append(out, n.ID)
	}
	return strings.Join(out, ",")
}

// Appended, moved, arranged and removed: the intervals always a tree; the
// ancestors and the subtree of a node by them; a node never under itself; a
// node of another tree refused; two trees of a table apart.
func TestTree(t *testing.T) {
	db := testDB(t)
	add(t, db, "s", "a", "")
	add(t, db, "s", "b", "a")
	add(t, db, "s", "c", "a")
	add(t, db, "s", "d", "c")
	add(t, db, "s", "e", "")
	add(t, db, "o", "x", "") // another tree
	if got := draw(t, db, "s"); got != "a(b,c(d)),e" {
		t.Fatalf("appended %s", got)
	}
	if anc, _ := tree.Ancestors(db, "s", "d"); ids(anc) != "a,c" {
		t.Errorf("ancestors of d: %s", ids(anc))
	}
	if anc, _ := tree.Ancestors(db, nil, "d"); ids(anc) != "a,c" {
		t.Errorf("ancestors of d, of its own tree: %s", ids(anc))
	}
	if sub, _ := tree.Subtree(db, "s", "a"); ids(sub) != "a,b,c,d" {
		t.Errorf("subtree of a: %s", ids(sub))
	}
	if ch, _ := tree.Children(db, "s", ""); ids(ch) != "a,e" {
		t.Errorf("roots: %s", ids(ch))
	}

	// c (with d) into e, first
	if err := tree.Move(db, "s", "c", "e", 0); err != nil {
		t.Fatal(err)
	}
	if got := draw(t, db, "s"); got != "a(b),e(c(d))" {
		t.Errorf("moved %s", got)
	}
	// under itself, under its descendant, another tree's: refused
	if err := tree.Move(db, "s", "e", "d", 0); !errors.Is(err, ErrCycle) {
		t.Errorf("under a descendant: %v", err)
	}
	if err := tree.Move(db, "s", "e", "e", 0); !errors.Is(err, ErrCycle) {
		t.Errorf("under itself: %v", err)
	}
	if err := tree.Move(db, "s", "e", "x", 0); !errors.Is(err, ErrNotInTree) {
		t.Errorf("under another tree's: %v", err)
	}
	if got := draw(t, db, "s"); got != "a(b),e(c(d))" {
		t.Errorf("after the refusals %s", got)
	}

	// arranged as a drag leaves it: e first, d to the root, b into d
	err := tree.Arrange(db, "s", []Place{{ID: "e"}, {ID: "c", Parent: "e"}, {ID: "a"}, {ID: "d"}, {ID: "b", Parent: "d"}})
	if err != nil {
		t.Fatal(err)
	}
	if got := draw(t, db, "s"); got != "e(c),a,d(b)" {
		t.Errorf("arranged %s", got)
	}
	if err := tree.Arrange(db, "s", []Place{{ID: "e", Parent: "c"}, {ID: "c", Parent: "e"}}); !errors.Is(err, ErrCycle) {
		t.Errorf("a cycle arranged: %v", err)
	}
	if err := tree.Arrange(db, "s", []Place{{ID: "a"}, {ID: "a", Parent: "e"}}); !errors.Is(err, ErrDuplicate) {
		t.Errorf("a node placed twice: %v", err)
	}
	if err := tree.Arrange(db, "s", []Place{{ID: "x"}}); !errors.Is(err, ErrNotInTree) {
		t.Errorf("another tree's arranged: %v", err)
	}

	// removed: its children up in its place; or with it
	if err := tree.Remove(db, "s", "d", true); err != nil {
		t.Fatal(err)
	}
	db.Delete(&node{ID: "d"})
	if got := draw(t, db, "s"); got != "e(c),a,b" {
		t.Errorf("removed, the children up %s", got)
	}
	if err := tree.Remove(db, "s", "e", false); err != nil {
		t.Fatal(err)
	}
	db.Where("id IN ?", []string{"e", "c"}).Delete(&node{})
	if got := draw(t, db, "s"); got != "a,b" {
		t.Errorf("removed with its subtree %s", got)
	}
	if got := draw(t, db, "o"); got != "x" {
		t.Errorf("the other tree %s", got)
	}
}

// Rebuilt from the parents and an order (a tree of before: parent_id and a
// position): the intervals made; a parent of no row, a root.
func TestRebuild(t *testing.T) {
	db := testDB(t)
	p := func(s string) *string { return &s }
	for _, n := range []node{
		{ID: "g", Scope: "s", Pos: 1},
		{ID: "i1", Scope: "s", ParentID: p("g"), Pos: 2},
		{ID: "i0", Scope: "s", ParentID: p("g"), Pos: 1},
		{ID: "r", Scope: "s", Pos: 0},
		{ID: "lost", Scope: "s", ParentID: p("gone"), Pos: 5},
	} {
		db.Create(&n)
	}
	if err := tree.Rebuild(db, "s", "pos"); err != nil {
		t.Fatal(err)
	}
	if got := draw(t, db, "s"); got != "r,g(i0,i1),lost" {
		t.Errorf("rebuilt %s", got)
	}
}
