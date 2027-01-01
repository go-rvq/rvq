package presets

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/ui/vuetifyx"
)

// ListingFilter is what a query filters of a listing, out of its page
// (ListingBuilder.FilterOf).
type ListingFilter struct {
	// Data are the filters of the listing, those of the query selected.
	Data vuetifyx.FilterData
	// Tabs are its tabs, Tab the one the query is in (nil: none).
	Tabs []*FilterTab
	Tab  *FilterTab
	// Conditions are those of the query and its tab; the listing's own are
	// not among them (GetConditions).
	Conditions []*SQLCondition
	// Unknown are the names of the query the listing does not have — a filter
	// or a tab gone, an option of a select —: what it would show is more than
	// was asked.
	Unknown []string
	// Ctx is the context of a request of the listing with the query: its
	// search, its tabs and its columns read there what they read on its page.
	Ctx *web.EventContext
}

// FilterOf is what query filters of the listing, under the parents: query as
// the address of the listing has it — "f_status=open&active_filter_tab=late"
// —, its filters and its tab alone, the rest of it ignored. To keep a filter
// of the listing and use it elsewhere (a widget, a calendar).
func (b *ListingBuilder) FilterOf(ctx *web.EventContext, query string, parents ...model.ID) (*ListingFilter, error) {
	given, err := url.ParseQuery(query)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	for k, v := range given {
		if (strings.HasPrefix(k, FilterKeyPrefix) || k == ActiveFilterTabQueryKey) && len(v) > 0 {
			q[k] = v
		}
	}
	c := *ctx
	c.R = ctx.R.WithContext(context.WithValue(ctx.R.Context(), ParentsModelIDKey, model.IDSlice(parents)))
	c.R.Method, c.R.Body, c.R.MultipartForm = http.MethodGet, http.NoBody, nil
	c.R.URL = &url.URL{Path: b.mb.Info().ListingHref(parents...), RawQuery: q.Encode()}
	c.R.RequestURI = c.R.URL.RequestURI()
	c.R.Form, c.R.PostForm = q, url.Values{}

	f := &ListingFilter{Ctx: &c, Tabs: b.allFilterTabs(&c)}
	f.Tab = activeFilterTab(&c, f.Tabs)
	if id := q.Get(ActiveFilterTabQueryKey); id != "" && f.Tab == nil {
		f.Unknown = append(f.Unknown, ActiveFilterTabQueryKey)
	}
	if b.filterDataFunc != nil {
		f.Data = b.filterDataFunc(&c)
		if cond, args := f.Data.SetByQueryStringIn(b.filterQuery(&c), TimeLocationOf(&c)); cond != "" {
			f.Conditions = append(f.Conditions, &SQLCondition{Query: cond, Args: args})
		}
	}
	normal, _, _, _ := normalizeFixedFilters(q)
	for k := range normal {
		if k == ActiveFilterTabQueryKey {
			continue
		}
		key := strings.SplitN(k, ".", 2)[0]
		i := slices.IndexFunc(f.Data, func(it *vuetifyx.FilterItem) bool { return it.Key == key })
		if i < 0 || !optionsKnown(f.Data[i]) {
			f.Unknown = append(f.Unknown, strings.TrimPrefix(key, FilterKeyPrefix))
		}
	}
	slices.Sort(f.Unknown)
	f.Unknown = slices.Compact(f.Unknown)
	return f, nil
}

// optionsKnown says the values of a select are of its options — of one that
// has them all.
func optionsKnown(it *vuetifyx.FilterItem) bool {
	if it.AutocompleteDataSource != nil || len(it.Options) == 0 {
		return true
	}
	var vs []string
	switch it.ItemType {
	case vuetifyx.ItemTypeSelect:
		if it.ValueIs != "" {
			vs = []string{it.ValueIs}
		}
	case vuetifyx.ItemTypeMultipleSelect:
		vs = it.ValuesAre
	}
	for _, v := range vs {
		if !slices.ContainsFunc(it.Options, func(o *vuetifyx.SelectItem) bool { return o.Value == v }) {
			return false
		}
	}
	return true
}
