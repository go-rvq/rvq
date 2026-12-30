package presets

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"reflect"
	"strings"

	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/admin/reflect_utils"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/web/datafield"
	"github.com/go-rvq/rvq/x/i18n"
	"github.com/go-rvq/rvq/x/perm"
	"github.com/iancoleman/strcase"
	"github.com/jinzhu/inflection"
	"github.com/sunfmin/reflectutils"
)

type ModelBuilderOptionFunc func(mb *ModelBuilder)

func ModelWithID(id string) ModelBuilderOptionFunc {
	return func(mb *ModelBuilder) {
		mb.id = id
	}
}

// ModelNotInMenu keeps the model out of the side menu, from registration.
//
// It says the same as InMenu(false), but in time to matter: the menu holds one
// entry per key, and a model's id is not unique by construction — a plugin may
// register a second builder over the same type, told apart by URIName, as
// publish does for its version-list dialog. A model that never wanted a menu
// entry takes no key, and so cannot collide with the one that does.
func ModelNotInMenu() ModelBuilderOptionFunc {
	return func(mb *ModelBuilder) {
		mb.notInMenu = true
	}
}

func (f ModelBuilderOptionFunc) Apply(mb *ModelBuilder) {
	f(mb)
}

type ModelBuilderOption interface {
	Apply(mb *ModelBuilder)
}

type ModelBuilder struct {
	parent *ModelBuilder
	// recursion makes it the child of itself too (Recursive)
	recursion *recursion
	// fieldView makes it the view of a field of its parent's record
	// (FieldView): the field's permissions
	fieldView *fieldView
	// guards check each request of its pages (Guard)
	guards []func(r *http.Request) error
	model  interface{}

	ModelBuilderConfigAttributes

	p *Builder
	writeFieldBuilders,
	listFieldBuilders,
	detailFieldBuilders FieldBuilders
	// diffing: Diffing
	diffing *DiffingBuilder

	modelType reflect.Type
	notInMenu bool
	// notInGlobalSearch: the search of the top bar does not look in it
	notInGlobalSearch bool
	// globalSearchParents: the ids of the parents of a record of a child the
	// search of the top bar looks in (GlobalSearchParents)
	globalSearchParents func(obj any) IDSlice
	// globalSearchHref, when set, is the link of a record found (GlobalSearchHref)
	globalSearchHref func(ctx *web.EventContext, obj any) string
	// noRecordStateStamp turns off the state-hash fallback of the optimistic
	// lock for a model with no UpdatedAt (see SetRecordStateStamp).
	noRecordStateStamp bool
	menuIcon           string
	// menuActive, when set, says the item of the model in the menu is the
	// active one at a page of its own out of its listing (MenuActiveFunc)
	menuActive   func(r *http.Request) bool
	menuChildren MenuChildrenFunc
	// menuRecordSelector: a record of it chosen in the side menu, its
	// resources under it (MenuRecordSelector)
	menuRecordSelector *MenuRecordSelectorConfig
	// deletedFunc says a record is deleted: in the trash (SetDeletedFunc)
	deletedFunc func(obj any) bool
	// listPermActions are actions of its listing no builder knows, for the
	// permissions (AppendListPermActions)
	listPermActions []func() []*PermNodeAction
	// permSets: the sets of permissions of its own (PermSet)
	permSets map[string]*resourceSet
	// descriptionFunc is what the model is, in the language of the request
	descriptionFunc     func(ctx context.Context) string
	defaultURLQueryFunc func(*http.Request) url.Values
	fieldLabels         map[string]func(ctx *web.EventContext) string
	fieldHints          map[string]func(ctx *web.EventContext) string
	placeholders        []string
	listing             *ListingBuilder
	detailing           *DetailingBuilder
	editing             *EditingBuilder
	creating            *EditingBuilder
	editingDisabled     bool
	deletingDisabled    bool
	detailingDisabled   bool
	creatingDisabled    bool
	hasDetailing        bool
	// detailingHrefFunc is the address of the detail of a record
	// (SetDetailingHrefFunc); nil, its listing's and its id
	detailingHrefFunc DetailingHrefFunc
	rightDrawerWidth  string
	link              string
	layoutConfig      *LayoutConfig
	modelInfo         *ModelInfo
	permissioner      *ModelPermissioner
	plugins           []ModelPlugin
	subRoutesSetup    func(mux *http.ServeMux, uri string)
	routePath         string
	itemRoutePath     string

	EventsHub web.EventsHub

	children         []*ModelBuilder
	saveURI          string
	routeSetuper     func(mux *http.ServeMux, uri string)
	itemRouteSetuper []func(mux *http.ServeMux, uri string)

	verifierModel *ModelBuilder
	verifiers     perm.PermVerifiers

	detailingParentsIDResolver   ParentsModelIDResolver
	BeforeFormUnmarshallHandlers ModelFormUnmarshallHandlers
	PostFormUnmarshallHandlers   ModelFormUnmarshallHandlers

	datafield.DataField[*ModelBuilder]

	ListingRestrictionField[*ModelBuilder]
	CreatingRestrictionField[*ModelBuilder]
	EditingRestrictionField[*ModelBuilder]
	DetailingRestrictionField[*ModelBuilder]
	DeletingRestrictionField[*ModelBuilder]
	DeletingWithRelatedRestrictionField[*ModelBuilder]
}

