package presets

import (
	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/web"
	. "github.com/go-rvq/rvq/x/ui/vuetify"
	vx "github.com/go-rvq/rvq/x/ui/vuetifyx"
)

type FormConfigure interface {
	ConfigureForm(f *Form)
}

type FormBuilder struct {
	id                string
	fb                *FieldsBuilder
	ctx               *web.EventContext
	msgr              *Messages
	mode              FieldMode
	mb                *ModelBuilder
	obj               interface{}
	portalName        string
	overlayMode       actions.OverlayMode
	pre, post         []ModeObjectComponentFunc
	renderBreadCrumbs bool
}

func NewFormBuilder(ctx *web.EventContext, mb *ModelBuilder, fb *FieldsBuilder, obj interface{}) *FormBuilder {
	rawID := mb.MustRecordID(obj)

	f := &FormBuilder{
		id:                vx.ObjectID(obj),
		fb:                fb,
		ctx:               ctx,
		msgr:              MustGetMessages(ctx.Context()),
		mb:                mb,
		obj:               obj,
		overlayMode:       GetOverlay(ctx),
		renderBreadCrumbs: ctx.R.FormValue(ParamRenderBreadcrumbs) == "true",
	}
	if rawID.IsZero() {
		f.mode = NEW
	} else {
		f.mode = EDIT
	}
	return f
}

func (f *FormBuilder) Mode() FieldMode {
	return f.mode
}

func (f *FormBuilder) SetPre(v []ModeObjectComponentFunc) *FormBuilder {
	f.pre = v
	return f
}

func (f *FormBuilder) SetPost(v []ModeObjectComponentFunc) *FormBuilder {
	f.post = v
	return f
}

func (f *FormBuilder) SetMode(mode FieldMode) *FormBuilder {
	f.mode = mode
	return f
}

func (f *FormBuilder) PortalName() string {
	return f.portalName
}

func (f *FormBuilder) SetPortalName(portalName string) {
	f.portalName = portalName
}

func (f *FormBuilder) Build() (form *Form) {
	ctx := f.ctx

	form = &Form{
		b:                 f,
		Obj:               f.obj,
		MB:                f.mb,
		Portal:            f.portalName,
		RenderBreadcrumbs: f.renderBreadCrumbs,
	}

	overlayType := f.overlayMode

	if f.portalName == "" {
		form.Portal = overlayType.PortalName()
	}

	{
		var (
			text  string
			color string
		)

		if msg, ok := ctx.Flash.(string); ok {
			if len(msg) > 0 {
				text = msg
				color = "success"
			}
		}
		vErr, ok := ctx.Flash.(*web.ValidationErrors)
		if ok {
			gErr := vErr.GetGlobalError()
			if len(gErr) > 0 {
				text = gErr
				color = "error"
			}
		}
		if text != "" {
			form.Notice = web.Scope(
				VSnackbar(
					h.Text(text),
					web.Slot(
						VBtn("").Variant("text").
							Attr("@click", "locals.show = false").
							Children(VIcon("mdi-close")),
					).Name("actions"),
				).Location("top").
					Timeout(-1).
					Color(color).
					Attr("v-model", "locals.show"),
			).Slot("{ locals }").LocalsInit(`{ show: true }`)
		}
	}

	form.Body = f.fb.ToComponentFull(f.pre, f.post, &ToComponentOptions{}, f.mb.Info(), f.obj, FieldModeStack{f.mode}, ctx)

	return
}

type Form struct {
	b            *FormBuilder
	Obj          interface{}
	MB           *ModelBuilder
	AutoSave     bool
	Portal       string
	PortalLoader *web.VueEventTagBuilder
	Title        string
	Notice,
	Body h.HTMLComponent
	Tabs []TabComponentFunc

	TopLeftActions  h.HTMLComponents
	TopRightActions h.HTMLComponents

	MainPortals       h.HTMLComponents
	PrimaryAction     h.HTMLComponent
	Menu              h.HTMLComponents
	Actions           h.HTMLComponents
	Wrap              func(h h.HTMLComponent) h.HTMLComponent
	RenderBreadcrumbs bool
}

