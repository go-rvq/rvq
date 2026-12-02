package presets_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/admin/presets/gorm2op"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/web/multipartestutils"
	"github.com/go-rvq/rvq/x/i18n"
	"github.com/go-rvq/rvq/x/perm"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type recFolder struct {
	ID   uint
	Name string
}

type recNode struct {
	ID       uint
	FolderID uint
	ParentID *uint
	Title    string
}

func (n *recNode) String() string { return n.Title }

// A model the child of itself (Recursive): its records at the top of their
// parent and under a record of it, at any depth, at their two addresses; the
// breadcrumb through the ancestors; a row's item of its children; a record
// saved under another; a model not recursive as it was.
func TestRecursive(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&recFolder{}, &recNode{}); err != nil {
		t.Fatal(err)
	}
	u := func(i uint) *uint { return &i }
	db.Create(&recFolder{ID: 1, Name: "F"})
	db.Create(&recFolder{ID: 2, Name: "Other"})
	for _, n := range []recNode{
		{ID: 1, FolderID: 1, Title: "Alpha"},
		{ID: 2, FolderID: 1, ParentID: u(1), Title: "Beta"},
		{ID: 3, FolderID: 1, ParentID: u(2), Title: "Gamma"},
		{ID: 4, FolderID: 1, Title: "Delta"},
	} {
		db.Create(&n)
	}

	b := presets.New(i18n.New()).URIPrefix("/admin").DataOperator(gorm2op.DataOperator(db))
	folders := b.Model(&recFolder{}).URIName("folders")
	nodes := presets.NewModelBuilder(b, &recNode{}, presets.ModelConfig().SetId("nodes")).URIName("nodes")
	folders.AddChild(nodes)
	nodes.Listing("Title")
	nodes.Editing("Title")
	nodes.Detailing("Title")
	// a level: the ones at the top of the folder, or the ones under a node
	nodes.Listing().WrapSearchFunc(func(in presets.SearchFunc) presets.SearchFunc {
		return func(m any, params *presets.SearchParams, ctx *web.EventContext) (any, int, error) {
			if ids := presets.ParentsModelID(ctx.R); len(ids) > 0 {
				params.SQLConditions = append(params.SQLConditions, &presets.SQLCondition{Query: "folder_id = ?", Args: []any{ids[0].String()}})
				if len(ids) > 1 {
					params.SQLConditions = append(params.SQLConditions, &presets.SQLCondition{Query: "parent_id = ?", Args: []any{ids[len(ids)-1].String()}})
				} else {
					params.SQLConditions = append(params.SQLConditions, &presets.SQLCondition{Query: "parent_id IS NULL"})
				}
			}
			return in(m, params, ctx)
		}
	})
	nodes.Recursive(func(r *http.Request, parents model.IDSlice, id model.ID) (out []model.ID, err error) {
		var n recNode
		if err = db.First(&n, id.String()).Error; err != nil {
			return
		}
		// of the folder the path names
		if len(parents) == 0 || fmt.Sprint(n.FolderID) != parents[0].String() {
			return nil, presets.ErrNotUnder
		}
		for n.ParentID != nil {
			var up recNode
			if err = db.First(&up, *n.ParentID).Error; err != nil {
				return
			}
			n = up
			out = append([]model.ID{nodes.MustParseRecordID(fmt.Sprint(n.ID))}, out...)
		}
		return
	})
	b.Build()

	get := func(uri string) (int, string) {
		w := httptest.NewRecorder()
		b.ServeHTTP(w, httptest.NewRequest("GET", uri, nil))
		return w.Code, w.Body.String()
	}
	has := func(name, body string, want ...string) {
		t.Helper()
		for _, s := range want {
			if !strings.Contains(body, s) {
				t.Errorf("%s: no %q", name, s)
			}
		}
	}
	hasNot := func(name, body string, not ...string) {
		t.Helper()
		for _, s := range not {
			if strings.Contains(body, s) {
				t.Errorf("%s: %q", name, s)
			}
		}
	}

	// the top of the folder: Alpha, Delta — Alpha's children by its row
	code, body := get("/admin/folders/1/nodes")
	if code != 200 {
		t.Fatalf("the top: %d", code)
	}
	has("the top", body, "Alpha", "Delta", "/admin/folders/1/nodes/1/nodes")
	hasNot("the top", body, "Beta")

	// under Alpha: Beta; under Beta (three levels): Gamma, the breadcrumb
	// through Alpha
	code, body = get("/admin/folders/1/nodes/1/nodes")
	if code != 200 {
		t.Fatalf("under Alpha: %d", code)
	}
	has("under Alpha", body, "Beta")
	hasNot("under Alpha", body, "Delta", "Gamma")
	code, body = get("/admin/folders/1/nodes/2/nodes")
	if code != 200 {
		t.Fatalf("under Beta: %d %.300s", code, body)
	}
	has("under Beta", body, "Gamma", "Alpha", "/admin/folders/1/nodes/1/nodes")

	// a record at its address under its parent: its detail, its edit
	if code, body = get("/admin/folders/1/nodes/2/nodes/3"); code != 200 || !strings.Contains(body, "Gamma") {
		t.Errorf("Gamma's detail: %d", code)
	}
	if code, _ = get("/admin/folders/1/nodes/2/nodes/3/edit"); code != 200 {
		t.Errorf("Gamma's edit: %d", code)
	}

	// the links: of the ids of its parents, the record above last
	f, beta := folders.MustParseRecordID("1"), nodes.MustParseRecordID("2")
	if got := nodes.Info().ListingHref(f, beta); got != "/admin/folders/1/nodes/2/nodes" {
		t.Errorf("the listing under Beta: %s", got)
	}
	if got := nodes.Info().DetailingHref(3, f, beta); got != "/admin/folders/1/nodes/2/nodes/3" {
		t.Errorf("Gamma's detail: %s", got)
	}
	if got := nodes.Info().ListingHref(f); got != "/admin/folders/1/nodes" {
		t.Errorf("the top: %s", got)
	}

	// saved at its address under Beta
	mb := multipartestutils.NewMultipartBuilder().PageURL("/admin/folders/1/nodes/2/nodes").
		EventFunc(actions.Update).Query(presets.ParamID, "3").AddField("Title", "Gamma 2")
	w := httptest.NewRecorder()
	req := mb.BuildEventFuncRequest()
	b.ServeHTTP(w, req.WithContext(web.WithSkipFormSign(req.Context())))
	var g recNode
	db.First(&g, 3)
	if g.Title != "Gamma 2" {
		body := w.Body.String()
		i := strings.Index(body, "error")
		t.Errorf("saved under Beta: %q %s", g.Title, body[max(0, i-200):min(len(body), i+400)])
	}

	// a node under a folder it is not of (a path made by hand): refused,
	// nothing of it shown
	if code, body = get("/admin/folders/2/nodes/2/nodes"); code == 200 && strings.Contains(body, "Gamma") {
		t.Errorf("Beta's children under another folder: %d", code)
	}
	if code, body = get("/admin/folders/2/nodes/2/nodes/3"); code == 200 && strings.Contains(body, "Gamma") {
		t.Errorf("Gamma under another folder: %d", code)
	}

	// a node named under one it is not a child of — its path, its event —:
	// refused, the permissions of that one not borrowed
	if code, _ = get("/admin/folders/1/nodes/1/nodes/3"); code != http.StatusNotFound {
		t.Errorf("Gamma under Alpha (it is Beta's): %d", code)
	}
	if code, _ = get("/admin/folders/1/nodes/1/nodes/3/edit"); code != http.StatusNotFound {
		t.Errorf("Gamma's edit under Alpha: %d", code)
	}
	mb = multipartestutils.NewMultipartBuilder().PageURL("/admin/folders/1/nodes/1/nodes").
		EventFunc(actions.Update).Query(presets.ParamID, "3").AddField("Title", "stolen")
	w = httptest.NewRecorder()
	req = mb.BuildEventFuncRequest()
	b.ServeHTTP(w, req.WithContext(web.WithSkipFormSign(req.Context())))
	db.First(&g, 3)
	if g.Title == "stolen" {
		t.Error("Gamma saved under Alpha")
	}
	// its id in the body, another in the query: each checked
	mb = multipartestutils.NewMultipartBuilder().PageURL("/admin/folders/1/nodes/1/nodes").
		EventFunc(actions.Update).Query(presets.ParamID, "2").AddField(presets.ParamID, "3").AddField("Title", "stolen")
	w = httptest.NewRecorder()
	req = mb.BuildEventFuncRequest()
	b.ServeHTTP(w, req.WithContext(web.WithSkipFormSign(req.Context())))
	db.First(&g, 3)
	if g.Title == "stolen" {
		t.Error("Gamma saved under Alpha by its id in the body")
	}
	if code, _ = get("/admin/folders/1/nodes/1/nodes?selected_ids=2,3"); code != http.StatusNotFound {
		t.Errorf("Gamma selected under Alpha: %d", code)
	}

	// the folders: as they were
	if code, body = get("/admin/folders"); code != 200 || !strings.Contains(body, "/admin/folders/1") {
		t.Errorf("the folders: %d", code)
	}
}

