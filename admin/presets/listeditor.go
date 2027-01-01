package presets

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/web/vue"
	"github.com/go-rvq/rvq/web/zeroer"
	. "github.com/go-rvq/rvq/x/ui/vuetify"
	"github.com/sunfmin/reflectutils"
)

type ListEditorItemType uint8

func (t ListEditorItemType) String() string {
	switch t {
	case ListEditorItemTypeNew:
		return "new"
	case ListEditorItemTypeEdit:
		return "edit"
	case ListEditorItemTypeDelete:
		return "delete"
	default:
		return "-"
	}
}

func (t ListEditorItemType) FormKeyValue(itemFormKey string) (string, string) {
	return itemFormKey + ".__type", t.String()
}

const (
	ListEditorItemTypeNew = iota
	ListEditorItemTypeEdit
	ListEditorItemTypeDelete
)

// Per-item form metadata emitted by the list editor. Each item posts these
// alongside its real fields, keyed as `<itemFormKey>.<field>` (e.g.
// `Parcelas[2].__deleted`). They replace the old global ModifiedIndexesBuilder:
// the server reads each item's own state instead of a shared hidden index.
//
//   - ListEditorPositionField: the item's desired position (used to reorder the
//     decoded slice by intent instead of by array index).
//   - ListEditorNewField:      "true" for items created in the browser.
//   - ListEditorDeletedField:  "true" for items the user removed; a non-new
//     deleted item is posted as `{ID, __deleted:true}` so it can be reverted.
//   - ListEditorPresentField:  always "1"; lets the server tell "the list was in
//     the form but empty" (delete all) from "the field was absent" (leave as is).
//   - ListEditorPurgedField:   client-only "true" for a deleted item the user
//     dismissed for good — the removed placeholder is hidden and can no longer be
//     reverted. The item stays __deleted, so the server still deletes it.
//   - ListEditorIndexField:    a stable per-item id, seeded once at init (= the
//     item's position) and preserved across re-renders. It is used as the item's
//     form-key bracket (`<slice>[__index].field`) instead of the volatile slice
//     position, so a row keeps the same form key when the list is sorted, and a
//     removed row does not leak its metadata onto whatever later reuses its slot.
//     New rows get a fresh __index.
const (
	ListEditorPositionField = web.PosFieldSuffix
	ListEditorNewField      = "__new"
	ListEditorDeletedField  = "__deleted"
	ListEditorPresentField  = "__present"
	// ListEditorLayoutKey is the key of the form that says the layout of its
	// list editors: ListEditorLayoutMobile, a phone's (the table's panels);
	// "", a wide screen's. The browser sets it (vx-layout-watch).
	ListEditorLayoutKey    = "__listEditorLayout"
	ListEditorLayoutMobile = "mobile"
	ListEditorPurgedField  = "__purged"
	ListEditorIndexField   = "__index"
	// ListEditorPatchField: "1" on the list (`<field>.__patch`) — the items
	// posted are a part of the list, not all of it: the record's not posted
	// kept in their places (the patch of a form's JSON, FormValuesOf).
	ListEditorPatchField = "__patch"
	// ListEditorAtField: where a new item of a patch goes — ListEditorAtStart,
	// before the record's items; ListEditorAtEnd, after them.
	ListEditorAtField = "__at"
	ListEditorAtStart = "start"
	ListEditorAtEnd   = "end"
	// ListEditorMoveField: of a patch, an item of the record moved —
	// ListEditorAtStart, ListEditorAtEnd, or ListEditorMoveAfter /
	// ListEditorMoveBefore the item whose key its ListEditorMoveRefField
	// holds (`<field>[i].__moveRef.<key field>`).
	ListEditorMoveField    = "__move"
	ListEditorMoveRefField = "__moveRef"
	ListEditorMoveAfter    = "after"
	ListEditorMoveBefore   = "before"
	// ListEditorMaxMoves is the most moves of a patch of a list: each one
	// goes over the list (a request is not to make the save quadratic).
	ListEditorMaxMoves = 1000
)

const (
	ListEditorAddRowParamJsonItems    = "presets_listEditorAddRowJsonItems"
	ListEditorAddRowParamCurrentItems = "presets_listEditorCurrentItems"
)

type ListEditorItemContext struct {
	FieldContext *FieldContext
	ItemVar      string
	RemoveEvent  string
	Item         any
	Path         FieldPath
	// ItemKey internal key of item in list
	ItemKey             int
	ItemFormKey         string
	ItemPositionFormKey string
	Deleted             bool
	New                 bool
	Body                func() h.HTMLComponent
	ItemType            ListEditorItemType
	// Label is the display label of the item (used by the deleted placeholder).
	Label string
}

// deletedKey is the flat form key holding this item's deletion flag,
// e.g. `Parcelas[2].__deleted`.
func (c *ListEditorItemContext) deletedKey() string {
	return c.ItemFormKey + "." + ListEditorDeletedField
}

// DeleteExpr is the @click expression that marks the item as deleted. Deletion
// is toggled on the reactive form (client-side) instead of round-tripping to the
// server, so the item's inputs stay in the DOM and it can be reverted.
func (c *ListEditorItemContext) DeleteExpr() string {
	return fmt.Sprintf("form[%q] = true", c.deletedKey())
}

