package admin

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"

	h "github.com/go-rvq/htmlgo"
	histmodels "github.com/go-rvq/rvq/admin/packages/history/models"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/gorm2op"
	"github.com/go-rvq/rvq/web"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
	vx "github.com/go-rvq/rvq/x/ui/vuetifyx"
	"gorm.io/gorm"
)

// installChild mounts the revisions as a nested model under the versioned model
// (parentMb.AddChild), so its routes live at /<parent>/{id}/revisions/… — its
// listing is the history, its detail renders the record as of that revision.
func (mh *ModelHistory) installChild() {
	b := mh.mb.Builder()

	// NewModelBuilder (not b.Model): a child must NOT join the builder's
	// top-level models, or its nested routes would be set up twice — once by the
	// top-level loop and once by the parent (which registers its children),
	// conflicting. AddChild registers it under the parent only.
	child := presets.NewModelBuilder(b, &histmodels.Revision{}, presets.ModelWithID(mh.table))
	child.URIName("revisions")
	// its labels — Revision, Revisions, its fields' — are this package's
	child.SetModuleKey(MessagesKey)
	child.MenuIcon("mdi-history").InMenu(!mh.notInMenu)
	// Revisions are recorded automatically on save; they are never created or
	// edited by hand. Read-only also makes a row click open the detail (the
	// compare-with-current view) instead of an edit form.
	child.SetReadonly(true)

	// One Revision Go type is mapped to every model's own <table>_revisions: force
	// the table on each query, and scope reads to the parent record from the path.
	child.UpdateDataOperator(func(do presets.DataOperator) presets.DataOperator {
		return do.(*gorm2op.DataOperatorBuilder).
			WithReadCallbacks(func(cb *gorm2op.Callbacks[*gorm2op.DataOperatorBuilder]) {
				cb.Pre(func(state *gorm2op.CallbackState) error {
					state.DB = state.DB.Table(mh.table)
					// the record of the path (a singleton's, its own), the user's
					// to read (Access): none resolved, nothing listed — never the
					// revisions of every record of the table
					key := mh.recordKey(state.Ctx)
					if key == "" {
						return presets.ErrRecordNotFound
					}
					state.DB = state.DB.Where("record_key = ?", key)
					// Listing scoped to fields (?field=): keep only the revisions
					// in which ANY of those fields changed.
					if state.SearchParams != nil && key != "" {
						if fields := fieldsParam(state.Ctx); len(fields) > 0 {
							seen := map[string]histmodels.Hash{}
							for _, field := range fields {
								hist, err := mh.FieldHistory(key, field)
								if err != nil {
									return err
								}
								for _, fr := range hist {
									seen[string(fr.Revision.Hash)] = fr.Revision.Hash
								}
							}
							hashes := make([]histmodels.Hash, 0, len(seen))
							for _, hh := range seen {
								hashes = append(hashes, hh)
							}
							state.DB = state.DB.Where("hash IN ?", hashes)
						}
					}
					return nil
				})
			})
	})

	child.RegisterEventFunc(mh.compareEventName(), mh.compareEvent)
	child.RegisterEventFunc(mh.revertViewEventName(), mh.revertViewEvent)

	mh.revisions = child
	mh.mb.AddChild(child)
	mh.configChildListing(child)
	mh.configChildDetailing(child)
	mh.installRevisionView(child)
	mh.installOriginAction(child)
	mh.installRevertConfirm(child)
}

// parentRecordKey is the id of the parent record in the request path — the
// revisions' RecordKey (the same string capture stores).
func parentRecordKey(ctx *web.EventContext) string {
	ids := presets.ParentsModelID(ctx.R)
	if len(ids) == 0 {
		return ""
	}
	return ids.Last().String()
}

// recordKey resolves the parent record key for a request: the id in the path
// (the revisions route captures it), or — for a singleton parent, whose route
// carries no {id} segment (see ModelInfo.DetailingHrefCtx: a singleton's href is
// just the base) — the singleton's own record id, loaded through the parent's
// fetcher and read with MustRecordID (the same key createRevision stores).
func (mh *ModelHistory) recordKey(ctx *web.EventContext) string {
	if k := parentRecordKey(ctx); k != "" {
		if mh.denied(ctx, k) {
			return "" // not the user's to read: as no record
		}
		return k
	}
	if mh.mb.GetSingleton() {
		obj := mh.mb.NewModel()
		if err := mh.mb.Editing().Fetcher(obj, mh.mb.MustRecordID(obj), ctx); err == nil {
			if id := mh.mb.MustRecordID(obj); !id.IsZero() && !mh.denied(ctx, id.String()) {
				return id.String()
			}
		}
	}
	return ""
}

