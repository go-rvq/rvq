package integration_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/gorm2op"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/i18n"
	"github.com/go-rvq/rvq/x/perm"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// A field edited apart (FieldView, go-rvq/rvq#41): a singleton child of the
// record at ".../{id}/content" and ".../{id}/content/edit", with no
// permission of its own — the field's (#Body) —, saved by its parent's Saver
// (the other fields as they are).

type FVArticle struct {
	ID    uint
	Title string
	Body  string
}

var fvSeq int64

func fvApp(t *testing.T, extra ...*perm.PolicyBuilder) (*presets.Builder, *gorm.DB) {
	t.Helper()
	return fvAppWith(t, nil, extra...)
}

// fvAppWith is fvApp, setup run on the articles after their FieldView (its
// rules configured after it).
func fvAppWith(t *testing.T, setup func(mb *presets.ModelBuilder), extra ...*perm.PolicyBuilder) (*presets.Builder, *gorm.DB) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:fieldview_%d?mode=memory&cache=shared", atomic.AddInt64(&fvSeq, 1))), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err = db.AutoMigrate(&FVArticle{}); err != nil {
		t.Fatal(err)
	}
	if err = db.Create(&FVArticle{ID: 1, Title: "title", Body: "the body"}).Error; err != nil {
		t.Fatal(err)
	}
	policies := append([]*perm.PolicyBuilder{
		perm.PolicyFor(perm.Anybody).WhoAre(perm.Allowed).ToDo(perm.Anything).On(perm.Anything),
	}, extra...)
	p := presets.New(i18n.New()).URIPrefix("/admin")
	p.Permission(perm.New().Policies(policies...).SubjectsFunc(func(*http.Request) []string { return []string{"editor"} }))
	p.DataOperator(gorm2op.DataOperator(db))
	mb := p.Model(&FVArticle{}).URIName("articles")
	mb.Listing("ID", "Title")
	mb.Editing("Title", "Body")
	mb.Detailing("Title", "Body")
	mb.FieldView("Body", "content").Label("Content")
	if setup != nil {
		setup(mb)
	}
	p.Build(http.NewServeMux())
	return p, db
}

