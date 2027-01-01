package dashboard

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"strings"

	"github.com/go-rvq/rvq/web"
	"github.com/google/uuid"
)

// The widgets made of a template by the program (go-rvq/rvq#55): a panel is
// born with them (Panel.Instance), the same for everyone; each user
// configures theirs — a record of the template's model, a copy of theirs, of
// the record of the panel (InstanceBase.Registered, PanelRecord) —, and
// restores it.

// registered is a widget of a panel the program made of a template.
type registered struct {
	t     *Template
	name  string
	obj   Instance
	title func(ctx context.Context) string
	size  Size
	order *int
}

// InstanceBuilder is a widget the program makes of a template (Panel.
// Instance): what of it is not its options.
type InstanceBuilder struct{ i *registered }

// Title is its title, in the language of ctx (its user's, when they give it
// one, in its place).
func (b *InstanceBuilder) Title(f func(ctx context.Context) string) *InstanceBuilder {
	b.i.title = f
	return b
}

// Size is its width (the template's by default).
func (b *InstanceBuilder) Size(v Size) *InstanceBuilder {
	b.i.size = v
	return b
}

// Order is its place among the widgets of its group (the template's by
// default), until its user moves it.
func (b *InstanceBuilder) Order(v int) *InstanceBuilder {
	b.i.order = &v
	return b
}

// registeredName is what the name of a registered instance may be: it goes
// in the id of its widget, kept in the preferences of the users.
var registeredName = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)

// Instance puts in the panel a widget made of the template t, of the options
// obj: for everyone, in the order they are given. Its name is its id in the
// panel ("<group>/<template>~<name>"): what each user did with it (its place,
// its width, removed) is kept by it. Each user may configure theirs — on the
// panel of a record, of that record — and restore it; remove it, and add it
// back. The panel takes the template: the users make others of it there.
//
//	panel.Instance(tpl, "overdue", &TaskList{Filter: "overdue"}, func(i *dashboard.InstanceBuilder) {
//		i.Title(msg("Overdue")).Size(dashboard.Half)
//	})
func (pn *Panel) Instance(t *TemplateBuilder, name string, obj Instance, configure ...func(i *InstanceBuilder)) *Panel {
	if _, err := uuid.Parse(name); err == nil || !registeredName.MatchString(name) {
		panic(fmt.Sprintf("dashboard: the instance %q of the template %q: not a name (a-z, 0-9, - and _)", name, t.ID()))
	}
	if pn.registered(t.t, name) != nil {
		panic(fmt.Sprintf("dashboard: the instance %q of the template %q registered twice in the panel %q", name, t.ID(), pn.id))
	}
	if got, want := reflect.TypeOf(obj), reflect.TypeOf(t.t.model.NewModel()); got != want {
		panic(fmt.Sprintf("dashboard: the instance %q of the template %q: options of %s, not %s", name, t.ID(), got, want))
	}
	i := &registered{t: t.t, name: name, obj: obj}
	for _, f := range configure {
		f(&InstanceBuilder{i})
	}
	pn.instances = append(pn.instances, i)
	pn.widgetIDs = append(pn.widgetIDs, t.ID())
	return pn
}

// registered is the instance name the program made of t in the panel, nil
// none.
func (pn *Panel) registered(t *Template, name string) *registered {
	for _, i := range pn.instances {
		if i.t == t && i.name == name {
			return i
		}
	}
	return nil
}

// options is a copy of its options: of the panel's record, no one's.
func (i *registered) options(s Scope) Instance {
	out := i.t.model.NewModel()
	reflect.ValueOf(out).Elem().Set(reflect.ValueOf(i.obj).Elem())
	obj := out.(Instance)
	*obj.Base() = InstanceBase{Panel: s.Panel, PanelRecord: s.Record, Registered: i.name, Title: i.obj.Base().Title}
	return obj
}

// configured says the widget w is one of the program's its user configured.
func configured(w *Widget) bool {
	return w.instance != nil && w.instance.Base().Registered != "" && w.instance.Base().ID != uuid.Nil
}

// restoreInstance drops what the user of ctx configured of the widget id of
// the program's: as it was registered again.
func (pn *Panel) restoreInstance(ctx *web.EventContext, id string) bool {
	w := pn.widget(id)
	if w == nil || !configured(w) {
		return false
	}
	base := w.instance.Base()
	u := userID(ctx.R)
	if base.UserID != u || u == uuid.Nil {
		return false
	}
	if pn.db.Where("user_id = ? AND panel = ? AND panel_record = ? AND registered = ?", u, base.Panel, base.PanelRecord, base.Registered).
		Delete(w.template.model.NewModel()).Error != nil {
		return false
	}
	pn.Invalidate(id)
	return true
}

// configureError is what a widget says of options no longer good (Configure).
type configureError struct{ msg string }

func (e *configureError) Error() string { return e.msg }

// NeedsConfiguring is the error of the Load of a widget of a template whose
// options are no longer good (the person of its filter gone): msg, and that
// it is to be configured, drawn in its place — never what it would show
// without them, which would be more than was asked.
func NeedsConfiguring(msg string) error { return &configureError{msg} }

// needsConfiguring is err as one of NeedsConfiguring, nil not one.
func needsConfiguring(err error) *configureError {
	var e *configureError
	errors.As(err, &e)
	return e
}

// foreign says the widget id is one a user made on a page of the panel of
// another record: kept in their layout, not on this page.
func (pn *Panel) foreign(id string) bool {
	_, inst, ok := strings.Cut(id, instanceSep)
	if !ok || pn.record == nil || pn.widget(id) != nil {
		return false
	}
	_, err := uuid.Parse(inst)
	return err == nil
}

// keepForeign puts back in the layout of p, where they were in old, the
// widgets of the other records of the panel (foreign): the layout is one for
// every record, and what is arranged on the page of one knows only its own.
func (pn *Panel) keepForeign(old []Section, p *Prefs) {
	if len(p.Sections) == 0 {
		return
	}
	in := map[string]bool{}
	for _, s := range p.Sections {
		for _, id := range s.Widgets {
			in[id] = true
		}
	}
	for _, s := range old {
		for i, id := range s.Widgets {
			if in[id] || !pn.foreign(id) || p.removed(id) {
				continue
			}
			ns := section(p.Sections, s.ID)
			if ns == nil {
				continue // its section gone: its group's again
			}
			at := 0
			for j := i - 1; j >= 0 && at == 0; j-- {
				for k, x := range ns.Widgets {
					if x == s.Widgets[j] {
						at = k + 1
					}
				}
			}
			ns.Widgets = append(ns.Widgets[:at:at], append([]string{id}, ns.Widgets[at:]...)...)
			in[id] = true
		}
	}
}

// forget drops the widget id of the choices of p (deleted).
func (p *Prefs) forget(id string) {
	for i := range p.Sections {
		p.Sections[i].Widgets = toggle(p.Sections[i].Widgets, id, false)
	}
	p.Removed, p.Disabled = toggle(p.Removed, id, false), toggle(p.Disabled, id, false)
	delete(p.Sizes, id)
}

// width is its width: its own, else its template's.
func (i *registered) width() Size { return cmp.Or(i.size, i.t.widget.Size) }
