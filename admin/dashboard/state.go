package dashboard

import (
	"context"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"net/http"

	"github.com/go-rvq/rvq/web"
)

// The state of a widget is where who looks at it is in it — the period a chart
// was moved to, say —: in the address of the page, to go back to it and to
// share it, and in nobody's options. A widget that has one says so
// (WidgetBuilder.Stateful, TemplateBuilder.Stateful); its load reads it
// (State), and what it draws changes it (StateEvent).

const (
	// paramState is the state, in the load of a widget; paramStateSet says it
	// is a new one, to be put in the address of the page.
	paramState    = "widget_state"
	paramStateSet = "widget_state_set"
	// maxState is how long a state is at most
	maxState = 200
)

// Stateful: it has a state of who looks at it, in the address of the page
// (State).
func (b *WidgetBuilder) Stateful() *WidgetBuilder { b.w.Stateful = true; return b }

// stateKey is the name of the state of w in the address of a page.
func stateKey(w *Widget) string {
	f := fnv.New32a()
	_, _ = f.Write([]byte(w.ID))
	return fmt.Sprintf("w_%x", f.Sum32())
}

// stateOf is the state of w in a request: its load's, else what the address
// of the page has.
func stateOf(r *http.Request, w *Widget) string {
	s := ""
	if r.FormValue("widget") == w.ID {
		s = r.FormValue(paramState)
	} else {
		s = r.URL.Query().Get(stateKey(w))
	}
	if len(s) > maxState {
		return ""
	}
	return s
}

// stateNow is the script of the state of w in the address of the page, asked
// by an event ($event).
func stateNow(w *Widget) string {
	const win = "$event.target.ownerDocument.defaultView"
	return fmt.Sprintf(`(new (%s.URLSearchParams)(%[1]s.location.search).get(%q) || "")`, win, stateKey(w))
}

// stateScript puts the state of w in the address of the page.
func stateScript(w *Widget, state string) string {
	s, _ := json.Marshal(state)
	return fmt.Sprintf(`{ const u = new URL(window.location.href), s = %s; s ? u.searchParams.set(%q, s) : u.searchParams.delete(%[2]q); window.history.replaceState({url: u.href}, "", u.href) }`,
		s, stateKey(w))
}

type statedKey struct{}

// stated is the widget being loaded.
type stated struct {
	b *Panel
	w *Widget
	p Period
}

func withStated(ctx *web.EventContext, s *stated) *web.EventContext {
	c := *ctx
	c.R = ctx.R.WithContext(context.WithValue(ctx.R.Context(), statedKey{}, s))
	return &c
}

// State is the state of the widget being loaded: of who looks at it, as the
// address says it — never to be trusted. "", none.
func State(ctx *web.EventContext) string {
	if s, ok := ctx.R.Context().Value(statedKey{}).(*stated); ok {
		return stateOf(ctx.R, s.w)
	}
	return ""
}

// StateEvent is the script that gives the widget being loaded another state —
// a string, or a web.Var —, and loads it again; nil, no widget with one is.
func StateEvent(ctx *web.EventContext, state any) *web.VueEventTagBuilder {
	s, ok := ctx.R.Context().Value(statedKey{}).(*stated)
	if !ok {
		return nil
	}
	ev := s.b.loadEvent(ctx.R, s.w, s.p)
	if IsFull(ctx) {
		ev = s.b.fullLoadEvent(ctx.R, s.w, s.p)
	}
	return ev.Query(paramState, state).Query(paramStateSet, "1").Query("refresh", "1")
}
