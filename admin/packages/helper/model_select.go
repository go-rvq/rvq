package helper

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/admin/presets/gorm2op"
	gormutils "github.com/go-rvq/rvq/thirdpart/gorm/utils"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/web/zeroer"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
	vx "github.com/go-rvq/rvq/x/ui/vuetifyx"
	"github.com/sunfmin/reflectutils"
	"gorm.io/gorm"
)

type ModelSelectorConfiguror func(input *vx.VXAdvancedSelectBuilder)

func (f ModelSelectorConfiguror) Wrap(configuror ModelSelectorConfiguror) ModelSelectorConfiguror {
	if f == nil {
		return configuror
	}
	return func(input *vx.VXAdvancedSelectBuilder) {
		f(input)
		configuror(input)
	}
}

type key string

var ModelSelectorConfigurorKey key = "ModelSelectorBuilderConfiguror"
var ModelSelectorItemsSearcherKey key = "ModelSelectorItemsSearcher"
var ModelSelectorEncoderKey key = "ModelSelectorEncoder"

type ModelSelectorItemsSearcher func(field *presets.FieldContext, tagBuilder *web.VueEventTagBuilder) *web.VueEventTagBuilder

type RecordEncodeFactory struct {
	Name    string
	TextKey string
	REF     presets.RecordEncoderFactory[any]
}

func (ref *RecordEncodeFactory) Configure(l *presets.ListingBuilder, searcher *web.VueEventTagBuilder, configuror ModelSelectorConfiguror) ModelSelectorConfiguror {
	l.SetRecordEncoderFactory(ref.Name, ref.REF)
	searcher.Query(presets.ParamListingEncoder, ref.Name)
	return configuror.Wrap(func(input *vx.VXAdvancedSelectBuilder) {
		input.ItemText(ref.TextKey)
	})
}

func SetDetaultItemsSearch(mb *presets.ModelBuilder, s ModelSelectorItemsSearcher) {
	mb.SetData(ModelSelectorItemsSearcherKey, s)
}

func SetToTitleRecordEncoderFactory[T any](l *presets.ListingBuilder, ttf ...presets.ToTitleFactory[T]) {
	SetRecordEncoderFactory(
		l.ModelBuilder(),
		&RecordEncodeFactory{
			Name:    presets.ToTitleRecordEncoderName,
			TextKey: "Title",
			REF:     presets.ToTitleRecordEncoderFactory(l, ttf...),
		})
}

func SetToAnyTitleRecordEncoderFactory(l *presets.ListingBuilder, ttf ...presets.ToTitleFactory[any]) {
	SetRecordEncoderFactory(
		l.ModelBuilder(),
		&RecordEncodeFactory{
			Name:    presets.ToTitleRecordEncoderName,
			TextKey: "Title",
			REF:     presets.ToTitleRecordEncoderFactory(l, ttf...),
		})
}

func SetRecordEncoderFactory(mb *presets.ModelBuilder, enc *RecordEncodeFactory) {
	mb.SetData(ModelSelectorEncoderKey, enc)
}

// ModelSelectorBuilder turns a belongs-to field into a searchable single-select
// of the related model. Model is the owner model builder and Field the name of
// its association field (e.g. "Type" on a model that also has "TypeID"): the
// select binds the foreign-key column (form["<Field>ID"]) while the association
// struct is loaded only for rendering.
//
// The foreign model is auto-detected from the field's type, or set with
// SetForeignModel. Composite foreign keys are supported: every FK column is
// written when a record is selected, and a record may be chosen by its
// multi-field slug ("<id>_<locale>"). On save the FK column is authoritative —
// the association is omitted so a stale loaded relation never overrides it (see
// the package doc). Configure with the SetXxx methods, then call Build.
type ModelSelectorBuilder struct {
	Model             *presets.ModelBuilder
	Field             string
	foreignModel      *presets.ModelBuilder
	parents           presets.ParentsModelIDResolver
	listingDisabled   bool
	detailingDisabled bool
	// listingLabels: in a cell of a listing, the titles only, a comma
	// between (SetListingLabels)
	listingLabels       bool
	creatingDisabled    bool
	itemsSearcher       ModelSelectorItemsSearcher
	configureSelector   func(fctx *presets.FieldContext, input *vx.VXAdvancedSelectBuilder)
	recordEncodeFactory *RecordEncodeFactory
	many                bool
	orderable           bool
	selectMode          SelectMode
}

