package activity

import (
	"context"
	"errors"
	"fmt"
	"github.com/go-rvq/rvq/x/migrate"
	"github.com/go-rvq/rvq/x/place"
	"reflect"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/admin/utils/uuidkey"
	"github.com/go-rvq/rvq/x/ui/vuetify"

	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/perm"
	"gorm.io/gorm"
)

const (
	Create = 1 << iota
	Delete
	Update
)

type contextKey int

const (
	CreatorContextKey contextKey = iota
	DBContextKey
)

// @snippet_begin(ActivityBuilder)
type Builder struct {
	db                *gorm.DB    // global db
	creatorContextKey interface{} // get the creator from context
	dbContextKey      interface{} // get the db from context

	lmb      *presets.ModelBuilder // log model builder
	logModel ActivityLogInterface  // log model

	models          []*ModelBuilder                   // registered model builders
	tabHeading      func(ActivityLogInterface) string // tab heading format
	permPolicy      *perm.PolicyBuilder               // permission policy
	logModelInstall presets.ModelInstallFunc
	// placeFunc is where an address is (PlaceFunc): the place of a log's IP
	placeFunc func(ip string) place.Place
}

// PlaceFunc sets how the place of the address an action came from is
// learned — an application that locates addresses (a GeoIP database) —: a
// log shows the place (its map, with coordinates) and the address in its
// tooltip. nil: the address alone.
func (ab *Builder) PlaceFunc(f func(ip string) place.Place) *Builder {
	ab.placeFunc = f
	return ab
}

// @snippet_end

func (ab *Builder) ModelInstall(pb *presets.Builder, m *presets.ModelBuilder) error {
	ab.RegisterModel(m)
	return nil
}

func (ab *Builder) WrapLogModelInstall(w func(presets.ModelInstallFunc) presets.ModelInstallFunc) *Builder {
	ab.logModelInstall = w(ab.logModelInstall)
	return ab
}

func (ab *Builder) PermPolicy(v *perm.PolicyBuilder) *Builder {
	ab.permPolicy = v
	return ab
}

func New(db *gorm.DB, logModel ...ActivityLogInterface) *Builder {
	uuidkey.MustRegister(db) // its records have UUID keys
	ab := &Builder{
		db:                db,
		creatorContextKey: CreatorContextKey,
		dbContextKey:      DBContextKey,
	}

	ab.logModelInstall = ab.defaultLogModelInstall
	if len(logModel) > 0 {
		ab.logModel = logModel[0]
	} else {
		ab.logModel = &ActivityLog{}
	}

	if err := migrate.Auto(db, func(db *gorm.DB) error { return db.AutoMigrate(ab.logModel) }); err != nil {
		panic(err)
	}

	ab.permPolicy = perm.PolicyFor(perm.Anybody).WhoAre(perm.Denied).
		ToDo(presets.PermUpdate, presets.PermDelete, presets.PermDeleteWithRelated, presets.PermCreate).On("*:activity_logs").On("*:activity_logs:*")

	return ab
}

// GetActivityLogs get activity logs
func (ab Builder) GetActivityLogs(m interface{}, db *gorm.DB) []*ActivityLog {
	objs := ab.GetCustomizeActivityLogs(m, db)
	if objs == nil {
		return nil
	}

	logs, ok := objs.(*[]*ActivityLog)
	if !ok {
		return nil
	}
	return *logs
}

// GetCustomizeActivityLogs get customize activity logs
func (ab Builder) GetCustomizeActivityLogs(m interface{}, db *gorm.DB) interface{} {
	mb, ok := ab.GetModelBuilder(m)

	if !ok {
		return nil
	}

	if db == nil {
		db = ab.db
	}

	keys := mb.KeysValue(m)
	logs := ab.NewLogModelSlice()
	err := db.Where("model_name = ? AND model_keys = ?", mb.typ.Name(), keys).Find(logs).Error
	if err != nil {
		return nil
	}
	return logs
}

// NewLogModelData new a log model data
func (ab Builder) NewLogModelData() interface{} {
	return reflect.New(reflect.Indirect(reflect.ValueOf(ab.logModel)).Type()).Interface()
}

// NewLogModelSlice new a log model slice
func (ab Builder) NewLogModelSlice() interface{} {
	sliceType := reflect.SliceOf(reflect.PointerTo(reflect.Indirect(reflect.ValueOf(ab.logModel)).Type()))
	slice := reflect.New(sliceType)
	slice.Elem().Set(reflect.MakeSlice(sliceType, 0, 0))
	return slice.Interface()
}

// CreatorContextKey change the default creator context key
func (ab *Builder) CreatorContextKey(key interface{}) *Builder {
	ab.creatorContextKey = key
	return ab
}

// DBContextKey change the default db context key
func (ab *Builder) DBContextKey(key interface{}) *Builder {
	ab.dbContextKey = key
	return ab
}

func (ab *Builder) TabHeading(f func(log ActivityLogInterface) string) *Builder {
	ab.tabHeading = f
	return ab
}

