package shared_test

import (
	"context"
	"html"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-rvq/rvq/admin/activity"
	"github.com/go-rvq/rvq/admin/packages/shared"
	"github.com/go-rvq/rvq/admin/packages/shared/sharedtest"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/gorm2op"
	"github.com/go-rvq/rvq/x/i18n"
	"github.com/go-rvq/rvq/x/perm"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// The report of the sharings: every event, the model by its title, the
// record and the subject by their names, who did it; the tab With me, only
// the events of the user (done by them, given to them); a filter by event.
// And the activity of the record (LogTo): each event an action of its own.
func TestReportAndActivity(t *testing.T) {
	f := newFixture(t)
	if err := f.db.AutoMigrate(&perm.DefaultDBPolicy{}); err != nil {
		t.Fatal(err)
	}
	p := presets.New(i18n.New()).DataOperator(gorm2op.DataOperator(f.db)).URIPrefix("/admin")
	p.Permission(perm.New().AllowAll())
	pastas := p.Model(&sharedtest.Pasta{}).URIName("pastas")
	pastas.Detailing("Nome")
	const res = "admin_pastas"
	if err := f.s.Install(pastas, shared.ModelOptions{
		Resource: shared.Resource{Name: res, Table: "sharedtest_pastas", OwnerColumn: "owner_id"},
		Roles:    []shared.RoleSeed{{Name: "Viewer", Actions: []string{presets.PermList, presets.PermGet}}},
	}); err != nil {
		t.Fatal(err)
	}
	roles, _ := shared.RolesOf(f.db, uuid.Nil, res)
	f.roles[res] = map[string]uuid.UUID{}
	for _, r := range roles {
		f.roles[res][r.Name] = r.ID
	}
	ab := activity.New(f.db)
	ab.RegisterModel(&sharedtest.Pasta{})
	f.s.LogTo(ab)
	f.s.InstallReport(p)
	p.Build()

	pasta := sharedtest.NewPasta(f.db, "Contratos", "ana")
	f.share(res, pasta.ID, shared.UserSubject("bia"), "Viewer", "ana")

	list := func(q string, user string) string {
		t.Helper()
		defer shared.SetReportUser(func(*http.Request) string { return user })()
		w := httptest.NewRecorder()
		p.ServeHTTP(w, httptest.NewRequest("GET", "/admin/shared-events?"+q, nil))
		if w.Code != 200 {
			t.Fatalf("%s: %d", q, w.Code)
		}
		return html.UnescapeString(w.Body.String())
	}
	m := shared.Messages_en_US
	body := list("", "")
	for _, want := range []string{m.EventName(shared.EventGranted), m.EventName(shared.EventAccepted), "Bia", "Ana", m.SharingEvents} {
		if !strings.Contains(body, want) {
			t.Errorf("the report: no %q", want)
		}
	}
	// the rows by the ids of the events (their names are in the filter too)
	ids := func(event string) (out []string) {
		f.db.Model(&shared.Event{}).Where("event = ?", event).Pluck("id", &out)
		if len(out) == 0 {
			t.Fatalf("no event %s", event)
		}
		return
	}
	granted, accepted := ids(shared.EventGranted)[0], ids(shared.EventAccepted)[0]
	if !strings.Contains(body, granted) || !strings.Contains(body, accepted) {
		t.Error("the report: not every event")
	}
	// with me: bia was given it; caio, nothing
	if body = list("f_with_me=1", "bia"); !strings.Contains(body, granted) {
		t.Error("with me (bia): no event of theirs")
	}
	if body = list("f_with_me=1", "caio"); strings.Contains(body, granted) || strings.Contains(body, accepted) {
		t.Error("with me (caio): an event of others")
	}
	// by event (the keys of the filters are f_<key>)
	if body = list("f_event="+shared.EventAccepted, ""); strings.Contains(body, granted) || !strings.Contains(body, accepted) {
		t.Errorf("the filter by event: granted %v accepted %v", strings.Contains(body, granted), strings.Contains(body, accepted))
	}

	// each event in the activity of the record
	var actions []string
	f.db.Table("activity_logs").Where("model_keys LIKE ?", "%"+pasta.ID+"%").Pluck("action", &actions)
	if !strings.Contains(strings.Join(actions, ","), shared.ActivityPrefix+shared.EventGranted) {
		t.Errorf("the activity of the record: %v", actions)
	}
	if got := activity.ActionLabel(f.ctx, shared.ActivityPrefix+shared.EventGranted); got != m.EventName(shared.EventGranted) {
		t.Errorf("the action's name: %q", got)
	}
}

// A name in the report — a record's (its Label), a note — is text, never a
// Vue template: "{{ … }}" in it drawn in a v-pre, in the listing and in the
// detail of an event.
func TestReportNotATemplate(t *testing.T) {
	f := newFixture(t)
	if err := f.db.AutoMigrate(&perm.DefaultDBPolicy{}); err != nil {
		t.Fatal(err)
	}
	p := presets.New(i18n.New()).DataOperator(gorm2op.DataOperator(f.db)).URIPrefix("/admin")
	p.Permission(perm.New().AllowAll())
	pastas := p.Model(&sharedtest.Pasta{}).URIName("pastas")
	pastas.Detailing("Nome")
	const res = "admin_pastas"
	if err := f.s.Install(pastas, shared.ModelOptions{
		Resource: shared.Resource{Name: res, Table: "sharedtest_pastas", OwnerColumn: "owner_id",
			Label: func(_ context.Context, db *gorm.DB, id string) string {
				var p sharedtest.Pasta
				db.Limit(1).Find(&p, "id = ?", id)
				return p.Nome
			}},
		Roles: []shared.RoleSeed{{Name: "Viewer", Actions: []string{presets.PermList, presets.PermGet}}},
	}); err != nil {
		t.Fatal(err)
	}
	roles, _ := shared.RolesOf(f.db, uuid.Nil, res)
	f.roles[res] = map[string]uuid.UUID{}
	for _, r := range roles {
		f.roles[res][r.Name] = r.ID
	}
	f.s.InstallReport(p)
	p.Build()
	evil := "{{ constructor.constructor('alert(1)')() }}"
	pasta := sharedtest.NewPasta(f.db, evil, "ana")
	f.share(res, pasta.ID, shared.UserSubject("bia"), "Viewer", "ana")
	var ev shared.Event
	f.db.Where("event = ?", shared.EventGranted).First(&ev)
	f.db.Model(&ev).Updates(map[string]any{"note": evil, "user_agent": evil})
	defer shared.SetReportUser(func(*http.Request) string { return "" })()
	for _, url := range []string{"/admin/shared-events", "/admin/shared-events/" + ev.ID.String()} {
		w := httptest.NewRecorder()
		p.ServeHTTP(w, httptest.NewRequest("GET", url, nil))
		body := strings.ReplaceAll(w.Body.String(), `\u003e`, ">")
		n, pre := strings.Count(body, ">{{ constructor"), strings.Count(body, "v-pre>{{ constructor")
		if n == 0 || n != pre {
			i := strings.Index(body, "constructor")
			t.Errorf("%s: %d texts, %d in a v-pre: %d …%s", url, n, pre, w.Code, body[max(0, i-150):max(0, i+20)])
		}
	}
}