// RevertExpr is the @click expression that restores a deleted item.
func (c *ListEditorItemContext) RevertExpr() string {
	return fmt.Sprintf("form[%q] = false", c.deletedKey())
}

// DeletedCond is the truthy Vue condition for this item being deleted.
func (c *ListEditorItemContext) DeletedCond() string {
	return fmt.Sprintf("form[%q]", c.deletedKey())
}

// purgedKey is the flat form key holding this item's "removed for good" flag.
func (c *ListEditorItemContext) purgedKey() string {
	return c.ItemFormKey + "." + ListEditorPurgedField
}

// PurgeExpr is the @click expression that dismisses a deleted item for good: it
// stays deleted (so the server removes it) but its placeholder is hidden and it
// can no longer be reverted.
func (c *ListEditorItemContext) PurgeExpr() string {
	return fmt.Sprintf("form[%q] = true", c.purgedKey())
}

// PurgedCond is the truthy Vue condition for this item having been purged.
func (c *ListEditorItemContext) PurgedCond() string {
	return fmt.Sprintf("form[%q]", c.purgedKey())
}

// DeletedVisibleCond is the condition for showing the deleted placeholder: the
// item is deleted and has not been purged.
func (c *ListEditorItemContext) DeletedVisibleCond() string {
	return c.DeletedCond() + " && !" + c.PurgedCond()
}

// listEditorItemInfo is the info of the model of the items of the list
// editor of fc — its labels the item model's (<Item><Field>), not the
// parent's —: of a nested slice its model, a child of the parent (an item of
// the slice when item >= 0, as the walk gives its fields); else the parent's.
func listEditorItemInfo(fc *FieldContext, item int) *ModelInfo {
	if fc.Nested == nil || fc.Nested.Model() == nil {
		return fc.ModelInfo
	}
	info := fc.Nested.Model().Info().ChildOf(fc.ModelInfo, fc.Obj)
	if item >= 0 {
		info = info.ItemOf(fc.RawValue(), item)
	}
	return info
}

type ListEditorContainerContext struct {
	FieldContext *FieldContext
}

// ListEditorAfterBuilder is a ListEditorComponentBuilder that renders
// something after the items — in the list editor's scope ($listEditorAddItems,
// form), even with no item: a place to drop files, say.
type ListEditorAfterBuilder interface {
	After(ctx *ListEditorContainerContext) h.HTMLComponent
}

type ListEditorComponentBuilder interface {
	Container(ctx *ListEditorContainerContext, items h.HTMLComponents) h.HTMLComponent
	Item(ctx *ListEditorItemContext) h.HTMLComponent
	// DeletedItem renders a persisted item that the user removed. It keeps the
	// item's place in the list (so order is preserved) and offers a way to
	// revert the deletion. It is shown, reactively, in place of Item while the
	// item is flagged deleted.
	DeletedItem(ctx *ListEditorItemContext) h.HTMLComponent
}

type ListEditorListBuilder struct {
}

// Container holds the cards of the items in a card of their own — a shade
// of the theme's (light or dark) —, a space between them; none with no
// item.
func (b *ListEditorListBuilder) Container(ctx *ListEditorContainerContext, items h.HTMLComponents) h.HTMLComponent {
	if len(items) == 0 {
		return nil
	}
	return VCard(
		h.Div(items...).Class("d-flex flex-column ga-3"),
	).Variant(VariantFlat).Class("rvq-list-editor-items pa-3 border rounded-lg").
		Style("background: rgba(var(--v-theme-on-surface), 0.03)").
		Attr("data-list-editor-items", true)
}

// Item is a card of the item: a header — its number among the items shown
// (1, 2, 3… a CSS counter: one removed not counted), its label, its delete
// — over its fields; its border the theme's.
func (b *ListEditorListBuilder) Item(ctx *ListEditorItemContext) h.HTMLComponent {
	head := h.Div(
		h.Span("").Class("rvq-list-editor-item__index"),
		h.If(ctx.Label != "", h.Span(ctx.Label).Class("text-body-2 text-medium-emphasis text-truncate").Attr("v-pre", true)),
		VSpacer(),
		h.If(!ctx.FieldContext.ReadOnly,
			VBtn("").
				Color("error").
				Variant(VariantText).
				Size(SizeSmall).
				Density(DensityComfortable).
				Icon("mdi-delete-outline").
				// mark the item deleted in the reactive scope instead of
				// round-tripping to the server, so it can be reverted and its
				// data is not lost.
				Attr("@click", ctx.DeleteExpr()).
				Attr("data-list-editor-item-delete", true),
		),
	).Class("rvq-list-editor-item__head d-flex align-center ga-2 px-3 py-1")
	return VCard(
		head,
		VDivider(),
		VCardText(ctx.Body()),
		// the surface over the shade of its container
	).Variant(VariantFlat).Class("rvq-list-editor-item bg-surface border").Attr("v-show", "!"+ctx.DeletedCond())
}

