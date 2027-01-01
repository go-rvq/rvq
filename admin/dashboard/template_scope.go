package dashboard

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strings"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/admin/packages/helper"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/inert"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
	vx "github.com/go-rvq/rvq/x/ui/vuetifyx"
	"github.com/google/uuid"
)

// The context of a widget made of a template (go-rvq/rvq#55): an option of
// it that is the record it is loaded for (TemplateBuilder.Scope: a team, a
// project of it) is the panel's when the panel is of that record — or of one
// under it —, shown in its form and not asked; else the user's to choose, the
// record above first, the ones under it only then.

const (
	// paramPanelRecord, in the events of the forms of the templates: the
	// record of the panel with its parents, "<team>/<project>" — read again
	// there (formScope), never trusted.
	paramPanelRecord = "panel_record"
	// paramScopeField is the field of the scope changed in the form.
	paramScopeField = "scope_field"
	// eventTemplateScope draws the form of an instance again, a field of its
	// scope changed: what depends on it cleared.
	eventTemplateScope = "dashboardTemplateScope"
)

// scopeField is an option of a template that is a record it is loaded for.
type scopeField struct {
	name string
	mb   *presets.ModelBuilder
}

// Records says its widgets are made on the panels of the records of mbs too
// (Panel.Record), besides the global ones: their record by ScopeOf, or an
// option of theirs (Scope, which says it by itself).
func (t *TemplateBuilder) Records(mbs ...*presets.ModelBuilder) *TemplateBuilder {
	sc := *t.t.widget.Scope
	for _, mb := range mbs {
		if !slices.Contains(sc.Records, mb) {
			sc.Records = append(slices.Clone(sc.Records), mb)
		}
	}
	t.t.widget.Scope = &sc
	return t
}

// Anywhere says its widgets are made on every panel, global or of a record of
// any model: of a template that finds by itself what its options are of
// (ScopeOf, ScopeRecords).
func (t *TemplateBuilder) Anywhere() *TemplateBuilder {
	sc := *t.t.widget.Scope
	sc.Any = true
	t.t.widget.Scope = &sc
	return t
}

// Scope says the option field — the key of a record: a model.UUID, a number,
// a text — is a record of mb its widgets are loaded for. Given from the top
// down, as the models are one under the other:
//
//	t.Scope("TeamID", teams).Scope("ProjectID", projects)
//
// On the panel of a project both are the panel's: shown, never asked. On the
// one of a team the team is, the project asked; on a global one, both: the
// project of the team chosen. What is chosen is read again — under its
// parents, by the user — when saved and each time the widget is drawn or
// acts: of another team, or no longer theirs, refused. Its field and its
// select are the template's: no ComponentFunc of the app's.
func (t *TemplateBuilder) Scope(field string, mb *presets.ModelBuilder) *TemplateBuilder {
	f, ok := reflect.TypeOf(t.t.model.NewModel()).Elem().FieldByName(field)
	if !ok || mb == nil {
		panic(fmt.Sprintf("dashboard: the scope of the template %q: no field %q in its model, or no model of it", t.t.ID, field))
	}
	switch f.Type.Kind() {
	case reflect.Pointer, reflect.Struct, reflect.Interface, reflect.Map, reflect.Func, reflect.Chan, reflect.Slice:
		panic(fmt.Sprintf("dashboard: the scope of the template %q: the field %q is a %s, not the key of a record", t.t.ID, field, f.Type))
	}
	t.t.scope = append(t.t.scope, scopeField{field, mb})
	return t.Records(mb)
}

// ScopeDependents are the options that are of the record of the scope (a
// person of the team, a label of the project): cleared in the form when it
// changes.
func (t *TemplateBuilder) ScopeDependents(fields ...string) *TemplateBuilder {
	t.t.dependents = append(t.t.dependents, fields...)
	return t
}

// checkScope says what is wrong with the scope of t ("" nothing): each model
// under the ones before it, all of them given.
func (t *Template) checkScope() string {
	for i, f := range t.scope {
		ps := f.mb.Parents()
		ok := len(ps) == i
		for j := 0; ok && j < i; j++ {
			ok = ps[j] == t.scope[j].mb
		}
		if !ok {
			return fmt.Sprintf("the field %q: the models it is under are not the fields given before it", f.name)
		}
	}
	return ""
}