// RegisterModels register mutiple models
func (ab *Builder) RegisterModels(models ...interface{}) *Builder {
	for _, model := range models {
		ab.RegisterModel(model)
	}
	return ab
}

// Model register a model and return model builder
func (ab *Builder) RegisterModel(m interface{}) (mb *ModelBuilder) {
	if m, exist := ab.GetModelBuilder(m); exist {
		return m
	}

	model := getBasicModel(m)
	if model == nil {
		panic(fmt.Sprintf("%v is nil", m))
	}

	reflectType := reflect.Indirect(reflect.ValueOf(model)).Type()
	if reflectType.Kind() != reflect.Struct {
		panic(fmt.Sprintf("%v is not a struct", reflectType.Name()))
	}

	keys := getPrimaryKey(reflectType)
	mb = &ModelBuilder{
		typ:      reflectType,
		activity: ab,

		keys:          keys,
		ignoredFields: keys,
	}
	ab.models = append(ab.models, mb)

	if presetModel, ok := m.(*presets.ModelBuilder); ok {
		ab.installModelBuilder(mb, presetModel)
	}

	return mb
}

func (ab *Builder) installModelBuilder(mb *ModelBuilder, presetModel *presets.ModelBuilder) {
	mb.presetModel = presetModel

	// every audited resource gets a detail action to view its activity log
	mb.InstallLogViewAction(presetModel)

	editing := presetModel.Editing()
	d := presetModel.Detailing()

	// the record's activity log, rendered inline — the same timeline the log
	// view action opens in a dialog (it was a placeholder returning an empty
	// timeline, so the field showed nothing)
	d.Field(Timeline).ComponentFunc(func(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
		id := presetModel.MustRecordID(field.Obj).String()
		logs, err := mb.RecordLogs(id)
		if err != nil {
			return vuetify.VAlert(h.Text(err.Error())).
				Type(vuetify.TypeError).Variant(vuetify.VariantTonal).Density(vuetify.DensityCompact)
		}
		return mb.logTimeline(ctx, logs)
	})

	editing.WrapSaveFunc(func(in presets.SaveFunc) presets.SaveFunc {
		return func(obj interface{}, id model.ID, ctx *web.EventContext) (err error) {
			// make this (audited) model's origin available to nested has-many
			// saves so their child changes are logged too.
			ctx.R = ctx.R.WithContext(ab.injectAssociationAuditor(ContextWithRequestInfo(ctx.R.Context(), ctx.R)))

			if mb.skip&Update != 0 && mb.skip&Create != 0 {
				return in(obj, id, ctx)
			}

			old, ok := findOld(obj, ab.getDBFromContext(ctx.R.Context()))
			if err = in(obj, id, ctx); err != nil {
				return err
			}

			// gorm2op.Save creates when the id is zero and updates otherwise
			// (operator.go Save). Mirror that: a zero id (or no existing row)
			// is a create, a non-zero id with an existing row is an edit.
			if id.IsZero() || !ok {
				if mb.skip&Create == 0 {
					return mb.AddRecords(ActivityCreate, ContextWithRequestInfo(ctx.R.Context(), ctx.R), obj)
				}
				return
			}

			if mb.skip&Update == 0 {
				return mb.AddEditRecordWithOldCtx(ContextWithRequestInfo(ctx.R.Context(), ctx.R), old, obj)
			}

			return
		}
	})

	editing.CreatingBuilder().WrapCreateFunc(func(in presets.CreateFunc) presets.CreateFunc {
		return func(obj interface{}, ctx *web.EventContext) (err error) {
			ctx.R = ctx.R.WithContext(ab.injectAssociationAuditor(ContextWithRequestInfo(ctx.R.Context(), ctx.R)))

			if mb.skip&Create != 0 {
				return in(obj, ctx)
			}
			if err = in(obj, ctx); err != nil {
				return err
			}
			return mb.AddRecords(ActivityCreate, ContextWithRequestInfo(ctx.R.Context(), ctx.R), obj)
		}
	})

	presetModel.Listing().WrapDeleteFunc(func(in presets.DeleteFunc) presets.DeleteFunc {
		return func(obj interface{}, id model.ID, cascade bool, ctx *web.EventContext) (err error) {
			if mb.skip&Delete != 0 {
				return in(obj, id, false, ctx)
			}

			old, ok := findOldWithSlug(obj, id, ab.getDBFromContext(ctx.R.Context()))
			if err = in(obj, id, false, ctx); err != nil {
				return err
			}

			if ok {
				return mb.AddRecords(ActivityDelete, ContextWithRequestInfo(ctx.R.Context(), ctx.R), old)
			}

			return
		}
	})
}

// GetModelBuilder 	get model builder
func (ab Builder) GetModelBuilder(v interface{}) (*ModelBuilder, bool) {
	var isPreset bool
	if _, ok := v.(*presets.ModelBuilder); ok {
		isPreset = true
	}

	typ := reflect.Indirect(reflect.ValueOf(getBasicModel(v))).Type()
	for _, m := range ab.models {
		if m.typ == typ {
			if !isPreset {
				return m, true
			}

			if isPreset && m.presetModel == v {
				return m, true
			}
		}
	}
	return &ModelBuilder{}, false
}