// SetOrderable puts the records chosen (many) in order: in the tab of the
// marked of its listing, dragged (the order they are saved in).
func (b *ModelSelectorBuilder) SetOrderable(v bool) *ModelSelectorBuilder {
	b.orderable = v
	return b
}

// SelectMode is how a ModelSelectorBuilder chooses the record.
type SelectMode uint8

const (
	// SelectDialog: a dialog with the search, the list and the pages (the
	// default).
	SelectDialog SelectMode = iota
	// SelectAutocomplete: an autocomplete under the field.
	SelectAutocomplete
)

// NewModelSelectorBuilder starts a selector for the belongs-to field on model.
// Call Build (or the ModelSelect shortcut) once configured.
func NewModelSelectorBuilder(model *presets.ModelBuilder, field string) *ModelSelectorBuilder {
	return &ModelSelectorBuilder{Model: model, Field: field}
}

func (b *ModelSelectorBuilder) ForeignModel() *presets.ModelBuilder {
	return b.foreignModel
}

func (b *ModelSelectorBuilder) SetForeignModel(foreignModel *presets.ModelBuilder) *ModelSelectorBuilder {
	b.foreignModel = foreignModel
	return b
}

func (b *ModelSelectorBuilder) ListingDisabled() bool {
	return b.listingDisabled
}

func (b *ModelSelectorBuilder) SetListingDisabled(v bool) *ModelSelectorBuilder {
	b.listingDisabled = v
	return b
}

func (b *ModelSelectorBuilder) DetailingDisabled() bool {
	return b.detailingDisabled
}

func (b *ModelSelectorBuilder) SetDetailingDisabled(v bool) *ModelSelectorBuilder {
	b.detailingDisabled = v
	return b
}

// SetListingLabels draws the records of a cell of a listing as their titles
// only, a comma between (ListLabelsSeparator) — no chip, no link to their
// detail: the tags of a record, say.
func (b *ModelSelectorBuilder) SetListingLabels(v bool) *ModelSelectorBuilder {
	b.listingLabels = v
	return b
}

// ListingLabels says the records of a cell are drawn as their titles only
// (SetListingLabels).
func (b *ModelSelectorBuilder) ListingLabels() bool {
	return b.listingLabels
}

func (b *ModelSelectorBuilder) CreatingDisabled() bool {
	return b.creatingDisabled
}

func (b *ModelSelectorBuilder) SetCreatingDisabled(v bool) *ModelSelectorBuilder {
	b.creatingDisabled = v
	return b
}

func (b *ModelSelectorBuilder) Parents() presets.ParentsModelIDResolver {
	return b.parents
}

func (b *ModelSelectorBuilder) SetParents(parents presets.ParentsModelIDResolver) *ModelSelectorBuilder {
	b.parents = parents
	return b
}

func (b *ModelSelectorBuilder) ItemsSearcher() ModelSelectorItemsSearcher {
	return b.itemsSearcher
}

func (b *ModelSelectorBuilder) SetItemsSearcher(f ModelSelectorItemsSearcher) *ModelSelectorBuilder {
	b.itemsSearcher = f
	return b
}

func (b *ModelSelectorBuilder) ConfigureSelector() func(fctx *presets.FieldContext, input *vx.VXAdvancedSelectBuilder) {
	return b.configureSelector
}

func (b *ModelSelectorBuilder) SetConfigureSelector(configureSelector func(fctx *presets.FieldContext, input *vx.VXAdvancedSelectBuilder)) *ModelSelectorBuilder {
	b.configureSelector = configureSelector
	return b
}

func (b *ModelSelectorBuilder) RecordEncodeFactory() *RecordEncodeFactory {
	return b.recordEncodeFactory
}