// fixed are how many fields of the scope of t, from the top, are of the
// panel pn: the parents of its record, and it.
func (t *Template) fixed(pn *Panel) (n int) {
	if pn == nil || pn.record == nil {
		return 0
	}
	chain := append(pn.record.Parents(), pn.record)
	for n < len(t.scope) && n < len(chain) && t.scope[n].mb == chain[n] {
		n++
	}
	return
}

// fill gives obj the fields of its scope that are the panel's, whatever it
// kept: the records of the scope s.
func (t *Template) fill(pn *Panel, s Scope, obj Instance) error {
	n := t.fixed(pn)
	if n == 0 {
		return nil
	}
	ids := s.Parents
	if len(ids) < n {
		id, err := pn.record.ParseRecordID(s.Record)
		if err != nil {
			return err
		}
		ids = append(slices.Clone(ids), id)
	}
	if len(ids) < n {
		return errors.New("dashboard: the parents of the record of the panel are not in its scope")
	}
	for i := 0; i < n; i++ {
		if err := setKey(obj, t.scope[i].name, ids[i]); err != nil {
			return err
		}
	}
	return nil
}

// keys are the records of the first n fields of the scope in obj; ok false:
// one not chosen, or no key.
func (t *Template) keys(obj Instance, n int) (ids []model.ID, ok bool) {
	for _, f := range t.scope[:n] {
		id, err := f.mb.ParseRecordID(keyOf(obj, f.name))
		if err != nil || id.IsZero() || len(id.Values) == 0 {
			return ids, false
		}
		ids = append(ids, id)
	}
	return ids, true
}

// reads says the user of ctx may read the record id of mb under the parents
// above, and the record: its permission of reading and its fetch, as its page
// does.
func reads(ctx *web.EventContext, mb *presets.ModelBuilder, above []model.ID, id model.ID) (any, bool) {
	pctx := *ctx
	pctx.R = ctx.R.WithContext(context.WithValue(ctx.R.Context(), presets.ParentsModelIDKey, model.IDSlice(above)))
	if mb.Permissioner().Reader(pctx.R, id, above...).Denied() {
		return nil, false
	}
	rec := mb.NewModel()
	fetch := mb.Detailing().GetFetchFunc()
	if fetch == nil || fetch(rec, id, &pctx) != nil {
		return nil, false
	}
	return rec, true
}

// readsAll says the user of ctx may read each of the records ids, of mbs, under
// the ones before it.
func readsAll(ctx *web.EventContext, mbs []*presets.ModelBuilder, ids []model.ID) bool {
	for i := range ids {
		if i >= len(mbs) {
			return false
		}
		if _, ok := reads(ctx, mbs[i], ids[:i], ids[i]); !ok {
			return false
		}
	}
	return true
}

// reaches says the user of ctx reaches the records of the scope of obj, each
// read under the ones above: those before the field from are the panel's (its
// record's parents, from an address: read, not trusted); from it down, the
// user's choice, which they must be able to list too.
func (t *Template) reaches(ctx *web.EventContext, obj Instance, from int) bool {
	ids, ok := t.keys(obj, len(t.scope))
	if !ok {
		return false
	}
	for i := range ids[:from] {
		if _, ok := reads(ctx, t.scope[i].mb, ids[:i], ids[i]); !ok {
			return false
		}
	}
	for i := from; i < len(ids); i++ {
		if id, _ := helper.RecordSelect(t.scope[i].mb).Parents(ids[:i]...).Value(ids[i].String()).Chosen(ctx); id == "" {
			return false
		}
	}
	return true
}

// keyOf is the key in the field name of obj as an id's text ("" none).
func keyOf(obj Instance, name string) string {
	f := reflect.ValueOf(obj).Elem().FieldByName(name)
	if f.IsZero() {
		return ""
	}
	return fmt.Sprint(f.Interface())
}

// setKey puts the key of id in the field name of obj (zero: none).
func setKey(obj Instance, name string, id model.ID) error {
	f := reflect.ValueOf(obj).Elem().FieldByName(name)
	if id.IsZero() {
		f.SetZero()
		return nil
	}
	if len(id.Values) != 1 {
		return fmt.Errorf("dashboard: the field %s: a record of %d keys", name, len(id.Values))
	}
	val := reflect.ValueOf(id.Values[0])
	switch {
	case f.Kind() == reflect.String:
		f.SetString(fmt.Sprint(id.Values[0]))
	case val.CanConvert(f.Type()):
		f.Set(val.Convert(f.Type()))
	default:
		return fmt.Errorf("dashboard: the field %s is a %s, not a %s", name, f.Type(), val.Type())
	}
	return nil
}

