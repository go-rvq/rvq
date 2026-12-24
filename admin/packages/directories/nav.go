package directories

import (
	"context"
	"sort"

	"github.com/go-rvq/rvq/admin/packages/shared"
	"github.com/google/uuid"
)

// A level of the navigator of the directories (go-rvq/rvq#48, phase 3): what
// a user sees in a directory — or at the root of their tree —, the way to it
// and what they may do there, apart from the screens (admin.go).

// Crumb is a step of the way to a directory: its id (zero: the root) and
// its name as the user sees it.
type Crumb struct {
	ID   uuid.UUID
	Name string
}

// Entry is a directory of a level: its id, its name as the user sees it (and
// the original, when theirs differs), how many items are in it (its
// subdirectories and what is placed in it), whether it is shared, a link
// of the user's tree to another's (Link) and whose it is.
type Entry struct {
	ID       uuid.UUID
	Name     string
	Original string
	Count    int
	Shared   bool
	Link     bool
	Owner    uuid.UUID
	// Organize, Share, Owned: what the user may do with it (Owned: theirs,
	// they rename, move, delete it)
	Organize, Share, Owned bool
}

// Level is a level of a user's navigator: the directory (nil: the root of
// their tree), the tree it is of, the way to it, its directories, the ones
// shared with the user (at the root only: not in their tree yet) and what
// they may do in it.
type Level struct {
	Dir    *Directory
	Tree   Key
	Path   []Crumb
	Dirs   []Entry
	Shared []Entry
	// Organize: the user makes directories, places and moves records in it;
	// Owned: it is of their own tree
	Organize, Owned bool
}

// LevelOf is the level of the directory dir (zero: the root) of the space as
// the user u sees it: a directory of their tree, or of another's they reach
// (shared: ErrNotFound when they do not).
func (a *Access) LevelOf(ctx context.Context, u uuid.UUID, space string, dir uuid.UUID) (*Level, error) {
	return a.levelOf(ctx, u, space, dir, true)
}

// levelOf is LevelOf; viaLinks: the way to another's directory under the
// place of the user's link to it (in their own tree).
func (a *Access) levelOf(ctx context.Context, u uuid.UUID, space string, dir uuid.UUID, viaLinks bool) (*Level, error) {
	mine := Key{Space: space, Owner: u}
	l := &Level{Tree: mine, Organize: true, Owned: true, Path: []Crumb{{}}}
	if dir != uuid.Nil {
		d, err := a.dirOf(ctx, u, space, dir)
		if err != nil {
			return nil, err
		}
		l.Dir, l.Tree = d, keyOf(*d)
		l.Owned = d.OwnerID.UUID() == u
		if !l.Owned {
			on, err := a.RoleOn(ctx, u, dir)
			if err != nil {
				return nil, err
			}
			l.Organize = on.Allows(ActionOrganize)
		}
		if l.Path, err = a.pathOf(ctx, u, d, viaLinks); err != nil {
			return nil, err
		}
	}
	ds, err := a.Store.Children(l.Tree, dir)
	if err != nil {
		return nil, err
	}
	// the links of the user's tree in it (theirs only: in their own tree)
	var links []*Directory
	if l.Owned {
		if links, err = a.linksIn(ctx, mine, dir); err != nil {
			return nil, err
		}
	}
	if l.Dirs, err = a.entries(ctx, u, ds, links); err != nil {
		return nil, err
	}
	if dir == uuid.Nil {
		tops, err := a.Shared(ctx, u, space)
		if err != nil {
			return nil, err
		}
		linked, err := a.linkedIn(ctx, mine)
		if err != nil {
			return nil, err
		}
		var free []*Directory
		for _, t := range tops {
			if !linked[t.ID] {
				free = append(free, t)
			}
		}
		if l.Shared, err = a.entries(ctx, u, nil, free); err != nil {
			return nil, err
		}
		for i := range l.Shared {
			l.Shared[i].Link = false
		}
	}
	return l, nil
}

// dirOf is the directory id of the space the user u reaches (theirs, or
// shared with them).
func (a *Access) dirOf(ctx context.Context, u uuid.UUID, space string, id uuid.UUID) (*Directory, error) {
	var d Directory
	if err := a.Store.DB.WithContext(ctx).Limit(1).Find(&d, "id = ? AND space = ?", id, space).Error; err != nil {
		return nil, err
	}
	if d.ID == uuid.Nil {
		return nil, ErrNotFound
	}
	if d.OwnerID.UUID() != u {
		on, err := a.RoleOn(ctx, u, id)
		if err != nil {
			return nil, err
		}
		if !on.Visible() {
			return nil, ErrNotFound
		}
	}
	return &d, nil
}

