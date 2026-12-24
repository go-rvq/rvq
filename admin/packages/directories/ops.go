package directories

import (
	"context"
	"errors"

	"github.com/go-rvq/rvq/admin/packages/shared"
	"github.com/google/uuid"
)

// What a user does in the navigator, each by the rule of who may: in their
// own tree, all; in another's directory, what its role gives (Editor
// organizes: makes directories, places and moves records and directories in
// it; only its owner renames it for everyone, moves it out, deletes it).

// NewDir makes the directory name under parent (zero: the root of the
// user's tree) by the user u: of the owner of parent (a directory made in
// another's is theirs, u its author).
func (a *Access) NewDir(ctx context.Context, u uuid.UUID, space string, parent uuid.UUID, name string) (*Directory, error) {
	k, err := a.MayOrganize(ctx, u, space, parent)
	if err != nil {
		return nil, err
	}
	return a.Store.Create(k, parent, name, u)
}

// RenameDir names the directory id name: its owner, for everyone; another,
// for themselves alone ("" their name no more).
func (a *Access) RenameDir(ctx context.Context, u uuid.UUID, space string, id uuid.UUID, name string) error {
	d, err := a.dirOf(ctx, u, space, id)
	if err != nil {
		return err
	}
	if d.OwnerID.UUID() == u {
		return a.Store.Rename(keyOf(*d), id, name)
	}
	return a.Store.SetName(u, id, name)
}

// MoveDir puts the directory id under parent (zero: the root of the user's
// tree): a directory of the user's tree, or a link of it to another's (the
// link moved); in another's tree, by who organizes both — never out of it.
func (a *Access) MoveDir(ctx context.Context, u uuid.UUID, space string, id, parent uuid.UUID) error {
	mine := Key{Space: space, Owner: u}
	d, err := a.dirOf(ctx, u, space, id)
	if err != nil {
		return err
	}
	k := keyOf(*d)
	if k != mine {
		// a link of the user's tree to it, in the user's tree: the link
		if place, _ := a.linkOf(ctx, mine, id); place {
			if parent != uuid.Nil {
				if _, err := getIn(a.Store.DB, mine, parent); err != nil {
					return err
				}
			}
			return a.Store.place(mine, LinkModel, id.String(), parent, u)
		}
		if parent == uuid.Nil || d.ParentID.IsZero() {
			return ErrOrganize
		}
		// who organizes both parents — and may share it: under another
		// parent, others may reach it (its accesses are its parents' too)
		for _, x := range []uuid.UUID{d.ParentID.UUID(), parent} {
			if _, err := a.MayOrganize(ctx, u, space, x); err != nil {
				return err
			}
		}
		if on, err := a.RoleOn(ctx, u, id); err != nil || !on.Allows(shared.PermShare) {
			return ErrOrganize
		}
	}
	return a.Store.Move(k, id, parent, -1)
}

// linkOf says whether the tree k has a link to the directory id.
func (a *Access) linkOf(ctx context.Context, k Key, id uuid.UUID) (bool, error) {
	var n int64
	err := a.Store.DB.WithContext(ctx).Model(&Item{}).Where("tree = ? AND model = ? AND record_id = ?", k.String(), LinkModel,
		id.String()).Count(&n).Error
	return n > 0, err
}

// DeleteDir: of the user's tree, the directory id to the trash (its records
// up to its parent); a link of the user's tree to it, the link no more;
// another's, refused.
func (a *Access) DeleteDir(ctx context.Context, u uuid.UUID, space string, id uuid.UUID) error {
	mine := Key{Space: space, Owner: u}
	if ok, err := a.linkOf(ctx, mine, id); err != nil {
		return err
	} else if ok {
		return a.Store.Unlink(mine, id)
	}
	d, err := a.dirOf(ctx, u, space, id)
	if err != nil {
		return err
	}
	if d.OwnerID.UUID() != u {
		return ErrOrganize
	}
	return a.Store.Delete(mine, id, nil)
}

// LinkDir puts in the directory into (zero: the root) of the user's tree a
// link to target, a directory shared with them.
func (a *Access) LinkDir(ctx context.Context, u uuid.UUID, space string, target, into uuid.UUID) error {
	if _, err := a.dirOf(ctx, u, space, target); err != nil {
		return err
	}
	return a.Store.Link(Key{Space: space, Owner: u}, into, target, u)
}

// ErrRecord is a record the user does not reach.
var ErrRecord = errors.New("directories: the user does not reach the record")

// MoveRecords puts the records ids of model in the directory dir (zero: the
// root of the user's tree: out of its directories) — records the user
// reaches (when the model is shared), in a directory they organize.
func (a *Access) MoveRecords(ctx context.Context, u uuid.UUID, space, model_ string, ids []string, dir uuid.UUID) error {
	k, err := a.MayOrganize(ctx, u, space, dir)
	if err != nil {
		return err
	}
	if err := allows(k, model_); err != nil {
		return err
	}
	others := k.Owner != u
	for _, id := range ids {
		on, err := a.Sharing.RoleOf(ctx, u.String(), model_, id)
		unknown := errors.Is(err, shared.ErrUnknownResource)
		switch {
		case unknown:
			// not shared: the application's permissions decided
		case err != nil:
			return err
		case !on.Visible():
			return ErrRecord
		}
		if others {
			// in another's tree: out of its directory, who organizes it
			// only; into another directory (who reaches it reaches the
			// record: others than the ones of where it was, maybe), who may
			// share it only
			cur, err := a.Store.PlaceOf(k, model_, id)
			if err != nil {
				return err
			}
			if cur != uuid.Nil {
				if _, err := a.MayOrganize(ctx, u, space, cur); err != nil {
					return err
				}
			}
			if dir != uuid.Nil && dir != cur && !unknown && !on.Allows(shared.PermShare) {
				return ErrRecord
			}
		}
		if dir == uuid.Nil {
			err = a.Store.Unplace(k, model_, id)
		} else {
			err = a.Store.Place(k, model_, id, dir, u)
		}
		if err != nil {
			return err
		}
	}
	return nil
}
