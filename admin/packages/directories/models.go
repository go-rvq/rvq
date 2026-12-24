package directories

import (
	"time"

	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/admin/softdelete"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// The tables of the package are of the prefix dirs_ (dirs_directories,
// dirs_items, dirs_names: go-rvq/rvq#48) — short, the package's own.

// LinkModel is the model of an item that is a link to a directory (its
// record id the directory's).
const LinkModel = "@directory"

// MaxName is the longest name of a directory.
const MaxName = 200

// Directory is a directory of a tree: its space, its owner, its tree (Key),
// its parent (none: at the root), its name, its interval (x/nestedset), who
// made it; in the trash, the parent it had and the directory whose deletion
// took it (none: its own).
type Directory struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	CreatedAt time.Time
	UpdatedAt time.Time

	Space    string     `gorm:"size:64;not null"`
	OwnerID  model.UUID `gorm:"type:uuid;not null;index"`
	Tree     string     `gorm:"size:120;not null;index"`
	ParentID model.UUID `gorm:"type:uuid;index"`
	Name     string     `gorm:"size:200;not null"`
	Lft      int        `gorm:"not null;default:0"`
	Rgt      int        `gorm:"not null;default:0"`
	Depth    int        `gorm:"not null;default:0"`

	// CreatedByID is its author and CreatedAt when it was made: never
	// changed (a new owner neither); OwnedAt is when its owner became it
	// (made, or a new owner).
	CreatedByID     model.UUID `gorm:"type:uuid"`
	OwnedAt         time.Time
	DeletedParentID model.UUID `gorm:"type:uuid"`
	DeletedWithID   model.UUID `gorm:"type:uuid;index"`
	softdelete.Deletion
}

// TableName is the table of the directories.
func (Directory) TableName() string { return "dirs_directories" }

// BeforeCreate gives it its id.
func (d *Directory) BeforeCreate(*gorm.DB) error {
	if d.ID == uuid.Nil {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		d.ID = id
	}
	return nil
}

// Item is what a directory of a tree holds (none: the root's): a record —
// its model, its id — or a link to a directory (LinkModel, the directory's
// id); one place of each record in a tree. MovedFromID is the directory it
// was in when a deletion took it up (back there when it is restored).
type Item struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	CreatedAt time.Time
	UpdatedAt time.Time

	Tree        string     `gorm:"size:120;not null;uniqueIndex:idx_dirs_items_place"`
	Model       string     `gorm:"size:64;not null;uniqueIndex:idx_dirs_items_place"`
	RecordID    string     `gorm:"size:64;not null;uniqueIndex:idx_dirs_items_place"`
	DirectoryID model.UUID `gorm:"type:uuid;index"`
	MovedFromID model.UUID `gorm:"type:uuid;index"`
	CreatedByID model.UUID `gorm:"type:uuid"`
}

// TableName is the table of the items of the directories.
func (Item) TableName() string { return "dirs_items" }

// IsLink says the item is a link to a directory.
func (i *Item) IsLink() bool { return i.Model == LinkModel }

// BeforeCreate gives it its id.
func (i *Item) BeforeCreate(*gorm.DB) error {
	if i.ID == uuid.Nil {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		i.ID = id
	}
	return nil
}

// Name is the name a user gives a directory of another's (the original as it
// was): one a user and a directory.
type Name struct {
	UserID      uuid.UUID `gorm:"type:uuid;primaryKey"`
	DirectoryID uuid.UUID `gorm:"type:uuid;primaryKey"`
	Name        string    `gorm:"size:200;not null"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// TableName is the table of the names of the users.
func (Name) TableName() string { return "dirs_names" }

// AutoMigrate makes the tables of the directories.
func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(&Directory{}, &Item{}, &Name{})
}
