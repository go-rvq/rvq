package presets

import (
	"context"
	"fmt"
	"strings"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/perm"
	vx "github.com/go-rvq/rvq/x/ui/vuetifyx"
)

func (mb *ModelBuilder) SetCreatingBuilder(b *EditingBuilder) {
	mb.creating = b
}

func (b *EditingBuilder) Creating(vs ...interface{}) (r *EditingBuilder) {
	if b.mb.creating != nil && len(vs) == 0 {
		return b.mb.creating
	}

	if b.mb.creating == nil {
		b.mb.creating = &EditingBuilder{
			mb:         b.mb,
			Fetcher:    b.Fetcher,
			Setter:     b.Setter,
			Creator:    b.Creator,
			Validators: append(Validators{}, b.Validators...),
		}
	}

	fb := *b.FieldsBuilder.Clone()

	r = b.mb.creating
	if len(vs) == 0 {
		for _, f := range b.fields {
			vs = append(vs, f.name)
		}
	}

	if len(vs) == 0 {
		fb.fields = b.fields.HasMode(NEW)
		b.fields = b.fields.HasMode(EDIT)
	} else {
		fb.fields = append(FieldBuilders{}, b.fields...)
		fb = *fb.Only(vs...)
	}

	r.FieldsBuilder = fb
	return r
}

func (b *EditingBuilder) defaultCreate(ctx *web.EventContext) (r web.EventResponse, err error) {
	// a form as JSON (an API): answered in JSON
	if IsFormJSONRequest(ctx.R) {
		return b.createJSON(ctx), nil
	}
	uErr := b.doCreate(ctx, &r, false)
	// a save that has something to say — ctx.Flash — keeps it
	if uErr == nil && ctx.Flash == nil {
		ctx.ShowMessage(MustGetMessages(ctx.Context()).SuccessfullyCreated)
	}
	return r, nil
}

func (b *EditingBuilder) doCreate(
	ctx *web.EventContext,
	r *web.EventResponse,
	// will not close drawer/dialog
	silent bool,
) (err error) {
	if b.mb.creatingDisabled {
		err = ErrCreateRecordNotAllowed
		return
	}

	// the response, to what the saving adds to it (ctx.Resp: a portal of the
	// page the record changes, say)
	prev := ctx.Resp
	ctx.Resp = r
	defer func() { ctx.Resp = prev }()

	// go on to its edit (SaveContinueBtn), where it may be edited
	continueEditing := !silent && ctx.R.FormValue(ParamContinue) != "" && b.mb.Editing().CanContinueEditing(ctx)

	b = b.CreatingBuilder()
	obj := b.mb.NewModel()

	if b.mb.permissioner.ReqCreator(ctx.R).Denied() {
		return perm.PermissionDenied
	}

	overlay := actions.OverlayMode(ctx.R.FormValue(ParamOverlay))
	// in a dialog or a drawer: the form of its edit in it, of the record as
	// stored — read after the deferred done of below (registered after this
	// one, it runs before: the record committed)
	if continueEditing && overlay.Overlayed() {
		defer func() {
			if err == nil {
				err = b.mb.Editing().continueEditing(ctx, r, obj)
			}
		}()
	}

	resetSaveContext := web.WithContextValue(ctx, CtxSaveContext, context.Background())
	defer resetSaveContext()

	var done []func(success bool) error

	defer func() {
		for _, f := range done {
			if e := f(err == nil); err == nil && e != nil {
				err = e
			}
		}
	}()

	if vErr := b.RunSetterFunc(nil, ctx, false, obj); vErr.HaveErrors() {
		b.UpdateOverlayContent(ctx, r, obj, "", &vErr)
		return &vErr
	}

	// saved otherwise (CanSaveFunc): not by this form — of its values, read
	if !b.CanSave(obj, NEW, ctx) {
		return b.saveRefused(obj, NEW, ctx, ErrCreateRecordNotAllowed)
	}

	if b.preSaveCallback != nil {
		if d, e := b.preSaveCallback(ctx, obj); e != nil {
			err = e
			return
		} else if d != nil {
			done = append(done, d)
		}
	}

	if b.preValidate != nil {
		if err = b.preValidate(ctx, obj); err != nil {
			return
		}
	}

	if vErr := b.Validators.Validate(obj, FieldModeStack{NEW}, ctx); vErr.HaveErrors() {
		b.UpdateOverlayContent(ctx, r, obj, "", &vErr)
		return &vErr
	}

	{
		var vErr web.ValidationErrors
		b.FieldsBuilder.WalkOptions(b.mb.modelInfo, obj, FieldModeStack{NEW}, ctx, &FieldWalkHandleOptions{
			SkipNestedNil:         true,
			SkipListEditorDeleted: true,
			ActiveOnly:            true,
			Handler: func(field *FieldContext) (s FieldWalkState) {
				vErr.Merge(field.Field.Validate(field))
				return s
			},
		})

		if vErr.HaveErrors() {
			b.UpdateOverlayContent(ctx, r, obj, "", &vErr)
			return &vErr
		}
	}

	restore := RemoveEmptySliceItems(obj, ContextModifiedIndexesBuilder(ctx))
	restoreKey := b.mb.keepPrimaryKey(obj)
	err1 := b.Creator(obj, ctx)
	if err1 != nil {
		restore()
		// not created: the key a hook gave it (BeforeCreate) was rolled
		// back with it — the form stays a new one's
		restoreKey()
		b.UpdateOverlayContent(ctx, r, obj, "", err1)
		return err1
	}

	id := vx.ObjectID(obj)
	// the record created, for who answers the save (createJSON)
	if created, ok := ctx.R.Context().Value(ctxCreatedRecordKey{}).(*any); ok {
		*created = obj
	}

	// see doUpdate: the closer is the host's state, which knows what to refresh
	web.AppendRunScripts(r, PostSaveScript(id))

	if postSaveConfig := ctx.R.URL.Query().Get(ParamPostChangeCallback); postSaveConfig != "" {
		cb := web.DecodeCallback(postSaveConfig)
		if len(cb.Scripts) > 0 {
			web.AppendRunScripts(r, strings.ReplaceAll(cb.Script(), "$ID$", id))
		}
		r.ReloadPortals = append(r.ReloadPortals, cb.ReloadPortals...)
	}

	switch {
	case continueEditing && overlay.Overlayed():
		// the form of its edit in its place (above, once committed)
	case continueEditing:
		// the page of its edit
		r.PushState = web.Location(nil).URL(b.mb.Info().EditingHrefCtx(ctx, id))
	case overlay.Overlayed():
		web.AppendRunScripts(r, "closer.show = false")
	default:
		r.PushState = web.Location(nil)
	}
	return
}

