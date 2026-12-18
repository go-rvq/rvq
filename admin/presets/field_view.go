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
//     saved by mb's Saver, under mb's rules of the save — its validators
//     and the field's, its restriction of the edit, CanSave, its hooks
//     (pre-save, pre- and post-validate) and its setters, asked at each
//     save —: the same validation, revisions, activity;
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

	// mb's rules of the save, asked at each save (configured after this
	// too): its validators and the field's, its restriction of the edit,
	// what it saves (CanSave), its hooks and its setters
	pe := mb.Editing()
	ed.EditingRestriction.Insert(pe.EditingRestriction)
	dt.EditingRestriction.Insert(mb.Detailing().EditingRestriction)
	ed.Validators.AppendFunc(func(obj any, mode FieldModeStack, ctx *web.EventContext) web.ValidationErrors {
		return pe.Validators.Validate(obj, mode, ctx)
	})
	ed.Field(field).Validators.AppendFunc(func(fc *FieldContext) (err web.ValidationErrors) {
		if pf := pe.GetField(field); pf != nil {
			return pf.Validate(fc)
		}
		return
	})
	ed.CanSaveFunc(func(obj any, mode FieldMode, ctx *web.EventContext) bool { return pe.CanSave(obj, mode, ctx) })
	ed.CanSaveHintFunc(func(obj any, mode FieldMode, ctx *web.EventContext) string { return pe.canSaveHint(obj, mode, ctx) })
	ed.PreValidate(func(ctx *web.EventContext, obj any) error {
		if pe.preValidate != nil {
			return pe.preValidate(ctx, obj)
		}
		return nil
	})
	ed.PostValidate(func(ctx *web.EventContext, obj any) error {
		if pe.postValidate != nil {
			return pe.postValidate(ctx, obj)
		}
		return nil
	})
	ed.PreSaveCallback(func(ctx *web.EventContext, obj any) (func(success bool) error, error) {
		if pe.preSaveCallback != nil {
			return pe.preSaveCallback(ctx, obj)
		}
		return nil, nil
	})
	ed.SetterFunc(func(obj any, ctx *web.EventContext) {
		if pe.Setter != nil {
			pe.Setter(obj, ctx)
		}
	})
	ed.PostSetterFunc(func(obj any, ctx *web.EventContext) {
		if pe.PostSetter != nil {
			pe.PostSetter(obj, ctx)
		}
	})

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
