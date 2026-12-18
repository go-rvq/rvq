package helper

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/actions"
	"github.com/go-rvq/rvq/web"
)

// The choice of records by the listing of their model (a select's dialog:
// vx-advanced-select open-selection-func): the listing opened to choose
// (actions.OpenListingDialogForSelection) under the parents — its views,
// its filters, its search —, the records chosen given back by the event
// EventRecordsChosen to the select of the page (window.__vxSelects[uid]),
// each one read again (Chosen: listed, read under the parents, fetched in
// the model's scope) — an id the user does not reach is not given.

// EventRecordsChosen is the event of the records chosen in the listing of
// a select (selectionFunc).
const EventRecordsChosen = "helper_recordsChosen"

// chosenConfig is what the listing opened to choose gives back with the
// ids (SelectedEventConfigParamName): the model (its MenuID, as
// GetModelByID finds it), its parents, the select
// (its uid), the item replaced (-1 none).
type chosenConfig struct {
	Model   string   `json:"m"`
	Parents []string `json:"p,omitempty"`
	UID     string   `json:"u"`
	Replace int      `json:"r"`
	// TextKey is the key of the title of each record given back, besides
	// Text and Title: the select's item-text (an encoder's, say) — none,
	// Text
	TextKey string `json:"t,omitempty"`
}

var (
	eventsMu sync.Mutex
	eventsOf = map[*presets.Builder]bool{}
)

// ensureEvents registers the event EventRecordsChosen in pb once.
func ensureEvents(pb *presets.Builder) {
	eventsMu.Lock()
	defer eventsMu.Unlock()
	if eventsOf[pb] {
		return
	}
	eventsOf[pb] = true
	ensureMessages(pb.I18n())
	pb.GetWebBuilder().RegisterEventFunc(EventRecordsChosen, func(ctx *web.EventContext) (r web.EventResponse, err error) {
		var cfg chosenConfig
		if json.Unmarshal([]byte(ctx.R.FormValue(presets.SelectedEventConfigParamName)), &cfg) != nil || cfg.UID == "" {
			return
		}
		mb := pb.GetModelByID(cfg.Model)
		if mb == nil {
			return
		}
		parents, ok := parseParents(mb, cfg.Parents)
		if !ok {
			return
		}
		ids := strings.Split(ctx.R.FormValue(presets.ParamSelectedIds), ",")
		if one := ctx.R.FormValue(presets.ParamSelectedID); one != "" {
			ids = []string{one}
		}
		items := []map[string]string{}
		for _, id := range ids {
			if id = strings.TrimSpace(id); id == "" {
				continue
			}
			// read again, as the select reads its value: one not reached, out
			if cid, rec := RecordSelect(mb).Parents(parents...).Value(id).Chosen(ctx); cid != "" {
				title := mb.RecordTitle(rec, ctx)
				item := map[string]string{"ID": cid, "Text": title, "Title": title}
				// its title where the select reads it too (its item-text)
				if cfg.TextKey != "" {
					item[cfg.TextKey] = title
				}
				items = append(items, item)
			}
		}
		web.AppendRunScripts(&r, fmt.Sprintf("window.__vxSelects && window.__vxSelects[%s] && window.__vxSelects[%s](%s, %d)",
			h.JSONString(cfg.UID), h.JSONString(cfg.UID), h.JSONString(items), cfg.Replace))
		return
	})
}

// parseParents are the ids of the parents of mb (their strings).
func parseParents(mb *presets.ModelBuilder, ids []string) (out []model.ID, ok bool) {
	ps := mb.Parents()
	if len(ids) != len(ps) {
		return nil, false
	}
	for i, p := range ps {
		id, err := p.ParseRecordID(ids[i])
		if err != nil {
			return nil, false
		}
		out = append(out, id)
	}
	return out, true
}

// RecordSelection is the choice of records of a model by its listing, as
// data: the listing opened to choose (actions.OpenListingDialogForSelection)
// under the parents, what it gives back (EventRecordsChosen) and the names of
// its parameters. vuetifyx's vxOpenRecordSelection opens it — the select of a
// form (selectionFunc) and a filter (vx.RecordPickerConfig, its Selection)
// the same.
type RecordSelection struct {
	URL         string                `json:"url"`
	Event       string                `json:"event"`
	ChosenEvent string                `json:"chosenEvent"`
	Config      chosenConfig          `json:"config"`
	Many        bool                  `json:"many,omitempty"`
	Orderable   bool                  `json:"orderable,omitempty"`
	Params      recordSelectionParams `json:"params"`
}

