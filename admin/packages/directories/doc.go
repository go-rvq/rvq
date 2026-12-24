// Package directories organizes records in directories, as a drive does
// (go-rvq/rvq#48): each user a tree of directories by space — a set of
// models filed together (an application's: "publications") —, each record
// in at most one place of each tree (a place of a user's: moving it changes
// that tree alone, never the record nor another's tree; none, at the root).
//
// A directory is a node of its tree (x/nestedset, the tree of a space and an
// owner: Key): moved under any other of the tree but itself or one of its
// own (ErrCycle); deleted to the trash with its subdirectories, never with a
// record — the records of its subtree go up to its parent (the root), and
// back when it is restored (where they were left). An item of a directory
// is a record (a model and an id) or a link to a directory of another's
// tree (shared with the user: a shortcut in the user's own tree); a user may
// name a directory of another's apart (Name: the user's own name, the
// original as it was).
//
// The Store keeps the rules of the trees; Access, who reaches what: a
// directory shared whole (admin/packages/shared: Leitor, Editor, Gestor) —
// its subdirectories, its records, the ones placed later too —, a record of
// it reached by a role of its own model never stronger than its owner's on
// it (access.go). A directory made another's (the action of a new owner of
// shared) goes to their tree alone or with all in it; a record made in a
// directory (Access.Adopt) is of its owner, who made it its author: an
// author and when it was made never change, an owner does (transfer.go).
//
// The screens (admin.go): Access.Navigator puts the navigator above the
// listing of a model of a space — the way to the directory of the query
// (ParamDir), its directories, then its records; the dialogs, Move to… on a
// row and on the records marked, the dragging —; Access.Admin, the model of
// the directories out of the menu, the dialogs of their sharing. The levels
// and what a user may do there, apart from the screens: nav.go, ops.go. The
// guide of the users: user_docs (Under: the application hangs it under the
// model of the listing).
package directories