func (b *ModelSelectorBuilder) SetRecordEncodeFactory(recordEncodeFactory *RecordEncodeFactory) *ModelSelectorBuilder {
	b.recordEncodeFactory = recordEncodeFactory
	return b
}

func (b *ModelSelectorBuilder) SetMany(v bool) *ModelSelectorBuilder {
	b.many = v
	return b
}

func (b *ModelSelectorBuilder) Many() bool {
	return b.many
}

// SetSelectMode sets how the record is chosen: SelectDialog (the default) or
// SelectAutocomplete.
func (b *ModelSelectorBuilder) SetSelectMode(m SelectMode) *ModelSelectorBuilder {
	b.selectMode = m
	return b
}

// SelectMode is how the record is chosen.
func (b *ModelSelectorBuilder) SelectMode() SelectMode { return b.selectMode }

// Build wires the selector into the owner model: it resolves the foreign model
// and foreign-key columns, registers the edit/detail/list components and the
// setter, and installs the data operator that joins the association on reads and
// omits it on save (so the FK column stays authoritative). It is idempotent per
// builder and returns b.
func (b *ModelSelectorBuilder) Build() *ModelSelectorBuilder {
	if b.foreignModel == nil {
		field, _ := b.Model.ModelType().Elem().FieldByName(b.Field)
		b.foreignModel = b.Model.Builder().GetModel(field.Type)
	}
	ensureMessages(b.Model.Builder().I18n())

	b.Model.UpdateDataOperator(func(dataOperator presets.DataOperator) presets.DataOperator {
		return dataOperator.(*gorm2op.DataOperatorBuilder).WrapPrepare(func(old gorm2op.Preparer) gorm2op.Preparer {
			return func(db *gorm.DB, mode gorm2op.Mode, obj interface{}, id model.ID, params *presets.SearchParams, ctx *web.EventContext) *gorm.DB {
				db = old(db, mode, obj, id, params, ctx)
				switch mode {
				case gorm2op.Create, gorm2op.Update:
					// On save the foreign-key column is authoritative: the input
					// binds it (form["<Field>ID"]), while the association struct is
					// loaded (joined) only for rendering and can be stale after a
					// partial update. Omit the association so GORM writes the FK
					// from the column, never from the loaded related record.
					//
					// This guards a model that is saved through its OWN operator
					// (a top-level belongs-to selector). A model saved as a nested
					// association of a parent cascades through the PARENT's operator
					// instead, so the parent must omit the nested association there
					// (see hermon-cms Post → Config.Type).
					return db.Omit(b.Field)
				default:
					// Load the association for rendering (label/hints) and detail.
					// A JOIN only works for a single related record (belongs-to /
					// has-one); a many-to-many read that way is joined as if the
					// key sat on the related table (`Pages.site_script_id`), so a
					// list of records is PRELOADED — its own query, through the
					// link table.
					// A field that is no relation of gorm (`gorm:"-"`: loaded and
					// saved by the application) is neither.
					if !isGormRelation(db, b.Model.Model(), b.Field) {
						return db
					}
					if b.many {
						return db.Preload(b.Field)
					}
					return db.Joins(b.Field)
				}
			}
		})
	})

	itemsSearcher := b.itemsSearcher

	if itemsSearcher == nil {
		if c, _ := b.foreignModel.GetData(ModelSelectorItemsSearcherKey).(ModelSelectorItemsSearcher); c != nil {
			itemsSearcher = c
		} else {
			itemsSearcher = func(_ *presets.FieldContext, tagBuilder *web.VueEventTagBuilder) *web.VueEventTagBuilder {
				return tagBuilder
			}
		}
	}

	configureSelector := b.configureSelector
	if configureSelector == nil {
		configureSelector = func(fctx *presets.FieldContext, input *vx.VXAdvancedSelectBuilder) {}
	}

	if b.recordEncodeFactory == nil {
		b.recordEncodeFactory, _ = b.foreignModel.GetData(ModelSelectorEncoderKey).(*RecordEncodeFactory)
	}

	var formKeySufix string
	if reflectutils.GetType(b.Model.Model(), b.Field+"ID") != nil {
		formKeySufix = "ID"
	}

	// foreignKeyFields holds every foreign-key column that stores the selected
	// record's key, in related-primary-key order — so a COMPOSITE foreign key
	// (two or more columns) is written in full, not just a single "<Field>ID".
	// It falls back to the "<Field>ID" convention for a single key.
	foreignKeyFields := b.foreignKeyFields(formKeySufix)

	configuror, _ := b.foreignModel.GetData(ModelSelectorConfigurorKey).(ModelSelectorConfiguror)

	searcher := web.GET().
		EventFunc(actions.ListData).Clone()

	if b.recordEncodeFactory != nil {
		configuror = b.recordEncodeFactory.Configure(b.foreignModel.Listing(), searcher, configuror)
	}

	setter := func(obj interface{}, field *presets.FieldContext, ctx *web.EventContext) (err error) {
		if field.ReadOnly {
			return
		}
		if b.many {
			var (
				i    int
				keys []string
			)
			fv := ctx.R.PostForm[field.FormKey]
			if len(fv) > 0 {
				for _, v := range fv {
					if v != "" {
						keys = append(keys, v)
					}
				}
			} else {
				for {
					key := fmt.Sprintf("%s[%d]", field.FormKey, i)
					fv = ctx.R.PostForm[key]
					if len(fv) == 0 {
						break
					}
					if fv[0] != "" {
						keys = append(keys, fv[0])
					}
					i++
				}
			}

			// each one the user reaches (read again: a key forged, refused)
			var entries []any
			for _, key := range keys {
				entry, ok := b.reachable(key, ctx)
				if !ok {
					return errors.New(GetMessages(ctx.Context()).SelectorNotReachable)
				}
				if entry != nil {
					entries = append(entries, entry)
				}
			}
			assoc := reflect.ValueOf(obj).Elem().FieldByName(field.Name)
			assoc.Set(reflect.Zero(assoc.Type()))
			for _, entry := range entries {
				assoc.Set(reflect.Append(assoc, reflect.ValueOf(entry)))
			}
		} else {
			// the key the component submits (comp: "<Field>ID" for a
			// belongs-to), else the field's own
			v := ctx.R.Form[field.FormKey+formKeySufix]
			if len(v) == 0 {
				v = ctx.R.Form[field.FormKey]
			}
			if len(v) > 0 {
				var id presets.ID
				if v[0] != "" {
					if id, err = b.foreignModel.ParseRecordID(v[0]); err != nil {
						return
					}
				}
				// none chosen — empty, or the zero key the component sends
				// for none ("00000000-…"): no record, the foreign key NULL, not
				// a pointer to the zero key (a foreign key it breaks)
				if id.IsZero() {
					f := reflect.ValueOf(obj).Elem().FieldByName(field.Name)
					f.Set(reflect.Zero(f.Type()))
					// clear every foreign-key column (composite keys included) but
					// one of the key of the record itself (its locale)
					own := map[string]bool{}
					if s, _ := b.Model.CurrentDataOperator().Schema(obj); s != nil {
						for _, f := range s.PrimaryFields() {
							own[f.Name()] = true
						}
					}
					for _, fk := range foreignKeyFields {
						if own[fk] {
							continue
						}
						if ff := reflect.ValueOf(obj).Elem().FieldByName(fk); ff.IsValid() {
							ff.Set(reflect.Zero(ff.Type()))
						}
					}
				} else {
					// one the user reaches (read again: a key forged, refused)
					if _, ok := b.reachable(v[0], ctx); !ok {
						return errors.New(GetMessages(ctx.Context()).SelectorNotReachable)
					}
					s, _ := b.foreignModel.CurrentDataOperator().Schema(obj)
					// map the selected record's (possibly composite) key onto the
					// owner's foreign-key columns, in related-primary-key order.
					id.Related(s, foreignKeyFields...).SetTo(obj)
				}
			}
		}
		return
	}

	comp := func(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
		// read only: of a dialog, the select itself (readonly: its chips,
		// their open — no change, no removal), as edited; else its text
		if field.Mode.IsDetail() {
			// (a detail drawn by the fields of the form)
			field.ReadOnly = true
		}
		readonly := field.ReadOnly && b.selectMode == SelectDialog
		if field.ReadOnly && !readonly {
			if comp := b.ReadonlyComponent(field, ctx); comp == nil {
				return nil
			} else {
				return vx.VXReadonlyField(comp).
					Label(field.Label)
			}
		} else if mode := field.Mode.Dot(); mode.Is(presets.NEW) {
			if b.creatingDisabled {
				return nil
			}
		}

		// the listing of the foreign model at the parents of the request (a
		// model mounted under another — an organization, say — has them in
		// its URL: {parent_0_id})
		parents, _ := presets.ResolveParentsModelID(b.parents, ctx.R)
		// its URL with the places of the parents ({parent_N_id}), each given
		// by parent(N, …): the ItemsSearcher may give another (a parent of
		// its own) — the search of the select and the listing of its dialog
		// the same
		searcher := searcher.Clone().
			URL(b.foreignModel.Info().ListingHref())
		for i, p := range parents {
			searcher.Parent(i, p.String())
		}

		val := field.Value()
		var (
			assign  any
			loadVal = func() {
				if b.many {
					var ids []string
					reflectutils.ForEach(val, func(item any) {
						id, _ := b.foreignModel.RecordID(item)
						ids = append(ids, id.String())
					})
					assign = ids
				} else {
					id, _ := b.foreignModel.RecordID(val)
					assign = id.String()
				}
			}
		)

		// A typed-nil association (e.g. *T(nil), when the fetch did not load it)
		// is not a usable record: treat it like an unset value so the foreign-key
		// column is used instead. Calling RecordID on it would nil-dereference.
		if val != nil && zeroer.IsNil(val) {
			val = nil
		}
		if val != nil {
			loadVal()
			// The value may be a record loaded partially by the parent's fetch
			// (e.g. a PageConfig without its Page), which would encode to an empty
			// title and leave the selected item blank. Re-fetch it through the
			// foreign model so its callbacks load what the title needs.
			if !b.many {
				if id, _ := b.foreignModel.RecordID(val); !id.IsZero() {
					fresh := b.foreignModel.NewModel()
					id.SetTo(fresh)
					if err := b.foreignModel.Fetcher(fresh, id, ctx); err == nil {
						val = fresh
					}
				}
			}
		} else {
			assign = ""
			if b.many {

			} else if val2 := reflectutils.MustGet(field.Obj, field.Name+formKeySufix); val2 != nil {
				if id := b.foreignModel.MustParseRecordID(fmt.Sprint(val2)); !id.IsZero() {
					assign = id.String()
					val = b.foreignModel.NewModel()
					id.SetTo(val)
					b.foreignModel.Fetcher(val, id, ctx)
					reflectutils.Set(field.Obj, field.Name, val)
				}
			}
		}

		// read only, nothing chosen: nothing drawn
		if readonly && len(asStrings(assign)) == 0 {
			return nil
		}

		is := itemsSearcher(field, searcher)
		selector := vx.VXSelectOne().
			Label(field.Label)
		if readonly {
			// nothing of it sent with the form
			selector.Readonly(true)
		} else {
			// The submitted form key must match what setter reads: the belongs-to
			// case binds the "<Field>ID" column (formKeySufix "ID"), while a
			// many-to-many has no such column (formKeySufix "") and setter reads
			// the association field key itself. A hardcoded "ID" here breaks the
			// many case (the values arrive under an unread key and the association
			// is cleared on save).
			selector.Attr(web.VField(field.FormKey+formKeySufix, assign)...)
		}
		selector.ItemValue("ID").
			ItemText("Text").
			ItemsSearcher(is).
			// :model-value is a Vue (JS) binding: the value must be JSON-encoded
			// so non-numeric ids (e.g. UUID strings) become a quoted JS string
			// rather than an invalid bare literal.
			Attr(":model-value", h.JSONString(assign)).
			Many(b.many)

		if b.selectMode == SelectDialog {
			msgs := GetMessages(ctx.Context())
			selector.Dialog(true).DialogTexts(field.Label, msgs.SelectorSelect, msgs.SelectorChange,
				msgs.SelectorSearch, msgs.SelectorNoItems, msgs.SelectorClose).
				ItemTexts(msgs.SelectorOpen, msgs.SelectorRemove)
		}

		configureSelector(field, selector)

		if configuror != nil {
			configuror(selector)
		}

		if b.selectMode == SelectDialog {
			// a chip each, chosen by the listing of the records — after its
			// configuration: the records chosen given back in its item-text
			chipsOf(selector, b.foreignModel, parents, b.many, b.orderable, is)
		}

		itemText := selector.GetAttr("item-text")
		if itemText != nil {
			is.Query(presets.ParamsItemTextKey, itemText.Value.(string))
		}

		if val == nil {
			if b.many {
			} else if formKeySufix != "" {
				id := reflectutils.MustGet(field.Obj, b.Field+formKeySufix)
				if !zeroer.IsZero(id) {
					val = b.foreignModel.NewModel()
					if err := b.foreignModel.CurrentDataOperator().Fetch(val, b.foreignModel.MustParseRecordID(fmt.Sprint(id)), field.EventContext); err != nil {
						field.Errors = append(field.Errors, fmt.Sprint("Fetch record: "+err.Error()))
					} else {
						reflectutils.Set(field.Obj, b.Field, val)
					}
				}
			}
		}

		if val != nil {
			if b.recordEncodeFactory != nil {
				selector.Items(b.recordEncodeFactory.REF.EncodeSlice(ctx, val))
			} else {
				// the records chosen: the one, or each of the many
				recs := []any{val}
				if b.many {
					recs = nil
					reflectutils.ForEach(val, func(item any) { recs = append(recs, item) })
				}
				var items any = recs
				if itemText != nil && len(recs) > 0 {
					key := itemText.Value.(string)
					mt := b.Model.ModelType().Elem()
					if _, ok := mt.FieldByName(key); !ok {
						if s, _ := recs[0].(fmt.Stringer); s != nil {
							items = h.JSONEncodeFunc(func() (b []byte, err error) {
								return presets.JSONEncodeItemsWithStringer(key, recs)
							})
						}
					}
				}
				selector.Items(items)
			}
		}
		selector.ErrorMessages(field.Errors...)

		return selector
	}

	b.Model.WithEditingBuilders(func(e *presets.EditingBuilder) {
		// the id: drawn and set by the selector (no column of a table
		// either) — a field of its own disabled: not unmarshaled over what
		// the selector set (an empty pointer made the zero key), no label
		// asked for
		e.Field(b.Field + "ID").ComponentFunc(func(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
			return nil
		}).NoColumn(true).SetDisabled(true)
		e.Field(b.Field).
			ComponentFunc(comp).
			SetterFunc(setter).
			// the component submits the selection under "<Field>ID"
			FormKeySuffixes(formKeySufix)
	})

	if !b.detailingDisabled {
		d := b.Model.Detailing()
		d.Field(b.Field).
			ComponentFunc(func(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
				// as the read only of the form (comp)
				field.ReadOnly = true
				return comp(field, ctx)
			})

		d.Except(b.Field + "ID")
	}

	if !b.listingDisabled {
		l := b.Model.Listing()
		l.Field(b.Field).
			ComponentFunc(func(field *presets.FieldContext, ctx *web.EventContext) (comp h.HTMLComponent) {
				return h.Td(b.ReadonlyComponent(field, ctx))
			})
		l.Except(b.Field + "ID")
	}

	return b
}

