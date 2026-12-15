package listeditor

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/actions"
	. "github.com/go-rvq/rvq/admin/presets/integration"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/i18n"
	"gorm.io/gorm"
)

// The form of a record as JSON (go-rvq/rvq#40): FormValuesOf writes what the
// list editor posts — the items the JSON keeps at their place in the record,
// the new after them, the record's it drops removed —, and a save of JSON is
// the save of the form.

func jsonApp(t *testing.T) (*presets.Builder, *gorm.DB) {
	t.Helper()
	db, err := NewDB()
	if err != nil {
		t.Fatal(err)
	}
	if err = db.Create(&Product{ID: 1, Name: "P1", Items: []*Item{
		{ID: 1, ProductID: 1, Label: "A", Pos: 0},
		{ID: 2, ProductID: 1, Label: "B", Pos: 1},
	}}).Error; err != nil {
		t.Fatal(err)
	}
	return NewApp(db), db
}

func productOf(t *testing.T, app *presets.Builder, id string) any {
	t.Helper()
	mb := app.GetModel(&Product{})
	mid, err := mb.ParseRecordID(id)
	if err != nil {
		t.Fatal(err)
	}
	obj := mb.NewModel()
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	if err = mb.Editing().Fetcher(obj, mid, &web.EventContext{R: r}); err != nil {
		t.Fatal(err)
	}
	return obj
}

