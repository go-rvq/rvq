// Package nestedset keeps trees of records as nested sets (go-rvq/rvq#23):
// each row its parent (Parent), its interval (Left, Right: a node's
// descendants are the rows of an interval inside its own) and its Depth, in
// a table; a Scope column holds several trees (the items of each task, say).
// What is read by them is one query — the ancestors of a node (its
// breadcrumb), its subtree, its children in order —; what changes them —
// appending, moving a node, arranging the whole tree, rebuilding it from the
// parents — makes its scope's intervals again, in the transaction given:
// simple and exact, for trees of hundreds or thousands of nodes.
package nestedset

import (
	"errors"
	"fmt"
	"sort"

	"gorm.io/gorm"
)

// Tree is a table of nested sets: its columns ("id", "parent_id", "lft",
// "rgt", "depth" when empty) and its scope's ("" one tree in the table).
type Tree struct {
	Table                          string
	Scope                          string
	ID, Parent, Left, Right, Depth string
	// Where, when set, is a condition every row read satisfies (the rows not
	// deleted: "deleted_at IS NULL").
	Where string
}

// ErrNotInTree says a node named is not of the tree (the scope).
var ErrNotInTree = errors.New("nestedset: not of the tree")

// ErrCycle says a node was put under itself or one of its descendants.
var ErrCycle = errors.New("nestedset: a node under itself")

// ErrDuplicate says a node was placed twice (Arrange).
var ErrDuplicate = errors.New("nestedset: a node placed twice")

func (t Tree) col(c, def string) string {
	if c == "" {
		return def
	}
	return c
}

func (t Tree) id() string     { return t.col(t.ID, "id") }
func (t Tree) parent() string { return t.col(t.Parent, "parent_id") }
func (t Tree) left() string   { return t.col(t.Left, "lft") }
func (t Tree) right() string  { return t.col(t.Right, "rgt") }
func (t Tree) depth() string  { return t.col(t.Depth, "depth") }

// Node is a row of a tree: its id, its parent ("" a root), its interval
// and its depth (0 a root). Ids are read as text.
type Node struct {
	ID, Parent         string
	Left, Right, Depth int
}

// rows is the query of the rows of the scope of the tree; a nil scope:
// the scope of the node of the reads by a node (Ancestors, Subtree: its
// interval is of its own tree), every row else.
func (t Tree) rows(tx *gorm.DB, scope any) *gorm.DB {
	q := tx.Table(t.Table)
	if t.Scope != "" && scope != nil {
		q = q.Where(t.Scope+" = ?", scope)
	}
	if t.Where != "" {
		q = q.Where(t.Where)
	}
	return q
}

func (t Tree) selectNodes(q *gorm.DB) ([]Node, error) {
	var rows []struct {
		ID     *string `gorm:"column:ns_id"`
		Parent *string `gorm:"column:ns_parent"`
		Left   int     `gorm:"column:ns_left"`
		Right  int     `gorm:"column:ns_right"`
		Depth  int     `gorm:"column:ns_depth"`
	}
	err := q.Select(fmt.Sprintf("CAST(%s AS TEXT) AS ns_id, CAST(%s AS TEXT) AS ns_parent, "+
		"COALESCE(%s, 0) AS ns_left, COALESCE(%s, 0) AS ns_right, COALESCE(%s, 0) AS ns_depth",
		t.id(), t.parent(), t.left(), t.right(), t.depth())).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]Node, 0, len(rows))
	for _, r := range rows {
		n := Node{Left: r.Left, Right: r.Right, Depth: r.Depth}
		if r.ID != nil {
			n.ID = *r.ID
		}
		if r.Parent != nil {
			n.Parent = *r.Parent
		}
		out = append(out, n)
	}
	return out, nil
}

// All are the nodes of the scope in their order (a node before its
// descendants, siblings by their place).
func (t Tree) All(tx *gorm.DB, scope any) ([]Node, error) {
	return t.selectNodes(t.rows(tx, scope).Order(t.left()))
}

// Children are the children of the node id ("" the roots), in their order.
func (t Tree) Children(tx *gorm.DB, scope any, id string) ([]Node, error) {
	q := t.rows(tx, scope)
	if id == "" {
		q = q.Where(t.parent() + " IS NULL")
	} else {
		q = q.Where(t.parent()+" = ?", id)
	}
	return t.selectNodes(q.Order(t.left()))
}

// Ancestors are the ancestors of the node id, the root first (its
// breadcrumb); none of a root.
func (t Tree) Ancestors(tx *gorm.DB, scope any, id string) ([]Node, error) {
	n, err := t.node(tx, scope, id)
	if err != nil {
		return nil, err
	}
	return t.selectNodes(t.sameTree(tx, scope, id).
		Where(t.left()+" < ? AND "+t.right()+" > ?", n.Left, n.Right).Order(t.left()))
}