// continueEditing answers, in place of the form of a new record, the form of
// the edit of made, just created — read as stored, in the same dialog or
// drawer (respondFormEdit, its portal). A record the user may not edit
// (its restriction), or no more there: the dialog or drawer closed, as a save.
func (b *EditingBuilder) continueEditing(ctx *web.EventContext, r *web.EventResponse, made any) error {
	obj := b.mb.NewModel()
	if err := b.Fetcher(obj, b.mb.MustRecordID(made), ctx); err != nil {
		web.AppendRunScripts(r, "closer.show = false")
		return nil
	}
	if b.mb.permissioner.ReqObjectUpdater(ctx.R, obj).Denied() || !b.CanEditObj(obj, ctx) {
		web.AppendRunScripts(r, "closer.show = false")
		return nil
	}
	er, err := b.respondFormEdit(ctx, obj)
	if err != nil {
		return err
	}
	r.UpdatePortals = append(r.UpdatePortals, er.UpdatePortals...)
	r.ReloadPortals = append(r.ReloadPortals, er.ReloadPortals...)
	if er.RunScript != "" {
		web.AppendRunScripts(r, er.RunScript)
	}
	// its address the edit's, replaced (a reload opens it, Back still closes
	// it): no more the new one's; saved, the guard of its form from what it
	// holds now (not the new one's: its changes saved)
	web.AppendRunScripts(r, fmt.Sprintf("closer.replaceUrl && closer.replaceUrl(%s); closer.saved && closer.saved()",
		h.JSONString(b.mb.Info().EditingHrefCtx(ctx, vx.ObjectID(obj)))))
	return nil
}

func (b *EditingBuilder) formNew(ctx *web.EventContext) (r web.EventResponse, err error) {
	if b.mb.creatingDisabled {
		err = ErrCreateRecordNotAllowed
		return
	}

	b = b.CreatingBuilder()

	if b.mb.permissioner.ReqCreator(ctx.R).Denied() {
		err = perm.PermissionDenied
		return
	}

	obj := b.mb.NewModel()

	if b.New != nil {
		if err = b.New(ctx, obj); err != nil {
			return
		}
	}

	// filled in by who opened it (ParamNewValues): drawn by its values
	ctx = b.applyNewValues(ctx, obj)

	respondTargetPortal := ctx.R.FormValue(ParamTargetPortal)
	overlay := actions.OverlayMode(ctx.R.FormValue(ParamOverlay))
	// Only when nobody asked for a portal — the same rule the edit form follows.
	// A form host DOES ask for one (its own), and the drawer has to land there:
	// in the layout's global portal the `closer` in scope is the root one, not
	// the host's, so `v-model='closer.show'` would be false and the drawer would
	// never open.
	if overlay.IsDrawer() && (respondTargetPortal == "" || CloserIsGlobal(ctx)) {
		// The layout's portal is the only place a drawer sizes itself against the
		// window; inside the caller's portal it registers with whatever box holds
		// it and opens below the app bar. Going there is only possible when the
		// caller's closer can be addressed from there — see ParamCloserRef.
		respondTargetPortal = overlay.PortalName()
	}
	targetPortal := respondTargetPortal
	ctx.R.Form.Set(ParamTargetPortal, targetPortal)

	// The `form` scope is established once by the NewForm wrapper; the form here
	// renders inside it (never creating its own scope).
	f := b.form(obj, ctx)
	f.Portal = targetPortal

	f.RespondToPortal(respondTargetPortal, &r)
	return
}

func (b *EditingBuilder) HasCreatingBuilder() bool {
	return b.mb.creating != nil
}

func (b *EditingBuilder) CreatingBuilder() (c *EditingBuilder) {
	if b.mb.creating != nil {
		return b.mb.creating
	}
	return b
}