func decodeJSON(t *testing.T, s string) map[string]any {
	t.Helper()
	v, err := presets.DecodeFormJSON([]byte(s))
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestFormValuesOf(t *testing.T) {
	app, _ := jsonApp(t)
	mb := app.GetModel(&Product{})
	fb := &mb.Editing().FieldsBuilder

	// the list's order, its items' places; the flags as they come
	conv, err := presets.FormValuesOf(fb, decodeJSON(t,
		`{"__formSign": "s", "Name": "P2", "Items": [{"ID": 2, "Label": "B2"}, {"Label": "C", "__new": true}, {"ID": 1, "__deleted": true}]}`))
	if err != nil {
		t.Fatal(err)
	}
	want := url.Values{
		"__formSign":         {"s"},
		"Name":               {"P2"},
		"Items.__present":    {"1"},
		"Items[0].ID":        {"2"},
		"Items[0].Label":     {"B2"},
		"Items[0].__index":   {"0"},
		"Items[0].__pos":     {"0"},
		"Items[1].Label":     {"C"},
		"Items[1].__new":     {"true"},
		"Items[1].__index":   {"1"},
		"Items[1].__pos":     {"1"},
		"Items[2].ID":        {"1"},
		"Items[2].__deleted": {"true"},
		"Items[2].__index":   {"2"},
		"Items[2].__pos":     {"2"},
	}
	if !reflect.DeepEqual(conv.Values, want) {
		t.Errorf("values:\n got %v\nwant %v", conv.Values, want)
	}

	// [] and null: the list present and empty (its items removed)
	for _, empty := range []string{`{"Items": []}`, `{"Items": null}`} {
		conv, err = presets.FormValuesOf(fb, decodeJSON(t, empty))
		if err != nil || !reflect.DeepEqual(conv.Values, url.Values{"Items.__present": {"1"}}) {
			t.Errorf("%s: %v %v", empty, conv, err)
		}
	}

	// names not of the form: an error, with all of them
	_, err = presets.FormValuesOf(fb, decodeJSON(t, `{"Name": "N", "Bogus": 1, "Items": [{"Label": "x", "Pos": 2}]}`))
	var unknown *presets.FormJSONUnknownError
	if !errors.As(err, &unknown) || !reflect.DeepEqual(unknown.Names, []string{"Bogus", "Items[0].Pos"}) {
		t.Errorf("unknown: %v", err)
	}
	// a value its field does not take
	if _, err = presets.FormValuesOf(fb, decodeJSON(t, `{"Name": {"a": 1}}`)); err == nil || !strings.Contains(err.Error(), "Name: ") {
		t.Errorf("an object for a text: %v", err)
	}
	if _, err = presets.FormValuesOf(fb, decodeJSON(t, `{"Items": {"Label": "x"}}`)); err == nil || !strings.Contains(err.Error(), "Items: ") {
		t.Errorf("an object for a list: %v", err)
	}

	// files: by the parts they refer to
	conv, err = presets.FormValuesOf(fb, decodeJSON(t, `{"Name": {"$file": ["a", "b"]}}`))
	if err != nil || !reflect.DeepEqual(conv.Files, map[string][]presets.FormFileRef{"Name": {{Part: "a"}, {Part: "b"}}}) {
		t.Errorf("files: %v %v", conv, err)
	}
}

// postJSON posts body to the event of the products' address, as JSON; the
// answer and its data (FormJSONResponse).
func postJSON(t *testing.T, app *presets.Builder, event, id string, body any) (int, presets.FormJSONResponse) {
	t.Helper()
	data, _ := json.Marshal(body)
	q := url.Values{web.EventFuncIDName: {event}}
	if id != "" {
		q.Set(presets.ParamID, id)
	}
	r := httptest.NewRequest(http.MethodPost, "/admin/products?"+q.Encode(), bytes.NewReader(data))
	r.Header.Set("Content-Type", "application/json")
	return serveJSON(t, app, r)
}

func serveJSON(t *testing.T, app *presets.Builder, r *http.Request) (int, presets.FormJSONResponse) {
	t.Helper()
	w := httptest.NewRecorder()
	app.ServeHTTP(w, r)
	var er struct {
		Data presets.FormJSONResponse `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &er); err != nil {
		t.Fatalf("not JSON (%d): %s", w.Code, w.Body.String())
	}
	return w.Code, er.Data
}

func TestFormJSONSave(t *testing.T) {
	app, db := jsonApp(t)

	// the stamp of its edit, asked as JSON
	r := httptest.NewRequest(http.MethodPost, "/admin/products?"+url.Values{web.EventFuncIDName: {actions.Edit},
		presets.ParamID: {"1"}}.Encode(), nil)
	r.Header.Set("Accept", "application/json")
	code, edit := serveJSON(t, app, r)
	if code != http.StatusOK || edit.ID != "1" || edit.Stamp == "" {
		t.Fatalf("edit: %d %+v", code, edit)
	}

	// the edit: B changed and first, C new, A removed
	code, out := postJSON(t, app, actions.Update, "1", map[string]any{
		presets.RecordStampFormKey: edit.Stamp,
		"Name":                     "P2",
		"Items": []any{map[string]any{"ID": 2, "Label": "B2"}, map[string]any{"Label": "C", "__new": true},
			map[string]any{"ID": 1, "Label": "A", "__deleted": true}},
	})
	if code != http.StatusOK || out.ID != "1" || out.Stamp == "" {
		t.Fatalf("update: %d %+v", code, out)
	}
	var p Product
	db.Preload("Items", func(db *gorm.DB) *gorm.DB { return db.Order("id") }).First(&p, 1)
	if p.Name != "P2" || len(p.Items) != 2 || p.Items[0].ID != 2 || p.Items[0].Label != "B2" || p.Items[1].Label != "C" {
		t.Fatalf("saved: %+v %+v", p, p.Items)
	}

	// an empty list: present, its items removed
	code, out = postJSON(t, app, actions.Update, "1", map[string]any{presets.RecordStampFormKey: out.Stamp, "Items": []any{}})
	if code != http.StatusOK {
		t.Fatalf("empty list: %d %+v", code, out)
	}
	var left int64
	db.Model(&Item{}).Where("product_id = ?", 1).Count(&left)
	if left != 0 {
		t.Errorf("empty list: %d items left", left)
	}

	// without the stamp: refused
	if code, out = postJSON(t, app, actions.Update, "1", map[string]any{"Name": "P3"}); code == http.StatusOK {
		t.Errorf("no stamp: %d %+v", code, out)
	}

	// what the validation refuses: 422, under its key
	code, out = postJSON(t, app, actions.Update, "1", map[string]any{presets.RecordStampFormKey: out.Stamp, "Name": ""})
	if code != http.StatusUnprocessableEntity {
		t.Errorf("invalid: %d %+v", code, out)
	}

	// a name not of the form: 400, nothing written
	code, out = postJSON(t, app, actions.Create, "", map[string]any{"Name": "N", "Bogus": 1})
	if code != http.StatusBadRequest || !reflect.DeepEqual(out.Unknown, []string{"Bogus"}) {
		t.Errorf("unknown: %d %+v", code, out)
	}

	// a new one, with its items
	code, out = postJSON(t, app, actions.Create, "", map[string]any{"Name": "N", "Items": []any{map[string]any{"Label": "x", "__new": true}}})
	if code != http.StatusOK || out.ID == "" || out.ID == "1" {
		t.Fatalf("create: %d %+v", code, out)
	}
	var n Product
	db.Preload("Items").First(&n, "name = ?", "N")
	if len(n.Items) != 1 || n.Items[0].Label != "x" {
		t.Errorf("created: %+v %+v", n, n.Items)
	}
}

// multipartJSON is a multipart request of the form's JSON and its parts.
func multipartJSON(t *testing.T, event string, body string, parts map[string]string) *http.Request {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	_ = mw.WriteField(presets.FormJSONPartName, body)
	for name, content := range parts {
		fw, err := mw.CreateFormFile(name, name+".txt")
		if err != nil {
			t.Fatal(err)
		}
		_, _ = fw.Write([]byte(content))
	}
	mw.Close()
	r := httptest.NewRequest(http.MethodPost, "/admin/products?"+url.Values{web.EventFuncIDName: {event}}.Encode(), &buf)
	r.Header.Set("Content-Type", mw.FormDataContentType())
	return r
}

func TestFormJSONFiles(t *testing.T) {
	app, _ := jsonApp(t)

	// a part no field refers to: 400
	code, out := serveJSON(t, app, multipartJSON(t, actions.Create, `{"Name": "N"}`, map[string]string{"loose": "x"}))
	if code != http.StatusBadRequest || !strings.Contains(strings.Join(out.Global, " "), "loose") {
		t.Errorf("an orphan part: %d %+v", code, out)
	}
	// a reference to a part not sent: 400, under its field
	code, out = serveJSON(t, app, multipartJSON(t, actions.Create, `{"Name": {"$file": "gone"}}`, nil))
	if code != http.StatusBadRequest || len(out.Errors["Name"]) == 0 {
		t.Errorf("a part not sent: %d %+v", code, out)
	}
	// the JSON of a multipart request alone: the save of the form
	code, out = serveJSON(t, app, multipartJSON(t, actions.Create, `{"Name": "M"}`, nil))
	if code != http.StatusOK || out.ID == "" {
		t.Errorf("multipart: %d %+v", code, out)
	}
}

type jsonAddress struct {
	City   string
	Street string
}

type jsonCustomer struct {
	ID      uint
	Name    string
	Address *jsonAddress `gorm:"-"`
	Tags    []string     `gorm:"-"`
	Type    *jsonAddress `gorm:"-"`
	TypeID  uint
}

// A nested struct, a list of values, a field submitted under another key.
func TestFormValuesOfNested(t *testing.T) {
	p := presets.New(i18n.New())
	mb := p.Model(&jsonCustomer{})
	addr := presets.NewModelBuilder(p, &jsonAddress{})
	aed := addr.Editing("City", "Street")
	ed := mb.Editing("Name", "Address", "Tags", "Type")
	ed.Field("Address").Nested(presets.NestedStruct(addr, &aed.FieldsBuilder))
	ed.Field("Type").FormKeySuffixes("ID")

	conv, err := presets.FormValuesOf(&ed.FieldsBuilder, decodeJSON(t,
		`{"Name": "Ana", "Address": {"City": "Viçosa"}, "Tags": ["a", "b"], "Type": 2.50}`))
	if err != nil {
		t.Fatal(err)
	}
	want := url.Values{
		"Name":         {"Ana"},
		"Address.City": {"Viçosa"},
		"Tags[0]":      {"a"},
		"Tags[1]":      {"b"},
		"TypeID":       {"2.50"},
	}
	if !reflect.DeepEqual(conv.Values, want) {
		t.Errorf("got %v", conv.Values)
	}
	// under its other key too; an empty list carried, empty; null, empty
	conv, err = presets.FormValuesOf(&ed.FieldsBuilder, decodeJSON(t, `{"TypeID": 3, "Tags": null, "Name": null}`))
	if err != nil || conv.Values.Get("TypeID") != "3" || conv.Values["Tags"] == nil || len(conv.Values["Tags"]) != 0 ||
		conv.Values.Get("Name") != "" {
		t.Errorf("got %v %v", conv, err)
	}
	// a name of no field of the nested
	if _, err = presets.FormValuesOf(&ed.FieldsBuilder, decodeJSON(t, `{"Address": {"Zip": 1}}`)); err == nil ||
		!strings.Contains(err.Error(), "Address.Zip") {
		t.Errorf("unknown nested: %v", err)
	}
}

// The New filled in: its form drawn by the values of its address; a JSON the
// form does not take, the New empty; the opener's call.
func TestNewValues(t *testing.T) {
	app, _ := jsonApp(t)
	mb := app.GetModel(&Product{})

	open := func(values string) string {
		q := url.Values{web.EventFuncIDName: {actions.New}, presets.ParamNewValues: {values}}
		r := httptest.NewRequest(http.MethodPost, "/admin/products?"+q.Encode(), nil)
		w := httptest.NewRecorder()
		app.ServeHTTP(w, r)
		return w.Body.String()
	}
	body := open(`{"Name": "Prefilled", "Items": [{"Label": "first row", "__new": true}]}`)
	for _, want := range []string{"Prefilled", "first row"} {
		if !strings.Contains(body, want) {
			t.Errorf("the New without %q", want)
		}
	}
	if strings.Contains(body, presets.ParamNewValues) {
		t.Error("the New's own calls carry its values")
	}
	if body = open(`{"Name": "Prefilled", "Bogus": 1}`); strings.Contains(body, "Prefilled") {
		t.Error("a JSON the form does not take: filled in")
	}

	// its portal in a form of its own
	if portal := h.MustString(presets.NewForm(mb).Portal("p1").PortalComponent(), context.Background()); !strings.Contains(portal, "go-plaid-scope") ||
		!strings.Contains(portal, `name='p1'`) || !strings.Contains(portal, ":form") {
		t.Errorf("the portal: %s", portal)
	}
	js := presets.NewForm(mb).Values(map[string]any{"Name": "Ana"}).Portal("p1").OnSave("done($ID$)").Go()
	for _, want := range []string{actions.New, presets.ParamNewValues, `\"Name\":\"Ana\"`, "p1", presets.ParamPostChangeCallback} {
		if !strings.Contains(js, want) {
			t.Errorf("the opener without %q: %s", want, js)
		}
	}
}

// A patch of a list editor's items: new ones before and after the record's,
// one changed and one removed by its key; the others as they are.
func TestFormJSONPatch(t *testing.T) {
	app, db := jsonApp(t)
	mb := app.GetModel(&Product{})
	fb := &mb.Editing().FieldsBuilder

	conv, err := presets.FormValuesOf(fb, decodeJSON(t, `{"Items": {
		"$prepend": [{"Label": "S"}], "$append": [{"Label": "E"}],
		"$update": [{"ID": 2, "Label": "B2"}], "$remove": [1]}}`))
	if err != nil {
		t.Fatal(err)
	}
	want := url.Values{
		"Items.__present":    {"1"},
		"Items.__patch":      {"1"},
		"Items[0].Label":     {"S"},
		"Items[0].__new":     {"true"},
		"Items[0].__at":      {"start"},
		"Items[0].__index":   {"0"},
		"Items[1].Label":     {"E"},
		"Items[1].__new":     {"true"},
		"Items[1].__at":      {"end"},
		"Items[1].__index":   {"1"},
		"Items[2].ID":        {"2"},
		"Items[2].Label":     {"B2"},
		"Items[2].__index":   {"2"},
		"Items[3].ID":        {"1"},
		"Items[3].__deleted": {"true"},
		"Items[3].__index":   {"3"},
	}
	if !reflect.DeepEqual(conv.Values, want) {
		t.Errorf("values:\n got %v\nwant %v", conv.Values, want)
	}

	for js, msg := range map[string]string{
		`{"Items": {"$swap": []}}`: "not an operator",
		`{"Items": {}}`:            "expected a list",
		`{"Items": {"$append": [{"ID": 3, "Label": "x"}]}}`:                 "a new item has no key",
		`{"Items": {"$update": [{"Label": "x"}]}}`:                          "has its key",
		`{"Items": {"$update": [{"ID": 1, "Label": "x"}], "$remove": [1]}}`: "updated and removed",
		`{"Items": {"$remove": [{"ID": 1, "Label": "x"}]}}`:                 "the fields of its key",
	} {
		if _, err = presets.FormValuesOf(fb, decodeJSON(t, js)); err == nil || !strings.Contains(err.Error(), msg) {
			t.Errorf("%s: %v, want %q", js, err, msg)
		}
	}

	// saved: S, B (changed), E; A removed
	r := httptest.NewRequest(http.MethodPost, "/admin/products?"+url.Values{web.EventFuncIDName: {actions.Edit},
		presets.ParamID: {"1"}}.Encode(), nil)
	r.Header.Set("Accept", "application/json")
	_, edit := serveJSON(t, app, r)
	code, out := postJSON(t, app, actions.Update, "1", map[string]any{
		presets.RecordStampFormKey: edit.Stamp,
		"Items": map[string]any{
			"$prepend": []any{map[string]any{"Label": "S"}},
			"$append":  []any{map[string]any{"Label": "E"}},
			"$update":  []any{map[string]any{"ID": 2, "Label": "B2"}},
			"$remove":  []any{1},
		},
	})
	if code != http.StatusOK {
		t.Fatalf("patch: %d %+v", code, out)
	}
	var items []Item
	db.Where("product_id = ?", 1).Order("id").Find(&items)
	var labels []string
	for _, it := range items {
		labels = append(labels, it.Label)
	}
	if want := []string{"B2", "S", "E"}; !reflect.DeepEqual(labels, want) {
		t.Errorf("items: %v, want %v", labels, want)
	}

	// a patch with only an append: the others as they are
	_, edit = serveJSON(t, app, r.Clone(r.Context()))
	code, out = postJSON(t, app, actions.Update, "1", map[string]any{
		presets.RecordStampFormKey: edit.Stamp,
		"Items":                    map[string]any{"$append": []any{map[string]any{"Label": "F"}}},
	})
	if code != http.StatusOK {
		t.Fatalf("append: %d %+v", code, out)
	}
	labels = nil
	items = nil
	db.Where("product_id = ?", 1).Order("id").Find(&items)
	for _, it := range items {
		labels = append(labels, it.Label)
	}
	if want := []string{"B2", "S", "E", "F"}; !reflect.DeepEqual(labels, want) {
		t.Errorf("after the append: %v, want %v", labels, want)
	}
}

// The New opened from a listing with a search: the text searched in the
// field NewFromKeyword names.
func TestNewFromKeyword(t *testing.T) {
	app, _ := jsonApp(t)
	page := func() string {
		r := httptest.NewRequest(http.MethodGet, "/admin/products?keyword=Zed", nil)
		w := httptest.NewRecorder()
		app.ServeHTTP(w, r)
		return w.Body.String()
	}
	if strings.Contains(page(), presets.ParamNewValues) {
		t.Error("filled in with no NewFromKeyword")
	}
	app.GetModel(&Product{}).Listing().NewFromKeyword("Name")
	body := page()
	// the text typed in its search box (kept in vars), else the address'
	if !strings.Contains(body, "presetsListingSearch") {
		t.Error("the search box keeps nothing of what is typed")
	}
	if !strings.Contains(body, presets.ParamNewValues) || !strings.Contains(body, "Zed") {
		i := strings.Index(body, "presets_New")
		t.Errorf("the New without the text searched: %s", body[max(0, i-200):min(len(body), i+400)])
	}
}

// patched runs the form of Product over p — the JSON js as its values —
// and gives the labels of its items in their order.
func patched(t *testing.T, app *presets.Builder, p *Product, js string) []string {
	t.Helper()
	mb := app.GetModel(&Product{})
	conv, err := presets.FormValuesOf(&mb.Editing().FieldsBuilder, decodeJSON(t, js))
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodPost, "/", nil)
	r.Form, r.PostForm = conv.Values, conv.Values
	r.MultipartForm = &multipart.Form{Value: conv.Values}
	if vErr := mb.Editing().Unmarshal(&presets.FieldsSetterOptions{SkipPermVerify: true}, p, mb.Info(), false,
		&web.EventContext{R: r}); vErr.HaveErrors() {
		t.Fatalf("%s: %v", js, vErr.Error())
	}
	var labels []string
	for _, it := range p.Items {
		labels = append(labels, it.Label)
	}
	return labels
}