// pathOf is the way the user u sees to the directory d: in their tree, from
// the root; of another's, from the one of its ancestors they reach first —
// under the place of their link to it, when they have one —, its names as
// they see them.
func (a *Access) pathOf(ctx context.Context, u uuid.UUID, d *Directory, viaLinks bool) ([]Crumb, error) {
	k := keyOf(*d)
	ds, err := a.Store.Path(k, d.ID)
	if err != nil {
		return nil, err
	}
	out := []Crumb{{}}
	if d.OwnerID.UUID() != u {
		// the ancestors they reach (a role of a directory reaches the ones
		// under it: the first reached starts the way)
		from := len(ds) - 1
		for i, x := range ds {
			if on, err := a.RoleOn(ctx, u, x.ID); err == nil && on.Visible() {
				from = i
				break
			}
		}
		ds = ds[from:]
		// a link of theirs to one of them: the way to it first
		mine := Key{Space: d.Space, Owner: u}
		for i, x := range ds {
			if !viaLinks {
				break
			}
			var it Item
			if a.Store.DB.WithContext(ctx).Limit(1).Find(&it, "tree = ? AND model = ? AND record_id = ?", mine.String(),
				LinkModel, x.ID.String()).RowsAffected == 0 {
				continue
			}
			if !it.DirectoryID.IsZero() {
				up, err := a.Store.Path(mine, it.DirectoryID.UUID())
				if err != nil {
					return nil, err
				}
				names, err := a.Store.NamesOf(u, up)
				if err != nil {
					return nil, err
				}
				for _, y := range up {
					out = append(out, Crumb{ID: y.ID, Name: names[y.ID]})
				}
			}
			ds = ds[i:]
			break
		}
	}
	names, err := a.Store.NamesOf(u, ds)
	if err != nil {
		return nil, err
	}
	for _, x := range ds {
		out = append(out, Crumb{ID: x.ID, Name: names[x.ID]})
	}
	return out, nil
}

// PathOf is the way the user u sees to the place of the record of model and
// id in their tree (nil: at its root — in none of its directories —, or
// none of theirs): the root, then its directories.
func (a *Access) PathOf(ctx context.Context, u uuid.UUID, space, model_, id string) ([]Crumb, error) {
	k := Key{Space: space, Owner: u}
	dir, err := a.Store.PlaceOf(k, model_, id)
	if err != nil || dir == uuid.Nil {
		return nil, err
	}
	d, err := a.Store.Get(k, dir)
	if err != nil {
		return nil, err
	}
	return a.pathOf(ctx, u, d, true)
}

// linksIn are the directories the links of the tree k in dir (zero: its
// root) go to — the ones still there.
func (a *Access) linksIn(ctx context.Context, k Key, dir uuid.UUID) ([]*Directory, error) {
	db := a.Store.DB.WithContext(ctx)
	q := db.Model(&Item{}).Where("tree = ? AND model = ?", k.String(), LinkModel)
	if dir == uuid.Nil {
		q = q.Where("directory_id IS NULL")
	} else {
		q = q.Where("directory_id = ?", dir)
	}
	var ids []string
	if err := q.Pluck("record_id", &ids).Error; err != nil || len(ids) == 0 {
		return nil, err
	}
	var out []*Directory
	return out, db.Where("id IN ?", ids).Find(&out).Error
}

// linkedIn are the directories the tree k has a link to.
func (a *Access) linkedIn(ctx context.Context, k Key) (map[uuid.UUID]bool, error) {
	var ids []string
	if err := a.Store.DB.WithContext(ctx).Model(&Item{}).Where("tree = ? AND model = ?", k.String(), LinkModel).
		Pluck("record_id", &ids).Error; err != nil {
		return nil, err
	}
	out := map[uuid.UUID]bool{}
	for _, s := range ids {
		if id, err := uuid.Parse(s); err == nil {
			out[id] = true
		}
	}
	return out, nil
}

