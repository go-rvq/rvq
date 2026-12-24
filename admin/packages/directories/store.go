package directories

import (
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/admin/softdelete"
	"github.com/go-rvq/rvq/x/nestedset"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// The errors of the trees.
var (
	// ErrNotFound: no directory of the tree by that id (or in the trash)
	ErrNotFound = errors.New("directories: no such directory")
	// ErrName: a name empty, too long (MaxName) or of a control character
	ErrName = errors.New("directories: a name of 1 to 200 bytes, no control character")
	// ErrCycle: a directory moved under itself or one of its own
	ErrCycle = nestedset.ErrCycle
	// ErrSpace: a space not registered (Register)
	ErrSpace = errors.New("directories: a space not registered")
	// ErrModel: a model not of the space
	ErrModel = errors.New("directories: a model not of the space")
	// ErrOwnLink: a link to a directory of the tree itself (it is there)
	ErrOwnLink = errors.New("directories: a link to a directory of the tree itself")
)

// Key is a tree: of a space, of an owner.
type Key struct {
	Space string
	Owner uuid.UUID
}

func (k Key) String() string { return k.Space + ":" + k.Owner.String() }

// tree is the nested set of the directories, a tree by its key (the
// directories not deleted).
var tree = nestedset.Tree{Table: "dirs_directories", Scope: "tree", Where: "deleted_at IS NULL"}

// Store keeps the trees of directories in DB.
type Store struct {
	DB *gorm.DB
}

// cleanName is name trimmed, checked (ErrName).
func cleanName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > MaxName || !utf8.ValidString(name) || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return "", ErrName
	}
	return name, nil
}

// Get is the directory id of the tree k (not in the trash).
func (s *Store) Get(k Key, id uuid.UUID) (*Directory, error) {
	return getIn(s.DB, k, id)
}

func getIn(db *gorm.DB, k Key, id uuid.UUID) (*Directory, error) {
	var d Directory
	if err := db.Limit(1).Find(&d, "id = ? AND tree = ?", id, k.String()).Error; err != nil {
		return nil, err
	}
	if d.ID == uuid.Nil {
		return nil, ErrNotFound
	}
	return &d, nil
}

// parentIn checks the parent of the tree k (zero: the root): its id as the
// tree's.
func parentIn(db *gorm.DB, k Key, parent uuid.UUID) (string, error) {
	if parent == uuid.Nil {
		return "", nil
	}
	if _, err := getIn(db, k, parent); err != nil {
		return "", err
	}
	return parent.String(), nil
}

// Create makes a directory named name under parent (zero: at the root) of
// the tree k, the last of its siblings, by the user by.
func (s *Store) Create(k Key, parent uuid.UUID, name string, by uuid.UUID) (*Directory, error) {
	name, err := cleanName(name)
	if err != nil {
		return nil, err
	}
	if _, ok := SpaceOf(k.Space); !ok {
		return nil, ErrSpace
	}
	d := &Directory{Space: k.Space, OwnerID: model.UUID(k.Owner), Tree: k.String(), ParentID: model.UUID(parent), Name: name,
		CreatedByID: model.UUID(by), OwnedAt: time.Now()}
	err = s.DB.Transaction(func(tx *gorm.DB) error {
		p, err := parentIn(tx, k, parent)
		if err != nil {
			return err
		}
		if err := tx.Create(d).Error; err != nil {
			return err
		}
		if err := tree.Append(tx, k.String(), d.ID.String(), p); err != nil {
			return err
		}
		return tx.Select("lft", "rgt", "depth").First(d, "id = ?", d.ID).Error
	})
	if err != nil {
		return nil, err
	}
	return d, nil
}

// Rename names the directory id of the tree k name (its original name: of
// everyone but who named it apart: SetName).
func (s *Store) Rename(k Key, id uuid.UUID, name string) error {
	name, err := cleanName(name)
	if err != nil {
		return err
	}
	if _, err := s.Get(k, id); err != nil {
		return err
	}
	return s.DB.Model(&Directory{}).Where("id = ?", id).Updates(map[string]any{"name": name, "updated_at": time.Now()}).Error
}

