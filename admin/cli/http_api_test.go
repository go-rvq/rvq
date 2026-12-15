package cli

import (
	"bytes"
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"context"
	"net/http"
	"net/http/httptest"

	"github.com/go-rvq/rvq/cli"

	"github.com/go-rvq/rvq/web"
)

func TestHttpApiHelp(t *testing.T) {
	cmd := HttpApiCommand(Config{})
	if cmd.Help == nil {
		t.Fatal("command has no Help handler")
	}
	var buf bytes.Buffer
	if err := cmd.Help(&cli.CommandContext{Err: &buf}); err != nil {
		t.Fatal(err)
	}
	s := buf.String()
	for _, want := range []string{"login", "method", "uri", "body", "file:", "expectedResponse", "keys"} {
		if !strings.Contains(s, want) {
			t.Errorf("help text missing %q", want)
		}
	}
}

func TestStripHTML(t *testing.T) {
	in := `<div class="v-snackbar"><div class="v-snackbar__content">Post &amp; salvo</div></div>`
	if got := stripHTML(in); got != "Post & salvo" {
		t.Fatalf("stripHTML = %q, want %q", got, "Post & salvo")
	}
}

func TestProcessResponseLiftsAndRemovesFlash(t *testing.T) {
	body := `{
		"updatePortals": [
			{"name": "flash", "body": "<div><span>Saved successfully</span></div>"},
			{"name": "presets_ListingDialog", "body": "<div>list</div>"}
		]
	}`
	res := processResponse(200, []byte(body))

	if len(res.Flash) != 1 || res.Flash[0] != "Saved successfully" {
		t.Fatalf("flash = %#v, want [\"Saved successfully\"]", res.Flash)
	}

	resp, ok := res.Response.(map[string]any)
	if !ok {
		t.Fatalf("response is %T, want map", res.Response)
	}
	ups, _ := resp["updatePortals"].([]any)
	if len(ups) != 1 {
		t.Fatalf("updatePortals kept %d, want 1 (flash removed)", len(ups))
	}
	if name := ups[0].(map[string]any)["name"]; name != "presets_ListingDialog" {
		t.Fatalf("kept portal %v, want presets_ListingDialog", name)
	}
}

func TestProcessResponseOnlyFlashDropsPortalsKey(t *testing.T) {
	body := `{"updatePortals":[{"name":"flash","body":"<p>Done</p>"}]}`
	res := processResponse(200, []byte(body))
	resp := res.Response.(map[string]any)
	if _, ok := resp["updatePortals"]; ok {
		t.Fatalf("updatePortals should be removed when only flash was present")
	}
	if len(res.Flash) != 1 || res.Flash[0] != "Done" {
		t.Fatalf("flash = %#v, want [\"Done\"]", res.Flash)
	}
}

func TestFlattenJSON(t *testing.T) {
	var decoded any
	json.Unmarshal([]byte(`{
		"Config": {"TypeID": 2, "Enabled": true},
		"Tags": ["a", "b"],
		"Title": "Hello"
	}`), &decoded)

	values := url.Values{}
	var files []formFile
	flattenJSON("", decoded, values, &files)

	want := map[string]string{
		"Config.TypeID":  "2",
		"Config.Enabled": "true",
		"Tags[0]":        "a",
		"Tags[1]":        "b",
		"Title":          "Hello",
	}
	for k, v := range want {
		if got := values.Get(k); got != v {
			t.Errorf("field %q = %q, want %q", k, got, v)
		}
	}
	if len(files) != 0 {
		t.Errorf("unexpected files: %#v", files)
	}
}

func TestFlattenJSONFileKey(t *testing.T) {
	var decoded any
	json.Unmarshal([]byte(`{"Title":"x","file:Cover":"/tmp/pic.png","Config":{"file:Doc":"/tmp/d.pdf"}}`), &decoded)

	values := url.Values{}
	var files []formFile
	flattenJSON("", decoded, values, &files)

	if values.Get("Cover") != "" || values.Get("file:Cover") != "" {
		t.Errorf("file field must not appear as a form value: %#v", values)
	}
	want := map[string]string{"Cover": "/tmp/pic.png", "Config.Doc": "/tmp/d.pdf"}
	got := map[string]string{}
	for _, f := range files {
		got[f.Field] = f.Path
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("files = %#v, want %#v", got, want)
	}
}

func TestEncodeMultipartWritesFileFromDisk(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "pic.txt")
	if err := os.WriteFile(path, []byte("PNGDATA"), 0o600); err != nil {
		t.Fatal(err)
	}

	body, ct, err := encodeMultipart(url.Values{"Title": {"x"}}, []formFile{{Field: "Cover", Path: path}})
	if err != nil {
		t.Fatal(err)
	}
	if ct == "" {
		t.Fatal("empty content type")
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("source file must remain on disk: %v", err)
	}
	if !containsAll(string(body), `name="Title"`, `name="Cover"`, "pic.txt", "PNGDATA") {
		t.Fatalf("multipart body missing expected parts:\n%s", body)
	}
}

