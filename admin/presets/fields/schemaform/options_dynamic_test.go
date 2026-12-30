//go:build !formscore

package schemaform

import (
	"encoding/json"
	"html"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/web"
)

// Options of a function of the record (its fields, those of the record above),
// in a record, a list, a choice; of numbers; of none.
const dynOptionsSchema = `
class listLayout { n? int }
const cities = {
	MA: (;bos="Boston", sal="Salem"),
	ME: (;por="Portland"),
}
class Trip {
	state? str
	[options=(this, parents) => cities[this.state ?? parents[0].self.state]]
	city? str
}
export class default {
	[options=(;MA="Massachusetts", ME="Maine")]
	state? str
	[options=(this, parents) => this.state ? cities[this.state] : nil]
	city? str
	[options=(this) => this.state == "MA" ? [[1, "One"], [2, "Two"]] : [[3, "Three"]]]
	rooms? int
	trip Trip
	links []Trip
	how? Trip | listLayout
}
`

func dynOptionsForm(t *testing.T) (*Builder, *Schema) {
	t.Helper()
	b := New()
	s, err := b.Parse(dynOptionsSchema)
	if err != nil {
		t.Fatal(err)
	}
	return b, s
}

func dynOptionsData() map[string]any {
	return map[string]any{"state": "MA", "city": "bos", "rooms": 1,
		"trip":  map[string]any{"state": "ME", "city": "por"},
		"links": []any{map[string]any{"city": "sal"}, map[string]any{"state": "ME", "city": "por"}},
		"how":   map[string]any{"Trip": map[string]any{"city": "sal"}}}
}

func dynOptionsHTML(ctx *web.EventContext, c h.HTMLComponent) string {
	return html.UnescapeString(h.MustString(c, web.ContextWithEventContext(ctx.R.Context(), ctx)))
}

// Shown — whole, one by one, in a comparison — by the label of the value.
func TestDynamicOptionsShown(t *testing.T) {
	b, s := dynOptionsForm(t)
	ctx := &web.EventContext{R: httptest.NewRequest("GET", "/", nil)}
	out := dynOptionsHTML(ctx, b.DetailComponent(ctx, s, dynOptionsData()))
	for label, n := range map[string]int{"Boston": 1, "One": 1, "Portland": 2, "Salem": 2} {
		if got := strings.Count(out, ">"+label+"<"); got != n {
			t.Errorf("%s %d times, not %d: %s", label, got, n, out)
		}
	}
	root := b.PathNode(ctx, s, dynOptionsData())
	for path, label := range map[string]string{"city": "Boston", "rooms": "One", "trip.city": "Portland", "how.Trip.city": "Salem"} {
		n := root.At(path)
		if n == nil {
			t.Errorf("%s: no node", path)
			continue
		}
		if out := dynOptionsHTML(ctx, n.Detail()); !strings.Contains(out, ">"+label+"<") {
			t.Errorf("%s: shown %s", path, out)
		}
	}
}

// Put back: the select of its values by the record, and only one of them read.
func TestDynamicOptionsRevert(t *testing.T) {
	b, s := dynOptionsForm(t)
	ctx := &web.EventContext{R: httptest.NewRequest("GET", "/", nil)}
	root := b.PathNode(ctx, s, dynOptionsData())
	for path, c := range map[string]struct {
		item    string
		good    any
		refused any
	}{
		"city":          {`{"title":"Salem","value":"sal"}`, "sal", "por"},
		"rooms":         {`{"title":"Two","value":2}`, 2, 3},
		"trip.city":     {`{"title":"Portland","value":"por"}`, "por", "bos"},
		"how.Trip.city": {`{"title":"Boston","value":"bos"}`, "bos", "por"},
	} {
		n := root.At(path)
		if out := dynOptionsHTML(ctx, n.Editor("field.value")); !strings.Contains(out, "<v-select") || !strings.Contains(out, c.item) {
			t.Errorf("%s: its input %s", path, out)
		}
		if v, err := n.Read(c.good); err != nil || v == nil {
			t.Errorf("%s: %v refused: %v", path, c.good, err)
		}
		if _, err := n.Read(c.refused); err == nil {
			t.Errorf("%s: %v taken", path, c.refused)
		}
	}
}