func fvDo(t *testing.T, h http.Handler, method, url, body string, header ...string) *httptest.ResponseRecorder {
	t.Helper()
	var r *http.Request
	if body != "" {
		r = httptest.NewRequest(method, url, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
	} else {
		r = httptest.NewRequest(method, url, nil)
	}
	for i := 0; i+1 < len(header); i += 2 {
		r.Header.Set(header[i], header[i+1])
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

// fvStamp is the stamp of the record, from the edit of the view asked as JSON.
func fvStamp(t *testing.T, h http.Handler) string {
	t.Helper()
	stamp, body := fvTryStamp(h)
	if stamp == "" {
		t.Fatalf("no stamp: %s", body)
	}
	return stamp
}

// fvTryStamp is fvStamp, "" when the edit gives none (refused).
func fvTryStamp(h http.Handler) (string, string) {
	r := httptest.NewRequest(http.MethodPost, "/admin/articles/1/content?__execute_event__=presets_Edit", nil)
	r.Header.Set("Accept", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	var out struct {
		Data struct {
			Stamp string `json:"stamp"`
		} `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return out.Data.Stamp, w.Body.String()
}

func fvArticle(t *testing.T, db *gorm.DB) FVArticle {
	t.Helper()
	var a FVArticle
	if err := db.First(&a, 1).Error; err != nil {
		t.Fatal(err)
	}
	return a
}

func TestFieldView(t *testing.T) {
	t.Run("its pages, saved by its parent", func(t *testing.T) {
		p, db := fvApp(t)
		if w := fvDo(t, p, http.MethodGet, "/admin/articles/1/content", ""); w.Code != 200 || !strings.Contains(w.Body.String(), "the body") {
			t.Fatalf("detail: %d", w.Code)
		}
		if w := fvDo(t, p, http.MethodGet, "/admin/articles/1/content/edit", ""); w.Code != 200 || !strings.Contains(w.Body.String(), "the body") {
			t.Fatalf("edit: %d", w.Code)
		}
		stamp := fvStamp(t, p)
		w := fvDo(t, p, http.MethodPost, "/admin/articles/1/content?__execute_event__=presets_Update&id=1",
			`{"__formSign": "`+stamp+`", "Body": "a new body"}`)
		if w.Code != 200 {
			t.Fatalf("save: %d %s", w.Code, w.Body.String())
		}
		if a := fvArticle(t, db); a.Body != "a new body" || a.Title != "title" {
			t.Fatalf("saved: %+v", a)
		}
	})

	t.Run("the field's update denied: seen, not edited", func(t *testing.T) {
		p, db := fvApp(t, perm.PolicyFor(perm.Anybody).WhoAre(perm.Denied).ToDo(presets.PermUpdate).On("*#Body:*"))
		if w := fvDo(t, p, http.MethodGet, "/admin/articles/1/content", ""); w.Code != 200 || !strings.Contains(w.Body.String(), "the body") {
			t.Fatalf("detail: %d", w.Code)
		}
		if w := fvDo(t, p, http.MethodGet, "/admin/articles/1/content/edit", ""); strings.Contains(w.Body.String(), `"Body"`) && w.Code == 200 &&
			!strings.Contains(strings.ToLower(w.Body.String()), "denied") {
			t.Fatalf("edit allowed: %d", w.Code)
		}
		w := fvDo(t, p, http.MethodPost, "/admin/articles/1/content?__execute_event__=presets_Update&id=1",
			`{"Body": "a new body"}`)
		if w.Code == 200 {
			t.Fatalf("save allowed: %s", w.Body.String())
		}
		if a := fvArticle(t, db); a.Body != "the body" {
			t.Fatalf("saved: %+v", a)
		}
	})

	t.Run("another field denied: edited still", func(t *testing.T) {
		p, db := fvApp(t, perm.PolicyFor(perm.Anybody).WhoAre(perm.Denied).ToDo(presets.PermUpdate).On("*#Title:*"))
		stamp := fvStamp(t, p)
		w := fvDo(t, p, http.MethodPost, "/admin/articles/1/content?__execute_event__=presets_Update&id=1",
			`{"__formSign": "`+stamp+`", "Body": "a new body"}`)
		if w.Code != 200 {
			t.Fatalf("save: %d %s", w.Code, w.Body.String())
		}
		if a := fvArticle(t, db); a.Body != "a new body" || a.Title != "title" {
			t.Fatalf("saved: %+v", a)
		}
	})

	t.Run("the field's reading denied: not seen", func(t *testing.T) {
		p, _ := fvApp(t, perm.PolicyFor(perm.Anybody).WhoAre(perm.Denied).ToDo(presets.PermGet).On("*#Body:*"))
		if w := fvDo(t, p, http.MethodGet, "/admin/articles/1/content", ""); strings.Contains(w.Body.String(), "the body") {
			t.Fatalf("detail seen: %d", w.Code)
		}
	})

	t.Run("never deletes its record", func(t *testing.T) {
		p, db := fvApp(t)
		if w := fvDo(t, p, http.MethodGet, "/admin/articles/1/content", ""); strings.Contains(w.Body.String(), "presets_DeleteConfirmation") {
			t.Fatal("its detail offers deleting")
		}
		fvDo(t, p, http.MethodPost, "/admin/articles/1/content?__execute_event__=presets_DoDelete&id=1", "")
		var n int64
		if db.Model(&FVArticle{}).Where("id = 1").Count(&n); n != 1 {
			t.Fatal("the record of its parent deleted")
		}
	})

	t.Run("under its parent's rules of the save, configured after it", func(t *testing.T) {
		save := func(t *testing.T, setup func(mb *presets.ModelBuilder)) FVArticle {
			p, db := fvAppWith(t, setup)
			// its edit refused (the restriction): saved anyway, with no stamp
			stamp, _ := fvTryStamp(p)
			fvDo(t, p, http.MethodPost, "/admin/articles/1/content?__execute_event__=presets_Update&id=1",
				`{"__formSign": "`+stamp+`", "Body": "a new body"}`)
			return fvArticle(t, db)
		}
		cases := map[string]func(mb *presets.ModelBuilder){
			"its validators": func(mb *presets.ModelBuilder) {
				mb.Editing().Validators.AppendFunc(func(obj any, _ presets.FieldModeStack, _ *web.EventContext) (err web.ValidationErrors) {
					if obj.(*FVArticle).Body == "a new body" {
						err.GlobalError("refused by the parent")
					}
					return
				})
			},
			"the field's validators": func(mb *presets.ModelBuilder) {
				mb.Editing().Field("Body").Validators.AppendFunc(func(fc *presets.FieldContext) (err web.ValidationErrors) {
					err.FieldError(fc.FormKey, "refused by the field")
					return
				})
			},
			"its restriction of the edit": func(mb *presets.ModelBuilder) {
				mb.EditingRestriction.ObjHandler(presets.OkObjHandlerFunc(func(any, *web.EventContext) (bool, bool) { return true, true }))
			},
			"its CanSave": func(mb *presets.ModelBuilder) {
				mb.Editing().CanSaveFunc(func(any, presets.FieldMode, *web.EventContext) bool { return false })
			},
			"its pre-validate": func(mb *presets.ModelBuilder) {
				mb.Editing().PreValidate(func(*web.EventContext, any) error { return perm.PermissionDenied })
			},
		}
		for name, setup := range cases {
			t.Run(name, func(t *testing.T) {
				if a := save(t, setup); a.Body != "the body" {
					t.Fatalf("saved past the parent's rule: %+v", a)
				}
			})
		}
		// its setters: the parent's PostSetter runs
		a := save(t, func(mb *presets.ModelBuilder) {
			mb.Editing().PostSetterFunc(func(obj any, _ *web.EventContext) { obj.(*FVArticle).Title = "set by the parent" })
		})
		if a.Body != "a new body" || a.Title != "set by the parent" {
			t.Fatalf("the parent's post-setter: %+v", a)
		}
	})

	t.Run("no permission of its own", func(t *testing.T) {
		p, _ := fvApp(t)
		var walk func(n *presets.PermNode)
		walk = func(n *presets.PermNode) {
			if strings.Contains(n.Name, ":content:") {
				t.Errorf("a node of its own: %s", n.Name)
			}
			for _, c := range n.Children {
				walk(c)
			}
		}
		walk(p.BuildPermissions().Tree())
	})
}
