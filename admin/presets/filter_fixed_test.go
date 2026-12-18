package presets

import (
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/go-rvq/rvq/web"
)

// The filters fixed by a query: as plain ones (their modifiers too), over the
// user's values of their keys; locked or hidden; the tab without its mark.
func TestNormalizeFixedFilters(t *testing.T) {
	q := url.Values{
		"f_!kind":               {"system"},
		"f_kind":                {"text"},
		"f_kind.in":             {"a,b"},
		"f_!!year.gte":          {"2020"},
		"f_year.lte":            {"2030"},
		"f_name":                {"x"},
		"keyword":               {"k"},
		ActiveFilterTabQueryKey: {"!!all"},
	}
	out, fixed, tabFixed, tabHidden := normalizeFixedFilters(q)
	want := url.Values{
		"f_kind":                {"system"},
		"f_year.gte":            {"2020"},
		"f_name":                {"x"},
		"keyword":               {"k"},
		ActiveFilterTabQueryKey: {"all"},
	}
	if !reflect.DeepEqual(out, want) {
		t.Errorf("the query: %v", out)
	}
	if !reflect.DeepEqual(fixed, fixedFilters{"f_kind": false, "f_year": true}) {
		t.Errorf("the fixed: %v", fixed)
	}
	if !tabFixed || !tabHidden {
		t.Errorf("the tab: fixed %v hidden %v", tabFixed, tabHidden)
	}
	if _, _, f, h := normalizeFixedFilters(url.Values{ActiveFilterTabQueryKey: {"!all"}}); !f || h {
		t.Errorf("the tab locked: fixed %v hidden %v", f, h)
	}

	tb := FixFilterTab(FixFilter(FixFilter(web.GET(), "kind", 1, false), "year", 2, true), "all", false)
	for _, want := range []string{`query("f_!kind", 1)`, `query("f_!!year", 2)`, `query("active_filter_tab", "!all")`} {
		if s := tb.String(); !strings.Contains(s, want) {
			t.Errorf("FixFilter: no %s: %s", want, s)
		}
	}
}