// Move puts the directory id of the tree k under parent (zero: the root)
// at the index among its children (past the end, negative: last), with its
// subtree; never under itself or one of its own (ErrCycle).
func (s *Store) Move(k Key, id, parent uuid.UUID, index int) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		if _, err := getIn(tx, k, id); err != nil {
			return err
		}
		p, err := parentIn(tx, k, parent)
		if err != nil {
			return err
		}
		if err := tree.Move(tx, k.String(), id.String(), p, index); err != nil {
			return err
		}
		return tx.Model(&Directory{}).Where("id = ?", id).UpdateColumn("parent_id", model.UUID(parent)).Error
	})
}

// Children are the directories under parent (zero: the root) of the tree
// k, in their order.
func (s *Store) Children(k Key, parent uuid.UUID) ([]*Directory, error) {
	q := s.DB.Where("tree = ?", k.String()).Order("lft")
	if parent == uuid.Nil {
		q = q.Where("parent_id IS NULL")
	} else {
		q = q.Where("parent_id = ?", parent)
	}
	var out []*Directory
	return out, q.Find(&out).Error
}

// Path is the way to the directory id of the tree k: its ancestors from the
// top, then it.
func (s *Store) Path(k Key, id uuid.UUID) ([]*Directory, error) {
	if _, err := s.Get(k, id); err != nil {
		return nil, err
	}
	ns, err := tree.Ancestors(s.DB, k.String(), id.String())
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(ns)+1)
	for _, n := range ns {
		ids = append(ids, n.ID)
	}
	ids = append(ids, id.String())
	var ds []*Directory
	if err := s.DB.Where("id IN ?", ids).Find(&ds).Error; err != nil {
		return nil, err
	}
	by := map[string]*Directory{}
	for _, d := range ds {
		by[d.ID.String()] = d
	}
	out := make([]*Directory, 0, len(ids))
	for _, i := range ids {
		if d := by[i]; d != nil {
			out = append(out, d)
		}
	}
	return out, nil
}

// subtreeIDs are the ids of the directory id of the tree k and of its
// descendants.
func subtreeIDs(tx *gorm.DB, k Key, id uuid.UUID) ([]string, error) {
	ns, err := tree.Subtree(tx, k.String(), id.String())
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(ns))
	for _, n := range ns {
		ids = append(ids, n.ID)
	}
	return ids, nil
}

// Delete deletes softly — to the trash — the directory id of the tree k,
// its subdirectories with it — cols, who and from where
// (softdelete.Columns) —; never a record: the items of its subtree go up to
// its parent (the root), each knowing where it was (back there when it is
// restored). Each directory keeps its parent (DeletedParentID), the
// subdirectories the directory (DeletedWithID).
func (s *Store) Delete(k Key, id uuid.UUID, cols map[string]any) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		d, err := getIn(tx, k, id)
		if err != nil {
			return err
		}
		ids, err := subtreeIDs(tx, k, id)
		if err != nil {
			return err
		}
		if err := tree.Remove(tx, k.String(), id.String(), false); err != nil {
			return err
		}
		// its items up to its parent, each knowing where it was
		up := tx.Model(&Item{}).Where("tree = ? AND directory_id IN ?", k.String(), ids)
		if err := up.Updates(map[string]any{"moved_from_id": gorm.Expr("directory_id"), "directory_id": d.ParentID,
			"updated_at": time.Now()}).Error; err != nil {
			return err
		}
		c := map[string]any{"deleted_at": time.Now(), "deleted_parent_id": gorm.Expr("parent_id")}
		for key, v := range cols {
			c[key] = v
		}
		if err := tx.Model(&Directory{}).Where("id IN ?", ids).UpdateColumns(c).Error; err != nil {
			return err
		}
		return tx.Unscoped().Model(&Directory{}).Where("id IN ? AND id <> ?", ids, id).UpdateColumn("deleted_with_id", id).Error
	})
}