// recordHref is the address of the record recordKey, under the parents it has in
// the request; a singleton's has no key.
func (mh *ModelHistory) recordHref(recordKey string, ctx *web.EventContext) string {
	parents := presets.ParentsModelID(ctx.R)
	parents = parents[:min(len(parents), mh.mb.Depth())]
	if mh.mb.GetSingleton() {
		return mh.mb.Info().DetailingHref(nil, parents...)
	}
	return mh.mb.Info().DetailingHref(recordKey, parents...)
}

// Access sets whether the user of a request may read, compare and revert the
// history of a record (its key): a model whose records are not all of every
// user of its routes — a user's own, shared with some — says so by it; an
// error, the history of that record is none (as of no record). Unset, whoever
// reaches the model's routes reads it.
func (mh *ModelHistory) Access(fn func(ctx *web.EventContext, recordKey string) error) *ModelHistory {
	mh.access = fn
	return mh
}

// denied says the user of ctx may not read the history of recordKey (Access).
func (mh *ModelHistory) denied(ctx *web.EventContext, recordKey string) bool {
	return mh.access != nil && mh.access(ctx, recordKey) != nil
}

// errRecordNotOfPath says a request named a record (its "record") other
// than the one of its path.
var errRecordNotOfPath = errors.New("history: the record is not the path's")

// requestRecordKey is the record of a request of the revisions: its path's
// (recordKey); a "record" the request names, only that one — what the
// application decided of the path (its permissions, its guards) holds for
// the record read, compared or reverted.
func (mh *ModelHistory) requestRecordKey(ctx *web.EventContext) (string, error) {
	key := mh.recordKey(ctx)
	if f := ctx.R.FormValue("record"); f != "" && f != key {
		return "", errRecordNotOfPath
	}
	if key == "" {
		return "", errRecordNotOfPath
	}
	return key, nil
}

// ParamHighlight is the parameter of the listing of the revisions that
// tells one apart (its hash, hex): its row marked, its page the one open.
const ParamHighlight = "highlight"

// highlightOf is the revision the request asks to be told apart (nil none).
func highlightOf(ctx *web.EventContext) histmodels.Hash {
	s := ctx.R.URL.Query().Get(ParamHighlight)
	if s == "" {
		s = ctx.R.FormValue(ParamHighlight)
	}
	if s == "" {
		// the reference of a comparison is told apart as well
		return referenceOf(ctx)
	}
	if len(s) > 128 {
		return nil
	}
	h, err := decodeHash(s)
	if err != nil {
		return nil
	}
	return h
}

// newerThan is how many revisions of the record are newer than its revision
// hash (false: no such revision of it).
func (mh *ModelHistory) newerThan(recordKey string, hash histmodels.Hash) (int64, bool) {
	var at struct{ CreatedAt sql.NullTime }
	if err := mh.db.Table(mh.table).Select("created_at").Where("hash = ? AND record_key = ?", hash, recordKey).
		Limit(1).Scan(&at).Error; err != nil || !at.CreatedAt.Valid {
		return 0, false
	}
	var n int64
	if err := mh.db.Table(mh.table).Where("record_key = ? AND created_at > ?", recordKey, at.CreatedAt.Time).
		Count(&n).Error; err != nil {
		return 0, false
	}
	return n, true
}

func decodeHash(s string) (histmodels.Hash, error) {
	b, err := hex.DecodeString(s)
	return histmodels.Hash(b), err
}

// latestHash is the record's current (newest) revision — what "compare with
// current" compares against; nil when the record has no revision yet.
func (mh *ModelHistory) latestHash(recordKey string) (histmodels.Hash, error) {
	return scanLatestHash(mh.db, mh.table, recordKey)
}

// latestHashCacheKey scopes the per-request latest-hash cache to this model's
// table (several histories may render on one request).
type latestHashCacheKey string

