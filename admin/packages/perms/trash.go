package perms

import (
	"context"
	"fmt"
	"github.com/go-rvq/rvq/x/migrate"
	"net/http"
	"reflect"
	"strings"
	"sync"

	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/gorm2op"
	"github.com/go-rvq/rvq/admin/softdelete"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/perm"
	"gorm.io/gorm"
)

// FilterTabTrash is the listing filter tab id that shows soft-deleted records.
const FilterTabTrash = "trash"

// TrashOptions configures SetupTrash.
type TrashOptions struct {
	// TableName of the soft-deletable model (required for the trash query and
	// the restore update).
	TableName string
	// OnRestore, when set, is called with the restored ids after a successful
	// restore (e.g. to write an audit record).
	OnRestore func(ctx *web.EventContext, ids []string) error
	// MayRestore, when set, says whether the user of ctx may restore the
	// deleted record obj — the application's rule of the record (its owner,
	// its parent's access), beside the permission of the model: checked of
	// each record before any is restored; one refused, none restored.
	MayRestore func(ctx *web.EventContext, obj any) bool
}

// SetupTrash turns a soft-delete listing into a trash-enabled one, gated by the
// PermTrash ('trash') listing permission: a "Trash" filter tab after the
// model's own tabs — after an "All" one, the default, when it has none —, the
// unscoped trash query and a restore bulk action are all only available to
// subjects allowed the trash verb (backend enforced). Deleted records use
// gorm's soft delete, so they are hidden from the default listing. The tab is
// added when the listing renders (presets.FilterTabsWrapper): the model's
// FilterTabsFunc, set before or after, keeps it.
//
// Once per model: a second call (the model's own, after AutoTrash's, say)
// only completes the options of the first — its OnRestore, its MayRestore, a
// TableName the first lacked —, no second tab nor action.
func SetupTrash(mb *presets.ModelBuilder, db *gorm.DB, opts TrashOptions) {
	trashSetupsMu.Lock()
	if prev := trashSetups[mb]; prev != nil {
		if opts.OnRestore != nil {
			prev.OnRestore = opts.OnRestore
		}
		if opts.MayRestore != nil {
			prev.MayRestore = opts.MayRestore
		}
		if prev.TableName == "" {
			prev.TableName = opts.TableName
		}
		trashSetupsMu.Unlock()
		return
	}
	// the closures below read opts: what a second call sets reaches them
	trashSetups[mb] = &opts
	trashSetupsMu.Unlock()

	registerMessages(mb.Builder())
	lb := mb.Listing()

	// the trash is the listing's tab of it, to who may see it (LIST | TRASH);
	// a record with a time of deletion is in it (DETAIL | TRASH): read only,
	// none of its actions but those available there (presets.TrashPolicy)
	lb.SetInTrashFunc(func(ctx *web.EventContext) bool {
		return ctx.R.URL.Query().Get(presets.ActiveFilterTabQueryKey) == FilterTabTrash &&
			mb.Permissioner().ReqListDo(ctx.R, PermTrash).Allowed()
	})
	mb.SetDeletedFunc(func(obj any) bool { return !deletedAtOf(obj).IsZero() })

	lb.AppendFilterTabsWrapper(func(ctx *web.EventContext, tabs []*presets.FilterTab) []*presets.FilterTab {
		if mb.Permissioner().ReqListDo(ctx.R, PermTrash).Denied() {
			return tabs
		}
		m := msgs(ctx.Context())
		if len(tabs) == 0 {
			tabs = append(tabs, &presets.FilterTab{Label: m.TabAll, Default: true})
		}
		// on the right, its icon alone (its name a tooltip): apart from the
		// tabs of the records there are
		return append(tabs, &presets.FilterTab{ID: FilterTabTrash, Label: m.TabTrash,
			Icon: "mdi-trash-can-outline", End: true})
	})

	// who deletes a record, and from where (softdelete.Deletion)
	deletion := hasDeletion(mb.NewModel())
	if err := migrate.Auto(db, func(db *gorm.DB) error { return MigrateDeleted(db, opts.TableName, mb.NewModel()) }); err != nil {
		panic(err)
	}
	offerTrashMigration(mb.Builder(), opts.TableName, mb.NewModel())
	installDeletedColumns(mb, db, opts.TableName)

	mb.UpdateDataOperator(func(do presets.DataOperator) presets.DataOperator {
		return do.(*gorm2op.DataOperatorBuilder).WithDeleteCallbacks(func(cb *gorm2op.Callbacks[*gorm2op.DataOperatorBuilder]) {
			cb.Post(func(state *gorm2op.CallbackState) error {
				if !deletion {
					return nil
				}
				var r *http.Request
				if state.Ctx != nil {
					r = state.Ctx.R
				}
				return state.DB.Session(&gorm.Session{NewDB: true}).Unscoped().
					Model(state.Obj).UpdateColumns(DeletedBy(r)).Error
			})
		}).WrapPrepare(func(old gorm2op.Preparer) gorm2op.Preparer {
			return func(db *gorm.DB, mode gorm2op.Mode, obj interface{}, id model.ID, params *presets.SearchParams, ctx *web.EventContext) *gorm.DB {
				db = old(db, mode, obj, id, params, ctx)
				if mode == gorm2op.Search && params != nil &&
					params.Query.Get(presets.ActiveFilterTabQueryKey) == FilterTabTrash &&
					mb.Permissioner().ReqListDo(ctx.R, PermTrash).Allowed() {
					db = db.Unscoped().Where(opts.TableName + ".deleted_at IS NOT NULL")
				}
				// a record of the trash opens — its detail, its history, as
				// the parent of its children —: fetched deleted, by who may
				// see the trash. Only a deleted one: unscoped, its preloads
				// would bring its deleted children too
				if (mode.Has(gorm2op.Fetch) || mode.Has(gorm2op.FetchTitle)) && ctx != nil && ctx.R != nil &&
					mb.Permissioner().ReqListDo(ctx.R, PermTrash).Allowed() && inTrash(db, mb, opts.TableName, id) {
					db = db.Unscoped()
				}
				return db
			}
		})
	})

	// the permissions of the trash, in the tree: browsing it (the listing's)
	mb.AppendListPermActions(func() []*presets.PermNodeAction {
		return []*presets.PermNodeAction{{Name: PermTrash,
			Title:       func(ctx context.Context) string { return msgs(ctx).PermTrashTitle },
			Description: func(ctx context.Context) string { return msgs(ctx).PermTrashDesc }}}
	})

	// restoring: of the records chosen in the trash, each of its own
	// permission (@restore); the listing's asks only the trash's
	lb.BulkAction(ActionRestore).
		SetI18nLabel(func(ctx context.Context) string { return msgs(ctx).Restore }).
		Icon("mdi-restore").
		// in the trash only: what it brings back is there
		SetTrash(presets.TrashOnly).
		SetPerm(perm.PermVerifier().Func(func(v *perm.Verifier) *perm.Verifier { return v.Do(PermTrash) })).
		UpdateFunc(func(selectedIds []string, ctx *web.EventContext, r *web.EventResponse) error {
			return restoreRecords(ctx, mb, db, deletion, selectedIds)
		})

	// and the record's, in its detail and in its row of the trash: of its
	// permission (@restore — the tree's, the action's own)
	mb.Detailing().Action(ActionRestore).
		SetI18nLabel(func(ctx context.Context) string { return msgs(ctx).PermRestoreTitle }).
		SetI18nDescription(func(ctx context.Context) string { return msgs(ctx).PermRestoreDesc }).
		Icon("mdi-restore").
		SetPermName(PermRestore).
		SetTrash(presets.TrashOnly).
		ShowInList().
		SetEnabledObj(func(obj any, _ string, _ *web.EventContext) (bool, error) {
			return !deletedAtOf(obj).IsZero(), nil
		}).
		OnClick(func(_ *web.EventContext, id string, _ any) string {
			return web.Plaid().EventFunc(EventRestore).Query(presets.ParamID, id).Go()
		})
	mb.RegisterEventFunc(EventRestore, func(ctx *web.EventContext) (r web.EventResponse, err error) {
		if err = restoreRecords(ctx, mb, db, deletion, []string{ctx.R.FormValue(presets.ParamID)}); err != nil {
			return
		}
		ctx.Flash = msgs(ctx.Context()).RestoredNotice
		r.Reload = true
		return
	})
}

