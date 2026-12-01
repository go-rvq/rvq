package workspace

import (
	"context"

	"github.com/go-rvq/rvq/admin/packages/user"
	"github.com/go-rvq/rvq/x/lifecycle"
	"github.com/go-rvq/rvq/x/migrate"
	"gorm.io/gorm"
)

// Key is the node of the package in the graphs of the commands
// (x/lifecycle).
const Key lifecycle.Key = "rvq/workspace"

// its migrations, in the graph of every package's (x/migrate): after the
// users' (the groups its workspaces are of)
func init() {
	migrate.Graph.Add(lifecycle.Node{
		Key:   Key,
		After: []lifecycle.Key{user.Key},
		Start: migrate.Func(func(_ context.Context, db *gorm.DB) error { return Migrate(db) }),
	})
}

// Migrate makes the tables of the workspaces.
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&Workspace{}, &WorkspaceGroup{}, &WorkspaceDefault{})
}