// The order a patch ends with — its moves too —, on the record's list.
func TestFormJSONPatchOrder(t *testing.T) {
	app, _ := jsonApp(t)
	record := func() *Product {
		return &Product{ID: 1, Name: "P1", Items: []*Item{
			{ID: 1, ProductID: 1, Label: "A"}, {ID: 2, ProductID: 1, Label: "B"}, {ID: 3, ProductID: 1, Label: "C"},
		}}
	}
	for js, want := range map[string][]string{
		`{"Items": {"$prepend": [{"Label": "S1"}, {"Label": "S2"}], "$append": [{"Label": "E"}], "$update": [{"ID": 2, "Label": "B2"}]}}`: {"S1", "S2", "A", "B2", "C", "E"},
		`{"Items": {"$move": [{"ID": 3, "to": "start"}]}}`:                                                                  {"C", "A", "B"},
		`{"Items": {"$move": [{"ID": 1, "to": "end"}]}}`:                                                                    {"B", "C", "A"},
		`{"Items": {"$move": [{"ID": 1, "after": 2}]}}`:                                                                     {"B", "A", "C"},
		`{"Items": {"$move": [{"ID": 3, "before": 1}, {"ID": 2, "before": 3}]}}`:                                            {"B", "C", "A"},
		`{"Items": {"$update": [{"ID": 3, "Label": "C2"}], "$move": [{"ID": 3, "after": 1}], "$append": [{"Label": "E"}]}}`: {"A", "C2", "B", "E"},
	} {
		if got := patched(t, app, record(), js); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %v, want %v", js, got, want)
		}
	}

	mb := app.GetModel(&Product{})
	for js, msg := range map[string]string{
		`{"Items": {"$move": [{"ID": 1}]}}`:                                        `one of "to", "after", "before"`,
		`{"Items": {"$move": [{"ID": 1, "to": "middle"}]}}`:                        `"start" or "end"`,
		`{"Items": {"$move": [{"ID": 1, "after": 1}]}}`:                            "moved by itself",
		`{"Items": {"$move": [{"ID": 1, "to": "end"}, {"ID": 1, "to": "start"}]}}`: "moved twice",
		`{"Items": {"$remove": [1], "$move": [{"ID": 1, "to": "end"}]}}`:           "removed and moved",
	} {
		if _, err := presets.FormValuesOf(&mb.Editing().FieldsBuilder, decodeJSON(t, js)); err == nil || !strings.Contains(err.Error(), msg) {
			t.Errorf("%s: %v, want %q", js, err, msg)
		}
	}
}