// recordChain is the record of the scope s with its parents, as the events
// of the forms carry it (paramPanelRecord).
func recordChain(s Scope) string {
	if s.Record == "" {
		return ""
	}
	var parts []string
	for _, id := range s.Parents {
		parts = append(parts, id.String())
	}
	return strings.Join(append(parts, s.Record), "/")
}

// formScope is the panel of the event of the form of a template (its
// query's) and ctx in its scope: of a panel of a record, the record of the
// query when the user may read it — as its page does (Panel.scoped). ok
// false: no such panel, or not theirs.
func (b *Builder) formScope(ctx *web.EventContext) (*Panel, *web.EventContext, bool) {
	id := ctx.R.FormValue(paramPanel)
	i := slices.IndexFunc(b.panels, func(pn *Panel) bool { return pn.id == id && pn.made })
	if i < 0 {
		return nil, ctx, false
	}
	pn, s := b.panels[i], Scope{Panel: id}
	c := *ctx
	if pn.record != nil {
		chain, parts := pn.record.Parents(), strings.Split(ctx.R.FormValue(paramPanelRecord), "/")
		if len(parts) != len(chain)+1 {
			return nil, ctx, false
		}
		for i, mb := range chain {
			pid, err := mb.ParseRecordID(parts[i])
			if err != nil || pid.IsZero() {
				return nil, ctx, false
			}
			if _, ok := reads(ctx, mb, s.Parents, pid); !ok {
				return nil, ctx, false
			}
			s.Parents = append(s.Parents, pid)
		}
		s.Record = parts[len(chain)]
		rc := *ctx
		rc.R = ctx.R.WithContext(context.WithValue(ctx.R.Context(), presets.ParentsModelIDKey, model.IDSlice(s.Parents)))
		if s.Record == "" || !pn.readable(&rc, s.Record) {
			return nil, ctx, false
		}
	}
	c.R = WithScope(ctx.R, s)
	return pn, &c, true
}

// formPanel is the panel of the form of obj: the one it is on, of a new one
// the event's.
func (b *Builder) formPanel(ctx *web.EventContext, obj Instance) *Panel {
	id := obj.Base().Panel
	if id == "" {
		id = ctx.R.FormValue(paramPanel)
	}
	for _, pn := range b.panels {
		if pn.id == id {
			return pn
		}
	}
	return nil
}

// formOptions makes what is sent by the form of a new one of t be over the
// options of the program's it configures — what the form does not show is
// kept —, its scope that is the panel's the panel's. After the app's own
// hooks of the form.
func (b *Builder) formOptions(t *Template) {
	ed := t.model.Editing()
	ed.WrapSetterFunc(func(in presets.SetterFunc) presets.SetterFunc {
		return func(obj any, ctx *web.EventContext) {
			// (of the query alone: the form is not read yet)
			q := ctx.R.URL.Query()
			if name := q.Get(paramRegistered); name != "" && obj.(Instance).Base().ID == uuid.Nil {
				for _, pn := range b.panels {
					if i := pn.registered(t, name); i != nil && pn.id == q.Get(paramPanel) {
						reflect.ValueOf(obj).Elem().Set(reflect.ValueOf(i.options(Scope{Panel: pn.id})).Elem())
					}
				}
			}
			if in != nil {
				in(obj, ctx)
			}
		}
	})
	ed.WrapPostSetterFunc(func(in presets.SetterFunc) presets.SetterFunc {
		return func(obj any, ctx *web.EventContext) {
			if o := obj.(Instance); o.Base().ID == uuid.Nil && len(t.scope) > 0 {
				if pn, sctx, ok := b.formScope(ctx); ok {
					_ = t.fill(pn, ScopeOf(sctx), o) // not filled: required
				}
			}
			if in != nil {
				in(obj, ctx)
			}
		}
	})
}