func (b *ListEditorListBuilder) DeletedItem(ctx *ListEditorItemContext) h.HTMLComponent {
	msgr := MustGetMessages(ctx.FieldContext.EventContext.Context())
	label := ctx.Label
	if label == "" {
		label = msgr.ListEditorDeletedItem
	}
	return VCard(
		VCardText(
			h.Div(
				VIcon("mdi-delete-outline").Class("mr-2").Color("error"),
				h.Span(label).Class("text-decoration-line-through text-medium-emphasis"),
				VSpacer(),
				h.If(!ctx.FieldContext.ReadOnly,
					h.Div(
						VBtn(msgr.ListEditorRevertDeletion).
							Variant(VariantText).
							Color("primary").
							Density(DensityCompact).
							PrependIcon("mdi-undo-variant").
							Attr("@click", ctx.RevertExpr()),
						VBtn(msgr.ListEditorRemoveItem).
							Variant(VariantText).
							Color("error").
							Density(DensityCompact).
							PrependIcon("mdi-delete-forever").
							// dismiss the removed item for good: stays deleted (server
							// removes it) but the placeholder is hidden and unrevertible.
							Attr("@click", ctx.PurgeExpr()),
					).Class("d-flex ga-2"),
				),
			).Class("d-flex align-center"),
		),
	).Variant(VariantTonal).Class("mb-0").Attr("v-show", ctx.DeletedVisibleCond())
}

type ListSorter struct {
	Items []ListSorterItem `json:"items"`
}

type ListSorterItem struct {
	Index int    `json:"index"`
	Label string `json:"label"`
}

type ListEditorItemAppendActionEventContext struct {
	*web.EventContext
	Model     *ModelBuilder
	items     any
	FieldName string
}

func (c *ListEditorItemAppendActionEventContext) Items() any {
	if c.items == nil {
		obj := c.Model.NewModel()
		formKey := c.R.FormValue(ParamAddRowFormKey)

		if err := c.EventContext.UnmarshalFormValues(c.R.PostForm, obj); err != nil {
			panic(err)
		}

		if items, err := reflectutils.Get(obj, formKey); err == nil {
			c.items = items
			return items
		}
	}
	return c.items
}

func (c *ListEditorItemAppendActionEventContext) AddItems(v any) {
	if rv := reflect.ValueOf(v); rv.Type().Kind() != reflect.Slice {
		panic("ListEditorItemAppendActionEventContext AddItems must be a slice")
	} else if rv.Len() > 0 {
		c.Resp.AppendRunScript(fmt.Sprintf("$listEditorAddItems(%s)", h.JSONString(v)))
	}
}

type ListEditorBuilder struct {
	fieldContext           *FieldContext
	value                  interface{}
	displayFieldInSorter   string
	addListItemRowEvent    string
	removeListItemRowEvent string
	sortListItemsEvent     string
	ComponentBuilder       ListEditorComponentBuilder
	addItemEvent           string
}

// NewListEditor is the editor of the list of the field v. In a detail (or a
// listing) there is nothing to edit: the list is read only there — no add, no
// delete, no sorter, whatever draws it. In a form, SetReadOnly makes it so.
func NewListEditor(v *FieldContext) *ListEditorBuilder {
	if v.Mode.IsDetail() || v.Mode.IsList() {
		v.ReadOnly = true
	}
	return &ListEditorBuilder{
		fieldContext:           v,
		addListItemRowEvent:    actions.AddRowEvent,
		removeListItemRowEvent: actions.RemoveRowEvent,
		sortListItemsEvent:     actions.SortEvent,
		ComponentBuilder:       &ListEditorListBuilder{},
	}
}

// SetReadOnly sets whether the list is read only: no add, no delete, no sorter,
// the fields of the items read only too, and nothing of the list posted — a save
// leaves it as it is. By default it is in a detail, and where the permissions let the
// field be read but not written. From a NestedSlice: its WithEditor.
func (b *ListEditorBuilder) SetReadOnly(v bool) *ListEditorBuilder {
	b.fieldContext.ReadOnly = v
	return b
}

func (b *ListEditorBuilder) Value(v interface{}) (r *ListEditorBuilder) {
	if v == nil {
		return b
	}
	if reflect.TypeOf(v).Kind() != reflect.Slice {
		panic("value must be slice")
	}
	b.value = v
	return b
}

func (b *ListEditorBuilder) DisplayFieldInSorter(v string) (r *ListEditorBuilder) {
	b.displayFieldInSorter = v
	return b
}

func (b *ListEditorBuilder) AddItemEvent(event string) *ListEditorBuilder {
	b.addItemEvent = event
	return b
}

func (b *ListEditorBuilder) RegisterItemEvent(mb *ModelBuilder, eventName string, handler func(ctx *ListEditorItemAppendActionEventContext) error) *ListEditorBuilder {
	b.addItemEvent = eventName
	mb.RegisterEventFunc(eventName, func(ctx *web.EventContext) (r web.EventResponse, err error) {
		ctx.Resp = &r
		err = handler(&ListEditorItemAppendActionEventContext{
			EventContext: ctx,
			Model:        mb,
		})
		return
	})

	return b
}

// SetComponentBuilder swaps the component builder (e.g. a table renderer). A nil
// value keeps the current one.
func (b *ListEditorBuilder) SetComponentBuilder(v ListEditorComponentBuilder) (r *ListEditorBuilder) {
	if v != nil {
		b.ComponentBuilder = v
	}
	return b
}