func NewModelBuilder(p *Builder, model interface{}, options ...ModelBuilderOption) (mb *ModelBuilder) {
	mb = datafield.New(&ModelBuilder{
		p:     p,
		model: model,
	})

	mb.modelType = reflect.TypeOf(model)
	if mb.modelType.Kind() != reflect.Ptr {
		panic(fmt.Sprintf("model %#+v must be pointer", model))
	}

	modelstr := mb.modelType.String()
	modelName := modelstr[strings.LastIndex(modelstr, ".")+1:]

	for _, option := range options {
		option.Apply(mb)
	}

	if mb.label == "" {
		mb.label = strcase.ToCamel(modelName)
	}

	if mb.pluralLabel == "" {
		mb.pluralLabel = strcase.ToCamel(inflection.Plural(modelName))
	}

	if mb.id == "" {
		if mb.singleton {
			mb.id = strcase.ToSnake(mb.label)
		} else {
			mb.id = strcase.ToSnake(mb.pluralLabel)
		}
	}

	if mb.uriName == "" {
		mb.uriName = strcase.ToKebab(mb.id)
	}

	mb.modelInfo = &ModelInfo{mb: mb}
	mb.permissioner = &ModelPermissioner{mb: mb}

	mb.EventsHub.Wraper(mb.BindEventFunc)

	setupers := p.ModelSetupFactories.Of(mb)
	setupers.Init()
	_, fields := reflect_utils.UniqueFieldsOfReflectType(mb.modelType)

	fieldBuilders := func(def *FieldDefaults, mode FieldMode) FieldBuilders {
		fb := def.NewFieldBuilders(fields)
		setupers.InitFields(0, &fb)
		return def.SetupFields(mb, fb, &FieldSetupFuncs{
			Init: func(mb *ModelBuilder, f *FieldBuilder) {
				setupers.InitField(mode, f)
			},
			Configure: func(f *FieldBuilder) {
				setupers.ConfigureField(mode, f)
			},
		})
	}

	mb.listFieldBuilders = fieldBuilders(p.listFieldDefaults, LIST)
	mb.detailFieldBuilders = fieldBuilders(p.detailFieldDefaults, DETAIL)
	mb.writeFieldBuilders = fieldBuilders(p.writeFieldDefaults, WRITE)

	mb.ListingRestriction = NewRestriction(mb, func(r *Restriction[*ModelBuilder]) {
		r.Handler(OkHandlerFunc(func(ctx *web.EventContext) (_, _ bool) {
			return r.dot.permissioner.ReqLister(ctx.R).Denied(), true
		}))
	})
	mb.CreatingRestriction = NewRestriction(mb, func(r *Restriction[*ModelBuilder]) {
		r.Handler(OkHandlerFunc(func(ctx *web.EventContext) (_, _ bool) {
			return r.dot.permissioner.ReqCreator(ctx.R).Denied(), true
		}))
	})
	// a deleted record (the trash) is read only: not edited, not deleted
	deleted := OkObjHandlerFunc(func(obj any, ctx *web.EventContext) (_, _ bool) {
		return mb.IsDeleted(obj), mb.IsDeleted(obj)
	})
	mb.EditingRestriction = NewObjRestriction(mb, func(r *ObjRestriction[*ModelBuilder]) {
		r.ObjHandler(deleted, OkObjHandlerFunc(func(obj any, ctx *web.EventContext) (_, _ bool) {
			return r.dot.permissioner.ReqObjectUpdater(ctx.R, obj).Denied(), true
		}))
	})
	mb.DetailingRestriction = NewObjRestriction(mb, func(r *ObjRestriction[*ModelBuilder]) {
		r.ObjHandler(OkObjHandlerFunc(func(obj any, ctx *web.EventContext) (_, _ bool) {
			return r.dot.permissioner.ReqObjectReader(ctx.R, obj).Denied(), true
		}))
	})
	mb.DeletingRestriction = NewObjRestriction(mb, func(r *ObjRestriction[*ModelBuilder]) {
		r.ObjHandler(deleted, OkObjHandlerFunc(func(obj any, ctx *web.EventContext) (_, _ bool) {
			return r.dot.permissioner.ReqObjectDeleter(ctx.R, obj).Denied(), true
		}))
	})
	mb.DeletingWithRelatedRestriction = NewObjRestriction(mb, func(r *ObjRestriction[*ModelBuilder]) {
		r.ObjHandler(deleted, OkObjHandlerFunc(func(obj any, ctx *web.EventContext) (_, _ bool) {
			return r.dot.permissioner.ReqObjectWithRelatedDeleter(ctx.R, obj).Denied(), true
		}))
	})

	// Be aware the uriName here is still the original struct
	mb.newListing()
	mb.newEditing()
	mb.newDetailing()

	return
}