func (b *ModelSelectorBuilder) ReadonlyComponent(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
	var (
		value = field.RawValue()
		texts []string
	)

	if value == nil {
		return nil
	}

	// in a listing (not in a dialog: its detail would take the dialog's
	// place), each one a link to its detail — its click its own, not the
	// row's (presets.RowClick)
	inListing := field.Mode.Dot().Has(presets.LIST) && !presets.GetOverlay(ctx).IsDialog() &&
		b.foreignModel.HasDetailing() && !b.detailingDisabled && !b.listingLabels
	if inListing {
		var links h.HTMLComponents
		add := func(record any, id model.ID) {
			links = append(links, b.listingLink(ctx, record, id))
		}
		if b.many {
			reflectutils.ForEach(value, func(item any) { add(item, b.foreignModel.MustRecordID(item)) })
		} else if id := b.listingID(field, value); !id.IsZero() {
			add(value, id)
		}
		if len(links) == 0 {
			return nil
		}
		// several: each a chip, side by side (wrapped when they do not fit)
		if b.many {
			return h.Div(links...).Class("d-inline-flex flex-wrap ga-1").Attr("data-listing-record-links", true)
		}
		return links
	}

	if b.many {
		reflectutils.ForEach(value, func(item any) {
			texts = append(texts, b.RecordToString(ctx, item, b.foreignModel.MustRecordID(item)))
		})
	} else {
		id := b.foreignModel.MustRecordID(value)

		if id.IsZero() {
			v := reflectutils.MustGet(field.Obj, b.Field+"ID")
			if v == nil {
				return nil
			}
			id = b.foreignModel.MustParseRecordID(fmt.Sprint(v))
			if id.IsZero() {
				return nil
			}
		}

		// Outside a listing, fetch the record through the foreign model so its
		// data-operator callbacks load whatever the title needs — associations the
		// parent fetch did not bring (e.g. a PageConfig's Page). Without this the
		// detail view shows the record's placeholder title. Skipped in LIST mode
		// to avoid an extra query per row.
		if !field.Mode.Dot().Has(presets.LIST) {
			fresh := b.foreignModel.NewModel()
			id.SetTo(fresh)
			if err := b.foreignModel.Fetcher(fresh, id, ctx); err == nil {
				value = fresh
			}
		}

		texts = []string{b.RecordToString(ctx, value, id)}
	}

	if len(texts) == 0 {
		return nil
	}

	return b.ReadonlyComponentOfRecord(value, texts, ctx, !field.Mode.Dot().Has(presets.LIST))
}

