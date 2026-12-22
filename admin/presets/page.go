package presets

import (
	"context"
	"errors"
	"net/http"
	"slices"

	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/perm"
)

type PageBuilder struct {
	r       *PagesRegistrator
	page    *HttpPageBuilder
	events  web.EventsHub
	actions []*ActionBuilder
	pf      web.PageFunc
	handler func(f web.PageFunc) http.Handler
	// dialogable: of a layout of the presets (Layout, RecordLayout,
	// RecordIDLayout), the page drawn in a dialog (presets_PageDialog) — unless
	// noDialog (Dialog(false))
	dialogable bool
	noDialog   bool
}

// Dialog says whether a step of a trail to the page opens it in a dialog of
// its own (presets_PageDialog: its content, its events to it; true, the
// default of Layout, RecordLayout and RecordIDLayout) or in an iframe
// (false: a page whose content does not fit one — a PushState, a reload of
// the window, a name of a portal of its own fixed —, go-rvq/rvq#46).
func (b *PageBuilder) Dialog(v bool) *PageBuilder {
	b.noDialog = !v
	return b
}

func Page(r *PagesRegistrator, page *HttpPageBuilder) *PageBuilder {
	return &PageBuilder{
		r:    r,
		page: page,
	}
}

// SubPage is a page under b (HttpPageBuilder.Sub), of the same registrator:
// its own actions and events, b's group and title, and no permission of its
// own — what it serves asks b's.
func (b *PageBuilder) SubPage(sub string) *PageBuilder {
	return b.r.New(b.page.Sub(sub))
}

func (b *PageBuilder) Page() *HttpPageBuilder {
	return b.page
}

func (b *PageBuilder) Title(f func(ctx context.Context) string) *PageBuilder {
	b.page.titleFunc = f
	return b
}

func (b *PageBuilder) SubTitle(f func(ctx context.Context) string) *PageBuilder {
	b.page.subTitleFunc = f
	return b
}

func (b *PageBuilder) InMenu(v bool) *PageBuilder {
	b.page.InMenu(v)
	return b
}

// MenuVisible is HttpPageBuilder.MenuVisible.
func (b *PageBuilder) MenuVisible(f func(r *http.Request) bool) *PageBuilder {
	b.page.MenuVisible(f)
	return b
}

func (b *PageBuilder) MenuIcon(v string) *PageBuilder {
	b.page.menuIcon = v
	return b
}

func (b *PageBuilder) EventHandler(eventFuncId string, ef web.EventHandler) *PageBuilder {
	b.events.RegisterEventHandler(eventFuncId, ef)
	return b
}

func (b *PageBuilder) EventFunc(eventFuncId string, ef web.EventFunc) *PageBuilder {
	return b.EventHandler(eventFuncId, ef)
}

func (b *PageBuilder) PrivateEventFunc(eventFuncId string, ef web.EventFunc, vf ...func(v *perm.Verifier) *perm.Verifier) *PageBuilder {
	return b.EventFunc(eventFuncId, func(ctx *web.EventContext) (r web.EventResponse, err error) {
		v := b.page.Verifier(ctx.R)
		for _, f := range vf {
			v = f(v)
		}
		if v.Denied() {
			err = perm.PermissionDenied
			return
		}
		return ef(ctx)
	})
}

func (b *PageBuilder) Raw(pf web.PageFunc) *PageBuilder {
	b.pf = pf
	// its own layout: in an iframe
	b.dialogable = false
	b.handler = func(f web.PageFunc) http.Handler {
		return b.r.Wrap(f, b.buildPage)
	}
	return b
}

func (b *PageBuilder) Layout(pf web.PageFunc, layout ...*LayoutConfig) *PageBuilder {
	return b.layoutWith(b.r.layoutFunc, pf, layout...)
}

// layoutWith is Layout in the layout lf (the registrator's, or the one of a
// record: its trail through the record).
func (b *PageBuilder) layoutWith(lf func(config *LayoutConfig, f func(ctx *web.EventContext) (r web.PageResponse, err error)) web.PageFunc,
	pf web.PageFunc, layout ...*LayoutConfig) *PageBuilder {
	var lc *LayoutConfig
	if len(layout) > 0 {
		lc = layout[0]
	}
	b.pf = pf
	b.dialogable = true
	b.handler = func(f web.PageFunc) http.Handler {
		page := lf(lc, func(ctx *web.EventContext) (r web.PageResponse, err error) {
			// where the page is: its groups and the pages it is under
			b.page.trail(ctx, GetOrInitBreadcrumbs(ctx.R))
			if r, err = f(ctx); err == nil {
				if r.PageTitle == "" {
					r.PageTitle = b.page.TTitle(ctx.Context())
				}
				// the page of an action of the page (".../action:<name>")
				var ok bool
				if ok, err = actionPage(ctx, &r, nil, b.actions, "", nil); ok && errors.Is(err, errNoActionPage) {
					return b.r.b.DefaultNotFoundPageFunc(ctx)
				}
			}
			return
		})
		b.registerDialog(page)
		return b.r.Wrap(page, b.buildPage)
	}
	return b
}