func (mb *ModelBuilder) String() string {
	var flags []string
	if mb.singleton {
		flags = append(flags, "S")
	} else {
		flags = append(flags, "*"+mb.pluralLabel)
	}
	flags = append(flags, mb.uriName)

	return fmt.Sprintf("%s [%s]", mb.label, strings.Join(flags, ", "))
}

func (mb *ModelBuilder) I18nModuleKeyOrDefault() i18n.ModuleKey {
	if mb.moduleKey == "" {
		return ModelsI18nModuleKey
	}
	return mb.moduleKey
}

func (mb *ModelBuilder) WriteFieldBuilders() FieldBuilders {
	return mb.writeFieldBuilders
}

func (mb *ModelBuilder) ListFieldBuilders() FieldBuilders {
	return mb.listFieldBuilders
}

func (mb *ModelBuilder) DetailFieldBuilders() FieldBuilders {
	return mb.detailFieldBuilders
}

func (mb *ModelBuilder) Female() bool {
	return mb.female
}

func (mb *ModelBuilder) SetFemale(v bool) *ModelBuilder {
	mb.female = v
	return mb
}

func (mb *ModelBuilder) SetPlural(v bool) *ModelBuilder {
	mb.plural = v
	return mb
}

func (mb *ModelBuilder) UriName() string {
	return mb.uriName
}

func (mb *ModelBuilder) SetUriName(uriName string) *ModelBuilder {
	mb.uriName = uriName
	return mb
}

// MenuGroup is the group the model sits in, or nil at the root.
//
// It is read from the menu tree, not kept on the model: the tree is where the
// item actually lives, and a copy here would go stale the moment something
// moved it.
//
// The group belongs to whoever OWNS the key. A second builder over the same
// type shares the id but not the entry — it has no menu entry at all — so it
// gets no group, and its URI does not repeat the prefix of the model that does
// own it.
func (mb *ModelBuilder) MenuGroup() *MenuGroupBuilder {
	if it := mb.p.MenuItems()[menuKey(MenuItemModel, mb.id)]; it == nil || (it.Value != nil && it.Value != mb) {
		return nil
	}
	return mb.p.menuGroupOf(ModelItem(mb.id))
}

// SetMenuGroup puts the model in the group, moving its menu entry with it.
func (mb *ModelBuilder) SetMenuGroup(g *MenuGroupBuilder) *ModelBuilder {
	if g == nil {
		return mb
	}
	if err := mb.p.MoveMenuItem(ModelItem(mb.id), g); err != nil {
		panic(err)
	}
	return mb
}

// MenuGroupName returns the model's menu-group path — "a/b/c" for a model in a
// group c nested in b nested in a. It is the model's URI prefix.
func (mb *ModelBuilder) MenuGroupName() string { return mb.MenuGroup().Path() }

// SetMenuGroupName sets the model's menu-group path segment. The menu-order
// mechanism sets this for top-level models; nested models (added via AddChild)
// are not reached by it, so a module mounting a resource under a parent can set
// the segment explicitly to place it at parent/{id}/<group>/<uri>.
func (mb *ModelBuilder) SetMenuGroupName(v string) *ModelBuilder {
	if v == "" {
		return mb
	}
	return mb.SetMenuGroup(mb.p.MenuGroup(v))
}

func (mb *ModelBuilder) SetLabel(label string) *ModelBuilder {
	mb.label = label
	return mb
}

func (mb *ModelBuilder) SetPluralLabel(label string) *ModelBuilder {
	mb.pluralLabel = label
	return mb
}

func (mb *ModelBuilder) ModelType() reflect.Type {
	return mb.modelType
}

func (mb *ModelBuilder) VerifierModel() *ModelBuilder {
	return mb.verifierModel
}

func (mb *ModelBuilder) SetVerifierModel(verifier *ModelBuilder) *ModelBuilder {
	mb.verifierModel = verifier
	return mb
}

func (mb *ModelBuilder) GetVerifierModel() *ModelBuilder {
	if mb.verifierModel != nil {
		return mb.verifierModel
	}
	return mb
}

func (mb *ModelBuilder) Depth() (i int) {
	for mb.parent != nil {
		i++
		mb = mb.parent
	}
	return
}

func (mb *ModelBuilder) Parent() *ModelBuilder {
	return mb.parent
}

func (mb *ModelBuilder) Root() *ModelBuilder {
	for mb.parent != nil {
		mb = mb.parent
	}
	return mb
}

func (mb *ModelBuilder) Parents() (parents []*ModelBuilder) {
	for mb.parent != nil {
		parents = append(parents, mb.parent)
		mb = mb.parent
	}
	for i, j := 0, len(parents)-1; i < j; i, j = i+1, j-1 {
		parents[i], parents[j] = parents[j], parents[i]
	}
	return
}

func (mb *ModelBuilder) DataOperator() DataOperator {
	return mb.dataOperator
}

func (mb *ModelBuilder) SetDataOperator(dataOperator DataOperator) *ModelBuilder {
	mb.dataOperator = dataOperator
	return mb
}

func (mb *ModelBuilder) CurrentDataOperator() DataOperator {
	if mb.dataOperator != nil {
		return mb.dataOperator
	}
	return mb.p.dataOperator
}