func (b *ModelSelectorBuilder) RecordToString(ctx *web.EventContext, record any, id model.ID) string {
	if id.IsZero() {
		return fmt.Sprintf("%s %v", b.foreignModel.TTitle(ctx.Context()), id)
	}
	return b.foreignModel.RecordTitle(record, ctx)
}

// ListSeparator is put between the titles of several records drawn as text
// (a listing's cell).
const ListSeparator = " \u2022 "

// ListLabelsSeparator is put between the titles of several records of a cell
// drawn as their labels (SetListingLabels).
const ListLabelsSeparator = ", "

// ReadonlyComponentOfRecord draws the records chosen (record, one or a
// slice; text their titles): with link, the chip of each (RecordChip), else
// their titles as text (a listing's cell).
func (b *ModelSelectorBuilder) ReadonlyComponentOfRecord(record any, text []string, ctx *web.EventContext, link bool) h.HTMLComponent {
	var (
		each = func(record any, text string) h.HTMLComponent {
			if !link {
				return h.Span(text).Attr("v-pre", true)
			}
			return RecordChip(ctx, b.foreignModel, b.foreignModel.MustRecordID(record), text, b.readonlyParents(ctx)...)
		}
	)

	if b.many {
		// as text (a listing's cell): the titles apart, a bullet between —
		// text only (v-pre: a title is not a Vue template)
		if !link {
			if len(text) == 0 {
				return nil
			}
			sep := ListSeparator
			if b.listingLabels {
				sep = ListLabelsSeparator
			}
			return h.Span(strings.Join(text, sep)).Attr("v-pre", true)
		}
		var (
			comp    h.HTMLComponents
			records = reflect.ValueOf(record)
		)
		for i, s := range text {
			comp = append(comp, each(records.Index(i).Interface(), s))
		}

		if len(text) > 0 {
			return v.VChipGroup(comp...)
		}

		return comp
	}
	return each(record, text[0])
}

