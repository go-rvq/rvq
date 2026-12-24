package directories

import (
	"context"
	"strings"

	"github.com/go-rvq/rvq/admin/packages/shared"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// The sharing of a directory (go-rvq/rvq#48, phase 2): a directory is
// shared whole — its subdirectories at any depth (the resource is its own
// parent: an access of a directory reaches the ones under it) and the
// records in them, the ones placed later too (a record taken out, reached no
// more). A record of a directory shared is reached by a role of its own
// model (Space.RoleOf: the role of the directory, as the model names it),
// never more than what the owner of the directory has on it (the strongest
// role of the model within both); a way never followed through another
// (shared.WithoutVia): a record reached by a directory shared is never
// shared on by placing it in another.

// Resource is the resource of the directories in the sharing (the model's
// id).
const Resource = "dirs_directories"

// The roles of a directory.
const (
	RoleReader  = "Leitor"
	RoleEditor  = "Editor"
	RoleManager = "Gestor"
)

// ActionOrganize is the action of who organizes a directory shared: makes
// subdirectories, places and takes out records (the ones they reach), moves
// in it.
const ActionOrganize = "!organize"

// Roles are the roles of a directory: Leitor sees it and what is in it,
// Editor also organizes it, Gestor also shares it (only its owner deletes
// it).
func Roles() []shared.RoleSeed {
	read := []string{presets.PermList, presets.PermGet}
	return []shared.RoleSeed{
		{Name: RoleReader, Actions: read},
		{Name: RoleEditor, Actions: append(append([]string{}, read...), ActionOrganize)},
		{Name: RoleManager, Actions: append(append([]string{}, read...), ActionOrganize, shared.PermShare)},
	}
}

// Access is the access to the directories: the trees (Store) and the
// sharing (shared).
type Access struct {
	Store   *Store
	Sharing *shared.Service
}

// Install registers the directories in the sharing — the resource, its
// roles — and a way (shared.Via) to the records of each model of the spaces
// registered (Register them before).
func (a *Access) Install() error {
	a.Sharing.Register(resource())
	a.Sharing.OnTransfer(Resource, a.transferred)
	if err := shared.SeedRoles(a.Store.DB, uuid.Nil, Resource, Roles()...); err != nil {
		return err
	}
	spacesMu.RLock()
	defer spacesMu.RUnlock()
	for _, sp := range spaces {
		for _, m := range sp.Models {
			a.Sharing.AddVia(m, &via{a: a, space: sp, model: m})
		}
	}
	return nil
}

// resource is the directories' in the sharing.
func resource() shared.Resource {
	return shared.Resource{Name: Resource, Table: "dirs_directories", OwnerColumn: "owner_id",
		ByColumn: "created_by_id", OwnedAtColumn: "owned_at", Parent: Resource, ParentColumn: "parent_id",
		TransferModes: transferModes,
		Label: func(_ context.Context, db *gorm.DB, id string) string {
			var d Directory
			if db.Unscoped().Limit(1).Find(&d, "id = ?", id).Error != nil || d.ID == uuid.Nil {
				return id
			}
			return d.Name
		}}
}

// RoleOn is the role of the user u on the directory id (its owner, an
// access of it or of one above it).
func (a *Access) RoleOn(ctx context.Context, u uuid.UUID, id uuid.UUID) (*shared.Effective, error) {
	return a.Sharing.RoleOf(ctx, u.String(), Resource, id.String())
}

// Shared are the directories shared with the user u (with them or their
// groups) — the tops of what they reach, not the ones under them —, of the
// space.
func (a *Access) Shared(ctx context.Context, u uuid.UUID, space string) ([]*Directory, error) {
	db := a.Store.DB.WithContext(ctx)
	var ids []string
	if err := db.Model(&shared.Access{}).Joins("JOIN shared_templates t ON t.id = shared_access.role_id").
		Where("shared_access.resource = ? AND shared_access.subject IN ? AND NOT t.none", Resource, a.Sharing.SubjectsOf(ctx, u.String())).
		Pluck("shared_access.record_id", &ids).Error; err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return nil, nil
	}
	var ds []*Directory
	if err := db.Where("id IN ? AND space = ? AND owner_id <> ?", ids, space, u).Order("name").Find(&ds).Error; err != nil {
		return nil, err
	}
	// a top: none of its ancestors shared with them too
	in := map[uuid.UUID]bool{}
	for _, d := range ds {
		in[d.ID] = true
	}
	var out []*Directory
	for _, d := range ds {
		top := true
		for p := d.ParentID; !p.IsZero(); {
			if in[p.UUID()] {
				top = false
				break
			}
			var up Directory
			if db.Unscoped().Select("id", "parent_id").Limit(1).Find(&up, "id = ?", p.UUID()).Error != nil || up.ID == uuid.Nil {
				break
			}
			p = up.ParentID
		}
		if top {
			out = append(out, d)
		}
	}
	return out, nil
}