// cachedLatestHash resolves the record's newest revision hash once per request,
// caching it on the EventContext (the listing calls it for every row). A query
// error yields nil (no highlight) rather than failing the whole listing.
func (mh *ModelHistory) cachedLatestHash(recordKey string, ctx *web.EventContext) histmodels.Hash {
	key := latestHashCacheKey(mh.table + "\x00" + recordKey)
	if v := ctx.ContextValue(key); v != nil {
		hash, _ := v.(histmodels.Hash)
		return hash
	}
	hash, err := mh.latestHash(recordKey)
	if err != nil {
		hash = nil
	}
	ctx.WithContextValue(key, hash)
	return hash
}

// scanLatestHash reads the newest revision's hash of a record from a given db
// (so it works inside a publish transaction). It scans through database/sql's
// Row, so the bytea runs through Hash's sql.Scanner. A gorm .Scan(&hash) would
// instead see Hash's []byte kind as a slice of rows and try to scan the 32-byte
// value into a single byte ("converting []uint8 to a uint8: invalid syntax").
func scanLatestHash(db *gorm.DB, table, recordKey string) (histmodels.Hash, error) {
	var hash histmodels.Hash
	err := db.Table(table).
		Select("hash").
		Where("record_key = ?", recordKey).
		Order("created_at DESC").
		Limit(1).
		Row().
		Scan(&hash)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return hash, err
}

