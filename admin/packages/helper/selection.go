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
				items = append(items, map[string]string{"ID": cid, "Text": title, "Title": title})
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

// selectionFunc is the open-selection-func of a select of the records of mb
// under the parents: the listing opened to choose — several (many: marked,
// its tab of the marked put in order when orderable), or one (its item
// replaced: the others fixed) —, the ones chosen marked (of one, the one
// replaced); what it gives back goes to the select (EventRecordsChosen).
func selectionFunc(mb *presets.ModelBuilder, parents []model.ID, many, orderable bool) string {
	ensureEvents(mb.Builder())
	var ps []string
	for _, p := range parents {
		ps = append(ps, p.String())
	}
	base := chosenConfig{Model: mb.MenuID(), Parents: ps}
	cfg, _ := json.Marshal(base)
	listing := mb.Info().ListingHref(parents...)
	return fmt.Sprintf(`function(o){
	const cfg = Object.assign(%s, {u: o.uid, r: o.replace});
	const one = o.replace >= 0 || !%t;
	const others = o.replace >= 0 ? o.selected.filter((_, i) => i !== o.replace) : [];
	return plaid().url(%s).eventFunc(%s)
		.query(%s, %s)
		.query(%s, JSON.stringify(cfg))
		.query(%s, one ? '' : '1')
		.query(%s, %t && !one ? '1' : '')
		.query(%s, o.replace >= 0 ? (o.selected[o.replace] || '') : o.selected.join(','))
		.query(%s, others.join(','))
		.query(%s, o.replace >= 0 ? (o.selected[o.replace] || '') : '')
		.go()
}`, cfg, many,
		h.JSONString(listing), h.JSONString(actions.OpenListingDialogForSelection),
		h.JSONString(presets.SelectedEventParamName), h.JSONString(EventRecordsChosen),
		h.JSONString(presets.SelectedEventConfigParamName),
		h.JSONString(presets.ParamSelectMany),
		h.JSONString(presets.ParamSelectOrderable), orderable,
		h.JSONString(presets.ParamSelectedIds),
		h.JSONString(presets.ParamSelectedDisabledIds),
		h.JSONString(presets.ParamSelectReplacing))
}