// GetModelBuilder 	get model builder
func (ab Builder) MustGetModelBuilder(v interface{}) *ModelBuilder {
	mb, ok := ab.GetModelBuilder(v)
	if !ok {
		panic(fmt.Sprintf("model %v is not registered", v))
	}
	return mb
}

// GetModelBuilders 	get all model builders
func (ab Builder) GetModelBuilders() []*ModelBuilder {
	return ab.models
}

// AddRecords add records log
func (ab *Builder) AddRecords(action string, ctx context.Context, vs ...interface{}) error {
	if len(vs) == 0 {
		return errors.New("data are empty")
	}

	for _, v := range vs {
		if mb, ok := ab.GetModelBuilder(v); ok {
			if err := mb.AddRecords(action, ctx, v); err != nil {
				return err
			}
		}
	}

	return nil
}

// AddCustomizedRecord add customized record
func (ab *Builder) AddCustomizedRecord(action string, diff bool, ctx context.Context, obj interface{}) error {
	if mb, ok := ab.GetModelBuilder(obj); ok {
		return mb.AddCustomizedRecord(action, diff, ctx, obj)
	}

	return fmt.Errorf("can't find model builder for %v", obj)
}

// AddActionDiffsRecordCtx logs the action of obj with its diffs, by the
// model builder of obj (ModelBuilder.AddActionDiffsRecordCtx).
func (ab *Builder) AddActionDiffsRecordCtx(ctx context.Context, action string, obj interface{}, diffs []Diff) error {
	if mb, ok := ab.GetModelBuilder(obj); ok {
		return mb.AddActionDiffsRecordCtx(ctx, action, obj, diffs)
	}
	return fmt.Errorf("can't find model builder for %v", obj)
}

// AddViewRecord add view record
func (ab *Builder) AddViewRecord(creator interface{}, v interface{}, db *gorm.DB) error {
	if mb, ok := ab.GetModelBuilder(v); ok {
		return mb.AddViewRecord(creator, v, db)
	}

	return fmt.Errorf("can't find model builder for %v", v)
}

// AddDeleteRecord	add delete record
func (ab *Builder) AddDeleteRecord(creator interface{}, v interface{}, db *gorm.DB) error {
	if mb, ok := ab.GetModelBuilder(v); ok {
		return mb.AddDeleteRecord(creator, v, db)
	}

	return fmt.Errorf("can't find model builder for %v", v)
}

// AddSaverRecord will save a create log or a edit log
func (ab *Builder) AddSaveRecord(creator interface{}, now interface{}, db *gorm.DB) error {
	if mb, ok := ab.GetModelBuilder(now); ok {
		return mb.AddSaveRecord(creator, now, db)
	}

	return fmt.Errorf("can't find model builder for %v", now)
}

// AddCreateRecord add create record
func (ab *Builder) AddCreateRecord(creator interface{}, v interface{}, db *gorm.DB) error {
	if mb, ok := ab.GetModelBuilder(v); ok {
		return mb.AddCreateRecord(creator, v, db)
	}

	return fmt.Errorf("can't find model builder for %v", v)
}

// AddEditRecord add edit record
func (ab *Builder) AddEditRecord(creator interface{}, now interface{}, db *gorm.DB) error {
	if mb, ok := ab.GetModelBuilder(now); ok {
		return mb.AddEditRecord(creator, now, db)
	}

	return fmt.Errorf("can't find model builder for %v", now)
}

// AddEditRecord add edit record
func (ab *Builder) AddEditRecordWithOld(creator interface{}, old, now interface{}, db *gorm.DB) error {
	if mb, ok := ab.GetModelBuilder(now); ok {
		return mb.AddEditRecordWithOld(creator, old, now, db)
	}

	return fmt.Errorf("can't find model builder for %v", now)
}

// AddEditRecordWithOldAndContext add edit record
func (ab *Builder) AddEditRecordWithOldAndContext(ctx context.Context, old, now interface{}) error {
	if mb, ok := ab.GetModelBuilder(now); ok {
		return mb.AddEditRecordWithOld(ab.getCreatorFromContext(ctx), old, now, ab.getDBFromContext(ctx))
	}

	return fmt.Errorf("can't find model builder for %v", now)
}

// ContextWithDB is ctx with db as the database of the records added by it
// (a transaction of the caller: the record kept or undone with it).
func (ab *Builder) ContextWithDB(ctx context.Context, db *gorm.DB) context.Context {
	return context.WithValue(ctx, ab.dbContextKey, db)
}

// GetDB get db from context
func (ab *Builder) getDBFromContext(ctx context.Context) *gorm.DB {
	if contextdb := ctx.Value(ab.dbContextKey); contextdb != nil {
		return contextdb.(*gorm.DB)
	}
	return ab.db
}

// GetDB get creator from context
func (ab *Builder) getCreatorFromContext(ctx context.Context) interface{} {
	if creator := ctx.Value(ab.creatorContextKey); creator != nil {
		return creator
	}
	return ""
}
