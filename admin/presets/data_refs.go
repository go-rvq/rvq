package presets

import (
	stdhtml "html"
	"strings"

	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/markup"
)

// The data of the texts (go-rvq/rvq#38): the Sheets and the charts of the
// application — its models, never written in a text — referred to by the
// texts (x/markup DataRef: `[[data:sheet:pub:populacao]]`, the rich text's
// node), given by its provider (DataProvider): the groups the editors show
// (scopes), the items found as one types, what a card of each shows (its
// title, its summary, its thumbnail), and the item drawn — for who may see
// it, in the context of the text (the record it is of: a division's
// publication).
//
// The editors ask them by DataSearchEvent, DataItemsEvent and DataDrawEvent
// (the page's meta mdkit-data); a text read in the admin has them drawn in
// its place (ExpandDataRefs).

// The events of the data of the texts.
const (
	DataSearchEvent = "presets_DataSearch"
	DataItemsEvent  = "presets_DataItems"
	DataDrawEvent   = "presets_DataDraw"
	// DataSheetFromTableEvent makes a table of a text a Sheet of a scope
	// (DataSheetMaker): "Transformar em Sheet"
	DataSheetFromTableEvent = "presets_DataSheetFromTable"
)

// dataRefsMax is how many references an event answers.
const dataRefsMax = 50

// DataScope is a group of items: its key (the scope of their references:
// "pub", "global"; the provider's), its title, and where a new Sheet and a
// new chart of it are made ("": not there).
type DataScope struct {
	Key      string `json:"key"`
	Title    string `json:"title"`
	NewSheet string `json:"newSheet,omitempty"`
	NewChart string `json:"newChart,omitempty"`
}

// DataThumbGrid is the thumbnail of a Sheet: its first rows of values
// (texts, the header first: 6 × 5 at most, each cut), and how many more rows
// and columns it has.
type DataThumbGrid struct {
	Rows     [][]string `json:"rows"`
	MoreRows int        `json:"moreRows,omitempty"`
	MoreCols int        `json:"moreCols,omitempty"`
}

// DataItem is a Sheet or a chart as a card shows it: its kind, its
// reference (scope:name), its title and summary (rows × columns, formulas,
// pinned; a chart's type and Sheet), where it is opened (its page), its
// thumbnail (a chart's: the address of its SVG; a Sheet's: its grid); Error,
// a notice in its place (not there, not theirs to see).
type DataItem struct {
	Kind      string         `json:"kind"`
	Ref       string         `json:"ref"`
	Title     string         `json:"title,omitempty"`
	Summary   string         `json:"summary,omitempty"`
	Href      string         `json:"href,omitempty"`
	ThumbSVG  string         `json:"thumbSVG,omitempty"`
	ThumbGrid *DataThumbGrid `json:"thumbGrid,omitempty"`
	Error     string         `json:"error,omitempty"`
}

// DataProvider gives the data of the texts. Every call is of the request's
// user: what they may not see answered as a notice (DataItem.Error, a drawn
// notice), never as data. dctx is the context of the text — what Context
// answered of its record, sent back by the editors —: the provider checks
// the user reaches it (an editor may send any).
type DataProvider interface {
	// Context is the context of the texts of obj (the record of the field:
	// a division's publication); "" none (the globals alone).
	Context(ctx *web.EventContext, obj any) string
	// Scopes are the groups of the context, in their order.
	Scopes(ctx *web.EventContext, dctx string) []DataScope
	// Search is the items of kind ("" both) matching q, of the scopes of
	// the context (a few of each).
	Search(ctx *web.EventContext, dctx, kind, q string) []*DataItem
	// Item is what the card of r shows.
	Item(ctx *web.EventContext, dctx string, r markup.DataRef) *DataItem
	// Draw is r drawn: the HTML of the Sheet, the SVG of the chart, or a
	// notice — safe (the cells escaped, the SVG the renderer's).
	Draw(ctx *web.EventContext, dctx string, r markup.DataRef) string
}

// DataSheetMaker is a provider that makes Sheets of the tables of the texts
// ("Transformar em Sheet"): in the context dctx, of the scope, its name and
// title, of the table (Markdown: the table builder's, its formulas and
// values) — for the request's user, who may make one there —; the item
// made, or why not (an error said to the user).
type DataSheetMaker interface {
	SheetFromTable(ctx *web.EventContext, dctx, scope, name, title, table string) (*DataItem, error)
}

// dataTableMax is the most bytes of a table made a Sheet.
const dataTableMax = 1 << 20

// dataSheetFromTable is DataSheetFromTableEvent: the table posted (table:
// Markdown, the table builder's — the rich text's made so by the editor)
// made a Sheet of the scope (scope, name, title): {item} or {error}.
func (b *Builder) dataSheetFromTable(ctx *web.EventContext) (r web.EventResponse, err error) {
	mk, ok := b.dataProvider.(DataSheetMaker)
	if !ok {
		r.Data = map[string]any{"error": "no Sheets here"}
		return
	}
	table := ctx.R.FormValue("table")
	if len(table) > dataTableMax {
		r.Data = map[string]any{"error": "the table is too large"}
		return
	}
	it, err := mk.SheetFromTable(ctx, ctx.R.FormValue("context"), ctx.R.FormValue("scope"),
		strings.TrimSpace(ctx.R.FormValue("name")), strings.TrimSpace(ctx.R.FormValue("title")), table)
	if err != nil {
		r.Data = map[string]any{"error": err.Error()}
		return r, nil
	}
	r.Data = map[string]any{"item": it}
	return
}