// ActionRestore is the action that restores deleted records: the trash's,
// of those chosen, and the detail's, of its record; EventRestore, the
// event of the detail's.
const (
	ActionRestore = "restore"
	EventRestore  = "perms_restore"
)

// restoreRecords brings back the deleted records of the ids of mb: who may
// browse its trash (@trash), each of them of its permission (@restore) and
// of the application's rule (TrashOptions.MayRestore) — one not, none
// restored (the error names them). Then TrashOptions.OnRestore.
func restoreRecords(ctx *web.EventContext, mb *presets.ModelBuilder, db *gorm.DB, deletion bool, ids []string) error {
	if mb.Permissioner().ReqListDo(ctx.R, PermTrash).Denied() {
		return perm.PermissionDenied
	}
	opts := trashOptionsOf(mb)
	var refused []string
	for _, id := range ids {
		mid, err := mb.ParseRecordID(id)
		if err != nil {
			return err
		}
		obj := mb.NewModel()
		mid.SetTo(obj)
		// deleted: out of the scoped queries
		if err = db.Session(&gorm.Session{NewDB: true}).Unscoped().Table(opts.TableName).Where(obj).First(obj).Error; err != nil {
			return err
		}
		if mb.Permissioner().ReqObjectActioner(ctx.R, obj, PermRestore).Denied() ||
			(opts.MayRestore != nil && !opts.MayRestore(ctx, obj)) {
			refused = append(refused, mb.RecordTitle(obj, ctx))
		}
	}
	if len(refused) > 0 {
		return fmt.Errorf(msgs(ctx.Context()).RestoreDenied, strings.Join(refused, ", "))
	}
	if err := db.Session(&gorm.Session{}).Unscoped().
		Table(opts.TableName).
		Where("id IN ?", ids).
		UpdateColumns(restored(deletion)).Error; err != nil {
		return err
	}
	if opts.OnRestore != nil {
		return opts.OnRestore(ctx, ids)
	}
	return nil
}

