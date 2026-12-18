package helper

import (
	"context"
	"fmt"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/web"
	vx "github.com/go-rvq/rvq/x/ui/vuetifyx"
)

// RecordSelectBuilder is the choice of a record of a model out of a form —
// the select of a ModelSelectorBuilder with no field, the one chosen a chip
// (its text, clicked, changes it; on its right its open — its detail:
// clicked in a dialog, its middle button in a new tab — and its removal,
// their tooltips the language's; Readonly: its open alone),
// in its dialog (the
// search, the list, the pages: as the menu's choice of an organization):
// its records searched by the model's listing (the ListData event at its
// address, under the parents given: the records the user may list, as the
// listing scopes them — the ones they do not reach are not offered), their
// titles by the model's encoder (SetRecordEncoderFactory); what to do when
// one is chosen, OnChange. Its messages: EnsureMessages, before the admin
// serves.
type RecordSelectBuilder struct {
	mb      *presets.ModelBuilder
	label   string
	parents []model.ID
	value   string
	// many: several chosen (Many, Values)
	many     bool
	values   []string
	onChange string
	readonly bool
	// hiddenLabel: drawn with no label (HiddenLabel)
	hiddenLabel bool
	attrs       []any
}

// RecordSelect is the choice of a record of mb.
func RecordSelect(mb *presets.ModelBuilder) *RecordSelectBuilder {
	return &RecordSelectBuilder{mb: mb}
}

// Label is its label (the model's title, singular, by default).
func (b *RecordSelectBuilder) Label(v string) *RecordSelectBuilder {
	b.label = v
	return b
}

// Parents are the records the model's are under (its listing's address).
func (b *RecordSelectBuilder) Parents(ids ...model.ID) *RecordSelectBuilder {
	b.parents = ids
	return b
}

// HiddenLabel draws it with no label — as presets' FieldContext.HiddenLabel:
// in a cell of a table, the column's heading is it —; its dialog keeps it
// as its title.
func (b *RecordSelectBuilder) HiddenLabel(v bool) *RecordSelectBuilder {
	b.hiddenLabel = v
	return b
}

// Value is the id of the record chosen ("" none).
func (b *RecordSelectBuilder) Value(id string) *RecordSelectBuilder {
	b.value = id
	return b
}

// Many makes it the choice of several records (each a chip, chosen by the
// listing at once): their ids by Values, the value of the select a list.
func (b *RecordSelectBuilder) Many(v bool) *RecordSelectBuilder {
	b.many = v
	return b
}

// Values are the ids of the records chosen of a choice of several (Many).
func (b *RecordSelectBuilder) Values(ids ...string) *RecordSelectBuilder {
	b.values = ids
	return b
}

// OnChange is the script run when a record is chosen: the id chosen its
// $event ("" none).
func (b *RecordSelectBuilder) OnChange(js string) *RecordSelectBuilder {
	b.onChange = js
	return b
}

// Readonly shows the one chosen alone: no change, no removal, no choice
// (its link to its detail still).
func (b *RecordSelectBuilder) Readonly(v bool) *RecordSelectBuilder {
	b.readonly = v
	return b
}

// Attr adds attributes to the select (name, value…).
func (b *RecordSelectBuilder) Attr(attrs ...any) *RecordSelectBuilder {
	b.attrs = append(b.attrs, attrs...)
	return b
}

// Listable says the user of the request may list the records of the model
// under the parents: none, no select (nothing to choose).
func (b *RecordSelectBuilder) Listable(ctx *web.EventContext) bool {
	return !b.mb.Permissioner().Lister(ctx.R, b.parents...).Denied()
}

// Component is the select for the request of ctx, in its dialog: the record
// of Value fetched for its title (one the user may not read: none chosen);
// nil when the user may not list the records (Listable).
func (b *RecordSelectBuilder) Component(ctx *web.EventContext) *vx.VXAdvancedSelectBuilder {
	if !b.Listable(ctx) {
		return nil
	}
	label := b.label
	if label == "" {
		label = b.mb.TTitle(ctx.Context())
	}
	searcher := web.GET().EventFunc(actions.ListData).URL(b.mb.Info().ListingHref(b.parents...))
	configuror, _ := b.mb.GetData(ModelSelectorConfigurorKey).(ModelSelectorConfiguror)
	enc, _ := b.mb.GetData(ModelSelectorEncoderKey).(*RecordEncodeFactory)
	if enc != nil {
		configuror = enc.Configure(b.mb.Listing(), searcher, configuror)
	}
	msgs := GetMessages(ctx.Context())
	sel := vx.VXSelectOne().ItemValue("ID").ItemText("Text").ItemsSearcher(searcher).
		Dialog(true).DialogTexts(label, msgs.SelectorSelect, msgs.SelectorChange, msgs.SelectorSearch,
		msgs.SelectorNoItems, msgs.SelectorClose).
		ItemTexts(msgs.SelectorOpen, msgs.SelectorRemove)
	if !b.hiddenLabel {
		sel.Label(label)
	}
	if configuror != nil {
		configuror(sel)
	}
	if itemText := sel.GetAttr("item-text"); itemText != nil {
		searcher.Query(presets.ParamsItemTextKey, itemText.Value.(string))
	}
	if b.readonly {
		sel.Readonly(true)
	}
	chipsOf(sel, b.mb, b.parents, b.many, false, searcher)
	// the attributes given (a form's v-model, say) before the value: of the
	// two the last binds the select's, and the form's is not set yet when it
	// is drawn
	if len(b.attrs) > 0 {
		sel.Attr(b.attrs...)
	}
	if b.many {
		sel.Many(true)
		sel.Attr(":model-value", h.JSONString(b.chosenMany(ctx, sel, enc)))
	} else {
		sel.Attr(":model-value", h.JSONString(b.chosen(ctx, sel, enc)))
	}
	if b.onChange != "" {
		sel.Attr("@update:model-value", b.onChange)
	}
	return sel
}