func (mh *ModelHistory) configChildListing(child *presets.ModelBuilder) {
	l := child.Listing("Hash", "ChangedFields", "Creator", "Origin", "CreatedAt", "Published", "Tag", "AccessCount").
		OrderBy("created_at DESC")

	// Highlight the CURRENT record's row (its newest revision) with the success
	// color. latestHash is resolved once per request (cached on the EventContext),
	// then each <tr> whose hash matches gets the "bg-success" class.
	l.RowWrapperFunc(func(row h.MutableAttrHTMLComponent, id string, obj interface{}, dataTableID string, ctx *web.EventContext) h.HTMLComponent {
		rev, ok := obj.(*histmodels.Revision)
		if !ok {
			return row
		}
		cur := mh.cachedLatestHash(rev.RecordKey, ctx)
		if len(cur) > 0 && bytes.Equal(cur, rev.Hash) {
			row.SetAttr("class", "bg-success")
		}
		// the revision asked to be seen (?highlight=<hash>): told apart
		if hl := highlightOf(ctx); len(hl) > 0 && bytes.Equal(hl, rev.Hash) {
			row.SetAttr("class", "bg-info")
			row.SetAttr("data-history-highlight", true)
		}
		return row
	})
	// the revision asked to be seen, with no page asked: the page it is on
	// (its place in the order of the listing, newest first)
	l.WrapSearchFunc(func(in presets.SearchFunc) presets.SearchFunc {
		return func(model any, params *presets.SearchParams, ctx *web.EventContext) (any, int, error) {
			if hl := highlightOf(ctx); len(hl) > 0 && ctx.R.URL.Query().Get("page") == "" && params.PerPage > 0 {
				if key, err := mh.requestRecordKey(ctx); err == nil {
					if n, ok := mh.newerThan(key, hl); ok {
						params.Page = n/params.PerPage + 1
					}
				}
			}
			return in(model, params, ctx)
		}
	})

	// Changed fields: the nested label of what changed in this revision. The
	// column takes the remaining width and truncates with an ellipsis on one
	// line; clicking it toggles to wrap and show the rest.
	l.Field("ChangedFields").
		SetI18nLabel(func(c context.Context) string { return getMessages(c).Changes }).
		ComponentFunc(func(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
			rev := field.Obj.(*histmodels.Revision)
			if rev.Event == histmodels.EventDeleted {
				return h.Td(v.VChip(h.Text(getMessages(ctx.Context()).EventDeleted)).
					Size(v.SizeSmall).Color("error").Variant(v.VariantTonal).PrependIcon("mdi-delete-outline").
					Attr("data-revision-event", rev.Event))
			}
			label := mh.ChangedFieldsLabel(rev, ctx)
			// A truncating inline-block (not td width:100%, which would collapse the
			// other columns and let Hash overlap the selection checkbox): wide cap,
			// ellipsis on one line; clicking toggles to wrap and show the rest.
			return h.Td(
				web.Scope(
					h.Div(literal(label)).
						Attr("title", label).
						Attr("@click", "locals.expanded = !locals.expanded").
						Attr(":style", "locals.expanded ? 'white-space:normal;word-break:break-word;cursor:pointer' : 'display:inline-block;max-width:40vw;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;vertical-align:bottom;cursor:pointer'"),
				).LocalsInit("{ expanded: false }"),
			)
		})

	// Column labels: the Revision struct's fields have no app-level
	// (ModelsI18nModuleKey) translations, so set them from this plugin's own
	// i18n messages instead of leaving the framework to warn about missing keys.
	l.Field("Hash").
		SetI18nLabel(func(c context.Context) string { return getMessages(c).Hash }).
		ComponentFunc(func(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
			rev := field.Obj.(*histmodels.Revision)
			// its comparison with the reference (or the current one)
			return h.Td(h.Div(h.Code(shortHash(rev.Hash)), mh.compareRowButton(child, rev, ctx)).
				Class("d-flex align-center").Style("white-space:nowrap"))
		})
	l.Field("Creator").SetI18nLabel(func(c context.Context) string { return getMessages(c).Author })
	// where the author made it from: the place and the address, the browser on
	// hover
	l.Field("Origin").
		SetI18nLabel(func(c context.Context) string { return getMessages(c).Origin }).
		ComponentFunc(func(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
			return h.Td(originLink(child, field.Obj.(*histmodels.Revision), ctx)).Style("white-space:nowrap")
		})
	l.Field("CreatedAt").SetI18nLabel(func(c context.Context) string { return getMessages(c).When })
	l.Field("Published").SetI18nLabel(func(c context.Context) string { return getMessages(c).Published })
	l.Field("Tag").SetI18nLabel(func(c context.Context) string { return getMessages(c).Tag })
	l.Field("AccessCount").SetI18nLabel(func(c context.Context) string { return getMessages(c).Accesses })

	// A "Field" select scopes the listing to one field's history (the actual
	// filtering — keeping only revisions where that field changed — is done in
	// the read callback via FieldHistory; this only provides the picker).
	l.FilterDataFunc(func(ctx *web.EventContext) vx.FilterData {
		paths := mh.fieldPaths(mh.fetchedRecord(ctx), ctx)
		// and the ones its revisions recorded that the form no longer has
		offered := map[string]bool{}
		for _, f := range paths {
			offered[f.Path] = true
		}
		paths = append(paths, mh.unknownPaths(ctx, offered)...)
		opts := make([]*vx.SelectItem, len(paths))
		for i, f := range paths {
			// its labels from the top, joined by LabelSep — the tree draws
			// them as a breadcrumb, its path in a chip —; none, its path
			text := f.Label
			if text == "" {
				text = f.Path
			}
			opts[i] = &vx.SelectItem{Text: text, Value: f.Path, Unknown: f.Unknown}
		}
		return vx.FilterData{
			{
				Key:      "field",
				Label:    getMessages(ctx.Context()).Field,
				ItemType: vx.ItemTypeTreeSelect,
				Options:  opts,
				SQLConditionFunc: func(val, mod string) (bool, string, []any) {
					return false, "", nil // filtered in the read callback
				},
			},
		}
	})

	msgr := func(ctx *web.EventContext) *Messages { return getMessages(ctx.Context()) }

	// Two selected → field-by-field diff between them. Icon-only trigger, its
	// label as the tooltip.
	l.BulkAction("Diff").
		Icon("mdi-compare").
		SetI18nLabel(func(c context.Context) string { return getMessages(c).Compare }).
		ButtonCompFunc(func(ctx *web.EventContext, title func() string, onclick *web.VueEventTagBuilder) h.HTMLComponent {
			return v.VBtn("").Icon("mdi-compare").
				Color(v.ColorSecondary).Variant(v.VariantFlat).Density(v.DensityComfortable).Class("ml-2").
				Attr("title", title()).
				Attr("@click", onclick.Go())
		}).
		ComponentFunc(func(selectedIds []string, ctx *web.EventContext) (h.HTMLComponent, error) {
			// one, with a reference: compared with it
			if ref := referenceOf(ctx); len(selectedIds) == 1 && len(ref) > 0 {
				selectedIds = append([]string{ref.String()}, selectedIds...)
			}
			if len(selectedIds) != 2 {
				return v.VAlert(h.Text(msgr(ctx).SelectTwoHint)).Type("warning").Variant(v.VariantTonal), nil
			}
			a, err := decodeHash(selectedIds[0])
			if err != nil {
				return nil, err
			}
			bb, err := decodeHash(selectedIds[1])
			if err != nil {
				return nil, err
			}
			return mh.compare(mh.recordKey(ctx), a, bb, ctx)
		})

}

