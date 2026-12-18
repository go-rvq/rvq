package presets

import (
	"github.com/go-rvq/rvq/web"
)

// fieldView makes a model the view of a field of its parent's record
// (FieldView).
type fieldView struct {
	// field is the parent's field it edits and shows
	field string
}

// FieldView is a child of mb that is the field field of mb's record, edited
// and shown apart (a long text, the SEO of a page): a singleton at uri —
// ".../{id}/<uri>" its detail, ".../{id}/<uri>/edit" its form (go-rvq/rvq#41).
//   - it has no permission of its own: it is not in the permissions, and
//     reading it, editing it… is asked of the field of mb's record (#field);
//   - its record is mb's of the path, fetched by mb's fetchers, and it is
//     saved by mb's Saver — as a POST of mb's Save with that field alone:
//     the same validation, record stamp, revisions, activity;
//   - its field is mb's (its component, its setter), until changed;
//   - it neither makes nor deletes a record (its record is mb's);
//   - it is in the menu of mb's detail and of mb's rows to whoever reads the
//     field.
func (mb *ModelBuilder) FieldView(field, uri string, opts ...ModelBuilderOption) *ModelBuilder {
	cfg := ModelConfig().SetId(uri).SetUriName(uri).SetSingleton(true)
	cfg.SetModuleKey(mb.moduleKey)
	child := NewModelBuilder(mb.Builder(), mb.NewModel(), append([]ModelBuilderOption{cfg}, opts...)...)
	child.fieldView = &fieldView{field: field}
	// its record is mb's: never made nor deleted by it
	child.SetCreatingDisabled(true).SetDeletingDisabled(true)

	// mb's record of the path
	parentID := func(ctx *web.EventContext) ID {
		if ids := ParentsModelID(ctx.R); len(ids) > 0 {
			return ids.Last()
		}
		return ID{}
	}
	ed := child.Editing(field)
	ed.FetchFunc(func(obj any, _ ID, ctx *web.EventContext) error {
		return mb.Editing().Fetcher(obj, parentID(ctx), ctx)
	})
	ed.SaveFunc(func(obj any, _ ID, ctx *web.EventContext) error {
		return mb.Editing().Saver(obj, mb.MustRecordID(obj), ctx)
	})
	dt := child.Detailing(field)
	dt.FetchFunc(func(obj any, _ ID, ctx *web.EventContext) error {
		return mb.Detailing().GetFetchFunc()(obj, parentID(ctx), ctx)
	})
	// mb's field: its component, its setter
	if f := mb.Editing().GetField(field); f != nil {
		if c := f.GetCompFunc(); c != nil {
			ed.Field(field).ComponentFunc(c)
		}
		if s := f.GetSetterFunc(); s != nil {
			ed.Field(field).SetterFunc(s)
		}
	}
	if f := mb.Detailing().GetField(field); f != nil {
		if c := f.GetCompFunc(); c != nil {
			dt.Field(field).ComponentFunc(c)
		}
	}

	mb.AddChild(child)
	return child
}

// ViewedField is the field of its parent's record the model is a view of
// (FieldView); "" when it is none.
func (mb *ModelBuilder) ViewedField() string {
	if mb.fieldView == nil {
		return ""
	}
	return mb.fieldView.field
}
