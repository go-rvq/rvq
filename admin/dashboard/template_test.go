package dashboard

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-rvq/rvq/admin/packages/user"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/admin/presets/gorm2op"
	"github.com/go-rvq/rvq/admin/role"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/web/multipartestutils"
	"github.com/go-rvq/rvq/x/i18n"
	"github.com/go-rvq/rvq/x/login"
	"github.com/go-rvq/rvq/x/perm"
	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// tplUser is a minimal user.User.
type tplUser struct {
	login.UserPass
	id uuid.UUID
}

func (f *tplUser) GetID() uuid.UUID              { return f.id }
func (f *tplUser) GetName() string               { return "Test" }
func (f *tplUser) String() string                { return f.GetName() }
func (f *tplUser) SetName(string)                {}
func (f *tplUser) SetEmail(string)               {}
func (f *tplUser) SetRegistrationDate(time.Time) {}
func (f *tplUser) GetStatus() string             { return "active" }
func (f *tplUser) GetRoles() role.Roles          { return nil }
func (f *tplUser) SetRoles(role.Roles)           {}
func (f *tplUser) SetID(v uuid.UUID)             { f.id = v }
func (f *tplUser) Anonymous() bool               { return false }
func (f *tplUser) GetAccountName() string        { return "test" }

var _ user.User = (*tplUser)(nil)

// tplNote is the model of the options of a template: a note shown, a word
// that hides it (AllowedFor).
type tplNote struct {
	InstanceBase
	Text string
}