// Subtree is the node id and its descendants, in their order.
func (t Tree) Subtree(tx *gorm.DB, scope any, id string) ([]Node, error) {
	n, err := t.node(tx, scope, id)
	if err != nil {
		return nil, err
	}
	return t.selectNodes(t.sameTree(tx, scope, id).
		Where(t.left()+" >= ? AND "+t.right()+" <= ?", n.Left, n.Right).Order(t.left()))
}

// sameTree is the rows of the tree of the node id: of scope, or — nil — of
// the scope of the node itself.
func (t Tree) sameTree(tx *gorm.DB, scope any, id string) *gorm.DB {
	q := t.rows(tx, scope)
	if t.Scope != "" && scope == nil {
		q = q.Where(t.Scope+" = (?)", tx.Table(t.Table).Select(t.Scope).Where(t.id()+" = ?", id))
	}
	return q
}

func (t Tree) node(tx *gorm.DB, scope any, id string) (Node, error) {
	ns, err := t.selectNodes(t.rows(tx, scope).Where(t.id()+" = ?", id))
	if err != nil {
		return Node{}, err
	}
	if len(ns) == 0 {
		return Node{}, ErrNotInTree
	}
	return ns[0], nil
}

// Place is where a node goes: under Parent ("" the root), in the order the
// list of places gives (Arrange).
type Place struct {
	ID     string `json:"id"`
	Parent string `json:"parent"`
}

// Append makes the row id — of the scope, its interval not made yet — the
// last child of parent ("" a root).
func (t Tree) Append(tx *gorm.DB, scope any, id, parent string) error {
	return t.change(tx, scope, func(kids map[string][]string, parentOf map[string]string) error {
		if parent != "" {
			if _, ok := parentOf[parent]; !ok {
				return ErrNotInTree
			}
		}
		detach(kids, parentOf, id)
		parentOf[id] = parent
		kids[parent] = append(kids[parent], id)
		return nil
	})
}

// Move puts the node id under parent ("" the root) at the index among its
// children (past the end: last), with its subtree; never under itself or one
// of its descendants (ErrCycle).
func (t Tree) Move(tx *gorm.DB, scope any, id, parent string, index int) error {
	return t.change(tx, scope, func(kids map[string][]string, parentOf map[string]string) error {
		if _, ok := parentOf[id]; !ok {
			return ErrNotInTree
		}
		if parent != "" {
			if _, ok := parentOf[parent]; !ok {
				return ErrNotInTree
			}
			for at := parent; at != ""; at = parentOf[at] {
				if at == id {
					return ErrCycle
				}
			}
		}
		detach(kids, parentOf, id)
		list := kids[parent]
		if index < 0 || index > len(list) {
			index = len(list)
		}
		list = append(list[:index], append([]string{id}, list[index:]...)...)
		kids[parent] = list
		parentOf[id] = parent
		return nil
	})
}

// Arrange puts the nodes of places where they say — each list of siblings in
// the order given —: the nodes all of the scope, a parent one of them, no
// node under itself (ErrCycle). A node of the scope not in places keeps its
// parent, after the ones placed. Nothing changed on a refusal.
func (t Tree) Arrange(tx *gorm.DB, scope any, places []Place) error {
	return t.change(tx, scope, func(kids map[string][]string, parentOf map[string]string) error {
		newParent := map[string]string{}
		order := map[string][]string{}
		for _, p := range places {
			if _, ok := parentOf[p.ID]; !ok {
				return ErrNotInTree
			}
			if _, twice := newParent[p.ID]; twice {
				return ErrDuplicate
			}
			if p.Parent != "" {
				if _, ok := parentOf[p.Parent]; !ok {
					return ErrNotInTree
				}
			}
			newParent[p.ID] = p.Parent
			order[p.Parent] = append(order[p.Parent], p.ID)
		}
		next := map[string]string{}
		for id, p := range parentOf {
			next[id] = p
		}
		for id, p := range newParent {
			next[id] = p
		}
		for id := range next {
			seen := map[string]bool{}
			for at := id; at != ""; at = next[at] {
				if seen[at] {
					return ErrCycle
				}
				seen[at] = true
			}
		}
		// the lists: the placed ones in their order, then the others of each
		// parent in theirs
		lists := map[string][]string{}
		for p, ids := range order {
			lists[p] = append(lists[p], ids...)
		}
		for p, ids := range kids {
			for _, id := range ids {
				if _, placed := newParent[id]; !placed {
					lists[p] = append(lists[p], id)
				}
			}
		}
		for k := range kids {
			delete(kids, k)
		}
		for p, ids := range lists {
			kids[p] = ids
		}
		for id, p := range next {
			parentOf[id] = p
		}
		return nil
	})
}