// recordSelectionParams are the names of the parameters of the listing
// opened to choose.
type recordSelectionParams struct {
	Event     string `json:"event"`
	Config    string `json:"config"`
	Many      string `json:"many"`
	Orderable string `json:"orderable"`
	Selected  string `json:"selected"`
	Disabled  string `json:"disabled"`
	Replacing string `json:"replacing"`
}

// NewRecordSelection is the choice of records of mb under the parents:
// several (many: its tab of the marked put in order when orderable) or one.
func NewRecordSelection(mb *presets.ModelBuilder, parents []model.ID, many, orderable bool) *RecordSelection {
	ensureEvents(mb.Builder())
	// the parents of mb (the outermost ones): a page deeper than it — a
	// record of a project choosing one of its organization's — gives more,
	// which the choice given back would not be read under (parseParents)
	if n := len(mb.Parents()); len(parents) > n {
		parents = parents[:n]
	}
	var ps []string
	for _, p := range parents {
		ps = append(ps, p.String())
	}
	return &RecordSelection{
		URL:         mb.Info().ListingHref(parents...),
		Event:       actions.OpenListingDialogForSelection,
		ChosenEvent: EventRecordsChosen,
		Config:      chosenConfig{Model: mb.MenuID(), Parents: ps},
		Many:        many,
		Orderable:   orderable,
		Params: recordSelectionParams{
			Event:     presets.SelectedEventParamName,
			Config:    presets.SelectedEventConfigParamName,
			Many:      presets.ParamSelectMany,
			Orderable: presets.ParamSelectOrderable,
			Selected:  presets.ParamSelectedIds,
			Disabled:  presets.ParamSelectedDisabledIds,
			Replacing: presets.ParamSelectReplacing,
		},
	}
}

// SetTextKey sets the key the title of each record chosen is given back in
// (besides Text and Title): the item-text of the select or the filter that
// reads it — "Title" for a model whose titles come so, any other when
// needed. Empty, Text.
func (s *RecordSelection) SetTextKey(key string) *RecordSelection {
	s.Config.TextKey = key
	return s
}

// searcherParents are the parents ps (their strings) with the ones searcher
// gives (its parent(N, value) calls, the last of each N) in their places — n
// of them, mb's.
func searcherParents(ps []string, searcher *web.VueEventTagBuilder, n int) []string {
	out := make([]string, n)
	copy(out, ps)
	for _, c := range searcher.Calls {
		if c.Method != "parent" || len(c.Args) != 2 {
			continue
		}
		if i, ok := c.Args[0].(int); ok && i >= 0 && i < n {
			out[i] = fmt.Sprint(c.Args[1])
		}
	}
	return out
}

// selectionFunc is the open-selection-func of a select of the records of mb
// under the parents (NewRecordSelection): the listing opened to choose, the
// ones chosen marked (of one, the one replaced: the others fixed); what it
// gives back goes to the select (EventRecordsChosen). Opened by searcher —
// the select's: its URL, its queries and its parents, which may differ from
// the page's (a filter of the field's, a parent of its own) —; nil, by mb's
// listing under the parents.
func selectionFunc(mb *presets.ModelBuilder, parents []model.ID, many, orderable bool, textKey string, searcher *web.VueEventTagBuilder) string {
	sel := NewRecordSelection(mb, parents, many, orderable).SetTextKey(textKey)
	base := "plaid()"
	if searcher != nil {
		// its URL the searcher's; a POST, as the opening of the listing; the
		// parents of the choice given back its own (parent(N, …)), over the
		// page's
		sel.URL = ""
		sel.Config.Parents = searcherParents(sel.Config.Parents, searcher, len(mb.Parents()))
		base = searcher.Clone().Method("POST").String()
	}
	return fmt.Sprintf("function(o){ return window.vxOpenRecordSelection(%s, %s, o) }", base, h.JSONString(sel))
}