// readonlyParents are the parents of the records chosen: the selector's
// (SetParents), else the request's cut to the foreign model's depth
// (RecordChip).
func (b *ModelSelectorBuilder) readonlyParents(ctx *web.EventContext) []model.ID {
	if b.parents == nil {
		return nil
	}
	parents, _ := presets.ResolveParentsModelID(b.parents, ctx.R)
	return parents
}

// foreignKeyFields returns the owner's foreign-key field names for the belongs-to
// Field, in related-primary-key order, resolved from the gorm relationship — so a
// composite foreign key (two or more columns) is fully represented. It falls back
// to the single "<Field><suffix>" convention when the relationship cannot be
// resolved (e.g. a non-gorm data operator) or exposes a single key.
func (b *ModelSelectorBuilder) foreignKeyFields(suffix string) []string {
	if do, ok := b.Model.Builder().GetDataOperator().(*gorm2op.DataOperatorBuilder); ok {
		if fks := gormutils.ForeignKeyFields(do.DB(), b.Model.Model(), b.Field); len(fks) > 0 {
			return fks
		}
	}
	if suffix != "" {
		return []string{b.Field + suffix}
	}
	return nil
}

func ModelSelect(model *presets.ModelBuilder, field string) {
	NewModelSelectorBuilder(model, field).Build()
}