// Trash are the directories of the tree k in the trash, each deleted by its
// own deletion (not with another), the latest first.
func (s *Store) Trash(k Key) ([]*Directory, error) {
	var out []*Directory
	return out, s.DB.Unscoped().Where("tree = ? AND deleted_at IS NOT NULL AND deleted_with_id IS NULL", k.String()).
		Order("deleted_at DESC").Find(&out).Error
}

// Restore brings back from the trash the directory id of the tree k with
// the subdirectories deleted with it: under the parent it had when it is
// there (else at the root), the last of them; the items its deletion took
// up back in their directories (the ones moved since, where they are).
func (s *Store) Restore(k Key, id uuid.UUID) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		var top Directory
		if err := tx.Unscoped().Limit(1).Find(&top, "id = ? AND tree = ? AND deleted_at IS NOT NULL AND deleted_with_id IS NULL",
			id, k.String()).Error; err != nil {
			return err
		}
		if top.ID == uuid.Nil {
			return ErrNotFound
		}
		var ids []string
		if err := tx.Unscoped().Model(&Directory{}).Where("tree = ? AND (id = ? OR deleted_with_id = ?)", k.String(), id, id).
			Pluck("id", &ids).Error; err != nil {
			return err
		}
		parent := top.DeletedParentID
		if !parent.IsZero() {
			if _, err := getIn(tx, k, parent.UUID()); err != nil {
				parent = model.UUID{}
			}
		}
		restored := softdelete.Restored()
		restored["deleted_parent_id"] = nil
		restored["deleted_with_id"] = nil
		if err := tx.Unscoped().Model(&Directory{}).Where("id IN ?", ids).UpdateColumns(restored).Error; err != nil {
			return err
		}
		// at its parent's end: its interval past every other, the tree made
		// again by them
		if err := tx.Model(&Directory{}).Where("id = ?", id).UpdateColumns(map[string]any{"parent_id": parent,
			"lft": gorm.Expr("lft + ?", 1<<30), "rgt": gorm.Expr("rgt + ?", 1<<30)}).Error; err != nil {
			return err
		}
		if err := tx.Model(&Directory{}).Where("deleted_with_id IS NULL AND id IN ? AND id <> ?", ids, id).
			UpdateColumns(map[string]any{"lft": gorm.Expr("lft + ?", 1<<30), "rgt": gorm.Expr("rgt + ?", 1<<30)}).Error; err != nil {
			return err
		}
		if err := tree.Rebuild(tx, k.String(), "lft"); err != nil {
			return err
		}
		return tx.Model(&Item{}).Where("tree = ? AND moved_from_id IN ?", k.String(), ids).
			Updates(map[string]any{"directory_id": gorm.Expr("moved_from_id"), "moved_from_id": nil, "updated_at": time.Now()}).Error
	})
}

// Place puts the record of model and id in the directory dir (zero: the
// root) of the tree k, by the user by: its one place in the tree (where it
// was, no more).
func (s *Store) Place(k Key, model_ string, recordID string, dir uuid.UUID, by uuid.UUID) error {
	if err := allows(k, model_); err != nil {
		return err
	}
	return s.place(k, model_, recordID, dir, by)
}

func (s *Store) place(k Key, model_, recordID string, dir, by uuid.UUID) error {
	if recordID == "" || len(recordID) > 64 {
		return ErrNotFound
	}
	return s.DB.Transaction(func(tx *gorm.DB) error {
		if _, err := parentIn(tx, k, dir); err != nil {
			return err
		}
		var it Item
		if err := tx.Limit(1).Find(&it, "tree = ? AND model = ? AND record_id = ?", k.String(), model_, recordID).Error; err != nil {
			return err
		}
		if it.ID != uuid.Nil {
			return tx.Model(&Item{}).Where("id = ?", it.ID).Updates(map[string]any{"directory_id": model.UUID(dir),
				"moved_from_id": nil, "updated_at": time.Now()}).Error
		}
		return tx.Create(&Item{Tree: k.String(), Model: model_, RecordID: recordID, DirectoryID: model.UUID(dir),
			CreatedByID: model.UUID(by)}).Error
	})
}

// Unplace takes the record of model and id out of the tree k (at its root
// again).
func (s *Store) Unplace(k Key, model_ string, recordID string) error {
	return s.DB.Where("tree = ? AND model = ? AND record_id = ?", k.String(), model_, recordID).Delete(&Item{}).Error
}

