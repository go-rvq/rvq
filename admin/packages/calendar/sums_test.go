package calendar

import (
	"errors"
	"net/http/httptest"
	"slices"
	"strconv"
	"testing"

	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/perm"
	"github.com/go-rvq/rvq/x/ui/vuetifyx"
)

// The sums of a source in consecutive periods are, by group, those of the
// records the calendar shows there.
func TestSums(t *testing.T) {
	a := newApp(t, "DueAt", func(a *app) {
		a.b.Measure("SUM(amount)", func(_ *web.EventContext, group string) Unit {
			return Unit{Label: group, Number: vuetifyx.VXChartNumber{Prefix: group + " ", Decimals: 2}}
		})
	})
	task := func(id uint, team uint, day string, amount float64, currency string, secret bool) calTask {
		return calTask{ID: id, TeamID: team, Title: "t", DueAt: at(day), Starts: at("2027-01-01 00:00"), Amount: amount, Currency: currency, Secret: secret}
	}
	a.db.Create([]calTask{
		task(1, 1, "2026-12-31 23:59", 1000, "R$", false), // before them
		task(2, 1, "2027-01-01 00:00", 10, "R$", false),
		task(3, 1, "2027-01-31 23:59", -4, "R$", false),
		task(4, 1, "2027-01-15 10:00", 7, "US$", false),
		task(5, 1, "2027-02-01 00:00", 5, "R$", false),
		task(6, 1, "2027-02-02 00:00", 500, "R$", true), // not of who reads
		task(7, 2, "2027-01-15 10:00", 300, "R$", false),
		task(8, 1, "2027-03-01 00:00", 2000, "R$", false), // after them
	})
	ctx := &web.EventContext{R: httptest.NewRequest("GET", "/admin", nil)}
	jan, feb, mar := Date(2027, 1, 1), Date(2027, 2, 1), Date(2027, 3, 1)
	parent := func(s string) *Source {
		id, err := a.mb.Parents()[0].ParseRecordID(s)
		if err != nil {
			t.Fatal(err)
		}
		return &Source{Parents: []model.ID{id}}
	}
	check := func(name string, s *Source, want map[string][]float64) {
		t.Helper()
		a.read = 0
		got, err := a.b.Sums(ctx, s, jan, feb, mar)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if a.read != 0 {
			t.Errorf("%s: %d records read", name, a.read)
		}
		if len(got) != len(want) {
			t.Errorf("%s: %+v", name, got)
		}
		for _, g := range got {
			var vs []float64
			for _, v := range g.Values {
				f, _ := strconv.ParseFloat(v, 64)
				vs = append(vs, f)
			}
			if !slices.Equal(vs, want[g.Group]) {
				t.Errorf("%s: %s: %v, not %v", name, g.Group, vs, want[g.Group])
			}
		}
	}
	check("of a team", parent("1"), map[string][]float64{"R$": {6, 5}, "US$": {7, 0}})
	check("of another", parent("2"), map[string][]float64{"R$": {300, 0}})
	s := parent("1")
	s.Conditions = []*presets.SQLCondition{{Query: "amount > ?", Args: []any{0}}}
	check("filtered", s, map[string][]float64{"R$": {10, 5}, "US$": {7, 0}})
	s = parent("1")
	s.From = Date(2027, 2, 1)
	check("within the days of the source", s, map[string][]float64{"R$": {0, 5}})
	s = parent("1")
	s.To = Date(2026, 12, 1)
	check("none of them", s, nil)

	if u := a.b.UnitOf(ctx, "R$"); u.Number.Format(-1.5) != "R$ -1.50" {
		t.Errorf("the unit: %+v", u)
	}
	// with no measure, how many there are
	a.b.Measure("", nil)
	check("counted", parent("1"), map[string][]float64{"": {3, 1}})

	if _, err := a.b.Sums(ctx, parent("1"), feb, jan); err == nil {
		t.Error("periods out of order")
	}
	if _, err := a.b.Sums(ctx, parent("1"), feb); err == nil {
		t.Error("no period")
	}
	a.denied = true
	if _, err := a.b.Sums(ctx, parent("1"), jan, feb); !errors.Is(err, perm.PermissionDenied) {
		t.Errorf("who may not list them: %v", err)
	}
}
