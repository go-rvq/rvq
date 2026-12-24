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
// The Store keeps the rules of the trees; who may do what (the owner, the
// roles of a directory shared: admin/packages/shared) is the next layer's.
package directories