// DataProvider sets the provider of the data of the texts (nil: none, the
// references shown as their text).
func (b *Builder) DataProvider(p DataProvider) *Builder {
	b.dataProvider = p
	return b
}

// GetDataProvider is the provider of the data of the texts (nil: none).
func (b *Builder) GetDataProvider() DataProvider { return b.dataProvider }

// DataContext is the context of the data of the texts of obj (the
// provider's; "" none).
func (b *Builder) DataContext(ctx *web.EventContext, obj any) string {
	if b.dataProvider == nil {
		return ""
	}
	return b.dataProvider.Context(ctx, obj)
}

// ExpandDataRefs is html (a text rendered: safe) with each reference drawn in
// its place by the provider, in the context dctx, for the request's user
// (none: as it is).
func (b *Builder) ExpandDataRefs(ctx *web.EventContext, dctx, html string) string {
	if b.dataProvider == nil {
		return html
	}
	return markup.ExpandDataRefs(html, func(r markup.DataRef) string {
		return dataFigure(r, b.dataProvider.Draw(ctx, dctx, r))
	})
}

// dataFigure is the drawing of r in its block: marked (its kind, its
// reference), its size.
func dataFigure(r markup.DataRef, drawn string) string {
	size := ""
	if r.Size != "" {
		size = " mdkit-data-" + r.Size
	}
	// v-pre: a page that compiles its HTML (the admin's: Vue) never reads
	// its texts (a cell, a title with {{ }}) as its own
	return `<div class="mdkit-data mdkit-data-` + r.Kind + size + `" data-data-ref="` + stdhtml.EscapeString(r.Kind+":"+r.Ref()) + `" v-pre>` +
		drawn + `</div>`
}

// dataRefsOf are the references posted (ref, many: "<kind>:<scope>:<name>",
// the options after as a line's: `sheet:pub:x caption="…"`), the valid
// ones, dataRefsMax at most.
func dataRefsOf(ctx *web.EventContext) []markup.DataRef {
	var out []markup.DataRef
	for _, s := range ctx.R.Form["ref"] {
		if len(out) == dataRefsMax {
			break
		}
		if r, ok := markup.ParseDataRef("[[data:" + strings.TrimSpace(s) + "]]"); ok {
			out = append(out, r)
		}
	}
	return out
}

// dataSearch is DataSearchEvent: the scopes of the context and the items
// matching q (kind: sheet, chart, "" both).
func (b *Builder) dataSearch(ctx *web.EventContext) (r web.EventResponse, err error) {
	if b.dataProvider == nil {
		r.Data = map[string]any{"scopes": []DataScope{}, "items": []*DataItem{}}
		return
	}
	dctx := ctx.R.FormValue("context")
	kind := ctx.R.FormValue("kind")
	if kind != markup.DataSheet && kind != markup.DataChart {
		kind = ""
	}
	q := strings.TrimSpace(ctx.R.FormValue("q"))
	if len(q) > 100 {
		q = q[:100]
	}
	items := b.dataProvider.Search(ctx, dctx, kind, q)
	if items == nil {
		items = []*DataItem{}
	}
	scopes := b.dataProvider.Scopes(ctx, dctx)
	if scopes == nil {
		scopes = []DataScope{}
	}
	r.Data = map[string]any{"scopes": scopes, "items": items}
	return
}

// dataItems is DataItemsEvent: what the card of each reference posted shows,
// by its reference ("<kind>:<scope>:<name>").
func (b *Builder) dataItems(ctx *web.EventContext) (r web.EventResponse, err error) {
	out := map[string]*DataItem{}
	if b.dataProvider != nil {
		dctx := ctx.R.FormValue("context")
		for _, ref := range dataRefsOf(ctx) {
			if it := b.dataProvider.Item(ctx, dctx, ref); it != nil {
				out[ref.Kind+":"+ref.Ref()] = it
			}
		}
	}
	r.Data = out
	return
}

// dataDraw is DataDrawEvent: each reference posted drawn (its HTML), by the
// reference as posted (one not valid left out).
func (b *Builder) dataDraw(ctx *web.EventContext) (r web.EventResponse, err error) {
	out := map[string]string{}
	if b.dataProvider != nil {
		dctx := ctx.R.FormValue("context")
		for _, s := range ctx.R.Form["ref"] {
			if len(out) == dataRefsMax {
				break
			}
			s = strings.TrimSpace(s)
			if ref, ok := markup.ParseDataRef("[[data:" + s + "]]"); ok {
				out[s] = dataFigure(ref, b.dataProvider.Draw(ctx, dctx, ref))
			}
		}
	}
	r.Data = out
	return
}

// dataMeta is the meta of the page that tells the editors and the pages
// where the data of the texts are asked (none: no provider).
func (b *Builder) dataMeta(prefix string) string {
	if b.dataProvider == nil {
		return ""
	}
	e := stdhtml.EscapeString
	return `<meta name="mdkit-data" content="` + e(prefix+"?__execute_event__="+DataItemsEvent) +
		`" data-search="` + e(prefix+"?__execute_event__="+DataSearchEvent) +
		`" data-draw="` + e(prefix+"?__execute_event__="+DataDrawEvent) +
		`" data-make="` + e(prefix+"?__execute_event__="+DataSheetFromTableEvent) + `">`
}