func (b *PageBuilder) RecordIDLayout(pf func(ctx *web.EventContext, mid model.ID, parents []model.ID) (r web.PageResponse, err error), layout ...*LayoutConfig) *PageBuilder {
	var lc *LayoutConfig
	if len(layout) > 0 {
		lc = layout[0]
	}
	b.pf = func(ctx *web.EventContext) (r web.PageResponse, err error) {
		return pf(ctx, ctx.ContextValue(ModelIDKey).(model.ID), ctx.ContextValue(ParentsModelIDKey).(model.IDSlice))
	}
	b.dialogable = true
	b.handler = func(f web.PageFunc) http.Handler {
		page := b.r.recordIdLayoutFunc(lc, func(ctx *web.EventContext) (r web.PageResponse, err error) {
			if r, err = f(ctx); err == nil {
				if r.PageTitle == "" {
					r.PageTitle = b.page.TTitle(ctx.Context())
				}
			}
			return
		})
		b.registerDialog(page)
		return b.r.Wrap(page, b.buildPage)
	}
	return b
}

// RecordLayout is the page of a record (of a detail: its pages), in the
// layout of a record when the registrator has one — the trail through the
// record (its title, the link to its detail) —, else in its layout.
func (b *PageBuilder) RecordLayout(f func(ctx *web.EventContext, mid model.ID, parents []model.ID, fetch func() (any, error)) (r web.PageResponse, err error), layout ...*LayoutConfig) *PageBuilder {
	if b.r.recordIdLayoutFunc != nil {
		return b.layoutWith(b.r.recordIdLayoutFunc, b.r.Record(f), layout...)
	}
	return b.Layout(b.r.Record(f), layout...)
}

func (b *PageBuilder) parseRequestAction(ctx *web.EventContext) (id string, action *ActionBuilder, err error) {
	action = getAction(b.actions, ctx.R.FormValue(ParamAction))
	if action == nil {
		err = errors.New("action required")
		return
	}

	var enabled bool
	if enabled, err = action.IsEnabled(id, ctx); err != nil {
		return
	}

	if !enabled {
		err = errors.New("action disabled")
		return
	}
	return
}

func (b *PageBuilder) actionForm(ctx *web.EventContext) (r web.EventResponse, err error) {
	var action *ActionBuilder
	if _, action, err = b.parseRequestAction(ctx); err != nil {
		return
	}
	ctx.Resp = &r
	err = action.View(nil, "", ctx)
	return
}

func (b *PageBuilder) doAction(ctx *web.EventContext) (r web.EventResponse, err error) {
	var action *ActionBuilder
	if _, action, err = b.parseRequestAction(ctx); err != nil {
		return
	}
	ctx.Resp = &r
	_, err = action.Do(nil, "", ctx)
	return
}

func (b *PageBuilder) buildPage(p *web.PageBuilder) {
	b.EventFunc(actions.Action, b.actionForm)
	b.EventFunc(actions.DoAction, b.doAction)
	p.MergeHub((&b.events).Wrap(WrapEventHandler))
}

// Action adds an action to the page. With a permission of the page
// (Private, AutoPerm), it asks the page's resource and the action
// ("…:/files:!publish"): no action passes by the permissions unasked.
func (b *PageBuilder) Action(name string) *ActionBuilder {
	action := Action(b.r.b, name)
	action.typ = ActionTypePage
	b.actions = append(b.actions, action)
	b.page.PermActions(ActionPerm(name))
	return action
}

func (b *PageBuilder) PrivateAction(name string, vf ...func(v *perm.Verifier) *perm.Verifier) *ActionBuilder {
	return b.Action(name).SetVerifier(func(ctx *web.EventContext) *perm.Verifier {
		v := b.page.Verifier(ctx.R)
		for _, f := range vf {
			v = f(v)
		}
		return v
	})
}

func (b *PageBuilder) Private(md ...RequestPermVerifierMiddleware) *PageBuilder {
	v := b.r.baseVerifier
	if len(md) > 0 {
		for _, md := range md {
			v = md(v)
		}
	}
	b.page.AutoPerm().BaseVerifier(v)
	b.page.PostBuild(func(*PageHandler) {
		b.page.BaseVerifier(v)
	})
	return b
}

func (b *PageBuilder) Build() {
	// the actions with no verifier of their own ask the page's permission of
	// them; one with no permission of its own (NoPerm), the page's — and it
	// is no action of the page's permissions
	for _, a := range b.actions {
		if !a.HasPerm() {
			b.page.permActions = slices.DeleteFunc(b.page.permActions, func(p string) bool { return p == ActionPerm(a.name) })
			if a.verifier == nil && b.page.verififer != nil {
				a.SetVerifier(func(ctx *web.EventContext) *perm.Verifier { return b.page.Verifier(ctx.R) })
			}
			continue
		}
		if a.verifier == nil && b.page.verififer != nil {
			name := ActionPerm(a.name)
			a.SetVerifier(func(ctx *web.EventContext) *perm.Verifier { return b.page.ActionVerifier(ctx.R, name) })
		}
	}
	b.page.dialog = b.pf != nil && b.dialogable && !b.noDialog
	if b.pf != nil {
		b.page.HandlerFromPageFunc(b.handler, b.pf)
	}
}