// PlaceOf is the directory of the record of model and id in the tree k
// (zero: the root — none placed —).
func (s *Store) PlaceOf(k Key, model_ string, recordID string) (uuid.UUID, error) {
	var it Item
	if err := s.DB.Limit(1).Find(&it, "tree = ? AND model = ? AND record_id = ?", k.String(), model_, recordID).Error; err != nil {
		return uuid.Nil, err
	}
	return it.DirectoryID.UUID(), nil
}

// Items are the items of the directory dir (zero: the root) of the tree k:
// its records and its links.
func (s *Store) Items(k Key, dir uuid.UUID) ([]*Item, error) {
	q := s.DB.Where("tree = ?", k.String()).Order("created_at")
	if dir == uuid.Nil {
		q = q.Where("directory_id IS NULL")
	} else {
		q = q.Where("directory_id = ?", dir)
	}
	var out []*Item
	return out, q.Find(&out).Error
}

// RecordsUnder are the ids of the records of model in the directory dir of
// the tree k and in its subdirectories (a search of a directory).
func (s *Store) RecordsUnder(k Key, model_ string, dir uuid.UUID) ([]string, error) {
	ids, err := subtreeIDs(s.DB, k, dir)
	if err != nil {
		return nil, err
	}
	var out []string
	return out, s.DB.Model(&Item{}).Where("tree = ? AND model = ? AND directory_id IN ?", k.String(), model_, ids).
		Pluck("record_id", &out).Error
}

// Link puts a link to the directory target — of another's tree (of the same
// space) — in the directory dir (zero: the root) of the tree k, by the user
// by: one link to it in the tree (moved there when it is elsewhere). Who may
// see target is the next layer's (its sharing).
func (s *Store) Link(k Key, dir, target, by uuid.UUID) error {
	var t Directory
	if err := s.DB.Limit(1).Find(&t, "id = ?", target).Error; err != nil {
		return err
	}
	if t.ID == uuid.Nil || t.Space != k.Space {
		return ErrNotFound
	}
	if t.Tree == k.String() {
		return ErrOwnLink
	}
	return s.place(k, LinkModel, target.String(), dir, by)
}

// Unlink takes the link to the directory target out of the tree k.
func (s *Store) Unlink(k Key, target uuid.UUID) error {
	return s.Unplace(k, LinkModel, target.String())
}

// SetName names the directory id name to the user u alone (its original
// as it was); "" the original again.
func (s *Store) SetName(u, id uuid.UUID, name string) error {
	if strings.TrimSpace(name) == "" {
		return s.DB.Where("user_id = ? AND directory_id = ?", u, id).Delete(&Name{}).Error
	}
	name, err := cleanName(name)
	if err != nil {
		return err
	}
	var d Directory
	if err := s.DB.Limit(1).Find(&d, "id = ?", id).Error; err != nil {
		return err
	}
	if d.ID == uuid.Nil {
		return ErrNotFound
	}
	// a name of before renamed: when it was given as it was
	now := time.Now()
	return s.DB.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "user_id"}, {Name: "directory_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"name", "updated_at"})}).
		Create(&Name{UserID: u, DirectoryID: id, Name: name, CreatedAt: now, UpdatedAt: now}).Error
}

// NamesOf are the names the user u sees of the directories ds: the user's
// own (SetName), else their originals; by their ids.
func (s *Store) NamesOf(u uuid.UUID, ds []*Directory) (map[uuid.UUID]string, error) {
	out := make(map[uuid.UUID]string, len(ds))
	ids := make([]uuid.UUID, 0, len(ds))
	for _, d := range ds {
		out[d.ID] = d.Name
		ids = append(ids, d.ID)
	}
	if len(ids) == 0 {
		return out, nil
	}
	var names []Name
	if err := s.DB.Where("user_id = ? AND directory_id IN ?", u, ids).Find(&names).Error; err != nil {
		return nil, err
	}
	for _, n := range names {
		out[n.DirectoryID] = n.Name
	}
	return out, nil
}