func (mb *ModelBuilder) Schema() (s Schema) {
	var (
		err error
		do  = mb.CurrentDataOperator()
	)
	if do == nil {
		return
	}
	if s, err = do.Schema(mb.model); err != nil {
		panic(err)
	}
	return s
}

func (mb *ModelBuilder) WithDataOperator(h func(do DataOperator)) bool {
	if do := mb.CurrentDataOperator(); do != nil {
		h(do)
		return true
	}
	return false
}

func (mb *ModelBuilder) UpdateDataOperator(h func(do DataOperator) DataOperator) *ModelBuilder {
	if mb.dataOperator != nil {
		mb.dataOperator = h(mb.dataOperator)
	} else {
		mb.dataOperator = h(mb.p.dataOperator.CloneDataOperator())
	}
	return mb
}

func (mb *ModelBuilder) SetSaveURI(updatingURI string) {
	mb.saveURI = updatingURI
}

func (mb *ModelBuilder) Builder() *Builder {
	return mb.p
}

func (mb *ModelBuilder) HasDetailing() bool {
	return mb.hasDetailing
}

func (mb *ModelBuilder) GetSingleton() bool {
	return mb.singleton
}

func (mb *ModelBuilder) RightDrawerWidth(v string) *ModelBuilder {
	mb.rightDrawerWidth = v
	return mb
}

func (mb *ModelBuilder) Link(v string) *ModelBuilder {
	mb.link = v
	return mb
}

func (mb *ModelBuilder) Searcher(model interface{}, params *SearchParams, ctx *web.EventContext) (r interface{}, totalCount int, err error) {
	return mb.CurrentDataOperator().Search(model, params, ctx)
}

func (mb *ModelBuilder) Fetcher(obj interface{}, id ID, ctx *web.EventContext) (err error) {
	return mb.CurrentDataOperator().Fetch(obj, id, ctx)
}

func (mb *ModelBuilder) TitleFetcher(obj interface{}, id ID, ctx *web.EventContext) (err error) {
	return mb.CurrentDataOperator().FetchTitle(obj, id, ctx)
}

func (mb *ModelBuilder) Saver(obj interface{}, id ID, ctx *web.EventContext) (err error) {
	return mb.CurrentDataOperator().Save(obj, id, ctx)
}

func (mb *ModelBuilder) Creator(obj interface{}, ctx *web.EventContext) (err error) {
	return mb.CurrentDataOperator().Create(obj, ctx)
}

func (mb *ModelBuilder) Deleter(obj interface{}, id ID, cascade bool, ctx *web.EventContext) (err error) {
	return mb.CurrentDataOperator().Delete(obj, id, cascade, ctx)
}

func (mb *ModelBuilder) Model() interface{} {
	return mb.model
}

func (mb *ModelBuilder) NewModel() (r interface{}) {
	return reflect.New(mb.modelType.Elem()).Interface()
}

func (mb *ModelBuilder) NewModelSlice() (r interface{}) {
	return reflect.New(reflect.SliceOf(mb.modelType)).Interface()
}

// NewFieldsBuilder builds a fields builder for this model, taking the defaults
// of the given mode — they are what a field created later (see
// FieldsBuilder.NewFieldWithName) is built from, so an editing builder must not
// hand out list components.
func (mb *ModelBuilder) NewFieldsBuilder(mode FieldMode, fields ...*FieldBuilder) *FieldsBuilder {
	return &FieldsBuilder{
		model:    mb.model,
		defaults: mb.p.FieldDefaults(mode),
		fields:   fields,
	}
}

func (mb *ModelBuilder) Info() *ModelInfo {
	return mb.modelInfo
}

func (mb *ModelBuilder) Permissioner() (r *ModelPermissioner) {
	return mb.modelInfo.Permissioner()
}

func (mb *ModelBuilder) URIName(v string) (r *ModelBuilder) {
	mb.uriName = v
	return mb
}

func (mb *ModelBuilder) DefaultURLQueryFunc(v func(*http.Request) url.Values) (r *ModelBuilder) {
	mb.defaultURLQueryFunc = v
	return mb
}

// SetRecordStateStamp turns the optimistic lock's fallback on or off for this
// model. It is ON: a model with no UpdatedAt is guarded by a hash of the fields
// its edit form carries (see EditingBuilder.RecordStateHash).
//
// Turn it off for a model whose form is not meant to be locked — or one whose
// fields are expensive to read — and updates of it stop carrying, and stop
// requiring, the stamp. A model WITH an UpdatedAt is guarded by it either way:
// this switch does not reach that.
func (mb *ModelBuilder) SetRecordStateStamp(v bool) (r *ModelBuilder) {
	mb.noRecordStateStamp = !v
	return mb
}

// RecordStateStamp reports whether the state-hash fallback is on for this model.
func (mb *ModelBuilder) RecordStateStamp() bool {
	return !mb.noRecordStateStamp
}

func (mb *ModelBuilder) InMenu(v bool) (r *ModelBuilder) {
	mb.notInMenu = !v
	return mb
}

func (mb *ModelBuilder) IsInMenu() bool {
	return !mb.notInMenu
}