func (b *ListEditorBuilder) AddListItemRowEvent(v string) (r *ListEditorBuilder) {
	if v == "" {
		return b
	}
	b.addListItemRowEvent = v
	return b
}

func (b *ListEditorBuilder) RemoveListItemRowEvent(v string) (r *ListEditorBuilder) {
	if v == "" {
		return b
	}
	b.removeListItemRowEvent = v
	return b
}

func (b *ListEditorBuilder) SortListItemsEvent(v string) (r *ListEditorBuilder) {
	if v == "" {
		return b
	}
	b.sortListItemsEvent = v
	return b
}

// itemLabel is the display label of an item, from the configured sorter field
// when set, otherwise — or the field still empty (a nil record of a new item)
// — a positional fallback.
func (b *ListEditorBuilder) itemLabel(obj any, i int) string {
	if b.displayFieldInSorter != "" {
		v := reflectutils.MustGet(obj, b.displayFieldInSorter)
		if rv := reflect.ValueOf(v); v != nil && !(rv.Kind() == reflect.Pointer && rv.IsNil()) {
			if l := fmt.Sprint(v); l != "" {
				return l
			}
		}
	}
	return fmt.Sprintf("Item %d", i+1)
}

func (b *ListEditorBuilder) BuildComponent(ctx *web.EventContext) h.HTMLComponent {
	var (
		form h.HTMLComponent
		// itemsState feeds the drag sorter's list (index + label per item).
		itemsState []map[string]any
		// itemFormKeys is the ordered list of each rendered item's form key,
		// used by Setup to seed per-item metadata (__pos, __deleted default).
		itemFormKeys []string
		// deletedItemFormKeys holds the form keys of the items the server
		// currently considers deleted (from the submitted form). Setup re-seeds
		// their __deleted flag after clearing stale ones, so a stale __deleted no
		// longer leaks onto a reused index across re-renders.
		deletedItemFormKeys []string
		// newItemFormKeys holds the form keys of the items flagged __new (browser
		// created). Setup re-seeds their __new flag the same way, so the "is a
		// creation" intent survives every re-render and is posted on save — the
		// persistence layer classifies by __new, never by primary key.
		newItemFormKeys []string

		msgr       = MustGetMessages(ctx.Context())
		formKey    = b.fieldContext.FormKey
		tempPortal = ctx.UID()
	)

	// the builder of the layout drawn: a phone's (the form's
	// ListEditorLayoutKey "mobile") when the builder has one (the table's
	// panels); the browser asks the other when its width crosses
	// (vx-layout-watch, ListEditorLayoutEvent)
	cb := b.ComponentBuilder
	var (
		hasMobile   bool
		drawnMobile bool
	)
	if mb, ok := b.ComponentBuilder.(ListEditorMobileBuilder); ok {
		if mobile := mb.Mobile(); mobile != nil {
			hasMobile = true
			if ctx.R.FormValue(ListEditorLayoutKey) == ListEditorLayoutMobile {
				cb, drawnMobile = mobile, true
			}
		}
	}

	if b.value != nil {
		// read per-item metadata from the reindexed multipart values, so slice
		// positions align with the decoded (possibly __pos-reordered) slice.
		vals := ListEditorFormValues(ctx)
		var (
			i int
			// stableIndexOf maps a slice position to the item's stable __index (the
			// bracket used in its form key). It reads the submitted __index at the
			// slice position and falls back to the slice position itself on the
			// first render / for freshly added rows, which the Setup then persists.
			opts = &ToComponentOptions{
				ItemFormKeyIndex: func(slicePos int) int {
					if vals != nil {
						if v := vals.Get(fmt.Sprintf("%s[%d].%s", formKey, slicePos, ListEditorIndexField)); v != "" {
							if n, err := strconv.Atoi(v); err == nil {
								return n
							}
						}
					}
					return slicePos
				},
			}
			items = b.fieldContext.Nested.FieldsBuilder().
				ToComponentForEach(opts, b.fieldContext, b.value, b.fieldContext.Mode, ctx, func(obj interface{}, path FieldPath, itemFormKey string, slicePos int, content func() h.HTMLComponent, ctx *web.EventContext) h.HTMLComponent {
					if zeroer.IsNil(obj) {
						return nil
					}

					// Read each per-item flag at the slice position (aligned with the
					// decoded, reindexed slice).
					//
					// __deleted is honored unconditionally, so any in-session re-render
					// (add / remove / sort, or a re-render after a failed save) keeps a
					// removed item removed. __new marks a browser-created row (set by the
					// add event, never inferred from a zero primary key).
					deleted := ListEditorItemFlag(vals, formKey, slicePos, ListEditorDeletedField)
					isNew := ListEditorItemFlag(vals, formKey, slicePos, ListEditorNewField)

					// A browser-created row that was removed has no persisted identity:
					// drop it entirely — do not render it, do not re-seed its flags, do
					// not track its key (so the Setup below prunes it from the reactive
					// form). It simply vanishes instead of lingering/leaking as a cached
					// "removed" placeholder.
					if isNew && deleted {
						return nil
					}

					idx := i
					i++

					label := b.itemLabel(obj, idx)
					itemsState = append(itemsState, map[string]any{"index": idx, "label": label})
					// itemFormKeys uses the stable __index form key; the Setup re-seeds
					// per-item metadata (and prunes anything not in this set).
					itemFormKeys = append(itemFormKeys, itemFormKey)

					if deleted {
						deletedItemFormKeys = append(deletedItemFormKeys, itemFormKey)
					}
					if isNew {
						newItemFormKeys = append(newItemFormKeys, itemFormKey)
					}

					itemCtx := &ListEditorItemContext{
						FieldContext:        b.fieldContext,
						ItemVar:             "",
						RemoveEvent:         b.removeListItemRowEvent,
						Item:                obj,
						Path:                path,
						ItemKey:             idx,
						ItemFormKey:         itemFormKey,
						ItemPositionFormKey: itemFormKey + "." + ListEditorPositionField,
						Label:               label,
						Deleted:             deleted,
						New:                 isNew,
						Body:                content,
					}

					// A new (unsaved) row has no "removed" placeholder: deleting it
					// client-side simply hides the row (v-show !__deleted) and it
					// vanishes — a browser-created row the user removed has nothing to
					// restore. Persisted rows render both views; each builder toggles its
					// own visibility via ctx.DeletedCond() (Item hidden when deleted,
					// DeletedItem shown), so the deleted placeholder takes the item's
					// place and list order is preserved. No wrapping element is added
					// here, so table rows (<tr>) stay valid direct children.
					if itemCtx.New || b.fieldContext.ReadOnly {
						return cb.Item(itemCtx)
					}
					return h.Components(
						cb.Item(itemCtx),
						cb.DeletedItem(itemCtx),
					)
				})
		)

		if i > 0 {
			form = cb.Container(&ListEditorContainerContext{FieldContext: b.fieldContext}, items)
		}
	}
	if ab, ok := cb.(ListEditorAfterBuilder); ok {
		if after := ab.After(&ListEditorContainerContext{FieldContext: b.fieldContext}); after != nil {
			form = h.Components(form, after)
		}
	}

	var (
		sorter         h.HTMLComponent
		isSortStart    = ctx.R.FormValue(ParamIsStartSort) == "1" && ctx.R.FormValue(ParamSortSectionFormKey) == formKey
		haveSorterIcon = true
	)

	// the drag sorter reuses the reactive `items` state (built above) as its
	// v-model, so deletion state and ordering share one source of truth instead
	// of the global ModifiedIndexesBuilder.
	if len(itemsState) < 2 {
		haveSorterIcon = false
	}
	// in the form of an action: no sorting (go-rvq/rvq#17)
	actionForm, _ := ctx.ContextValue(ctxListEditorActionForm).(*listEditorActionForm)
	if actionForm != nil {
		haveSorterIcon = false
	}

	if haveSorterIcon && isSortStart {
		sorter = VCard(
			VList(
				h.Tag("vx-draggable").Attr("v-model", "items", "handle", ".handle", "animation", "300", "item-key", "index").Children(
					h.Template().Attr("#item", " { element } ").Children(
						VListItem(
							web.Slot(
								VIcon("mdi-drag").Class("handle mx-2 cursor-grab"),
							).Name("prepend"),
							VListItemTitle(h.Text("{{element.label}}")),
							VDivider(),
						),
					),
				),
			).Class("pa-0")).Variant(VariantOutlined).Class("mx-0 mt-1 mb-4")
	}

	var (
		url          = b.fieldContext.ModelInfo.ListingHref(ParentsModelID(ctx.R)...)
		addItemClick string
		addItemTb    = web.Plaid().
				URL(url).
				EventFunc(b.addListItemRowEvent).
				Queries(web.Query(ctx.Queries()).
					Set(ParamAddRowFormKey, b.fieldContext.FormKey).
					Set(ParamID, b.recordID(ctx)).
					URLValues())
		scopeSetup strings.Builder
	)
	// in the form of an action: the + sends the action again, to add the row
	if actionForm != nil {
		addItemTb = actionForm.addRow(b.fieldContext.FormKey)
	}

	fmt.Fprintf(&scopeSetup, `({ scope }) => {
			const formKey = "%s";
			// expose the ambient (root) form as the slot-scoped form binding so the
			// item inputs and the delete/revert expressions bind to the real parent
			// form -- NOT a fresh object (which would reset the field).
			scope.form = form
			// presence marker: always posted so the server can tell an empty list
			// that was submitted (delete all children) from a field that was
			// absent (leave children untouched).
			form[formKey + "." + %q] = "1"
			// seed each item's position on the reactive form so submit order is
			// preserved (the server reorders the decoded slice by __pos).
			const keys = %s
			keys && keys.forEach((k, i) => { form[k + %q] = i })
			// seed each item's stable __index (the numeric bracket of its form key)
			// so it is posted and the next render can recover the stable key after
			// the decoded slice is reindexed by __pos.
			keys && keys.forEach((k) => { const m = k.match(/\[(\d+)\]$/); if (m) form[k + %q] = Number(m[1]) })
			// Prune the reactive form of any item that is NOT part of this render,
			// then reset the current items' toggle flags for re-seeding below. The
			// reactive form persists across re-renders — and even across forms — so a
			// removed/leaked row would otherwise linger and be re-submitted. Since
			// each item is keyed by its stable __index, anything whose index is not
			// rendered here (e.g. a browser-created row that was removed, or a row
			// left over from another form) is stale and dropped entirely.
			const allowed = new Set();
			keys && keys.forEach((k) => { const m = k.match(/\[(\d+)\]$/); if (m) allowed.add(m[1]) });
			const itemPrefix = formKey + "[";
			Object.keys(form).forEach((k) => {
				if (!k.startsWith(itemPrefix)) return;
				const m = k.slice(itemPrefix.length).match(/^(\d+)\]/);
				if (!m) return;
				if (!allowed.has(m[1])) { delete form[k]; return; }
				if (k.endsWith(%q) || k.endsWith(%q) || k.endsWith(%q)) delete form[k];
			});
			const deletedKeys = %s
			deletedKeys && deletedKeys.forEach((k) => { form[k + %q] = true })
			const newKeys = %s
			newKeys && newKeys.forEach((k) => { form[k + %q] = true })
		`,
		formKey,
		ListEditorPresentField,
		h.JSONString(itemFormKeys),
		"."+ListEditorPositionField,
		"."+ListEditorIndexField,
		"."+ListEditorDeletedField,
		"."+ListEditorPurgedField,
		"."+ListEditorNewField,
		h.JSONString(deletedItemFormKeys),
		"."+ListEditorDeletedField,
		h.JSONString(newItemFormKeys),
		"."+ListEditorNewField,
	)

	// $listEditorAddItems(items) adds rows made of items (objects of the item's
	// fields, or their JSON): always there — the selector of items calls it, and
	// so may a component in the list (a drop of files, a row each).
	fmt.Fprintf(&scopeSetup, `
			scope.$listEditorAddItems = (items) => {
				if (!items) return;
				((typeof items) !== "string" && (items = JSON.stringify(items)))
				%s.formData({%s: items}).go()
			}`,
		addItemTb,
		ListEditorAddRowParamJsonItems,
	)

	if len(b.addItemEvent) > 0 {
		addItemClick = "openItemsSelector"
		fmt.Fprintf(&scopeSetup, `
			scope.openItemsSelector = () => {
				const items = {},
					prefix = formKey + "["

				Object.entries(form).forEach(([key, value]) => {
					if (key.startsWith(prefix)) items[key] = value
				});

				%s.form(items).scope({$listEditorAddItems: scope.$listEditorAddItems}).go()
			}`,
			web.Plaid().
				EventFunc(b.addItemEvent).
				URL(url).
				Query(ParamTargetPortal, tempPortal).
				FormData(map[string]any{
					ParamAddRowFormKey: formKey,
				}).
				SkipFiles(true),
		)
	} else {
		addItemClick = addItemTb.
			Go()
	}

	scopeSetup.WriteByte('}')

	// read only: nothing of it goes in the form — the items have a copy
	if b.fieldContext.ReadOnly {
		scopeSetup.Reset()
		scopeSetup.WriteString(`({ scope }) => { scope.form = {...form} }`)
	}

	return h.Div(
		vue.UserComponent(
			h.If(!b.fieldContext.ReadOnly,
				h.Div(
					h.Label(b.fieldContext.Label).Class("v-label theme--light text-caption"),
					VSpacer(),
					// add: a plus at the label's right (left of the sorter's icon),
					// white on the primary color, as the theme's add buttons
					h.If(!isSortStart,
						// small, the plus filling it
						VBtn("").
							Children(VIcon("mdi-plus").Size("22")).
							Attr(":icon", "true").
							Variant(VariantFlat).
							Color("primary").
							Size(SizeXSmall).
							Class("mr-1").
							Attr("title", msgr.AddRow).
							Attr("aria-label", msgr.AddRow).
							Attr("data-list-editor-add", formKey).
							Attr("@click", addItemClick),
					),
					h.If(haveSorterIcon,
						h.If(!isSortStart,
							VBtn("").
								Variant(VariantText).
								Icon("mdi-sort-variant").
								Size(SizeSmall).
								Attr("@click",
									web.Plaid().
										URL(b.fieldContext.ModelInfo.ListingHref(ParentsModelID(ctx.R)...)).
										EventFunc(b.sortListItemsEvent).
										Queries(ctx.Queries()).
										Query(ParamID, b.recordID(ctx)).
										Query(ParamOverlay, ctx.R.FormValue(ParamOverlay)).
										Query(ParamSortSectionFormKey, b.fieldContext.FormKey).
										Query(ParamIsStartSort, "1").
										Go(),
								),
						).Else(
							VBtn("").
								Variant(VariantText).
								Icon("mdi-check").
								Size(SizeSmall).
								Attr("@click",
									web.Plaid().
										URL(b.fieldContext.ModelInfo.ListingHref(ParentsModelID(ctx.R)...)).
										EventFunc(b.sortListItemsEvent).
										Queries(ctx.Queries()).
										Query(ParamID, b.recordID(ctx)).
										Query(ParamOverlay, ctx.R.FormValue(ParamOverlay)).
										Query(ParamSortSectionFormKey, b.fieldContext.FormKey).
										FieldValue(ParamSortResultFormKey, web.Var("JSON.stringify(items)")).
										Query(ParamIsStartSort, "0").
										Go(),
								),
						),
					),
				// the label and its buttons on one line, centered
				).Class("d-flex align-center mb-1"),
			).Else(
				h.If(b.fieldContext.Label != "",
					h.Div(h.Label(b.fieldContext.Label).Class("v-label theme--light text-caption")).Class("mb-1"),
				),
			),
			sorter,
			h.Div(
				form,
			).Attr("v-show", h.JSONString(!isSortStart)).
				Class("mt-1 mb-4"),
		// the sorter's list: an expression (an array), not a string — Scope
		// writes a plain value as JSON, a string as a JS string
		).Scope("items", vue.Var(jsonOrEmptyArray(itemsState))).
			Scope("$listEditorAddItems").
			Scope("openItemsSelector").
			Scope("form").
			Setup(scopeSetup.String()),
		web.Portal().Name(tempPortal),
		h.If(hasMobile, b.layoutWatch(ctx, drawnMobile)),
	)
}