// Remove takes the node id out of the tree — its descendants up to its
// parent, in its place —: the row itself is the caller's (deleted, or of
// the tree no more). up false: the descendants out with it (their rows, the
// caller's: Subtree before).
func (t Tree) Remove(tx *gorm.DB, scope any, id string, up bool) error {
	return t.change(tx, scope, func(kids map[string][]string, parentOf map[string]string) error {
		parent, ok := parentOf[id]
		if !ok {
			return ErrNotInTree
		}
		list := kids[parent]
		at := indexOf(list, id)
		children := kids[id]
		delete(kids, id)
		delete(parentOf, id)
		if up {
			for _, c := range children {
				parentOf[c] = parent
			}
			list = append(list[:at], append(append([]string{}, children...), list[at+1:]...)...)
		} else {
			list = append(list[:at], list[at+1:]...)
			var drop func(n string)
			drop = func(n string) {
				for _, c := range kids[n] {
					drop(c)
				}
				delete(kids, n)
				delete(parentOf, n)
			}
			for _, c := range children {
				drop(c)
			}
		}
		kids[parent] = list
		return nil
	})
}

// Rebuild makes the intervals of the scope again from the parents, the
// siblings by order (a column, an expression: "position, created_at"; ""
// their intervals of before): a tree of before (parent_id and a position),
// or one to repair. A row whose parent is not of the scope becomes a root.
func (t Tree) Rebuild(tx *gorm.DB, scope any, order string) error {
	if order == "" {
		order = t.left()
	}
	ns, err := t.selectNodes(t.rows(tx, scope).Order(order))
	if err != nil {
		return err
	}
	kids, parentOf := shape(ns)
	return t.write(tx, scope, ns, kids, parentOf)
}

// change reads the shape of the scope, lets f change it and writes the
// intervals it makes (the rows that changed).
func (t Tree) change(tx *gorm.DB, scope any, f func(kids map[string][]string, parentOf map[string]string) error) error {
	ns, err := t.selectNodes(t.rows(tx, scope).Order(t.left()))
	if err != nil {
		return err
	}
	kids, parentOf := shape(ns)
	if err := f(kids, parentOf); err != nil {
		return err
	}
	return t.write(tx, scope, ns, kids, parentOf)
}

// shape is the children of each node (in the order of ns; "" the roots)
// and the parent of each — a parent not among ns: a root.
func shape(ns []Node) (kids map[string][]string, parentOf map[string]string) {
	kids, parentOf = map[string][]string{}, map[string]string{}
	in := make(map[string]bool, len(ns))
	for _, n := range ns {
		in[n.ID] = true
	}
	for _, n := range ns {
		p := n.Parent
		if !in[p] {
			p = ""
		}
		parentOf[n.ID] = p
		kids[p] = append(kids[p], n.ID)
	}
	return
}

func detach(kids map[string][]string, parentOf map[string]string, id string) {
	p, ok := parentOf[id]
	if !ok {
		return
	}
	if i := indexOf(kids[p], id); i >= 0 {
		kids[p] = append(kids[p][:i:i], kids[p][i+1:]...)
	}
}

func indexOf(list []string, id string) int {
	for i, x := range list {
		if x == id {
			return i
		}
	}
	return -1
}

// write gives each node of the shape its interval and depth (a walk from
// the roots), updating the rows whose values changed (ns: as they were).
func (t Tree) write(tx *gorm.DB, scope any, ns []Node, kids map[string][]string, parentOf map[string]string) error {
	was := make(map[string]Node, len(ns))
	for _, n := range ns {
		was[n.ID] = n
	}
	next := 1
	now := map[string]Node{}
	// a node met twice: a shape that is no tree — refused, not walked forever
	var walk func(id string, depth int) error
	walk = func(id string, depth int) error {
		if _, seen := now[id]; seen {
			return ErrCycle
		}
		now[id] = Node{}
		n := Node{ID: id, Parent: parentOf[id], Left: next, Depth: depth}
		next++
		for _, c := range kids[id] {
			if err := walk(c, depth+1); err != nil {
				return err
			}
		}
		n.Right = next
		next++
		now[id] = n
		return nil
	}
	for _, r := range kids[""] {
		if err := walk(r, 0); err != nil {
			return err
		}
	}
	ids := make([]string, 0, len(now))
	for id := range now {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		n := now[id]
		if w, ok := was[id]; ok && w == n {
			continue
		}
		var parent any
		if n.Parent != "" {
			parent = n.Parent
		}
		if err := t.rows(tx, scope).Where(t.id()+" = ?", id).UpdateColumns(map[string]any{
			t.parent(): parent, t.left(): n.Left, t.right(): n.Right, t.depth(): n.Depth,
		}).Error; err != nil {
			return err
		}
	}
	return nil
}