// scopeFields makes the fields of the scope of t, in its form: first, when
// the app's form does not place them.
func (b *Builder) scopeFields(t *Template) {
	if len(t.scope) == 0 {
		return
	}
	ed := t.model.Editing()
	var first []any
	for _, f := range t.scope {
		if !slices.Contains(ed.Layout.Names(), f.name) {
			first = append(first, f.name)
		}
	}
	if len(first) > 0 {
		ed.Prepend(first...)
	}
	for i, f := range t.scope {
		t.model.Editing().Field(f.name).Required(true).
			ComponentFunc(func(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
				return b.scopeComponent(t, i, field, ctx)
			}).
			SetterFunc(func(obj any, field *presets.FieldContext, ctx *web.EventContext) error {
				return b.scopeSetter(t, i, obj.(Instance), field, ctx)
			})
	}
	t.model.RegisterEventFunc(eventTemplateScope, func(ctx *web.EventContext) (web.EventResponse, error) {
		return b.onTemplateScope(t, ctx)
	})
}

// scopeComponent draws the field i of the scope: the panel's, its title; the
// user's to choose, its select under the one chosen above (none yet: said).
func (b *Builder) scopeComponent(t *Template, i int, field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
	obj, f := field.Obj.(Instance), t.scope[i]
	msgs := MessagesOf(ctx.Context())
	fixed := i < t.fixed(b.formPanel(ctx, obj))
	above, ok := t.keys(obj, i)
	if !ok {
		// the one above first
		return v.VTextField().Label(field.Label).Disabled(true).Variant(v.VariantOutlined).Density(v.DensityCompact).
			Attr("placeholder", fmt.Sprintf(msgs.ChooseFirst, t.scope[i-1].mb.TTitle(ctx.Context()))).
			Attr("persistent-placeholder", true).
			Attr(web.VField(field.FormKey, "")...).
			ErrorMessages(field.Errors...).
			Attr("data-dashboard-scope-wait", f.name)
	}
	value := keyOf(obj, f.name)
	if fixed {
		title := "—" // one they may not read: not said
		if id, err := f.mb.ParseRecordID(value); err == nil {
			if rec, ok := reads(ctx, f.mb, above, id); ok {
				title = f.mb.RecordTitle(rec, ctx)
			}
		}
		return h.Div(vx.VXReadonlyField(inert.Text(title)).Label(field.Label)).Attr("data-dashboard-scope-fixed", f.name)
	}
	rs := helper.RecordSelect(f.mb).Label(field.Label).Parents(above...).Value(value).
		Attr(web.VField(field.FormKey, value)...)
	if i < len(t.scope)-1 || len(t.dependents) > 0 {
		rs.OnChange(web.Plaid().URL(t.model.Info().ListingHref()).EventFunc(eventTemplateScope).
			Queries(ctx.Queries()).Query(paramScopeField, f.name).Method("POST").Go())
	}
	sel := rs.Component(ctx)
	if sel == nil {
		return v.VAlert(h.Text(msgs.NoAccess)).Type("warning").Variant(v.VariantTonal)
	}
	return sel.ErrorMessages(field.Errors...).Attr("data-dashboard-scope", f.name)
}

// scopeSetter reads the field i of the scope from the form: the record
// chosen, when the user reaches it under the one above.
func (b *Builder) scopeSetter(t *Template, i int, obj Instance, field *presets.FieldContext, ctx *web.EventContext) error {
	f := t.scope[i]
	if i < t.fixed(b.formPanel(ctx, obj)) {
		return nil // the panel's (formOptions), whatever is sent
	}
	given := ctx.R.FormValue(field.FormKey)
	if _, sent := ctx.R.Form[field.FormKey]; !sent {
		return nil
	}
	if err := setKey(obj, f.name, model.ID{}); err != nil || given == "" {
		return err
	}
	// the ones above, as the form gives them (whatever the order of the
	// fields in it)
	above := reflect.New(reflect.TypeOf(obj).Elem()).Interface().(Instance)
	reflect.ValueOf(above).Elem().Set(reflect.ValueOf(obj).Elem())
	pn := b.formPanel(ctx, obj)
	if t.fixed(pn) > 0 && obj.Base().ID == uuid.Nil {
		// of the panel: filled in the one made once its form is read
		fpn, sctx, ok := b.formScope(ctx)
		if !ok || t.fill(fpn, ScopeOf(sctx), above) != nil {
			return errors.New(MessagesOf(ctx.Context()).NoAccess)
		}
	}
	for j := t.fixed(pn); j < i; j++ {
		if s, sent := ctx.R.Form[t.scope[j].name]; sent && len(s) > 0 {
			id, err := t.scope[j].mb.ParseRecordID(s[0])
			if err != nil {
				return errors.New(MessagesOf(ctx.Context()).NoAccess)
			}
			if err = setKey(above, t.scope[j].name, id); err != nil {
				return err
			}
		}
	}
	ids, ok := t.keys(above, i)
	if !ok {
		return nil // none above: the required says it
	}
	_, rec := helper.RecordSelect(f.mb).Parents(ids...).Value(given).Chosen(ctx)
	if rec == nil {
		return errors.New(MessagesOf(ctx.Context()).NoAccess)
	}
	id, err := f.mb.ParseRecordID(given)
	if err != nil {
		return err
	}
	return setKey(obj, f.name, id)
}