// MenuActiveFunc makes the item of the model in the menu the active one at
// the pages f says too — pages of its records out of its listing's path (an
// editor of a record, say) —, beside its listing and what is under it.
func (mb *ModelBuilder) MenuActiveFunc(f func(r *http.Request) bool) *ModelBuilder {
	mb.menuActive = f
	return mb
}

func (mb *ModelBuilder) MenuIcon(v string) (r *ModelBuilder) {
	mb.menuIcon = v
	return mb
}

func (mb *ModelBuilder) GetMenuIcon() string {
	return mb.menuIcon
}

func (mb *ModelBuilder) Label(v string) (r *ModelBuilder) {
	mb.label = v
	return mb
}

// BothLabel sets the singular and the plural label to the same value — handy for
// a singleton (or an uncountable name) so the menu, page title and breadcrumb
// all read (and translate) the same.
func (mb *ModelBuilder) BothLabel(v string) (r *ModelBuilder) {
	mb.label = v
	mb.pluralLabel = v
	return mb
}

func (mb *ModelBuilder) GetLabel() string {
	return mb.label
}

func (mb *ModelBuilder) Labels(vs ...string) (r *ModelBuilder) {
	if mb.fieldLabels == nil {
		mb.fieldLabels = make(map[string]func(ctx *web.EventContext) string)
	}

	for i := 0; i < len(vs); i = i + 2 {
		name, label := vs[i], vs[i+1]
		mb.fieldLabels[name] = func(*web.EventContext) string {
			return label
		}
	}
	return mb
}

func (mb *ModelBuilder) FieldLabelFunc(name string, f func(ctx *web.EventContext) string) (r *ModelBuilder) {
	if mb.fieldLabels == nil {
		mb.fieldLabels = make(map[string]func(ctx *web.EventContext) string)
	}
	mb.fieldLabels[name] = f
	return mb
}
func (mb *ModelBuilder) Hints(vs ...string) (r *ModelBuilder) {
	if mb.fieldHints == nil {
		mb.fieldHints = make(map[string]func(ctx *web.EventContext) string)
	}

	for i := 0; i < len(vs); i = i + 2 {
		name, label := vs[i], vs[i+1]
		mb.fieldHints[name] = func(*web.EventContext) string {
			return label
		}
	}
	return mb
}

func (mb *ModelBuilder) FieldHintFunc(name string, f func(ctx *web.EventContext) string) (r *ModelBuilder) {
	if mb.fieldHints == nil {
		mb.fieldHints = make(map[string]func(ctx *web.EventContext) string)
	}
	mb.fieldHints[name] = f
	return mb
}

func (mb *ModelBuilder) LayoutConfig(v *LayoutConfig) (r *ModelBuilder) {
	mb.layoutConfig = v
	return mb
}

func (mb *ModelBuilder) Placeholders(vs ...string) (r *ModelBuilder) {
	mb.placeholders = append(mb.placeholders, vs...)
	return mb
}

func (mb *ModelBuilder) Singleton(v bool) (r *ModelBuilder) {
	mb.singleton = v
	return mb
}

func (mb *ModelBuilder) FieldLabel(field *FieldBuilder, ctx *web.EventContext) (r string) {
	if f := mb.fieldLabels[field.name]; f != nil {
		return f(ctx)
	}

	return field.ContextLabel(mb.Info(), ctx.Context())
}

func (mb *ModelBuilder) FieldHint(field *FieldBuilder, ctx *web.EventContext) (r string) {
	if f := mb.fieldHints[field.name]; f != nil {
		return f(ctx)
	}
	return field.ContextFormHint(mb.Info(), ctx.Context())
}

func (b *ModelBuilder) Verifier(vf ...*perm.PermVerifierBuilder) (r *ModelBuilder) {
	b.verifiers = append(b.verifiers, vf...)
	return b
}

func (b *ModelBuilder) GetVerifiers() perm.PermVerifiers {
	return b.verifiers
}

func (mb *ModelBuilder) SubRoutesSetup(f func(mux *http.ServeMux, baseUri string)) *ModelBuilder {
	mb.subRoutesSetup = f
	return mb
}

// BindEventFunc wraps an event of the model: of a child model, it runs with
// the IDs and the records of the parents. The parent is looked for when the
// event runs — an event may be registered before the model is made a child.
func (mb *ModelBuilder) BindEventFunc(f web.EventHandler) web.EventHandler {
	return web.EventFunc(func(ctx *web.EventContext) (r web.EventResponse, err error) {
		if mb.parent != nil {
			if err = WithModelAndLoadBreadcrumbsAndParents(ctx, mb); err != nil {
				return
			}
		}
		return f.Handle(ctx)
	})
}

func (mb *ModelBuilder) BindPageFunc(f web.PageFunc) web.PageFunc {
	return func(ctx *web.EventContext) (r web.PageResponse, err error) {
		if err = WithModelAndLoadBreadcrumbsAndParents(ctx, mb); err != nil {
			return
		}
		return f(ctx)
	}
}