// The widgets made of a template: made on a global panel by its form (the
// presets' model of its options), the user's own — another user does not
// see, configure nor delete them —; each one a widget of the panel, its Load
// reading its options; AllowedFor refusing one, not drawn; none on a panel
// of no such template.
func TestTemplates(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&tplNote{}); err != nil {
		t.Fatal(err)
	}
	p := presets.New(i18n.New()).URIPrefix("/admin")
	p.DataOperator(gorm2op.DataOperator(db))
	p.Permission(perm.New().AllowAll().SubjectsFunc(func(*http.Request) []string { return []string{"user"} }))
	d := New(p, db)
	if err := d.Install(); err != nil {
		t.Fatal(err)
	}
	d.Group("notes").Title(titled("Notas")).Template("note", &tplNote{}, func(tb *TemplateBuilder) {
		tb.Title(titled("Nota")).
			InstanceTitle(func(_ context.Context, obj Instance) string { return "Nota: " + obj.(*tplNote).Text }).
			AllowedFor(func(_ *http.Request, obj Instance) bool {
				return obj.(*tplNote).Text != "hidden" && obj.(*tplNote).Text != "forbidden"
			}).
			Load(func(ctx *web.EventContext, _ Period) ([]Block, error) {
				return []Block{&Note{Text: "says " + OptionsOf[*tplNote](ctx).Text}}, nil
			})
		tb.Model().Editing("Title", "Text")
	})
	d.Group("other").Title(titled("Outro")).Widget("w", func(w *WidgetBuilder) { w.Title(titled("W")) })
	home := d.Panel(PanelHome).AllGroups()
	only := d.Panel("only").Group(d.GetGroup("other"))
	p.Build()

	ana, bob := uuid.New(), uuid.New()
	as := func(u uuid.UUID, r *http.Request) *http.Request {
		return r.WithContext(context.WithValue(r.Context(), login.UserKey, &tplUser{id: u}))
	}
	tpl := d.GetGroup("notes").GetTemplate("note").Model()
	do := func(u uuid.UUID, r *http.Request) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		p.ServeHTTP(w, as(u, r.WithContext(web.WithSkipFormSign(r.Context()))))
		return w
	}
	make := func(u uuid.UUID, panel, text string) {
		t.Helper()
		mb := multipartestutils.NewMultipartBuilder().PageURL(tpl.Info().ListingHref()).EventFunc(actions.Create).
			AddField("Text", text).AddField(paramPanel, panel)
		do(u, mb.BuildEventFuncRequest())
	}
	make(ana, PanelHome, "comprar pão")
	make(ana, PanelHome, "later") // its access lost after (hidden)
	make(ana, "only", "not here") // a panel of no such template: refused
	make(ana, "nowhere", "nowhere")
	make(ana, PanelHome, "forbidden") // its options refused by AllowedFor: not written
	var all []tplNote
	db.Find(&all)
	if len(all) != 2 || all[0].UserID != ana || all[0].Panel != PanelHome {
		t.Fatalf("made: %+v", all)
	}
	note := all[0]
	if note.Text == "later" {
		note = all[1]
	}
	db.Model(&tplNote{}).Where("text = ?", "later").Update("text", "hidden")

	// ana's panel: her note (the hidden one not drawn), loaded with its
	// options; bob's: none
	r := as(ana, httptest.NewRequest("GET", "/admin", nil))
	pa := home.forUser(r)
	id := "notes/note" + instanceSep + note.ID.String()
	w := pa.widget(id)
	if w == nil || !w.visible(r) || w.Title(context.Background()) != "Nota: comprar pão" {
		t.Fatalf("ana's widget: %+v", w)
	}
	blocks, err := w.Load(&web.EventContext{R: r}, Period{})
	if err != nil || len(blocks) != 1 || blocks[0].(*Note).Text != "says comprar pão" {
		t.Errorf("loaded: %v %v", blocks, err)
	}
	for _, x := range pa.all() {
		if x.instance != nil && x.instance.(*tplNote).Text == "hidden" && x.visible(r) {
			t.Error("the hidden one drawn")
		}
	}
	rb := as(bob, httptest.NewRequest("GET", "/admin", nil))
	if home.forUser(rb).widget(id) != nil {
		t.Error("bob has ana's widget")
	}
	if only.forUser(r).widget(id) != nil {
		t.Error("a panel of no such template has it")
	}

	// bob: ana's form, her saving and deleting refused
	edit := multipartestutils.NewMultipartBuilder().PageURL(tpl.Info().ListingHref()).EventFunc(actions.Update).
		Query(presets.ParamID, note.ID.String()).AddField("Text", "bob's")
	do(bob, edit.BuildEventFuncRequest())
	del := multipartestutils.NewMultipartBuilder().PageURL(tpl.Info().ListingHref()).EventFunc(actions.DoDelete).
		Query(presets.ParamID, note.ID.String())
	do(bob, del.BuildEventFuncRequest())
	if home.forUser(rb).deleteInstance(rb, id) {
		t.Error("bob deleted ana's by the panel")
	}
	var got tplNote
	if db.First(&got, "id = ?", note.ID).Error != nil || got.Text != "comprar pão" {
		t.Errorf("bob changed ana's: %+v", got)
	}

	// ana configures hers (its user and panel kept), then deletes it
	edit = multipartestutils.NewMultipartBuilder().PageURL(tpl.Info().ListingHref()).EventFunc(actions.Update).
		Query(presets.ParamID, note.ID.String()).AddField("Text", "comprar leite")
	resp := do(ana, edit.BuildEventFuncRequest())
	db.First(&got, "id = ?", note.ID)
	if got.Text != "comprar leite" || got.UserID != ana || got.Panel != PanelHome {
		t.Errorf("ana configured: %+v %.300s", got, resp.Body.String())
	}
	if !home.forUser(r).deleteInstance(r, id) {
		t.Error("ana could not delete hers")
	}
	var n int64
	db.Model(&tplNote{}).Where("id = ?", note.ID).Count(&n)
	if n != 0 {
		t.Error("not deleted")
	}
	if !strings.HasPrefix(id, "notes/note~") {
		t.Errorf("the id %s", id)
	}
}

// A template without AllowedFor: refused when registered (fail closed).
func TestTemplateNeedsAllowedFor(t *testing.T) {
	p := presets.New(i18n.New()).URIPrefix("/admin")
	d := New(p, nil)
	defer func() {
		if recover() == nil {
			t.Error("a template with no AllowedFor taken")
		}
	}()
	d.Group("g").Template("t", &tplNote{}, func(tb *TemplateBuilder) {})
}