func (f *Form) Component() (comp h.HTMLComponent) {
	var cb = &ContentComponentBuilder{
		Obj:     f.Obj,
		Context: f.b.ctx,
		Tabs:    f.Tabs,
		Title:   f.Title,
		Menu:    f.Menu,
		Body:    f.Body,

		TopLeftActions:  f.TopLeftActions,
		TopRightActions: f.TopRightActions,
		MainPortals:     f.MainPortals,
		Fill:            f.fills(),

		Overlay: &ContentComponentBuilderOverlay{
			Mode: f.b.overlayMode,
			// the configured width (RightDrawerWidth): the model's when it set
			// one, otherwise the builder's — without it the overlay card falls
			// back to its own default and the configuration is ignored
			Width: f.overlayWidth(),
		},
	}

	overlay := f.b.overlayMode

	if f.RenderBreadcrumbs {
		var title string
		if !overlay.Overlayed() {
			title = f.Title
		}

		var (
			tag  *h.HTMLTagBuilder
			comp = BuildBreadcrumbsComponent(
				f.b.mb.Builder(),
				GetOrInitBreadcrumbs(f.b.ctx.R),
				f.b.ctx,
				title)
		)
		switch c := comp.(type) {
		case *h.HTMLTagBuilder:
			tag = c
		default:
			tag = comp.(h.TagGetter).GetHTMLTagBuilder()
		}
		tag.Class("px-3")
		cb.AppendHeader = append(h.HTMLComponents{VDivider()}, comp)
	}

	cb.PreBody = append(cb.PreBody, f.Notice)

	if f.b.ctx.R.FormValue(ParamActionsDisabled) != "true" {
		cb.PrimaryAction = f.PrimaryAction
		cb.BottomActions = f.Actions
	}

	if overlay.Overlayed() {
		// a form whose changes are not saved as they are made asks before it is
		// closed (FormGuard); one saved as it changes (autosave) has none
		if f.MB.Editing().onChangeAction == nil {
			cb.PreBody = append(cb.PreBody, FormGuard(f.b.ctx))
		}
		// The `form` scope is established by the EditForm/NewForm wrapper; only the
		// locals/vars scopes are created here (a go-plaid-scope without :form keeps
		// the injected form).
		scope := web.Scope().Locals().Vars()
		f.setupAutoSave(scope)
		cb.Scope = scope
		return cb.BuildOverlay()
	}
	// Page: no wrapper, so create the form/locals/vars scope here.
	scope := GetScope(f.b.ctx)
	if scope == nil {
		scope = web.Scope()
		cb.Scope = scope
	}
	scope.Form().Locals().Vars()
	f.setupAutoSave(scope)
	return cb.BuildPage()
}

// overlayWidth is the width configured for this model's overlays, or the
// builder's default.
func (f *Form) overlayWidth() string {
	if f.MB.rightDrawerWidth != "" {
		return f.MB.rightDrawerWidth
	}
	return f.MB.p.rightDrawerWidth
}

// setupAutoSave makes the form save itself when its values change, for models
// that asked for it with EditingBuilder.OnChangeActionFunc — the page builder
// does, so a container's fields are stored as they are edited.
func (f *Form) setupAutoSave(scope *web.ScopeBuilder) {
	action := f.MB.Editing().onChangeAction
	if action == nil {
		return
	}
	if s := action(f.b.id, f.b.ctx); s != "" {
		scope.OnChange(s)
	}
}

func (f *Form) Respond(r *web.EventResponse) {
	f.RespondToPortal(f.Portal, r)
}

func (f *Form) RespondToPortal(portal string, r *web.EventResponse) {
	comp := f.Component()

	// The dialog/drawer no longer wraps its content in its own `form` scope: the
	// single `form` is defined by the EditForm/NewForm wrapper above it.

	switch f.b.overlayMode {
	case actions.Dialog:
		f.MB.p.Dialog().
			SetTargetPortal(portal).
			SetContentPortalName(f.Portal+"Content").
			SetScrollable(true).
			RootWrap(f.Wrap).
			Respond(f.b.ctx, r, comp)
	default:
		if f.Portal != "" && f.b.overlayMode.IsDrawer() {
			// where the form was opened (respondFormEdit, editing_new.go): the
			// layout's portal whenever the caller's closer is reachable from
			// there — a form sent back (its errors) into the caller's portal
			// would be a second drawer, behind the open one
			if CloserIsGlobal(f.b.ctx) {
				portal = f.b.overlayMode.PortalName()
			}
			d := f.MB.p.Drawer(f.b.overlayMode).
				SetHelpURI(HelpURI(f.b.ctx)).
				SetPortalName(portal).
				SetScrollable(true).
				SetValidWidth(f.MB.rightDrawerWidth).
				SetCloserProvided(CloserProvided(f.b.ctx)).
				SetCloserRef(CloserRef(f.b.ctx)).
				RootWrap(f.Wrap)

			d.Respond(r, comp)
		} else {
			// no overlay and no portal: the form on its own page, in the
			// portal of the page (DefaultPageFuncMode), not the whole body
			if portal == "" {
				portal = actions.Edit
			}
			r.UpdatePortal(portal, comp)
		}
	}
}

// fills says the form fills its area: a form of a new record or of an edit
// by its editing's Fill, a detail by its detailing's.
func (f *Form) fills() bool {
	if f.b.mode == NEW || f.b.mode == EDIT {
		return f.MB.Editing().fill
	}
	return f.MB.Detailing().fill
}