func TestParseSpecsMode(t *testing.T) {
	specs, array, err := parseSpecsMode([]byte(`[{"uri":"/a"},{"uri":"/b"}]`))
	if err != nil || !array || len(specs) != 2 {
		t.Fatalf("array parse: specs=%d array=%v err=%v", len(specs), array, err)
	}
	specs, array, err = parseSpecsMode([]byte(`{"uri":"/a","method":"POST","login":"admin"}`))
	if err != nil || array || len(specs) != 1 || specs[0].Method != "POST" || specs[0].account() != "admin" {
		t.Fatalf("object parse: specs=%d array=%v login=%q err=%v", len(specs), array, specs[0].account(), err)
	}
}

func strptr(s string) *string { return &s }
func intptr(i int) *int       { return &i }

func TestValidateResponseStatus(t *testing.T) {
	if err := validateResponse(&ExpectedResponse{Status: intptr(200)}, 200, nil); err != nil {
		t.Fatalf("status match should pass: %v", err)
	}
	if err := validateResponse(&ExpectedResponse{Status: intptr(200)}, 500, nil); err == nil {
		t.Fatal("status mismatch should fail")
	}
	if err := validateResponse(nil, 500, nil); err != nil {
		t.Fatalf("nil expected should always pass: %v", err)
	}
}

func TestValidateResponseBody(t *testing.T) {
	body := []byte("hello world")
	cases := []struct {
		name string
		m    BodyMatch
		ok   bool
	}{
		{"equal ok", BodyMatch{Equal: strptr("hello world")}, true},
		{"equal fail", BodyMatch{Equal: strptr("nope")}, false},
		{"contains ok", BodyMatch{Contains: strptr("lo wo")}, true},
		{"contains fail", BodyMatch{Contains: strptr("xyz")}, false},
		{"starts ok", BodyMatch{Starts: strptr("hello")}, true},
		{"starts fail", BodyMatch{Starts: strptr("world")}, false},
		{"ends ok", BodyMatch{Ends: strptr("world")}, true},
		{"ends fail", BodyMatch{Ends: strptr("hello")}, false},
	}
	for _, c := range cases {
		err := validateResponse(&ExpectedResponse{Body: &c.m}, 200, body)
		if (err == nil) != c.ok {
			t.Errorf("%s: err=%v want ok=%v", c.name, err, c.ok)
		}
	}
}

func TestValidateResponseKeys(t *testing.T) {
	body := []byte(`{"response":{"updatePortals":[]},"flash":[]}`)
	if err := validateResponse(&ExpectedResponse{Keys: []string{"flash", "response.updatePortals"}}, 200, body); err != nil {
		t.Fatalf("existing keys should pass: %v", err)
	}
	if err := validateResponse(&ExpectedResponse{Keys: []string{"response.missing"}}, 200, body); err == nil {
		t.Fatal("missing key should fail")
	}
	if err := validateResponse(&ExpectedResponse{Keys: []string{"x"}}, 200, []byte("not json")); err == nil {
		t.Fatal("non-JSON response with key check should fail")
	}
}

func TestExpectedResponseParsesFromSpec(t *testing.T) {
	specs, _, err := parseSpecsMode([]byte(`{"uri":"/a","expectedResponse":{"status":200,"body":{"contains":"ok"},"keys":["flash"]}}`))
	if err != nil || len(specs) != 1 {
		t.Fatalf("parse: %v", err)
	}
	exp := specs[0].ExpectedResponse
	if exp == nil || exp.Status == nil || *exp.Status != 200 {
		t.Fatalf("status not parsed: %#v", exp)
	}
	if exp.Body == nil || exp.Body.Contains == nil || *exp.Body.Contains != "ok" {
		t.Fatalf("body.contains not parsed: %#v", exp)
	}
	if len(exp.Keys) != 1 || exp.Keys[0] != "flash" {
		t.Fatalf("keys not parsed: %#v", exp.Keys)
	}
}

func TestRequestSpecAccountAlias(t *testing.T) {
	if got := (requestSpec{Login: "a"}).account(); got != "a" {
		t.Fatalf("login field: got %q", got)
	}
	if got := (requestSpec{User: "b"}).account(); got != "b" {
		t.Fatalf("user alias: got %q", got)
	}
	if got := (requestSpec{Login: "a", User: "b"}).account(); got != "a" {
		t.Fatalf("login should win over user: got %q", got)
	}
}