// inTrash says whether the record id of mb (of the table) is deleted.
func inTrash(db *gorm.DB, mb *presets.ModelBuilder, table string, id model.ID) bool {
	if id.IsZero() || table == "" {
		return false
	}
	obj := mb.NewModel()
	id.SetTo(obj)
	var n int64
	db.Session(&gorm.Session{NewDB: true}).Unscoped().Table(table).Where(obj).
		Where(table + ".deleted_at IS NOT NULL").Count(&n)
	return n > 0
}

// trashOptionsOf are the options of the trash of mb (SetupTrash).
func trashOptionsOf(mb *presets.ModelBuilder) TrashOptions {
	trashSetupsMu.Lock()
	defer trashSetupsMu.Unlock()
	if o := trashSetups[mb]; o != nil {
		return *o
	}
	return TrashOptions{}
}

// trashSetups are the options of the models whose trash SetupTrash set up.
var (
	trashSetupsMu sync.Mutex
	trashSetups   = map[*presets.ModelBuilder]*TrashOptions{}
)

// AutoTrash sets up the trash (SetupTrash) of every model of b made from now
// on whose records are soft-deleted — a gorm.DeletedAt field —, listed by
// the gorm data operator, not a singleton: the default of a soft-delete
// listing. Before the models.
func AutoTrash(b *presets.Builder, db *gorm.DB) {
	b.ModelConfigurators.Append(presets.ModelConfiguratorFunc(func(mb *presets.ModelBuilder) {
		if mb.GetSingleton() {
			return
		}
		if _, ok := mb.CurrentDataOperator().(*gorm2op.DataOperatorBuilder); !ok {
			return
		}
		if table, ok := softDeleteTable(db, mb.NewModel()); ok {
			SetupTrash(mb, db, TrashOptions{TableName: table})
		}
	}))
}

// softDeleteTable is the table of obj's model when its records are
// soft-deleted: a gorm.DeletedAt field.
func softDeleteTable(db *gorm.DB, obj any) (string, bool) {
	stmt := &gorm.Statement{DB: db}
	if err := stmt.Parse(obj); err != nil || stmt.Schema == nil {
		return "", false
	}
	for _, f := range stmt.Schema.Fields {
		if f.FieldType == reflect.TypeOf(gorm.DeletedAt{}) && f.DBName != "" {
			return stmt.Schema.Table, true
		}
	}
	return "", false
}

// restored are the columns of records restored: not deleted — by nobody, from
// nowhere, when the model keeps who deleted them.
func restored(deletion bool) map[string]any {
	if deletion {
		return softdelete.Restored()
	}
	return map[string]any{"deleted_at": nil}
}