// recordID is the id of the record of the form (its events draw it again,
// not a new one): the request's (an overlay's, an event's), else the
// record's own — a page of its own carries it in its path, not in its query.
func (b *ListEditorBuilder) recordID(ctx *web.EventContext) string {
	if v := ctx.R.FormValue(ParamID); v != "" {
		return v
	}
	root := b.fieldContext
	for root != nil && root.Parent != nil {
		root = root.Parent
	}
	if root == nil || root.Obj == nil || root.ModelInfo == nil {
		return ""
	}
	if id, err := root.ModelInfo.mb.RecordID(root.Obj); err == nil && !id.IsZero() {
		return id.String()
	}
	return ""
}

// layoutWatch asks the layout of the browser's width when it is not the one
// drawn (drawnMobile): the form's ListEditorLayoutKey set, the form drawn
// again (ListEditorLayoutEvent) — once for all its list editors (the first
// to ask sets the key; the others see it set).
func (b *ListEditorBuilder) layoutWatch(ctx *web.EventContext, drawnMobile bool) h.HTMLComponent {
	reload := web.Plaid().
		URL(b.fieldContext.ModelInfo.ListingHref(ParentsModelID(ctx.R)...)).
		EventFunc(actions.ListEditorLayoutEvent).
		Queries(ctx.Queries()).
		Query(ParamID, b.recordID(ctx)).
		Go()
	return h.Tag("vx-layout-watch").
		Attr(":mobile", h.JSONString(drawnMobile)).
		Attr("@change", fmt.Sprintf(`const layout = $event ? %q : ''; if ((form[%q] || '') !== layout) { form[%q] = layout; %s }`,
			ListEditorLayoutMobile, ListEditorLayoutKey, ListEditorLayoutKey, reload)).
		Attr("data-list-editor-layout-watch", true)
}