func (mb *ModelBuilder) BindVerifiedPageFunc(vf *perm.PermVerifierBuilder, f web.PageFunc) web.PageFunc {
	if vf != nil {
		mb.Verifier(vf)
		old := f
		f = func(ctx *web.EventContext) (_ web.PageResponse, err error) {
			if vf.Build(mb.permissioner.ReqList(ctx.R)).Denied() {
				err = perm.PermissionDenied
				return
			}
			return old(ctx)
		}
	}
	return mb.BindPageFunc(f)
}

func (mb *ModelBuilder) TPageLabel(ctx context.Context, args ...string) (s string) {
	if mb.singleton {
		return mb.TTitle(ctx, args...)
	}
	return mb.TTitlePlural(ctx, args...)
}

func (mb *ModelBuilder) TTitleAuto(ctx context.Context, args ...string) string {
	if mb.singleton && !mb.plural {
		return mb.TTitle(ctx, args...)
	}
	return mb.TTitlePlural(ctx, args...)
}

func (mb *ModelBuilder) TTitle(ctx context.Context, args ...string) string {
	return i18n.Translate(mb.Translator(), ctx, mb.label, args...)
}

// DescriptionFunc sets what the model is, in the language of the request
// (TDescription).
func (mb *ModelBuilder) DescriptionFunc(f func(ctx context.Context) string) *ModelBuilder {
	mb.descriptionFunc = f
	return mb
}

// TDescription is what the model is, in the language of ctx: its
// DescriptionFunc, or the "<Label>_Desc" of its translator; "" when there is
// none.
func (mb *ModelBuilder) TDescription(ctx context.Context) string {
	if mb.descriptionFunc != nil {
		return mb.descriptionFunc(ctx)
	}
	return i18n.TranslateD(mb.KeyFormatTranslatorD("%[2]s", true), nil, ctx, mb.label+"_Desc")
}

func (mb *ModelBuilder) TTitlePlural(ctx context.Context, args ...string) string {
	return i18n.Translate(mb.Translator(), ctx, mb.pluralLabel, args...)
}

func (mb *ModelBuilder) TTheTitle(ctx context.Context, args ...string) string {
	return MustGetMessages(ctx).TheTitle(mb.female, mb.TTitle(ctx), args...)
}

func (mb *ModelBuilder) DefaultRecordTitle(ctx *web.EventContext, obj any) string {
	if mb.singleton {
		return mb.TTitle(ctx.Context())
	}
	return mb.TTitle(ctx.Context()) + "#" + mb.MustRecordID(obj).String()
}

func (mb *ModelBuilder) RecordTitle(obj any, ctx *web.EventContext) (s string) {
	if mb.singleton {
		return ""
	}
	switch t := obj.(type) {
	case ContextTitler:
		s = t.ContextTitle(ctx)
	case ContextStringer:
		s = t.ContextString(ctx)
	case PageTitle:
		s = t.PageTitle()
	case fmt.Stringer:
		s = t.String()
	}

	if s != "" {
		return
	}

	return mb.DefaultRecordTitle(ctx, obj)
}

func (mb *ModelBuilder) RecordTitleFetch(obj any, ctx *web.EventContext) (_ string, err error) {
	if err = mb.TitleFetcher(obj, mb.MustRecordID(obj), ctx); err != nil {
		return
	}
	return mb.RecordTitle(obj, ctx), nil
}

func (mb *ModelBuilder) LoadParentsID(ctx *web.EventContext) (err error) {
	var parentsID IDSlice
	if parentsID, err = mb.ParseParentsID(ctx.R); err != nil {
		return
	}

	ctx.WithContextValue(ParentsModelIDKey, parentsID)
	return
}

func (mb *ModelBuilder) LoadBreadCrumbs(ctx *web.EventContext) (records []any, err error) {
	bc := GetOrInitBreadcrumbs(ctx.R)
	parentsID := ParentsModelID(ctx.R)

	if len(parentsID) == 0 {
		appendRootGroups(ctx, bc, mb.Root().MenuGroup())
	} else {
		// of the level under a record of itself (Recursive), the ancestors
		// of that record too
		parents, ids, perr := mb.breadcrumbParents(ctx, parentsID)
		if perr != nil {
			return nil, perr
		}
		if records, err = AddModelsTreeToBreadcrumb(true, ctx, parents, ids, bc); err != nil {
			return
		}
		// its own menu groups, the ones its parent has not
		appendMenuGroups(ctx, bc, mb.parent, mb, parentsID[len(parentsID)-1].String(), parentsID[:len(parentsID)-1])
	}

	if !mb.singleton {
		uri := mb.Info().ListingHref(parentsID...)
		if ctx.R.URL.EscapedPath() != uri {
			bc.Append(&Breadcrumb{
				URI:   mb.Info().ListingHref(parentsID...),
				Label: mb.TTitlePlural(ctx.Context()),
				Click: mb.listingClick(ctx, parentsID...),
			})
		}
	}
	return
}

func (mb *ModelBuilder) Children() []*ModelBuilder {
	return mb.children
}