func containsAll(s string, subs ...string) bool {
	for _, sub := range subs {
		found := false
		for i := 0; i+len(sub) <= len(s); i++ {
			if s[i:i+len(sub)] == sub {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// The opt-out travels in the request record, so a spec file can carry it per
// request — and it defaults to OFF, which is to say the stamp is required.
func TestParseSpecsSkipFormSign(t *testing.T) {
	specs, _, err := parseSpecsMode([]byte(`{"uri":"/a","skipFormSign":true}`))
	if err != nil || len(specs) != 1 {
		t.Fatalf("parse: specs=%d err=%v", len(specs), err)
	}
	if !specs[0].SkipFormSign {
		t.Error("skipFormSign do JSON não chegou ao spec")
	}

	specs, _, err = parseSpecsMode([]byte(`[{"uri":"/a"},{"uri":"/b","skipFormSign":true}]`))
	if err != nil || len(specs) != 2 {
		t.Fatalf("parse: specs=%d err=%v", len(specs), err)
	}
	if specs[0].SkipFormSign {
		t.Error("sem o campo, o padrão devia ser exigir o stamp")
	}
	if !specs[1].SkipFormSign {
		t.Error("skipFormSign do segundo request não chegou")
	}
}

// And what it does is put the flag in the request's CONTEXT, which is where the
// admin reads it (web.SkipFormSign) — a network request can never set it.
func TestServeCarriesSkipFormSignInTheContext(t *testing.T) {
	for _, skip := range []bool{false, true} {
		var got, served bool

		cfg := Config{
			Handler: func(mux *http.ServeMux) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					got, served = web.SkipFormSign(r), true
					w.WriteHeader(http.StatusOK)
				})
			},
		}

		if _, err := Serve(context.Background(), cfg, Dispatch{
			Method:       http.MethodPost,
			URI:          "/admin/things",
			ContentType:  "application/json",
			RawBody:      []byte(`{}`),
			SkipFormSign: skip,
		}); err != nil {
			t.Fatal(err)
		}

		if !served {
			t.Fatal("o handler não foi chamado")
		}
		if got != skip {
			t.Errorf("web.SkipFormSign = %v, want %v", got, skip)
		}
	}
}

func TestRemoteURL(t *testing.T) {
	for _, c := range []struct{ base, uri, want string }{
		{"https://h.com/admin", "/content/posts?__execute_event__=x", "https://h.com/admin/content/posts?__execute_event__=x"},
		{"https://h.com/admin", "/admin/content/posts", "https://h.com/admin/content/posts"},
		{"https://h.com/admin/", "/admin/pages", "https://h.com/admin/pages"},
		{"https://h.com/admin", "/admin", "https://h.com/admin"},
		{"https://h.com/admin", "/administrators", "https://h.com/admin/administrators"},
		{"https://h.com", "pages", "https://h.com/pages"},
	} {
		got, err := remoteURL(c.base, c.uri)
		if err != nil {
			t.Fatal(err)
		}
		if got != c.want {
			t.Errorf("remoteURL(%q, %q) = %q, want %q", c.base, c.uri, got, c.want)
		}
	}
	if _, err := remoteURL("h.com/admin", "/x"); err == nil {
		t.Error("an address without scheme must be refused")
	}
}

func TestServeRemote(t *testing.T) {
	var auth, ct, path, title string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth, ct, path = r.Header.Get("Authorization"), r.Header.Get("Content-Type"), r.URL.RequestURI()
		// the save of a form: its JSON as it is
		var body struct{ Title string }
		_ = json.NewDecoder(r.Body).Decode(&body)
		title = body.Title
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"updatePortals":[{"name":"flash","body":"<b>Saved</b>"}]}`))
	}))
	defer srv.Close()

	res, err := Serve(context.Background(), Config{}, Dispatch{
		Method: http.MethodPost, URI: "/pages?__execute_event__=presets_Update",
		ContentType: "application/json", RawBody: []byte(`{"Title":"Oi"}`),
		Remote: srv.URL + "/admin", Token: "k3y",
	})
	if err != nil {
		t.Fatal(err)
	}
	if auth != "Bearer k3y" {
		t.Errorf("Authorization = %q", auth)
	}
	if ct != "application/json" || title != "Oi" {
		t.Errorf("body: Content-Type %q, Title %q", ct, title)
	}
	if path != "/admin/pages?__execute_event__=presets_Update" {
		t.Errorf("path = %q", path)
	}
	if res.Status != 200 || len(res.Flash) != 1 || res.Flash[0] != "Saved" {
		t.Errorf("result = %+v", res)
	}

	if _, err := Serve(context.Background(), Config{}, Dispatch{Method: "GET", URI: "/x", Remote: srv.URL, SkipFormSign: true}); err == nil {
		t.Error("skipFormSign must be refused remotely")
	}
}

func TestRemoteToken(t *testing.T) {
	f := filepath.Join(t.TempDir(), "key")
	os.WriteFile(f, []byte("  abc\n"), 0o600)
	if tok, err := remoteToken(f); err != nil || tok != "abc" {
		t.Errorf("remoteToken(file) = %q, %v", tok, err)
	}
	t.Setenv("HTTP_API_TOKEN", "env")
	if tok, err := remoteToken(""); err != nil || tok != "env" {
		t.Errorf("remoteToken(env) = %q, %v", tok, err)
	}
	t.Setenv("HTTP_API_TOKEN", "")
	if _, err := remoteToken(""); err == nil {
		t.Error("no key must be an error")
	}
}

func TestServeJoinsTheURIPrefix(t *testing.T) {
	for _, uri := range []string{"/content/posts?x=1", "/admin/content/posts?x=1"} {
		var got string
		cfg := Config{
			Handler: func(*http.ServeMux) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { got = r.URL.RequestURI() })
			},
			URIPrefix: func() string { return "/admin" },
		}
		if _, err := Serve(context.Background(), cfg, Dispatch{Method: "GET", URI: uri}); err != nil {
			t.Fatal(err)
		}
		if got != "/admin/content/posts?x=1" {
			t.Errorf("%s: served %q", uri, got)
		}
	}
}

func TestRemoteAsked(t *testing.T) {
	t.Setenv("HTTP_API_REMOTE", "")
	for args, want := range map[string]bool{
		"--remote https://h/admin /x": true,
		"-remote=https://h/admin /x":  true,
		"--user admin /x":             false,
		"--remote= /x":                false,
	} {
		if got := remoteAsked(strings.Fields(args)); got != want {
			t.Errorf("remoteAsked(%q) = %v", args, got)
		}
	}
	t.Setenv("HTTP_API_REMOTE", "https://h/admin")
	if !remoteAsked([]string{"/x"}) {
		t.Error("$HTTP_API_REMOTE asks a remote run")
	}
	if handled, _ := RunRemoteIfAsked([]string{"app", "serve"}); handled {
		t.Error("another command is not handled")
	}
}

// The save of a form goes as JSON (its files a multipart of the JSON and
// their parts); another event's body, flattened as before.
func TestPrepareBodyFormJSON(t *testing.T) {
	const update = "/admin/products?__execute_event__=presets_Update&id=1"
	raw := []byte(`{"Name": "P", "Amount": 12.50, "Items": {"$append": [{"Label": "x"}]}}`)
	body, ct, err := prepareBody("application/json", update, raw)
	if err != nil || ct != "application/json" || string(body) != string(raw) {
		t.Fatalf("as JSON: %s %q %v", ct, body, err)
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "pic.txt")
	if err = os.WriteFile(path, []byte("PNGDATA"), 0o600); err != nil {
		t.Fatal(err)
	}
	body, ct, err = prepareBody("application/json", update,
		[]byte(`{"Name": "P", "Amount": 12.50, "Items": [{"file:Doc": "`+path+`"}]}`))
	if err != nil || !strings.HasPrefix(ct, "multipart/form-data") {
		t.Fatalf("with a file: %s %v", ct, err)
	}
	if !containsAll(string(body), `name="__json"`, `"Doc":{"$file":"file1"}`, `"Amount":12.50`, `name="file1"`, "pic.txt", "PNGDATA") {
		t.Fatalf("multipart body:\n%s", body)
	}

	// another event: flattened
	body, ct, err = prepareBody("application/json", "/admin/products?__execute_event__=presets_DoAction", []byte(`{"Name": "P"}`))
	if err != nil || !strings.HasPrefix(ct, "multipart/form-data") || !containsAll(string(body), `name="Name"`) {
		t.Fatalf("another event: %s %v\n%s", ct, err, body)
	}
}

// The requests of the events of a form's JSON ask for JSON.
func TestServeAsksFormJSON(t *testing.T) {
	var accept, ct string
	cfg := Config{Handler: func(*http.ServeMux) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			accept, ct = r.Header.Get("Accept"), r.Header.Get("Content-Type")
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"data": {"id": "1"}}`))
		})
	}}
	if _, err := Serve(context.Background(), cfg, Dispatch{Method: http.MethodPost, ContentType: "application/json",
		URI: "/admin/products?__execute_event__=presets_Update&id=1", RawBody: []byte(`{"Name": "P"}`)}); err != nil {
		t.Fatal(err)
	}
	if accept != "application/json" || ct != "application/json" {
		t.Errorf("update: accept %q, content type %q", accept, ct)
	}
	if _, err := Serve(context.Background(), cfg, Dispatch{Method: http.MethodPost,
		URI: "/admin/products?__execute_event__=presets_DoAction"}); err != nil {
		t.Fatal(err)
	}
	if accept != "" {
		t.Errorf("another event: accept %q", accept)
	}
}
