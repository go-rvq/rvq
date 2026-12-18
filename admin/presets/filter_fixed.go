package presets

import (
	"net/url"
	"strings"

	"github.com/go-rvq/rvq/web"
)

// A filter fixed by the URL of a listing: its key marked after FilterKeyPrefix
// — "f_!key" shown locked (no clearing, no change), "f_!!key" hidden —,
// applied as "f_key" over any value of key the query (or a tab) gives. A tab
// the same: active_filter_tab "!id" the only tab shown, "!!id" no tabs. What
// a select's ItemsSearcher gives the listing of its dialog (FixFilter,
// FixFilterTab): a restriction of what is shown, not of what is saved — the
// save validates.
const (
	// FilterFixedMark marks a filter (or a tab) fixed: shown locked.
	FilterFixedMark = "!"
	// FilterHiddenMark marks a filter (or a tab) fixed and hidden.
	FilterHiddenMark = "!!"
)

// FixFilter gives tb the filter key fixed to value: locked, or hidden.
func FixFilter(tb *web.VueEventTagBuilder, key string, value any, hidden bool) *web.VueEventTagBuilder {
	mark := FilterFixedMark
	if hidden {
		mark = FilterHiddenMark
	}
	return tb.Query(FilterKeyPrefix+mark+key, value)
}

// FixFilterTab gives tb the filter tab id fixed: the only one shown, or no
// tabs (hidden).
func FixFilterTab(tb *web.VueEventTagBuilder, id string, hidden bool) *web.VueEventTagBuilder {
	mark := FilterFixedMark
	if hidden {
		mark = FilterHiddenMark
	}
	return tb.Query(ActiveFilterTabQueryKey, mark+id)
}

// fixedFilters are the filters a query fixes, by their item keys (with the
// prefix: "f_key"): hidden or locked.
type fixedFilters map[string]bool

// splitFixed is the mark of name ("!", "!!" or "") and name without it.
func splitFixed(name string) (rest string, fixed, hidden bool) {
	switch {
	case strings.HasPrefix(name, FilterHiddenMark):
		return name[len(FilterHiddenMark):], true, true
	case strings.HasPrefix(name, FilterFixedMark):
		return name[len(FilterFixedMark):], true, false
	}
	return name, false, false
}

// normalizeFixedFilters is q with its fixed filters as plain ones ("f_!key",
// "f_!!key" → "f_key", their modifiers too: "f_!key.gte"), each over the
// values of its key (and their modifiers) q gives; and the tab without its
// mark. fixed: the filters fixed (hidden, true); tab: its mark.
func normalizeFixedFilters(q url.Values) (out url.Values, fixed fixedFilters, tabFixed, tabHidden bool) {
	out = url.Values{}
	fixed = fixedFilters{}
	given := url.Values{}
	for k, v := range q {
		if !strings.HasPrefix(k, FilterKeyPrefix) {
			out[k] = v
			continue
		}
		name, isFixed, hidden := splitFixed(k[len(FilterKeyPrefix):])
		if !isFixed {
			out[k] = v
			continue
		}
		item := FilterKeyPrefix + strings.SplitN(name, ".", 2)[0]
		fixed[item] = fixed[item] || hidden
		given[FilterKeyPrefix+name] = v
	}
	// a fixed one over the user's: its key and its modifiers
	for k := range out {
		if item := strings.SplitN(k, ".", 2)[0]; strings.HasPrefix(k, FilterKeyPrefix) {
			if _, ok := fixed[item]; ok {
				delete(out, k)
			}
		}
	}
	for k, v := range given {
		out[k] = v
	}
	if tab := out.Get(ActiveFilterTabQueryKey); tab != "" {
		var id string
		id, tabFixed, tabHidden = splitFixed(tab)
		out.Set(ActiveFilterTabQueryKey, id)
	}
	return
}

// listingQuery is the query of the request with its fixed filters applied
// (normalizeFixedFilters).
func listingQuery(ctx *web.EventContext) (q url.Values, fixed fixedFilters, tabFixed, tabHidden bool) {
	return normalizeFixedFilters(ctx.R.URL.Query())
}