func (mb *ModelBuilder) URI() string {
	dotUri := mb.uriName
	if pth := mb.MenuGroup().URIPath(); pth != "" {
		dotUri = pth + "/" + dotUri
	}
	if mb.parent != nil {
		pth := []string{mb.parent.URI()}
		if !mb.parent.singleton {
			pth = append(pth, fmt.Sprintf("{parent_%d_id}", mb.parent.Depth()))
		}
		pth = append(pth, dotUri)
		return path.Join(pth...)
	}
	return dotUri
}

func (mb *ModelBuilder) SplitedURI() (r []any) {
	if mb.parent != nil {
		r = mb.parent.SplitedURI()

		if !mb.parent.singleton {
			r = append(r, ParentUriPart(mb.parent.Depth()))
		}
	}
	r = append(r, mb.uriName)
	return
}

// MenuID is the model's id: the name of its menu entry, and what
// Builder.GetModelByID finds it by (admin_locales); ID is its URI's.
func (mb *ModelBuilder) MenuID() string {
	return mb.id
}

func (mb *ModelBuilder) ID() string {
	if mb.parent != nil {
		return mb.parent.ID() + "." + mb.uriName
	}
	return mb.uriName
}

func (mb *ModelBuilder) SaveURI() (uri string) {
	if mb.saveURI != "" {
		return mb.saveURI
	}

	uri = mb.URI()

	if mb.editing.mb != mb {
		uri = mb.editing.mb.URI()
	}

	return uri
}

func (mb *ModelBuilder) AddRowMenuItem(label string, componentFunc RecordMenuItemFunc) {
	mb.listing.RowMenu().SetRowMenuItem(label).ComponentFunc(componentFunc)
	mb.detailing.RowMenu().SetRowMenuItem(label).ComponentFunc(componentFunc)
}

func (mb *ModelBuilder) GetChildByID(id string) *ModelBuilder {
	for _, child := range mb.children {
		if child.id == id {
			return child
		}
	}
	return nil
}

// GetChildByFqId returns a child by full qualified id
func (mb *ModelBuilder) GetChildByFqId(pth string) *ModelBuilder {
	id := strings.Split(pth, ".")
	for _, s := range id {
		mb = mb.GetChildByID(s)
	}
	return mb
}

func (mb *ModelBuilder) AddChild(child *ModelBuilder) {
	mb.AddChildH(child)
}

func (mb *ModelBuilder) AddChildH(child *ModelBuilder, h ...func(mb *ModelBuilder)) *ModelBuilder {
	child.parent = mb
	mb.children = append(mb.children, child)
	if !child.notInMenu {
		label := child.label
		if !child.singleton {
			label = child.pluralLabel
		}
		mb.AddRowMenuItem(label, childRowMenuItemFunc(child))
		mb.listing.RowMenu().RowMenuItem(label).child = child
		mb.detailing.RowMenu().RowMenuItem(label).child = child
	}

	mb.p.ModelConfigurators.ConfigureModel(child)

	for _, h := range h {
		h(child)
	}
	return mb
}

func (mb *ModelBuilder) TakeFieldAsChild(fieldName string, h ...func(mb *ModelBuilder)) *ModelBuilder {
	var (
		rfield, _ = mb.ModelType().Elem().FieldByName(fieldName)
		cfg       = ModelConfig().
				SetId(fieldName).
				SetSingleton(rfield.Type.Kind() != reflect.Slice)

		fieldObject interface{}
	)

	if cfg.singleton {
		// required field is a ptr (*Type)
		fieldObject = reflect.New(rfield.Type.Elem()).Interface()
	} else {
		// require field is slice of ptr ([]*Type)
		fieldObject = reflect.New(rfield.Type.Elem().Elem()).Interface()
		cfg.SetPluralLabel(fieldName)
	}

	cfg.SetModuleKey(mb.moduleKey)

	return mb.AddChildH(NewModelBuilder(
		mb.Builder(),
		fieldObject,
		cfg,
	), h...)
}

func (mb *ModelBuilder) ChildOf(parent *ModelBuilder) *ModelBuilder {
	mb.parent = parent
	return mb
}

func (mb *ModelBuilder) RecordID(obj interface{}) (id ID, err error) {
	s := mb.Schema()
	if s == nil {
		return
	}
	id.Schema = s
	id.Fields = s.PrimaryFields()
	id.Values = make([]any, len(id.Fields))

	for i, field := range id.Fields {
		id.Values[i] = reflectutils.MustGet(obj, field.Name())
	}

	return
}

// keepPrimaryKey keeps the primary key of obj as it is: the func given sets it
// back (a creation that failed, after a hook gave it one).
func (mb *ModelBuilder) keepPrimaryKey(obj any) (restore func()) {
	s := mb.Schema()
	rv := reflect.ValueOf(obj)
	if s == nil || rv.Kind() != reflect.Pointer || rv.Elem().Kind() != reflect.Struct {
		return func() {}
	}
	type kept struct {
		field reflect.Value
		value reflect.Value
	}
	var keys []kept
	for _, f := range s.PrimaryFields() {
		field := rv.Elem().FieldByName(f.Name())
		if !field.IsValid() || !field.CanSet() {
			continue
		}
		value := reflect.New(field.Type()).Elem()
		value.Set(field)
		keys = append(keys, kept{field, value})
	}
	return func() {
		for _, k := range keys {
			k.field.Set(k.value)
		}
	}
}