// fetchByID is the record of mb of the id key, read whole; nil when key is
// no id of it or it is not there. An association saved with records made of
// their id alone would write them again with their other columns empty —
// NULL for a model.UUID, refused by a NOT NULL —: what is chosen is read.
// reachable is the record key of the foreign model when the user reaches
// it — lists the records, reads it under the parents of the selector,
// fetches it in the model's scope (RecordSelect.Chosen) —; ok false not
// (one forged, of another organization); an empty or zero key, none (ok).
func (b *ModelSelectorBuilder) reachable(key string, ctx *web.EventContext) (rec any, ok bool) {
	if id, err := b.foreignModel.ParseRecordID(key); err == nil && id.IsZero() || key == "" {
		return nil, true
	}
	parents, _ := presets.ResolveParentsModelID(b.parents, ctx.R)
	id, rec := RecordSelect(b.foreignModel).Parents(parents...).Value(key).Chosen(ctx)
	return rec, id != ""
}

func fetchByID(mb *presets.ModelBuilder, key string, ctx *web.EventContext) any {
	id, err := mb.ParseRecordID(key)
	if err != nil || id.IsZero() {
		return nil
	}
	r := mb.NewModel()
	id.SetTo(r)
	if err = mb.CurrentDataOperator().Fetch(r, id, ctx); err != nil {
		return nil
	}
	return r
}