// entries are the entries of the directories ds and of the ones links go to
// (Link), as the user u sees them, the links by name after the others.
func (a *Access) entries(ctx context.Context, u uuid.UUID, ds, links []*Directory) ([]Entry, error) {
	all := append(append([]*Directory{}, ds...), links...)
	if len(all) == 0 {
		return nil, nil
	}
	db := a.Store.DB.WithContext(ctx)
	names, err := a.Store.NamesOf(u, all)
	if err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, 0, len(all))
	sids := make([]string, 0, len(all))
	for _, d := range all {
		ids = append(ids, d.ID)
		sids = append(sids, d.ID.String())
	}
	count := map[uuid.UUID]int{}
	var rows []struct {
		ID uuid.UUID
		N  int
	}
	if err := db.Model(&Directory{}).Select("parent_id AS id, COUNT(*) AS n").Where("parent_id IN ?", ids).
		Group("parent_id").Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, r := range rows {
		count[r.ID] += r.N
	}
	rows = nil
	if err := db.Model(&Item{}).Select("directory_id AS id, COUNT(*) AS n").Where("directory_id IN ?", ids).
		Group("directory_id").Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, r := range rows {
		count[r.ID] += r.N
	}
	var shares []string
	if err := db.Model(&shared.Access{}).Joins("JOIN shared_templates t ON t.id = shared_access.role_id").
		Where("shared_access.resource = ? AND shared_access.record_id IN ? AND NOT t.none", Resource, sids).
		Distinct("shared_access.record_id").Pluck("shared_access.record_id", &shares).Error; err != nil {
		return nil, err
	}
	isShared := map[string]bool{}
	for _, s := range shares {
		isShared[s] = true
	}
	// another's the user does not reach (a link to one shared no more, a
	// subdirectory taken out): not shown
	visible := func(d *Directory) bool {
		if d.OwnerID.UUID() == u {
			return true
		}
		on, err := a.RoleOn(ctx, u, d.ID)
		return err == nil && on.Visible()
	}
	entry := func(d *Directory, link bool) Entry {
		e := Entry{ID: d.ID, Name: names[d.ID], Count: count[d.ID], Shared: isShared[d.ID.String()], Link: link,
			Owner: d.OwnerID.UUID(), Owned: d.OwnerID.UUID() == u}
		if e.Name != d.Name {
			e.Original = d.Name
		}
		if e.Owned {
			e.Organize, e.Share = true, true
		} else if on, err := a.RoleOn(ctx, u, d.ID); err == nil {
			e.Organize, e.Share = on.Allows(ActionOrganize), on.Allows(shared.PermShare)
		}
		return e
	}
	out := make([]Entry, 0, len(all))
	for _, d := range ds {
		if visible(d) {
			out = append(out, entry(d, false))
		}
	}
	var ls []Entry
	for _, d := range links {
		if visible(d) {
			ls = append(ls, entry(d, true))
		}
	}
	sort.SliceStable(ls, func(i, j int) bool { return ls[i].Name < ls[j].Name })
	return append(out, ls...), nil
}

// Targets are the directories of the tree of dir (zero: the user's own
// tree) the user u may put records or a directory in, as a list in the
// order of the tree with their depths (the root first, of their own tree:
// zero ID); but the subtree of except (a directory moved: not into itself).
func (a *Access) Targets(ctx context.Context, u uuid.UUID, space string, dir, except uuid.UUID) ([]Target, error) {
	k := Key{Space: space, Owner: u}
	if dir != uuid.Nil {
		d, err := a.dirOf(ctx, u, space, dir)
		if err != nil {
			return nil, err
		}
		k = keyOf(*d)
	}
	var ds []*Directory
	if err := a.Store.DB.WithContext(ctx).Where("tree = ?", k.String()).Order("lft").Find(&ds).Error; err != nil {
		return nil, err
	}
	names, err := a.Store.NamesOf(u, ds)
	if err != nil {
		return nil, err
	}
	var out []Target
	own := k.Owner == u
	if own {
		out = append(out, Target{})
	}
	skip := map[uuid.UUID]bool{}
	for _, d := range ds {
		if d.ID == except || skip[d.ParentID.UUID()] {
			skip[d.ID] = true
			continue
		}
		if !own {
			on, err := a.RoleOn(ctx, u, d.ID)
			if err != nil || !on.Allows(ActionOrganize) {
				continue
			}
		}
		out = append(out, Target{ID: d.ID, Name: names[d.ID], Depth: d.Depth})
	}
	return out, nil
}

// Target is a directory to put in (zero ID: the root of the user's tree),
// at its depth.
type Target struct {
	ID    uuid.UUID
	Name  string
	Depth int
}

// MayOrganize says whether the user u organizes the directory dir (zero:
// the root of their own tree): theirs, or another's they are an editor of.
func (a *Access) MayOrganize(ctx context.Context, u uuid.UUID, space string, dir uuid.UUID) (Key, error) {
	if dir == uuid.Nil {
		return Key{Space: space, Owner: u}, nil
	}
	d, err := a.dirOf(ctx, u, space, dir)
	if err != nil {
		return Key{}, err
	}
	if d.OwnerID.UUID() != u {
		on, err := a.RoleOn(ctx, u, dir)
		if err != nil {
			return Key{}, err
		}
		if !on.Allows(ActionOrganize) {
			return Key{}, ErrOrganize
		}
	}
	return keyOf(*d), nil
}
