package directories

import (
	"context"
	"errors"
	"time"

	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/admin/packages/shared"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// A directory made another's (shared.TransferOwner, the action of a new
// owner) goes to the tree of the new owner — a tree is of one owner —, by
// one of two modes:
//
//   - TransferItem, the directory alone: with the records placed in it
//     (their owners the same); its subdirectories stay in the tree of the
//     former owner, up in its place;
//   - TransferRecursive, the directory and all in it: its subdirectories at
//     any depth the new owner's too, and the records in them that the former
//     owner owned.
//
// The former owner keeps a link to it where it was (when they keep a role
// of it); a link of the new owner to it, no more (it is theirs).
//
// A record made in a directory (Adopt) is of the owner of the directory —
// who made it, an editor of another's directory, its author still (the
// record's own column) —: what is in a directory is of its owner.

// The modes of a new owner of a directory.
const (
	TransferItem      = "item"
	TransferRecursive = "recursive"
)

// ErrOrganize is a user who may not organize the directory.
var ErrOrganize = errors.New("directories: the user may not organize the directory")

// ErrNotYours is a record adopted that is not of the user who made it.
var ErrNotYours = errors.New("directories: the record is not the user's")

// transferModes are the modes of a new owner of a directory (the first the
// default).
func transferModes(ctx context.Context) []shared.Choice {
	m := msgs(ctx)
	return []shared.Choice{{Value: TransferItem, Title: m.TransferItem}, {Value: TransferRecursive, Title: m.TransferRecursive}}
}

// transferred moves the directory of t to the tree of its new owner (a
// shared.TransferHook).
func (a *Access) transferred(tx *gorm.DB, t shared.Transfer) error {
	id, err := uuid.Parse(t.RecordID)
	if err != nil {
		return ErrNotFound
	}
	var d Directory
	if err := tx.Limit(1).Find(&d, "id = ?", id).Error; err != nil {
		return err
	}
	if d.ID == uuid.Nil {
		return ErrNotFound
	}
	owner, err := uuid.Parse(t.Owner)
	if err != nil {
		return err
	}
	// its owner column is the new owner's already (shared: before the hooks)
	former, err := uuid.Parse(t.Former)
	if err != nil {
		return ErrNotFound
	}
	from, to := Key{Space: d.Space, Owner: former}, Key{Space: d.Space, Owner: owner}
	if d.Tree != from.String() {
		return ErrNotFound
	}
	recursive := t.Mode == TransferRecursive
	ids := []string{d.ID.String()}
	if recursive {
		if ids, err = subtreeIDs(tx, from, d.ID); err != nil {
			return err
		}
	}
	if err := tree.Remove(tx, from.String(), d.ID.String(), !recursive); err != nil {
		return err
	}
	// the top at the root of the new owner's tree (the last); the ones under
	// it with it — their authors and dates as they were
	now := time.Now()
	if err := tx.Model(&Directory{}).Where("id IN ?", ids).UpdateColumns(map[string]any{"tree": to.String(),
		"owner_id": model.UUID(owner), "owned_at": now, "updated_at": now}).Error; err != nil {
		return err
	}
	if err := tx.Model(&Directory{}).Where("id = ?", d.ID).UpdateColumn("parent_id", nil).Error; err != nil {
		return err
	}
	if err := tree.Rebuild(tx, to.String(), ""); err != nil {
		return err
	}
	if err := tree.Move(tx, to.String(), d.ID.String(), "", 1<<30); err != nil {
		return err
	}
	// its records with it: a place of them in the new owner's tree, no more
	// (theirs now in it); a link of theirs to it, no more
	var items []Item
	if err := tx.Where("tree = ? AND directory_id IN ?", from.String(), ids).Find(&items).Error; err != nil {
		return err
	}
	for _, it := range items {
		if err := tx.Where("tree = ? AND model = ? AND record_id = ?", to.String(), it.Model, it.RecordID).
			Delete(&Item{}).Error; err != nil {
			return err
		}
	}
	if err := tx.Model(&Item{}).Where("tree = ? AND directory_id IN ?", from.String(), ids).
		UpdateColumns(map[string]any{"tree": to.String(), "updated_at": now}).Error; err != nil {
		return err
	}
	if err := tx.Where("tree = ? AND model = ? AND record_id IN ?", to.String(), LinkModel, ids).Delete(&Item{}).Error; err != nil {
		return err
	}
	// the former owner sees it where it was (a role kept)
	if t.Keep != nil {
		if err := tx.Create(&Item{Tree: from.String(), Model: LinkModel, RecordID: d.ID.String(), DirectoryID: d.ParentID,
			CreatedByID: modelUUID(t.By)}).Error; err != nil {
			return err
		}
	}
	if !recursive {
		return nil
	}
	// the subdirectories are the new owner's (its owner column above): an
	// access of theirs, no more; the records the former owned, theirs
	var mine []string
	if err := tx.Model(&shared.Access{}).Where("resource = ? AND record_id IN ? AND subject = ?", Resource, ids[1:],
		shared.UserSubject(t.Owner)).Pluck("record_id", &mine).Error; err != nil {
		return err
	}
	for _, sub := range mine {
		if err := a.Sharing.RevokeIn(tx, Resource, sub, shared.UserSubject(t.Owner), t.By, t.Origin); err != nil {
			return err
		}
	}
	for _, it := range items {
		if it.Model == LinkModel {
			continue
		}
		if o, err := a.Sharing.OwnerIn(tx, it.Model, it.RecordID); err != nil || o != t.Former {
			continue
		}
		if err := a.Sharing.TransferIn(tx, it.Model, it.RecordID, t.Owner, nil, t.By, t.Origin); err != nil {
			return err
		}
	}
	return nil
}

// Adopt places the record of model and id just made by the user by in the
// directory dir — theirs, or another's they organize (ActionOrganize) — and
// makes it of the owner of the directory (by, its author still: the
// record's own column).
func (a *Access) Adopt(ctx context.Context, by, dir uuid.UUID, model_, recordID string, o shared.Origin) error {
	db := a.Store.DB.WithContext(ctx)
	var d Directory
	if err := db.Limit(1).Find(&d, "id = ?", dir).Error; err != nil {
		return err
	}
	if d.ID == uuid.Nil {
		return ErrNotFound
	}
	k := keyOf(d)
	if err := allows(k, model_); err != nil {
		return err
	}
	if d.OwnerID.UUID() != by {
		on, err := a.RoleOn(ctx, by, dir)
		if err != nil {
			return err
		}
		if !on.Allows(ActionOrganize) {
			return ErrOrganize
		}
	}
	// made by them (its author, when known)
	if author, err := a.Sharing.Author(ctx, model_, recordID); err != nil || (author != "" && author != by.String()) {
		return ErrNotYours
	}
	return db.Transaction(func(tx *gorm.DB) error {
		// the user's own record (theirs: made by them) — or the directory's
		// owner's, by its owner —, checked before it is placed
		owner, err := a.Sharing.OwnerIn(tx, model_, recordID)
		if err != nil {
			return err
		}
		if owner != by.String() {
			return ErrNotYours
		}
		if err := (&Store{DB: tx}).place(k, model_, recordID, dir, by); err != nil {
			return err
		}
		if owner == d.OwnerID.String() {
			return nil
		}
		return a.Sharing.TransferIn(tx, model_, recordID, d.OwnerID.String(), nil, by.String(), o)
	})
}

// keyOf is the key of the tree of the directory d.
func keyOf(d Directory) Key { return Key{Space: d.Space, Owner: d.OwnerID.UUID()} }

// modelUUID is the id s (zero: none, or not an id).
func modelUUID(s string) model.UUID {
	u, _ := uuid.Parse(s)
	return model.UUID(u)
}
