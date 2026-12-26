package presets

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/markup"
)

// testDataProvider has the Sheet pub:pop of the context "pub-1"; any other
// reference, a notice.
type testDataProvider struct{ ctxs []string }

func (p *testDataProvider) Context(ctx *web.EventContext, obj any) string { return "pub-1" }

func (p *testDataProvider) Scopes(ctx *web.EventContext, dctx string) []DataScope {
	return []DataScope{{Key: "pub", Title: "This publication"}, {Key: "global", Title: "Globals"}}
}

func (p *testDataProvider) Search(ctx *web.EventContext, dctx, kind, q string) []*DataItem {
	p.ctxs = append(p.ctxs, dctx)
	if kind == markup.DataChart {
		return nil
	}
	return []*DataItem{{Kind: markup.DataSheet, Ref: "pub:pop", Title: "Population"}}
}

func (p *testDataProvider) Item(ctx *web.EventContext, dctx string, r markup.DataRef) *DataItem {
	if dctx != "pub-1" || r.Ref() != "pub:pop" {
		return &DataItem{Kind: r.Kind, Ref: r.Ref(), Error: "not found"}
	}
	return &DataItem{Kind: r.Kind, Ref: r.Ref(), Title: "Population", Summary: "3 × 2"}
}

func (p *testDataProvider) Draw(ctx *web.EventContext, dctx string, r markup.DataRef) string {
	if dctx != "pub-1" || r.Ref() != "pub:pop" {
		return `<p class="notice">not found</p>`
	}
	return "<table><caption>" + r.Caption + "</caption></table>"
}

func dataEventCtx(form url.Values) *web.EventContext {
	r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return &web.EventContext{R: r}
}

// The events of the data: the search (its scopes, its items, the kind), the
// cards by reference, the drawings by the reference posted (one not valid
// left out); no provider, empty answers; a text read drawn in place.
func TestDataEvents(t *testing.T) {
	b := &Builder{}
	res, _ := b.dataSearch(dataEventCtx(url.Values{"q": {"x"}}))
	if m := res.Data.(map[string]any); len(m["items"].([]*DataItem)) != 0 || len(m["scopes"].([]DataScope)) != 0 {
		t.Fatalf("no provider: %#v", m)
	}
	if b.dataMeta("/admin") != "" || b.DataContext(nil, nil) != "" {
		t.Fatal("no provider: a meta or a context")
	}

	p := &testDataProvider{}
	b.DataProvider(p)
	res, _ = b.dataSearch(dataEventCtx(url.Values{"q": {"po"}, "kind": {"bogus"}, "context": {"pub-1"}}))
	m := res.Data.(map[string]any)
	if len(m["items"].([]*DataItem)) != 1 || len(m["scopes"].([]DataScope)) != 2 || p.ctxs[0] != "pub-1" {
		t.Fatalf("search: %#v", m)
	}
	res, _ = b.dataSearch(dataEventCtx(url.Values{"kind": {"chart"}}))
	if items := res.Data.(map[string]any)["items"].([]*DataItem); items == nil || len(items) != 0 {
		t.Fatalf("search charts: %#v", items)
	}

	res, _ = b.dataItems(dataEventCtx(url.Values{"context": {"pub-1"}, "ref": {"sheet:pub:pop size=m", "chart:global:x", "table:pub:y"}}))
	items := res.Data.(map[string]*DataItem)
	if len(items) != 2 || items["sheet:pub:pop"].Title != "Population" || items["chart:global:x"].Error == "" {
		t.Fatalf("items: %#v", items)
	}

	posted := `sheet:pub:pop caption="A <b>"`
	res, _ = b.dataDraw(dataEventCtx(url.Values{"context": {"pub-1"}, "ref": {"bad", posted}}))
	drawn := res.Data.(map[string]string)
	if len(drawn) != 1 || !strings.Contains(drawn[posted], `data-data-ref="sheet:pub:pop"`) ||
		!strings.Contains(drawn[posted], `class="mdkit-data mdkit-data-sheet"`) {
		t.Fatalf("draw: %#v", drawn)
	}

	meta := b.dataMeta("/admin")
	for _, ev := range []string{DataItemsEvent, DataSearchEvent, DataDrawEvent} {
		if !strings.Contains(meta, ev) {
			t.Errorf("meta without %s: %s", ev, meta)
		}
	}

	html := markup.Render(markup.Markdown, "Before\n\n[[data:sheet:pub:pop size=l]]\n\nAfter")
	out := b.ExpandDataRefs(nil, "pub-1", html)
	if !strings.Contains(out, `<div class="mdkit-data mdkit-data-sheet mdkit-data-l" data-data-ref="sheet:pub:pop" v-pre><table>`) ||
		strings.Contains(out, markup.DataRefClass) {
		t.Fatalf("expanded: %s", out)
	}
}

// makerProvider makes Sheets of tables: the scope pub only.
type makerProvider struct {
	testDataProvider
	got string
}

func (p *makerProvider) SheetFromTable(ctx *web.EventContext, dctx, scope, name, title, table string) (*DataItem, error) {
	if scope != "pub" {
		return nil, errors.New("not here")
	}
	p.got = table
	return &DataItem{Kind: markup.DataSheet, Ref: scope + ":" + name, Title: title}, nil
}

// A table made a Sheet (Markdown: the table builder's), the item made or
// why not; a provider that makes none, said.
func TestDataSheetFromTable(t *testing.T) {
	b := &Builder{}
	b.DataProvider(&testDataProvider{})
	res, _ := b.dataSheetFromTable(dataEventCtx(url.Values{"scope": {"pub"}, "name": {"x"}, "table": {"| a |\n|---|\n| 1 |"}}))
	if res.Data.(map[string]any)["error"] == nil {
		t.Fatal("no maker: made")
	}
	p := &makerProvider{}
	b.DataProvider(p)
	res, _ = b.dataSheetFromTable(dataEventCtx(url.Values{"scope": {"pub"}, "name": {" vendas "}, "title": {"Vendas"},
		"table": {"| Mês |\n|---|\n| Jan |"}}))
	it, _ := res.Data.(map[string]any)["item"].(*DataItem)
	if it == nil || it.Ref != "pub:vendas" || !strings.Contains(p.got, "| Mês |") {
		t.Fatalf("made: %#v, table %q", res.Data, p.got)
	}
	res, _ = b.dataSheetFromTable(dataEventCtx(url.Values{"scope": {"global"}, "name": {"x"}, "table": {"| a |"}}))
	if res.Data.(map[string]any)["error"] != "not here" {
		t.Fatalf("refused: %#v", res.Data)
	}
}