// An embedded file: its name, type and data; refused, a name with a path,
// data not base64.
func TestFormJSONEmbeddedFile(t *testing.T) {
	app, _ := jsonApp(t)
	fb := &app.GetModel(&Product{}).Editing().FieldsBuilder
	conv, err := presets.FormValuesOf(fb, decodeJSON(t,
		`{"Name": {"$file": [{"name": "a.txt", "type": "text/plain", "data": "b2xh"}, "part1"]}}`))
	if err != nil {
		t.Fatal(err)
	}
	want := []presets.FormFileRef{{Name: "a.txt", Type: "text/plain", Data: []byte("ola")}, {Part: "part1"}}
	if !reflect.DeepEqual(conv.Files["Name"], want) {
		t.Errorf("files: %+v", conv.Files)
	}
	for js, msg := range map[string]string{
		`{"Name": {"$file": {"name": "../x", "data": "b2xh"}}}`: "no path",
		`{"Name": {"$file": {"name": "x", "data": "@@"}}}`:      "not base64",
		`{"Name": {"$file": {"name": "x", "size": 1}}}`:         "not of an embedded file",
	} {
		if _, err = presets.FormValuesOf(fb, decodeJSON(t, js)); err == nil || !strings.Contains(err.Error(), msg) {
			t.Errorf("%s: %v, want %q", js, err, msg)
		}
	}
}

