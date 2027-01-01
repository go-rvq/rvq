package calendar_test

import (
	"fmt"
	"net/url"
	"time"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/packages/calendar"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/i18n"
)

type Visit struct {
	ID       uint
	Customer string
	At       time.Time
	Price    float64
	Done     bool
}

// The visits of a team in a calendar: each day with its records and its
// total, several of them marked together.
func Example() {
	admin := presets.New(i18n.New())
	visits := admin.Model(&Visit{})

	cal := calendar.New().
		Date("At").
		Levels(calendar.Month, calendar.Week, calendar.Day, calendar.Year).
		Item(func(c *calendar.Context, obj any) calendar.Item {
			v := obj.(*Visit)
			return calendar.Item{Text: v.Customer, Detail: fmt.Sprintf("%.2f", v.Price), Muted: v.Done}
		}).
		TotalBase("price", "price").
		Total("price", presets.Sum("price")).
		Source("open", func(ctx *web.EventContext, args url.Values) (*calendar.Source, error) {
			return &calendar.Source{
				Conditions: []*presets.SQLCondition{{Query: "done = ?", Args: []any{false}}},
				Mark: func(c *calendar.Context, obj any) calendar.Mark {
					if obj.(*Visit).Done {
						return calendar.Mark{Reason: "It is done"}
					}
					return calendar.Mark{}
				},
				SelectionBar: func(c *calendar.Context) h.HTMLComponent {
					return h.Button("Done").Attr("@click", web.Plaid().EventFunc("visits_done").
						Query("ids", web.Var(c.SelectedIDs())).Go())
				},
			}, nil
		})
	visits.Use(cal)

	// in a page, a widget of a dashboard (dashboard.Custom), a tab:
	_ = func(ctx *web.EventContext) h.HTMLComponent {
		return cal.Component(ctx, calendar.Show{ID: "visits", Source: "open"})
	}
}
