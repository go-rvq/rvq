package web

import (
	h "github.com/go-rvq/htmlgo"
)

// EventBaseBuilder is go-plaid-event-base: the events of what is in it with
// no address of their own go to its url, its query with them — a page drawn
// in a dialog of another (go-rvq/rvq#46): its events go to it, its
// portal_id with them, not to the window's —, and a reload in it (an event
// of none, web.GET().Reload(), a PushState of a query) is its reload event
// (Reload): the content drawn again, not the window. Its children take its
// plaid in its slot (v-slot="{ plaid }"); the components inside it, by
// injection. It gives no form nor locals of its own (Scope does).
type EventBaseBuilder struct {
	tag *h.HTMLTagBuilder
}

func EventBase(url string, children ...h.HTMLComponent) *EventBaseBuilder {
	return &EventBaseBuilder{tag: h.Tag("go-plaid-event-base").Attr("url", url).Attr("v-slot", "{ plaid }").Children(children...)}
}

// Query is the query of its events (under theirs).
func (b *EventBaseBuilder) Query(query map[string]string) *EventBaseBuilder {
	if len(query) > 0 {
		b.tag.Attr(":query", h.JSONString(query))
	}
	return b
}

// Reload is the event of a reload in it, query its query.
func (b *EventBaseBuilder) Reload(event string, query map[string]string) *EventBaseBuilder {
	b.tag.Attr("reload-event", event)
	if len(query) > 0 {
		b.tag.Attr(":reload-query", h.JSONString(query))
	}
	return b
}

func (b *EventBaseBuilder) Write(ctx *h.Context) error {
	return b.tag.Write(ctx)
}