// More moves than ListEditorMaxMoves: refused.
func TestFormJSONPatchMaxMoves(t *testing.T) {
	app, _ := jsonApp(t)
	var moves []any
	for i := 0; i <= presets.ListEditorMaxMoves; i++ {
		moves = append(moves, map[string]any{"ID": i + 1, "to": "end"})
	}
	_, err := presets.FormValuesOf(&app.GetModel(&Product{}).Editing().FieldsBuilder,
		map[string]any{"Items": map[string]any{"$move": moves}})
	if err == nil || !strings.Contains(err.Error(), "more than") {
		t.Errorf("moves over the limit: %v", err)
	}
}

// The listing of a dialog drawn again by a search: its bar with the host of
// its New around it (its own scope: a portal drawn apart reaches none of the
// content's), the New opened with the text searched.
func TestUpdateListingDialogNewHost(t *testing.T) {
	app, _ := jsonApp(t)
	app.GetModel(&Product{}).Listing().NewFromKeyword("Name")
	q := url.Values{web.EventFuncIDName: {actions.UpdateListingDialog}, "keyword": {"Zed"}, presets.ParamPortalID: {"_p1"}}
	r := httptest.NewRequest(http.MethodPost, "/admin/products?"+q.Encode(), nil)
	w := httptest.NewRecorder()
	app.ServeHTTP(w, r)
	body := w.Body.String()
	for _, want := range []string{presets.ListingNewScope, presets.ParamNewValues, "Zed"} {
		if !strings.Contains(body, want) {
			t.Errorf("the bar drawn again without %q", want)
		}
	}
}