// The form begins with the options by its values; asked again, those by what
// is posted; saved, only one of them, the message naming them.
func TestDynamicOptionsForm(t *testing.T) {
	b, s := dynOptionsForm(t)
	ctx := &web.EventContext{R: httptest.NewRequest("GET", "/", nil)}
	field := &presets.FieldContext{Name: "Value", FormKey: "Value", EventContext: ctx, ValueOverride: dynOptionsData(), Mode: presets.FieldModeStack{presets.EDIT}}
	out := strings.ReplaceAll(dynOptionsHTML(ctx, b.ComponentFunc(s)(field, ctx)), `\"`, `"`)
	for _, want := range []string{`"Value.city":[{"title":"Boston","value":"bos"}`, `"Value.links[1].city":[{"title":"Portland"`, `"Value.how.Trip.city":[{"title":"Boston"`,
		`(vars.sfOpt_Value || {})["Value" + ".city"] || []`, `"[" + itemIndex + "]"`} {
		if !strings.Contains(out, want) {
			t.Errorf("no %s in %s", want, out)
		}
	}
	if strings.Contains(out, "no values to choose from") {
		t.Error("said to have no values")
	}

	posted := url.Values{"Value.state": {"ME"}, "Value.links[0].state": {""}, "Value.links[0].city": {""}, "Value.how.Trip.state": {"MA"}}
	o := b.dynOptions(ctx, s, Nest(posted, "Value"))
	for path, want := range map[string]string{"city": "por", "links[0].city": "por", "how.Trip.city": "bos,sal", "rooms": "3"} {
		items, err := o.at(path)
		var got []string
		for _, it := range items {
			got = append(got, it.Name)
		}
		if err != nil || strings.Join(got, ",") != want {
			t.Errorf("%s: %v %v, not %s", path, got, err, want)
		}
	}

	for k, v := range map[string]string{"Value.city": "bos", "Value.how.Trip.city": "por"} {
		form := url.Values{}
		for k, v := range posted {
			form[k] = v
		}
		form.Set(k, v)
		if _, err := b.DecodeForm(ctx, s, form, "Value"); err == nil || !strings.Contains(err.Error(), "por") {
			t.Errorf("%s=%s: %v", k, v, err)
		}
	}
	posted.Set("Value.city", "por")
	posted.Set("Value.how.Trip.city", "sal")
	posted.Set("Value.trip.state", "MA")
	if v, err := b.DecodeForm(ctx, s, posted, "Value"); err != nil {
		t.Errorf("good values refused: %v", err)
	} else if raw, _ := json.Marshal(v); !strings.Contains(string(raw), `"city":"por"`) {
		t.Errorf("read: %s", raw)
	}
}

// A form drawn by many at once: each by its own record.
func TestDynamicOptionsConcurrent(t *testing.T) {
	b, s := dynOptionsForm(t)
	var wg sync.WaitGroup
	for i := range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			state, want := "MA", "Salem"
			if i%2 == 1 {
				state, want = "ME", "Portland"
			}
			ctx := &web.EventContext{R: httptest.NewRequest("GET", "/", nil)}
			for range 20 {
				items, err := b.dynOptions(ctx, s, map[string]any{"state": state}).at("city")
				if err != nil || len(items) == 0 || items[len(items)-1].Label != want {
					t.Errorf("%s: %v %v", state, items, err)
					return
				}
			}
		}()
	}
	wg.Wait()
}

// Of a request: fetched for the page; failed, said, the value shown as it is.
func TestDynamicOptionsRequest(t *testing.T) {
	srv, _ := citiesServer(t)
	s := dynamicSchema(t, srv.URL, OptionsErrorRefuse)
	b := New()
	ctx := &web.EventContext{R: httptest.NewRequest("GET", "/", nil)}
	items, err := b.dynOptions(ctx, s, map[string]any{"lead": map[string]any{"state": "MA"}}).at("lead.city")
	if err != nil || len(items) != 2 || items[0].Label != "Boston" {
		t.Errorf("fetched: %v %v", items, err)
	}
	bad := map[string]any{"lead": map[string]any{"state": "XX", "city": "Atlantis"}}
	if out := dynOptionsHTML(ctx, b.DetailComponent(ctx, s, bad)); !strings.Contains(out, "Atlantis") {
		t.Errorf("failed, shown %s", out)
	}
	n := b.PathNode(ctx, s, bad).At("lead.city")
	if _, err := n.Read("Atlantis"); err == nil {
		t.Error("a value never checked taken")
	}
}
