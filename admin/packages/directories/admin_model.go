package directories

import (
	"github.com/go-rvq/rvq/admin/packages/shared"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/web"
	"github.com/google/uuid"
)

// ModelURIName is the path of the model of the directories in the admin.
const ModelURIName = "dirs-directories"

// Admin puts the model of the directories in the admin pb, out of its menu:
// the dialogs of their sharing (shared: Share, Accesses, a new owner — of
// its modes), opened by the navigator (NavOptions.Directories). Its listing
// is of the directories the user reaches. The permissions of the model are
// the application's to give (list, get, !share: never create, update,
// delete — the navigator does that by its rules); who shares a directory,
// sees its accesses and its history: who may share it (its owner, a
// Gestor); a new owner: its owner only.
func (a *Access) Admin(pb *presets.Builder) (*presets.ModelBuilder, error) {
	RegisterMessages(pb.I18n())
	mb := pb.Model(&Directory{}, presets.ModelConfig().SetModuleKey(I18nKey)).URIName(ModelURIName).InMenu(false).
		MenuIcon("mdi-folder-outline").
		// what the navigator does by its rules, never here
		SetReadonly(true).SetDeletingDisabled(true)
	mb.Listing("Name", "UpdatedAt")
	mb.Detailing("Name", "UpdatedAt")
	err := a.Sharing.Install(mb, shared.ModelOptions{Resource: resource(), Roles: Roles(), ReadScope: true,
		May: a.maySharing})
	return mb, err
}

// maySharing is the rule of the dialogs of the sharing of the directory id
// (shared.ModelOptions.May).
func (a *Access) maySharing(ctx *web.EventContext, id, action string) bool {
	u := currentUser(ctx.R)
	did, err := uuid.Parse(id)
	if u == uuid.Nil || err != nil {
		return false
	}
	on, err := a.RoleOn(ctx.R.Context(), u, did)
	if err != nil {
		return false
	}
	if action == shared.ActionTransferOwner {
		return on.Owner
	}
	return on.Allows(shared.PermShare)
}