// Chosen is the id of the record of Value when the user may choose it — list
// the records (Listable), read it under the parents and fetch it (the
// model's scope of reading) —, and the record; "" none.
func (b *RecordSelectBuilder) Chosen(ctx *web.EventContext) (string, any) {
	if b.value == "" || !b.Listable(ctx) {
		return "", nil
	}
	id, err := b.mb.ParseRecordID(b.value)
	if err != nil {
		return "", nil
	}
	// read and fetched under the parents given, as at their address: the
	// model's scope of reading filters by them (a child's parent from the
	// request's parents — none, no filter: a record of another's)
	pctx := *ctx
	pctx.R = ctx.R.WithContext(context.WithValue(ctx.R.Context(), presets.ParentsModelIDKey, model.IDSlice(b.parents)))
	if b.mb.Permissioner().Reader(pctx.R, id, b.parents...).Denied() {
		return "", nil
	}
	rec := b.mb.NewModel()
	if fetch := b.mb.Detailing().GetFetchFunc(); fetch == nil || fetch(rec, id, &pctx) != nil {
		return "", nil
	}
	return id.String(), rec
}

// chosen is Chosen, its item in sel.
func (b *RecordSelectBuilder) chosen(ctx *web.EventContext, sel *vx.VXAdvancedSelectBuilder, enc *RecordEncodeFactory) string {
	id, rec := b.Chosen(ctx)
	if id == "" {
		return ""
	}
	if enc != nil {
		sel.Items(enc.REF.EncodeSlice(ctx, rec))
	} else {
		sel.Items([]map[string]string{{"ID": id, "Text": fmt.Sprint(rec)}})
	}
	return id
}

// chosenMany are the ids of Values the user may choose (Chosen, each), their
// items in sel.
func (b *RecordSelectBuilder) chosenMany(ctx *web.EventContext, sel *vx.VXAdvancedSelectBuilder, enc *RecordEncodeFactory) []string {
	ids := []string{}
	var recs []any
	for _, v := range b.values {
		one := *b
		one.many, one.value = false, v
		if id, rec := one.Chosen(ctx); id != "" {
			ids = append(ids, id)
			recs = append(recs, rec)
		}
	}
	if len(ids) == 0 {
		return ids
	}
	if enc != nil {
		// (a list of them, as the field's select of many encodes)
		sel.Items(enc.REF.EncodeSlice(ctx, recs))
	} else {
		items := make([]map[string]string, len(ids))
		for i, id := range ids {
			items[i] = map[string]string{"ID": id, "Text": fmt.Sprint(recs[i])}
		}
		sel.Items(items)
	}
	return ids
}

// chipsOf makes sel (a select of the records of mb under the parents, in its
// dialog) the one of the chips: each one chosen a chip — its text changes
// it, its open (the detail: in a dialog, a new tab by the middle button)
// and its removal on its right —, the choice by the listing of the records
// (selectionFunc: its views, its filters; several, many — their order,
// orderable —; the one of a chip replaced in its place) — opened by the
// searcher of the select (its URL, its queries, its parents; nil, mb's
// listing under the parents).
func chipsOf(sel *vx.VXAdvancedSelectBuilder, mb *presets.ModelBuilder, parents []model.ID, many, orderable bool, searcher *web.VueEventTagBuilder) {
	// the records chosen given back with their title in the key the select
	// reads (its item-text: set before)
	textKey := ""
	if a := sel.GetAttr("item-text"); a != nil {
		textKey, _ = a.Value.(string)
	}
	sel.Chips(true).OpenSelectionFunc(selectionFunc(mb, parents, many, orderable, textKey, searcher))
	if many && orderable {
		// the chips dragged in the form too
		sel.Orderable(true)
	}
	if mb.Info().HasDetailing() {
		sel.ItemHref(mb.Info().DetailingHref("{id}", parents...)).
			Attr("@open-item", web.Plaid().URL(mb.Info().ListingHref(parents...)).
				EventFunc(actions.Detailing).
				Query(presets.ParamID, web.Var("$event.ID")).
				Query(presets.ParamOverlay, actions.Dialog).
				Query(presets.ParamTargetPortal, actions.Dialog.PortalName()).Go())
	}
}
