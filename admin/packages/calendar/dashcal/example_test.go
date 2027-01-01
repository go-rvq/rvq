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
