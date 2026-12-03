// Package workspace is the workspaces of the admin (go-rvq/rvq#21): views of
// it — a name, an icon, the items of the main menu it shows, how the menu
// opens, where it begins — personal (a user's) or of groups (their
// members'). The admin whole is the workspace Administration (AdminName). A
// workspace narrows the menu only (presets.MenuView): what the permissions
// deny stays out, a page out of it is still reached by its address. Its name
// is in the address (/admin/@name, presets' views); the home of the admin
// with none goes to the default (of this browser, of the device, of the
// user, of a group, in this order).
package workspace

import (
	"encoding/json"
	"regexp"
	"strings"
	"time"

	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/web/str_utils"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// AdminName is the name of the admin whole in the address (/admin/@admin):
// the workspace of every item the permissions allow.
const AdminName = "admin"

// The kinds of device a default is of ("" any).
const (
	DeviceAny      = ""
	DevicePhone    = "phone"
	DeviceTablet   = "tablet"
	DeviceComputer = "computer"
)

// Devices are the kinds of device a default may be of, any first.
var Devices = []string{DeviceAny, DevicePhone, DeviceTablet, DeviceComputer}

// Workspace is a view of the admin: a user's (OwnerID), or of groups (no
// owner: WorkspaceGroup).
type Workspace struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	CreatedAt time.Time
	UpdatedAt time.Time

	Name string `gorm:"size:80;not null"`
	// Slug is its name in the address (/admin/@slug): of its name, unique
	// among the workspaces a user sees.
	Slug string `gorm:"size:63;not null;index"`
	Icon string `gorm:"size:80"`
	// OwnerID is the user it is of; zero, of its groups.
	OwnerID model.UUID `gorm:"type:uuid;index"`
	// Items are the keys of the items of the menu it shows (presets'
	// MenuView.Items), JSON.
	Items string `gorm:"type:text"`
	// Menu is how the menu opens (presets.MenuState: visible, hidden, rail;
	// "": as the browser keeps it).
	Menu string `gorm:"size:16"`
	// Home is where it begins: a path of the admin ("": its first page).
	Home     string `gorm:"size:400"`
	Position int    `gorm:"not null;default:0"`

	// Groups are the ids of its groups (WorkspaceGroup), of a workspace of
	// groups; DefaultFor the kinds of device it is their default on
	// (WorkspaceDefault) — what its form edits.
	Groups     []string `gorm:"-"`
	DefaultFor []string `gorm:"-"`
	// System: registered by the application (Store.System), every user's;
	// kept in no table, changed by none
	System bool `gorm:"-"`
}

// BeforeCreate gives it its id.
func (w *Workspace) BeforeCreate(*gorm.DB) error {
	if w.ID == uuid.Nil {
		w.ID = uuid.New()
	}
	return nil
}

// String is its name (its title in the admin).
func (w *Workspace) String() string { return w.Name }

// ItemKeys are the keys of its items.
func (w *Workspace) ItemKeys() (keys []string) {
	if strings.TrimSpace(w.Items) == "" {
		return nil
	}
	_ = json.Unmarshal([]byte(w.Items), &keys)
	return
}

// SetItemKeys makes keys its items.
func (w *Workspace) SetItemKeys(keys []string) {
	if len(keys) == 0 {
		w.Items = ""
		return
	}
	b, _ := json.Marshal(keys)
	w.Items = string(b)
}

// OfGroups says it is of groups (no owner).
func (w *Workspace) OfGroups() bool { return w.OwnerID.IsZero() }

// WorkspaceGroup is a group of a workspace of groups: its members see it.
type WorkspaceGroup struct {
	WorkspaceID uuid.UUID `gorm:"type:uuid;primaryKey"`
	GroupID     uuid.UUID `gorm:"type:uuid;primaryKey;index"`
}

// WorkspaceDefault is the workspace a user — or the members of a group —
// begin in, on a kind of device ("" any).
type WorkspaceDefault struct {
	// OwnerKind is "user" or "group".
	OwnerKind   string    `gorm:"size:8;primaryKey"`
	OwnerID     uuid.UUID `gorm:"type:uuid;primaryKey"`
	Device      string    `gorm:"size:16;primaryKey"`
	WorkspaceID uuid.UUID `gorm:"type:uuid;not null;index"`
}

// The kinds of owner of a default.
const (
	OwnerUser  = "user"
	OwnerGroup = "group"
)

var slugJunk = regexp.MustCompile(`[^a-z0-9]+`)

// SlugOf is the name of the address of a workspace named name: its letters
// and digits (no accents), hyphens between; never AdminName ("admin-2"), never
// empty ("espaco").
func SlugOf(name string) string {
	s := slugJunk.ReplaceAllString(strings.ToLower(str_utils.RemoveAccents(name)), "-")
	s = strings.Trim(s, "-")
	if len(s) > 50 {
		s = strings.TrimRight(s[:50], "-")
	}
	switch s {
	case "":
		return "espaco"
	case AdminName:
		return AdminName + "-2"
	}
	return s
}