func (mb *ModelBuilder) MustRecordID(obj interface{}) ID {
	id, err := mb.RecordID(obj)
	if err != nil {
		panic(err)
	}
	return id
}

func (mb *ModelBuilder) ParseRecordIDTo(dst any, v string) (err error) {
	var id ID
	if id, err = mb.ParseRecordID(v); err != nil {
		return
	}
	id.SetTo(dst)
	return
}

func (mb *ModelBuilder) ParseRecordID(v string) (id ID, err error) {
	if v == "" {
		return
	}

	var schema model.Schema
	if schema, err = mb.CurrentDataOperator().Schema(mb.model); err != nil {
		return
	}

	return ParseRecordID(schema, v)
}
func (mb *ModelBuilder) MustParseRecordID(v string) (id ID) {
	var err error
	id, err = mb.ParseRecordID(v)
	if err != nil {
		panic(err)
	}
	return
}

func (mb *ModelBuilder) DetailingParentsIDResolver() ParentsModelIDResolver {
	return mb.detailingParentsIDResolver
}

func (mb *ModelBuilder) SetDetailingParentsIDResolver(detailingParentsIDResolver ParentsModelIDResolver) *ModelBuilder {
	mb.detailingParentsIDResolver = detailingParentsIDResolver
	return mb
}

func (mb *ModelBuilder) GetLayoutConfig() *LayoutConfig {
	return mb.layoutConfig
}

func (mb *ModelBuilder) FieldBuilders() (r []FieldsBuilderInterface) {
	r = append(r, mb.listing, mb.editing)
	if mb.creating != nil {
		r = append(r, mb.creating)
	}
	if mb.detailing != nil {
		r = append(r, mb.detailing)
	}
	return
}

func (mb *ModelBuilder) RouteSetuper(f func(mux *http.ServeMux, uri string)) *ModelBuilder {
	mb.routeSetuper = f
	return mb
}

func (mb *ModelBuilder) WrapRouteSetuper(f func(old func(mux *http.ServeMux, uri string)) func(mux *http.ServeMux, uri string)) *ModelBuilder {
	mb.routeSetuper = f(mb.routeSetuper)
	return mb
}

func (mb *ModelBuilder) ItemRouteSetuper(f func(mux *http.ServeMux, uri string)) *ModelBuilder {
	mb.itemRouteSetuper = append(mb.itemRouteSetuper, f)
	return mb
}

func (mb *ModelBuilder) EditingDisabled() bool {
	return mb.editingDisabled
}

func (mb *ModelBuilder) SetEditingDisabled(v bool) *ModelBuilder {
	mb.editingDisabled = v
	return mb
}

func (mb *ModelBuilder) DeletingDisabled() bool {
	return mb.deletingDisabled
}

func (mb *ModelBuilder) SetDeletingDisabled(v bool) *ModelBuilder {
	mb.deletingDisabled = v
	return mb
}

func (mb *ModelBuilder) CreatingDisabled() bool {
	return mb.creatingDisabled
}

func (mb *ModelBuilder) SetCreatingDisabled(v bool) *ModelBuilder {
	mb.creatingDisabled = v
	return mb
}

// SetReadonly makes the model read-only in the admin: it disables both creating
// and editing (so a listing row opens the detail, not an edit form). Use it for
// models that are only viewed — e.g. an audit/revisions listing.
func (mb *ModelBuilder) SetReadonly(v bool) *ModelBuilder {
	mb.creatingDisabled = v
	mb.editingDisabled = v
	return mb
}

func (mb *ModelBuilder) DetailingDisabled() bool {
	return mb.detailingDisabled
}

func (mb *ModelBuilder) SetDetailingDisabled(v bool) *ModelBuilder {
	mb.detailingDisabled = v
	return mb
}

// DetailingHrefFunc is the address of the detail of the record id of a
// model, under the parents parentID (the ones of its listing); "" when the
// record has none.
type DetailingHrefFunc func(id any, parentID ...ID) string

// SetDetailingHrefFunc makes f the address of the detail of a record of mb
// — the detail of another model, "<its listing>/<id>" (its
// ModelInfo.DetailingHref) —: ModelInfo.DetailingHref, DetailingHrefCtx, and
// so every link that uses them (the middle click of a row, the global
// search, the path of a record); the click of a row of its listing opens
// that detail in the overlay of the listing (a drawer, a dialog), as its own
// would be, and with Ctrl or Cmd the address in a new tab. A child that lists
// records of another model opens that model's detail. nil, the address of
// its own (its listing's and the id).
func (mb *ModelBuilder) SetDetailingHrefFunc(f DetailingHrefFunc) *ModelBuilder {
	mb.detailingHrefFunc = f
	return mb
}

// DetailingHrefFunc is the address of the detail of a record of mb
// (SetDetailingHrefFunc); nil, its own.
func (mb *ModelBuilder) DetailingHrefFunc() DetailingHrefFunc {
	return mb.detailingHrefFunc
}