// asStrings is the ids of an assign (one, or several): none, nil.
func asStrings(v any) []string {
	switch t := v.(type) {
	case string:
		if t == "" {
			return nil
		}
		return []string{t}
	case []string:
		return t
	}
	return nil
}

// listingID is the id of the record of a field of one in a listing: of its
// record, else of its foreign key.
func (b *ModelSelectorBuilder) listingID(field *presets.FieldContext, value any) model.ID {
	id := b.foreignModel.MustRecordID(value)
	if id.IsZero() {
		if v := reflectutils.MustGet(field.Obj, b.Field+"ID"); v != nil {
			id = b.foreignModel.MustParseRecordID(fmt.Sprint(v))
		}
	}
	return id
}

// listingLink is the record chosen in a cell of a listing: its title, a
// link to its detail (in a dialog; its address, a new tab) as a chip: a
// light background, of the theme's color under the pointer (rvq-record-link,
// assets/fix-layout.css of presets).
func (b *ModelSelectorBuilder) listingLink(ctx *web.EventContext, record any, id model.ID) h.HTMLComponent {
	parents := presets.ParentsModelID(ctx.R)
	if n := len(b.foreignModel.Parents()); n < len(parents) {
		parents = parents[:n]
	}
	return b.foreignModel.DetailingLink(ctx, id.String(), parents, "", nil, h.Text(b.RecordToString(ctx, record, id))).
		Attr("data-listing-record-link", true).Class("rvq-record-link")
}

// isGormRelation tells whether the field of the model is one of its gorm
// relations.
func isGormRelation(db *gorm.DB, model any, field string) bool {
	stmt := &gorm.Statement{DB: db}
	if err := stmt.Parse(model); err != nil {
		return true
	}
	_, ok := stmt.Schema.Relationships.Relations[field]
	return ok
}
