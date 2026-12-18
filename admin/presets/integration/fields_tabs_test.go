package integration_test

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	h "github.com/go-rvq/htmlgo"
	. "github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/i18n"
)

type tabsRecord struct {
	Sender   string
	Prefix   string
	Server   string
	Mailbox  string
	Unplaced string
}

// A group drawn as tabs (NewFieldsTabs): a tab of each of its groups, by
// its title, every field of every tab in the form (eager windows); the tab
// of a field in error is marked, and is the one open.
func TestFieldsTabs(t *testing.T) {
	pb := New(i18n.New())
	pb.Model(&tabsRecord{})
	fb := NewFieldsBuilder(pb).Model(&tabsRecord{}).Defaults(NewFieldDefaults(WRITE))
	fb = fb.Only(NewFieldsTabs("Settings",
		&FieldsGroup{Name: "Sending", Title: func(context.Context) string { return "Envio" },
			Items: FieldsLayout{"Sender", "Prefix"}},
		&FieldsGroup{Name: "Answers", Title: func(context.Context) string { return "Respostas" },
			Items: FieldsLayout{"Server", "Mailbox"}},
	))

	render := func(vErr *web.ValidationErrors, target ...string) string {
		url := "/"
		if len(target) > 0 {
			url += "?" + target[0]
		}
		ctx := &web.EventContext{R: httptest.NewRequest("POST", url, nil)}
		if vErr != nil {
			ctx.Flash = vErr
		}
		return h.MustString(fb.ToComponent(nil, nil, &tabsRecord{Server: "imap.example.com"}, FieldModeStack{WRITE}, ctx), context.TODO())
	}

	got := render(nil)
	for _, want := range []string{
		"<v-tabs", "Envio", "Respostas", "<v-window", "data-fields-tabs='Settings'",
		`form["Sender"]`, `form["Prefix"]`, `form["Server"]`, `form["Mailbox"]`, "imap.example.com",
		"{tab: 0, last: 0}",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the tabs have no %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, `form["Unplaced"]`) {
		t.Error("a field out of the layout is drawn")
	}
	if strings.Count(got, ":eager='true'") != 2 {
		t.Errorf("each tab's fields eager: %d", strings.Count(got, ":eager='true'"))
	}
	if strings.Contains(got, "mdi-alert-circle") {
		t.Error("a tab marked with no error")
	}

	// a field of the second tab in error: it is marked, and open
	vErr := &web.ValidationErrors{}
	vErr.FieldError("Server", "required")
	got = render(vErr)
	if !strings.Contains(got, "mdi-alert-circle") || !strings.Contains(got, "{tab: 1, last: 1}") {
		t.Errorf("the tab in error is not marked and open:\n%s", got)
	}

	// the address opens a tab (FieldsTabParam); a tab in error before it
	if got = render(nil, FieldsTabParam("Settings")+"=Answers"); !strings.Contains(got, "{tab: 1, last: 1}") {
		t.Errorf("the tab of the address is not open:\n%s", got)
	}
	vErr = &web.ValidationErrors{}
	vErr.FieldError("Sender", "required")
	if got = render(vErr, FieldsTabParam("Settings")+"=Answers"); !strings.Contains(got, "{tab: 0, last: 0}") {
		t.Errorf("the tab in error is not the one open:\n%s", got)
	}
}

// Tabs at the side too (TabsLayout, TabsSwitchable), sections between them
// (TabsSection: one with no tab after it not drawn), counts (Badge: zero
// none), in lines (TabsWrap); the default as before.
func TestFieldsTabsLayouts(t *testing.T) {
	pb := New(i18n.New())
	pb.Model(&tabsRecord{})
	title := func(s string) func(context.Context) string { return func(context.Context) string { return s } }
	group := func(layout TabsLayout, switchable bool) *FieldsGroup {
		return NewFieldsTabs("Settings",
			TabsSection("Out").WithTitle(title("Saída")),
			(&FieldsGroup{Name: "Sending", Title: title("Envio"), Items: FieldsLayout{"Sender", "Prefix"}}).
				Badge(func(any, *web.EventContext) (int, string) { return 3, "warning" }),
			TabsSection("Empty").WithTitle(title("Vazia")),
			TabsSection("In").WithTitle(title("Entrada")),
			(&FieldsGroup{Name: "Answers", Title: title("Respostas"), Items: FieldsLayout{"Server", "Mailbox"}}).
				Badge(func(any, *web.EventContext) (int, string) { return 0, "" }),
		).TabsLayout(layout).TabsSwitchable(switchable)
	}
	render := func(g *FieldsGroup) string {
		fb := NewFieldsBuilder(pb).Model(&tabsRecord{}).Defaults(NewFieldDefaults(WRITE)).Only(g)
		ctx := &web.EventContext{R: httptest.NewRequest("POST", "/", nil)}
		return h.MustString(fb.ToComponent(nil, nil, &tabsRecord{}, FieldModeStack{WRITE}, ctx), context.TODO())
	}

	// the default: a row, as before; the sections dividers, the count
	got := render(group(TabsHorizontal, false))
	for _, want := range []string{"{tab: 0, last: 0}", "border-b", "data-fields-tabs-section='Out'", "data-fields-tabs-section='In'",
		"title='Saída'", "data-fields-tab-badge='3'", "warning"} {
		if !strings.Contains(got, want) {
			t.Errorf("horizontal: no %q:\n%s", want, got)
		}
	}
	for _, not := range []string{"Vazia", "data-fields-tab-badge='0'", ":direction", "locals.vertical", "data-fields-tabs-switch"} {
		if strings.Contains(got, not) {
			t.Errorf("horizontal: %q", not)
		}
	}
	if strings.Index(got, "Saída") > strings.Index(got, "Envio") || strings.Index(got, "Entrada") > strings.Index(got, "Respostas") {
		t.Error("a section not before its tabs")
	}

	// vertical: from md up, the column; the sections titles there
	got = render(group(TabsVertical, false))
	for _, want := range []string{"{tab: 0, last: 0, vertical: true}", `:direction='(locals.vertical && $vuetify.display.mdAndUp) ? &#39;vertical&#39; : &#39;horizontal&#39;'`,
		"border-e", "text-overline", ">Saída<", "data-fields-tabs-head"} {
		if !strings.Contains(got, want) {
			t.Errorf("vertical: no %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "data-fields-tabs-switch") {
		t.Error("vertical: a switch not asked for")
	}

	// switchable: the button, the choice kept by the group's name
	got = render(group(TabsHorizontal, true))
	for _, want := range []string{"data-fields-tabs-switch", `vertical: ((v) => v ? v === "v" : false)($storage.get("rvq:tabs:Settings"))}`,
		`$storage.set("rvq:tabs:Settings", locals.vertical ? &#39;v&#39; : &#39;h&#39;)`, "Tabs at the side", "Tabs on top"} {
		if !strings.Contains(got, want) {
			t.Errorf("switchable: no %q:\n%s", want, got)
		}
	}

	// in lines
	got = render(group(TabsWrap, false))
	for _, want := range []string{"data-fields-tabs-wrap", "flex-wrap: wrap", "{tab: 0, last: 0}"} {
		if !strings.Contains(got, want) {
			t.Errorf("wrap: no %q:\n%s", want, got)
		}
	}
}