// chooseOnly chooses, from the field from of the scope down, the record of
// one not chosen that has one alone to choose.
func (t *Template) chooseOnly(ctx *web.EventContext, obj Instance, from int) {
	for i := from; i < len(t.scope); i++ {
		above, ok := t.keys(obj, i)
		if !ok {
			return
		}
		if keyOf(obj, t.scope[i].name) != "" {
			continue
		}
		mb := t.scope[i].mb
		rs := helper.RecordSelect(mb).Parents(above...)
		if !rs.Listable(ctx) {
			return
		}
		pctx := *ctx
		pctx.R = ctx.R.WithContext(context.WithValue(ctx.R.Context(), presets.ParentsModelIDKey, model.IDSlice(above)))
		recs, total, err := mb.Searcher(mb.NewModelSlice(), &presets.SearchParams{Page: 1, PerPage: 2, Context: ctx.R.Context()}, &pctx)
		s := reflect.Indirect(reflect.ValueOf(recs))
		if err != nil || total != 1 || s.Kind() != reflect.Slice || s.Len() != 1 {
			return
		}
		e := s.Index(0)
		if e.Kind() != reflect.Pointer {
			e = e.Addr()
		}
		id, err := mb.RecordID(e.Interface())
		if err != nil {
			return
		}
		if c, _ := rs.Value(id.String()).Chosen(ctx); c == "" || setKey(obj, t.scope[i].name, id) != nil {
			return
		}
	}
}

// onTemplateScope draws the form again with its values, a field of its scope
// changed: the ones under it and what depends on it cleared, the only record
// of one chosen.
func (b *Builder) onTemplateScope(t *Template, ctx *web.EventContext) (r web.EventResponse, err error) {
	return b.redrawForm(t, ctx, func(o Instance) error {
		i := slices.IndexFunc(t.scope, func(f scopeField) bool { return f.name == ctx.R.FormValue(paramScopeField) })
		if i < 0 {
			return presets.ErrRecordNotFound
		}
		for _, f := range t.scope[i+1:] {
			_ = setKey(o, f.name, model.ID{})
		}
		for _, name := range t.dependents {
			if f := reflect.ValueOf(o).Elem().FieldByName(name); f.IsValid() {
				f.SetZero()
			}
		}
		t.chooseOnly(ctx, o, i+1)
		return nil
	}, paramScopeField)
}

// redrawForm draws the form of the event again with its values, changed by
// change; params are the parameters of this event alone.
func (b *Builder) redrawForm(t *Template, ctx *web.EventContext, change func(obj Instance) error, params ...string) (r web.EventResponse, err error) {
	ed := t.model.Editing()
	var id model.ID
	if s := ctx.R.FormValue(presets.ParamID); s != "" {
		if id, err = t.model.ParseRecordID(s); err != nil {
			return r, presets.ErrRecordNotFound
		}
	}
	obj := t.model.NewModel()
	if id.IsZero() {
		ed = ed.CreatingBuilder()
	} else if err = ed.Fetcher(obj, id, ctx); err != nil {
		return
	}
	// what is missing yet is not said: the form is not being saved
	_ = ed.RunSetterFunc(nil, ctx, false, obj)
	if err = change(obj.(Instance)); err != nil {
		return
	}
	// the events of the form drawn: not of this one
	q := ctx.R.URL.Query()
	for _, p := range params {
		q.Del(p)
	}
	ctx.R.URL.RawQuery = q.Encode()
	ed.UpdateOverlayContent(ctx, &r, obj, "", nil)
	return
}

// eventContext is an event context of r alone: of a rule of a widget, asked
// with the request.
func eventContext(r *http.Request) *web.EventContext { return &web.EventContext{R: r} }