// configChildDetailing makes /<parent>/{id}/revisions/{hash} the detail of
// the revision: the record as it was then (installRevisionView: its bar, its
// fields), where its author made it from; compared with the others by its
// action Compare (go-rvq/rvq#35).
func (mh *ModelHistory) configChildDetailing(child *presets.ModelBuilder) {
	child.Detailing("Info", "Origin", "Snapshot")

	// Fetch the revision through our own table-qualified query. gorm2op's default
	// Fetch does state.DB.First(&Revision{}), and First appends ORDER BY on the
	// Revision schema's default table "revisions" — but the FROM is <table>_revisions
	// (set via .Table), so Postgres rejects it ("missing FROM-clause entry for table
	// revisions"). mh.Revision uses .Table(mh.table).Take (no schema-qualified order).
	child.Detailing().FetchFunc(func(obj interface{}, id presets.ID, ctx *web.EventContext) error {
		hash, err := decodeHash(id.String())
		if err != nil {
			return err
		}
		rev, err := mh.Revision(mh.recordKey(ctx), hash)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return presets.ErrRecordNotFound
			}
			return err
		}
		*(obj.(*histmodels.Revision)) = *rev
		return nil
	})
}

// fetchedRecord is the record of the revisions listed (its path's), as the
// model's fetcher loads it (its associations: a page's PageOptions); nil when
// there is none, or no field needs it to say what is in it (FieldSubPaths,
// presets.PathOpener).
func (mh *ModelHistory) fetchedRecord(ctx *web.EventContext) any {
	key := mh.recordKey(ctx)
	if key == "" || len(mh.subPaths) == 0 && !slices.ContainsFunc(mh.resolved, mh.opens) {
		return nil
	}
	id, err := mh.mb.ParseRecordID(key)
	if err != nil {
		return nil
	}
	fetch := mh.fetcher
	if fetch == nil {
		fetch = mh.mb.Editing().Fetcher
	}
	obj := mh.mb.NewModel()
	if fetch == nil || fetch(obj, id, ctx) != nil {
		return nil
	}
	return obj
}

// currentRecord loads the live parent record for recordKey.
func (mh *ModelHistory) currentRecord(recordKey string) (any, error) {
	id, err := mh.mb.ParseRecordID(recordKey)
	if err != nil {
		return nil, err
	}
	obj := mh.mb.NewModel()
	id.SetTo(obj)
	if err := mh.db.First(obj).Error; err != nil {
		return nil, err
	}
	return obj, nil
}

// loadedRecord is the live record recordKey loaded whole — as its form loads
// it, its associations too (what its snapshot holds) —: what a revert compares
// and saves.
func (mh *ModelHistory) loadedRecord(recordKey string, ctx *web.EventContext) (any, error) {
	obj, err := mh.currentRecord(recordKey)
	if err != nil {
		return nil, err
	}
	fetch := mh.fetcher
	if fetch == nil {
		fetch = mh.mb.Editing().Fetcher
	}
	if fetch == nil {
		return obj, nil
	}
	fresh := mh.mb.NewModel()
	if err = fetch(fresh, mh.mb.MustRecordID(obj), ctx); err != nil {
		return nil, err
	}
	return fresh, nil
}

// applied loads the parent record and overlays the revision's versioned-field
// snapshot onto it, so it reads as it did at that revision.
func (mh *ModelHistory) applied(rev *histmodels.Revision) (any, error) {
	id, err := mh.mb.ParseRecordID(rev.RecordKey)
	if err != nil {
		return nil, err
	}
	obj := mh.mb.NewModel()
	id.SetTo(obj)
	// deleted softly too (in the trash): its fields not of the history
	if err := mh.db.Unscoped().First(obj).Error; err != nil {
		// gone: the revision's fields alone
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
		obj = mh.mb.NewModel()
		id.SetTo(obj)
	}
	m, err := fieldMap(rev)
	if err != nil {
		return nil, err
	}
	m = mh.unfold(m)
	for _, f := range mh.resolved {
		raw, ok := m[f]
		if !ok {
			continue
		}
		if err := setFieldFromJSON(obj, f, raw); err != nil {
			return nil, fmt.Errorf("history: apply field %q: %w", f, err)
		}
	}
	return obj, nil
}
