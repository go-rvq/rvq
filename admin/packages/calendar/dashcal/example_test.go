package dashcal_test

import (
	"context"

	"github.com/go-rvq/rvq/admin/dashboard"
	"github.com/go-rvq/rvq/admin/packages/calendar"
	"github.com/go-rvq/rvq/admin/packages/calendar/dashcal"
	"github.com/go-rvq/rvq/admin/presets"
)

// The late tasks of a project, on the page of its panel.
func Example() {
	var (
		d               *dashboard.Builder
		projects, tasks *presets.ModelBuilder // the tasks are under the projects
	)
	register := func() {
		tasks.Use(calendar.New().Dates("DueAt", "DoneAt"))
		tpl := dashcal.Install(d.Group("calendars"))
		d.Panel("follow").
			Instance(tpl, "late", &dashcal.Widget{
				Period: dashcal.Overdue, Level: string(calendar.List),
				Connections: dashcal.Connections{{Listing: tasks.ID(), Filter: "f_status=open", Color: "error"}},
			}, func(i *dashboard.InstanceBuilder) {
				i.Title(func(context.Context) string { return "Late" }).Size(dashboard.Half)
			}).
			Record(projects, "/follow")
	}
	_ = register // called where the admin is made
}

// What is done and what is to do of a project, by month, on the page of its
// panel; of every project, on the home.
func ExampleInstallChart() {
	var (
		d               *dashboard.Builder
		projects, tasks *presets.ModelBuilder // the tasks are under the projects
	)
	register := func() {
		tpl := dashcal.InstallChart(d.Group("calendars"))
		months := func(all bool) *dashcal.Chart {
			return &dashcal.Chart{By: string(calendar.Month), Before: 3, After: 6, Total: true, Connections: dashcal.Connections{
				{ID: "done", Listing: tasks.ID(), Date: "DoneAt", Filter: "f_status=done", Color: "#2e7d32", All: all},
				{ID: "open", Listing: tasks.ID(), Filter: "f_status=open", Color: "#a5d6a7", All: all},
			}}
		}
		d.Panel("follow").Instance(tpl, "months", months(false)).Record(projects, "/follow")
		d.Panel(dashboard.PanelHome).Instance(tpl, "months", months(true)).Home()
	}
	_ = register // called where the admin is made
}
