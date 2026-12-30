package integration

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/web/multipartestutils"
)

// The options of a field that are a function's, in the admin: those of the
// record as its form opens; asked by the page as the select does, those by what
// is in the form then; of a record that is not there, none.
func TestSchemaformDynamicOptions(t *testing.T) {
	handler, err := NewSchemaformSeededHandler()
	if err != nil {
		t.Fatal(err)
	}
	do := func(r *http.Request) string {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w.Body.String()
	}
	open := do(multipartestutils.NewMultipartBuilder().PageURL("/admin/"+SchemaformTripURI).
		EventFunc(actions.Edit).Query(presets.ParamID, "1").BuildEventFuncRequest())
	for _, want := range []string{`Salem`, actions.AskField, `vars.sfOpt_Options`} {
		if !strings.Contains(open, want) {
			t.Errorf("the form has no %s: %.3000s", want, open)
		}
	}
	ask := func(id, key string, form map[string]string) string {
		b := multipartestutils.NewMultipartBuilder().PageURL("/admin/"+SchemaformTripURI).
			EventFunc(actions.AskField).Query(presets.ParamFieldAsk, key)
		if id != "" {
			b.Query(presets.ParamID, id)
		}
		for k, v := range form {
			b.AddField(k, v)
		}
		out := do(b.BuildEventFuncRequest())
		var r struct {
			Data *struct {
				Items []struct{ Value, Title string }
				Error string
			}
		}
		if err := json.Unmarshal([]byte(out), &r); err != nil {
			return "not JSON: " + out
		}
		if strings.Contains(out, "v-select") {
			t.Error("the form sent with the answer")
		}
		if r.Data == nil {
			return "none"
		}
		var s []string
		for _, it := range r.Data.Items {
			s = append(s, it.Title)
		}
		return strings.Join(s, ",") + r.Data.Error
	}
	for name, c := range map[string]struct {
		id, key string
		form    map[string]string
		want    string
	}{
		"as it was":          {"1", "Options.city", map[string]string{"Options.state": "MA"}, "Boston,Salem"},
		"another state":      {"1", "Options.city", map[string]string{"Options.state": "ME"}, "Portland"},
		"no state":           {"1", "Options.city", map[string]string{"Options.state": ""}, ""},
		"a new record":       {"", "Options.city", map[string]string{"Options.state": "ME"}, "Portland"},
		"of a list":          {"1", "Options.stops[1].stopCity", map[string]string{"Options.stops[0].stopState": "MA", "Options.stops[1].stopState": "ME"}, "Portland"},
		"of no such field":   {"1", "Options.other", nil, "none"},
		"of no options":      {"1", "Options.state", nil, "none"},
		"of another's field": {"1", "OptionsX.city", nil, "none"},
	} {
		if got := ask(c.id, c.key, c.form); got != c.want {
			t.Errorf("%s: %q, not %q", name, got, c.want)
		}
	}
	if got := ask("99", "Options.city", map[string]string{"Options.state": "ME"}); strings.Contains(got, "Portland") {
		t.Errorf("a record that is not there: %s", got)
	}
}