// A rule refusing a record of a recursive model refuses what is under it,
// at any depth: under Alpha's child (Beta) as under Alpha.
func TestRecursiveAncestorDenied(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	db.AutoMigrate(&recFolder{}, &recNode{})
	u := func(i uint) *uint { return &i }
	db.Create(&recFolder{ID: 1, Name: "F"})
	for _, n := range []recNode{
		{ID: 1, FolderID: 1, Title: "Alpha"},
		{ID: 2, FolderID: 1, ParentID: u(1), Title: "Beta"},
		{ID: 3, FolderID: 1, ParentID: u(2), Title: "Gamma"},
	} {
		db.Create(&n)
	}
	b := presets.New(i18n.New()).URIPrefix("/admin").DataOperator(gorm2op.DataOperator(db))
	folders := b.Model(&recFolder{}).URIName("folders")
	nodes := presets.NewModelBuilder(b, &recNode{}, presets.ModelConfig().SetId("nodes")).URIName("nodes")
	folders.AddChild(nodes)
	nodes.Listing("Title")
	nodes.Editing("Title")
	nodes.Detailing("Title")
	nodes.Recursive(func(r *http.Request, parents model.IDSlice, id model.ID) (out []model.ID, err error) {
		var n recNode
		if err = db.First(&n, id.String()).Error; err != nil {
			return
		}
		for n.ParentID != nil {
			var up recNode
			if err = db.First(&up, *n.ParentID).Error; err != nil {
				return
			}
			n = up
			out = append([]model.ID{nodes.MustParseRecordID(fmt.Sprint(n.ID))}, out...)
		}
		return
	})
	b.Permission(perm.New().AllowAll())
	b.Build()
	f, alpha := folders.MustParseRecordID("1"), nodes.MustParseRecordID("1")
	res := nodes.Permissioner().Reader(httptest.NewRequest("GET", "/", nil), alpha, f).Resource()
	b.Permission(perm.New().Policies(
		perm.PolicyFor("u").WhoAre(perm.Allowed).ToDo(perm.Anything).On("*"),
		perm.PolicyFor("u").WhoAre(perm.Denied).ToDo(perm.Anything).On(res+"*"),
	).SubjectsFunc(func(*http.Request) []string { return []string{"u"} }))

	get := func(uri string) int {
		w := httptest.NewRecorder()
		b.ServeHTTP(w, httptest.NewRequest("GET", uri, nil))
		return w.Code
	}
	if code := get("/admin/folders/1/nodes/2/nodes/3"); code == http.StatusOK {
		t.Errorf("Gamma, under Alpha refused: %d (%s)", code, res)
	}
	if code := get("/admin/folders/1/nodes/2/nodes"); code == http.StatusOK {
		t.Errorf("the children of Beta, under Alpha refused: %d", code)
	}
}