// via is the way to the records of a model through the directories shared
// that hold them (shared.Via).
type via struct {
	a     *Access
	space Space
	model string
}

// RolesVia: of each directory of another's tree holding the record id that
// the user reaches, the strongest role of the model within the role of the
// directory (as the model names it: Space.RoleOf) and the role of the
// owner of the directory on the record (its owner: the role itself; one
// who may not share it: none).
func (v *via) RolesVia(ctx context.Context, user, id string) ([]*shared.Effective, error) {
	db := v.a.Store.DB.WithContext(ctx)
	var items []Item
	if err := db.Where("model = ? AND record_id = ? AND directory_id IS NOT NULL", v.model, id).Find(&items).Error; err != nil {
		return nil, err
	}
	var out []*shared.Effective
	for _, it := range items {
		var d Directory
		if err := db.Limit(1).Find(&d, "id = ?", it.DirectoryID.UUID()).Error; err != nil {
			return nil, err
		}
		if d.ID == uuid.Nil || d.OwnerID.String() == user {
			continue // gone, or of the user's own tree: nothing more
		}
		on, err := v.a.Sharing.RoleOf(ctx, user, Resource, d.ID.String())
		if err != nil {
			return nil, err
		}
		if !on.Visible() || on.Owner || on.Role == nil {
			continue
		}
		role, err := v.roleOf(db, on.Role.Name)
		if err != nil || role == nil {
			continue
		}
		owner, err := v.a.Sharing.RoleOf(ctx, d.OwnerID.String(), v.model, id)
		if err != nil {
			continue
		}
		if !owner.Owner {
			// another's record: by the directory only if its owner may
			// share it (never more than they may give)
			if !owner.Allows(shared.PermShare) {
				continue
			}
			roles, err := shared.RolesOf(db, uuid.Nil, v.model)
			if err != nil {
				return nil, err
			}
			if role = meet(roles, role, owner.Role); role == nil {
				continue
			}
		}
		out = append(out, &shared.Effective{Role: role, Resource: Resource, RecordID: d.ID.String(), Subject: on.Subject})
	}
	return out, nil
}

// roleOf is the role of the model named as the space names the role of a
// directory (nil: none).
func (v *via) roleOf(db *gorm.DB, dirRole string) (*shared.ShareTemplate, error) {
	name := dirRole
	if v.space.RoleOf != nil {
		if name = v.space.RoleOf(v.model, dirRole); name == "" {
			return nil, nil
		}
	}
	roles, err := shared.RolesOf(db, uuid.Nil, v.model)
	if err != nil {
		return nil, err
	}
	for i := range roles {
		if strings.EqualFold(roles[i].Name, name) && !roles[i].None {
			return &roles[i], nil
		}
	}
	return nil, nil
}

// meet is the strongest of roles within both a and b (a role giving nothing
// either does not; nil: none).
func meet(roles []shared.ShareTemplate, a, b *shared.ShareTemplate) *shared.ShareTemplate {
	var best *shared.ShareTemplate
	size := -1
	for i := range roles {
		r := &roles[i]
		if r.None || shared.More(a, r) || shared.More(b, r) {
			continue
		}
		if n := len(r.Actions) + len(r.Rules); n > size {
			best, size = r, n
		}
	}
	return best
}

// IDsVia: the records of the model in the directories shared with the user
// (and in the ones under them), the ones RolesVia gives a role.
func (v *via) IDsVia(ctx context.Context, user string) ([]string, error) {
	u, err := uuid.Parse(user)
	if err != nil {
		return nil, nil
	}
	tops, err := v.a.Shared(ctx, u, v.space.Name)
	if err != nil {
		return nil, err
	}
	db := v.a.Store.DB.WithContext(ctx)
	seen := map[string]bool{}
	var out []string
	for _, d := range tops {
		dirs, err := subtreeIDs(db, Key{Space: d.Space, Owner: d.OwnerID.UUID()}, d.ID)
		if err != nil {
			return nil, err
		}
		var ids []string
		if err := db.Model(&Item{}).Where("model = ? AND directory_id IN ?", v.model, dirs).Distinct("record_id").
			Pluck("record_id", &ids).Error; err != nil {
			return nil, err
		}
		for _, id := range ids {
			if seen[id] {
				continue
			}
			seen[id] = true
			if gs, err := v.RolesVia(ctx, user, id); err == nil && len(gs) > 0 {
				out = append(out, id)
			}
		}
	}
	return out, nil
}
