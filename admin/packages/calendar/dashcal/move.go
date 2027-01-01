package dashcal

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/dashboard"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/inert"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
)

// maxMoves is how many steps a chart is moved at most, each way.
const maxMoves = 1200

// moved is where who looks at a chart moved it to: the state of its widget
// (dashboard.State), in the address of the page.
type moved struct {
	// start is the day it begins at; zero, today. Its year is the base its
	// steps are counted from (Step).
	start time.Time
	// by is how many steps it was moved from there.
	by int
}

// movedOf reads the state "2025-01-01", "2025-01-01~2", "~-1": of no good, none.
func movedOf(state string) (m moved) {
	day, by, _ := strings.Cut(state, "~")
	if d, err := time.Parse(time.DateOnly, day); err == nil && d.Year() >= 1900 && d.Year() <= 2200 {
		m.start = d
	}
	if n, err := strconv.Atoi(by); err == nil {
		m.by = min(max(n, -maxMoves), maxMoves)
	}
	return
}

func (m moved) String() (s string) {
	if !m.start.IsZero() {
		s = m.start.Format(time.DateOnly)
	}
	if m.by != 0 {
		s += "~" + strconv.Itoa(m.by)
	}
	return
}

// mover are the buttons that move the chart: a step back, the one it is at
// (name), a step on, today, and the day it begins at.
func (k *kit) mover(ctx *web.EventContext, m moved, name string) h.HTMLComponent {
	to := func(state any) string {
		if ev := dashboard.StateEvent(ctx, state); ev != nil {
			return ev.Go()
		}
		return ""
	}
	if to("") == "" {
		return nil
	}
	msgs := GetMessages(ctx.Context())
	at := func(by int) string { return to(moved{m.start, m.by + by}.String()) }
	start := ""
	if !m.start.IsZero() {
		start = m.start.Format(time.DateOnly)
	}
	goDay := strings.TrimRight(to(web.Var("$event.target.value")), "; ")
	return h.Div(
		iconBtn("mdi-chevron-left", msgs.PreviousStep, at(-1)).Attr("data-dashcal-move", "-1"),
		h.Div(inert.Text(name)).Class("text-subtitle-2 text-center").Style("min-width: 110px").Attr("data-dashcal-at", m.String()).Attr("aria-live", "polite"),
		iconBtn("mdi-chevron-right", msgs.NextStep, at(1)).Attr("data-dashcal-move", "1"),
		v.VBtn(msgs.Today).Size(v.SizeSmall).Variant(v.VariantText).Disabled(m == moved{}).Attr("@click", to("")).Attr("data-dashcal-today", true),
		v.VTextField().Type("date").Label(msgs.StartsAt).Density(v.DensityCompact).Variant(v.VariantOutlined).HideDetails(true).
			ModelValue(start).Style("max-width: 180px").Attr("min", "1900-01-01", "max", "2200-12-31").
			// (one chosen in its calendar is asked at once; one typed, when it is
			// left or by Enter: each digit is a change of it, a year of one too)
			Attr("@pointerdown", `$event.target.dataset.typed = ""`, "@keydown", `$event.target.dataset.typed = "1"`).
			Attr("@change", `$event.target.dataset.typed || (`+goDay+`)`, "@keyup.enter", `$event.target.blur()`).
			Attr("@blur", fmt.Sprintf(`$event.target.dataset.typed && $event.target.checkValidity() && $event.target.value !== %q && (%s)`, start, goDay)).
			Attr("data-dashcal-start", start),
	).Class("d-flex flex-wrap align-center ga-1 mb-2").Attr("data-dashcal-mover", true)
}
