package dashboard

import (
	"net/url"
	"slices"

	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/web"
)

// What a template of the application's needs for a widget that has events of
// its own — a calendar that goes from a month to another — and for a form
// that changes as it is filled.

// paramWidget is the widget of an event (its query).
const paramWidget = "widget"

// Ref names the widget of the template being loaded (its Load), for an event
// of the application's to find it again (Resolve): its panel, the record of
// the panel, itself. It goes to the browser and comes back: it says which
// widget, never what it shows.
func (t *TemplateBuilder) Ref(ctx *web.EventContext) url.Values {
	s := ScopeOf(ctx)
	q := url.Values{paramPanel: {s.Panel}}
	if chain := recordChain(s); chain != "" {
		q.Set(paramPanelRecord, chain)
	}
	if obj, ok := ctx.R.Context().Value(optionsKey{}).(Instance); ok {
		base := obj.Base()
		key := base.Registered
		if key == "" {
			key = base.ID.String()
		}
		q.Set(paramWidget, t.t.ID+instanceSep+key)
	}
	return q
}

// Resolve is ctx in the scope and with the options of the widget ref names
// (ScopeOf, OptionsOf), everything read again, as the panel does to load it:
// the record of the panel, the widget — the program's, or one of the user of
// the request —, who may see it. Else presets.ErrRecordNotFound.
func (t *TemplateBuilder) Resolve(ctx *web.EventContext, ref url.Values) (*web.EventContext, error) {
	c := *ctx
	c.R = ctx.R.WithContext(ctx.R.Context())
	c.R.Form = ref
	pn, sctx, ok := t.g.b.formScope(&c)
	if !ok {
		return nil, presets.ErrRecordNotFound
	}
	out := *ctx
	out.R = WithScope(ctx.R, ScopeOf(sctx))
	id := ref.Get(paramWidget)
	w := pn.forUser(out.R).widget(id)
	if w == nil || w.template != t.t || w.instance == nil || !w.visible(out.R) {
		return nil, presets.ErrRecordNotFound
	}
	return withOptions(&out, w.instance), nil
}

// FormScope is the scope of the panel a form of the template is opened in:
// the record of the panel, read again. ok false: no such panel, or not the
// user's.
func (t *TemplateBuilder) FormScope(ctx *web.EventContext) (Scope, bool) {
	_, sctx, ok := t.g.b.formScope(ctx)
	return ScopeOf(sctx), ok
}

// FormEvent is an event of the form of the template that draws it again, with
// what is filled in it, changed by f: a choice that says what else is asked.
// Its parameters are params, of its alone. Asked by FormEventScript.
func (t *TemplateBuilder) FormEvent(name string, f func(ctx *web.EventContext, obj Instance) error, params ...string) *TemplateBuilder {
	t.t.model.RegisterEventFunc(name, func(ctx *web.EventContext) (web.EventResponse, error) {
		return t.g.b.redrawForm(t.t, ctx, func(obj Instance) error { return f(ctx, obj) }, params...)
	})
	return t
}

// FormEventScript asks for the event name (FormEvent) of the form drawn in
// ctx.
func (t *TemplateBuilder) FormEventScript(ctx *web.EventContext, name string) *web.VueEventTagBuilder {
	return web.Plaid().URL(t.t.model.Info().ListingHref()).EventFunc(name).Queries(ctx.Queries()).Method("POST")
}

// ScopeRecords are the models and the ids of the record of the panel of s and
// of those it is under, from the top; none of a global panel, or when the
// user may not read them all.
func (t *TemplateBuilder) ScopeRecords(s Scope) (mbs []*presets.ModelBuilder, ids []model.ID) {
	i := slices.IndexFunc(t.g.b.panels, func(pn *Panel) bool { return pn.id == s.Panel })
	if i < 0 || t.g.b.panels[i].record == nil || s.Record == "" {
		return
	}
	mb := t.g.b.panels[i].record
	id, err := mb.ParseRecordID(s.Record)
	if err != nil || len(s.Parents) != len(mb.Parents()) {
		return
	}
	return append(mb.Parents(), mb), append(slices.Clone(s.Parents), id)
}