// jsonOrEmptyArray marshals v, guaranteeing a JS array literal (never "null")
// so a Vue v-model bound to it stays iterable.
func jsonOrEmptyArray(v []map[string]any) string {
	if len(v) == 0 {
		return "[]"
	}
	return h.JSONString(v)
}

// listSliceLen returns the length of the slice field at formKey on obj, or 0
// when it is absent or not a slice.
func listSliceLen(obj any, formKey string) int {
	v := reflectutils.MustGet(obj, formKey)
	if v == nil {
		return 0
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Slice {
		return 0
	}
	return rv.Len()
}

func addListItemRow(mb *ModelBuilder) web.EventFunc {
	return func(ctx *web.EventContext) (r web.EventResponse, err error) {
		var mid ID
		if mid, err = mb.ParseRecordID(ctx.R.FormValue(ParamID)); err != nil {
			return
		}

		me := mb.Editing()
		if mid.IsZero() {
			me = me.CreatingBuilder()
		}
		obj, _ := me.FetchAndUnmarshal(nil, mid, false, ctx)
		if err = appendListEditorRows(ctx, obj, ctx.R.FormValue(ParamAddRowFormKey)); err != nil {
			return
		}

		return me.respondFormEdit(ctx, obj)
	}
}

// listEditorLayout draws the form again as it is (its values posted) in the
// layout its ListEditorLayoutKey says: the browser's width crossed md.
func listEditorLayout(mb *ModelBuilder) web.EventFunc {
	return func(ctx *web.EventContext) (r web.EventResponse, err error) {
		var mid ID
		if mid, err = mb.ParseRecordID(ctx.R.FormValue(ParamID)); err != nil {
			return
		}
		me := mb.Editing()
		if mid.IsZero() {
			me = me.CreatingBuilder()
		}
		obj, _ := me.FetchAndUnmarshal(nil, mid, false, ctx)
		return me.respondFormEdit(ctx, obj)
	}
}

func removeListItemRow(mb *ModelBuilder) web.EventFunc {
	return func(ctx *web.EventContext) (r web.EventResponse, err error) {
		me := mb.Editing()
		var mid ID
		if mid, err = mb.ParseRecordID(ctx.R.FormValue(ParamID)); err != nil {
			return
		}
		if mid.IsZero() {
			me = me.CreatingBuilder()
		}
		formKey := ctx.R.FormValue(ParamRemoveRowFormKey)
		lb := strings.LastIndex(formKey, "[")
		sliceField := formKey[0:lb]
		strIndex := formKey[lb+1 : strings.LastIndex(formKey, "]")]

		var index int
		index, err = strconv.Atoi(strIndex)
		if err != nil {
			return
		}

		obj, _ := me.FetchAndUnmarshal(nil, mid, false, ctx)

		ContextModifiedIndexesBuilder(ctx).AppendDeleted(sliceField, index)

		return me.respondFormEdit(ctx, obj)
	}
}

func sortListItems(mb *ModelBuilder) web.EventFunc {
	return func(ctx *web.EventContext) (r web.EventResponse, err error) {
		me := mb.Editing()
		var mid ID
		if mid, err = mb.ParseRecordID(ctx.R.FormValue(ParamID)); err != nil {
			return
		}
		obj, _ := me.FetchAndUnmarshal(nil, mid, false, ctx)
		sortSectionFormKey := ctx.R.FormValue(ParamSortSectionFormKey)
		mib := ContextModifiedIndexesBuilder(ctx)

		isStartSort := ctx.R.FormValue(ParamIsStartSort)
		if isStartSort != "1" {
			sortResult := ctx.R.FormValue(ParamSortResultFormKey)

			var result []ListSorterItem
			err = json.Unmarshal([]byte(sortResult), &result)
			if err != nil {
				return
			}
			var indexes []string
			for _, i := range result {
				indexes = append(indexes, fmt.Sprint(i.Index))
			}
			mib.SetSorted(sortSectionFormKey, indexes)
		}

		return me.respondFormEdit(ctx, obj)
	}
}

func RemoveEmptySliceItems(obj any, mib *ModifiedIndexesBuilder) func() {
	type State struct {
		key   string
		value any
	}

	var old []State

	for k, m := range mib.deletedValues {
		slice := reflectutils.MustGet(obj, k)
		sliceV := reflect.ValueOf(slice)
		if sliceV.Len() == 0 {
			continue
		}

		old = append(old, State{
			key:   k,
			value: slice,
		})

		length := sliceV.Len()
		newLength := length - len(m)
		newSlice := reflect.MakeSlice(sliceV.Type(), newLength, newLength)

		for i, j := 0, 0; i < length; i++ {
			if _, ok := m[i]; ok {
				continue
			}
			newSlice.Index(j).Set(sliceV.Index(i))
			j++
		}
		if err := reflectutils.Set(obj, k, newSlice.Interface()); err != nil {
			panic(err)
		}
	}

	return func() {
		for _, state := range old {
			if err := reflectutils.Set(obj, state.key, state.value); err != nil {
				panic(err)
			}
		}
	}
}

// appendListEditorRows appends to the list formKey of obj the items of the
// request (ListEditorAddRowParamJsonItems, a JSON array) or, without them, a
// new item; the rows appended are flagged __new on the form values the render
// reads. The add-row of an editing form (addListItemRow) and of the form of an
// action (ActionForm, go-rvq/rvq#17) share it.
func appendListEditorRows(ctx *web.EventContext, obj any, formKey string) (err error) {
	t := reflectutils.GetType(obj, formKey+"[0]")

	// items appended below land at indexes [startLen, newLen); they are flagged
	// __new so the persistence layer treats them as creations without inspecting
	// the primary key (which may be absent or pre-assigned).
	startLen := listSliceLen(obj, formKey)

	if jsonItems := ctx.R.FormValue(ListEditorAddRowParamJsonItems); len(jsonItems) > 0 {
		// jsonItems is a JSON array of serialized items; decode them into the
		// slice element type and append each to obj's slice.
		itemsPtr := reflect.New(reflect.SliceOf(t))
		if err = json.Unmarshal([]byte(jsonItems), itemsPtr.Interface()); err != nil {
			return
		}
		items := itemsPtr.Elem()
		for i := 0; i < items.Len(); i++ {
			if err = reflectutils.Set(obj, formKey+"[]", items.Index(i).Interface()); err != nil {
				return
			}
		}
	} else {
		if t.Kind() == reflect.Ptr {
			t = t.Elem()
		}
		newVal := reflect.New(t).Interface()
		if err = reflectutils.Set(obj, formKey+"[]", newVal); err != nil {
			return
		}
	}

	// flag the freshly appended rows as new, so the render seeds __new for them
	// (and every later submit carries it, letting the persistence layer classify
	// them as creations without inspecting the primary key). The flag must be set
	// on the SAME values the render reads (ListEditorFormValues: the reindexed
	// multipart values), not ctx.R.Form — otherwise the render never sees it. The
	// appended rows land at slice indexes [startLen, newLen), which is where the
	// render reads their flags.
	if vals := ListEditorFormValues(ctx); vals != nil {
		for i := startLen; i < listSliceLen(obj, formKey); i++ {
			vals.Set(fmt.Sprintf("%s[%d].%s", formKey, i, ListEditorNewField), "true")
		}
	}

	return
}

// listEditorActionForm is what the list editors of the form of an action
// (ActionForm) are drawn with: their + sends the action again with the key of
// the list (ParamActionFormAddRow), which adds the row and draws the dialog
// again, not the editing form of a model (go-rvq/rvq#17).
type listEditorActionForm struct {
	addRow func(formKey string) *web.VueEventTagBuilder
}
