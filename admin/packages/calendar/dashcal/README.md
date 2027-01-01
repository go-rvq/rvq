# dashcal

A widget of a [dashboard](../../../dashboard/README.md): a calendar of the
listings its user connects to it. Each is a
[layer](../README.md#several-calendars-one-over-the-other), with its name, its
color, its date and a filter of the listing. Any model with a calendar may be
connected; nothing else is asked of it.

```go
// a model whose listing may be connected
tasks.Use(calendar.New().
	Dates("DueAt", "DoneAt").
	Mark(canBePaid).SelectionBar(payButton))

// the widget, in a group of the dashboard
tpl := dashcal.Install(group)

// a panel born with one of them; its users make others
d.Panel("follow").
	Instance(tpl, "late", &dashcal.Widget{
		Period: dashcal.Overdue, Level: string(calendar.List),
		Connections: dashcal.Connections{
			{Listing: "projects.tasks", Filter: "f_status=open", Color: "error"},
		},
	}, func(i *dashboard.InstanceBuilder) { i.Title(msg("Late")) }).
	Record(projects, "/follow")
```

The application migrates `dashcal.Widget` (the table `dashboard_calendars`).
Install it once: its group says where it is offered.

## Options

| `Widget` | |
|---|---|
| `Period` | the days: `All`; `Overdue`, `RestOfWeek` (from today on) and `AfterWeek`, each day in one of the three; `ThisWeek` (the whole of it), `NextWeeks` (the four after this one), `Days7`, `Days30`, `Custom` (`From` and `To`, both of it) |
| `Level` | the one it opens at, of those of the calendar |
| `Connections` | the listings, at most 12; the order is that of the list |

| `Connection` | |
|---|---|
| `Listing` | the id of the model, `ModelBuilder.ID()`; of one under another, `projects.tasks` |
| `Name`, `Color` | by default the name of the model (and of the record it is under), a color of its own |
| `Date` | one of the calendar's `Dates`; by default the first |
| `Filter` | as the address of the listing has it: `f_status=open&active_filter_tab=late` |
| `Parents` | the records a nested listing is under, from the top |
| `Off` | it begins turned off |
| `ID` | tells it from the others; set it when a listing is connected twice |

The periods are of today, each time it is drawn. The dashboard's own period
does not change them.

The form is the same for all of them: the tabs and the filters it offers are
the listing's, drawn by the component of its page. Nothing is mapped by hand:
a filter added to the listing is offered there.

## The chart

`InstallChart` makes a second widget: the same connections, in a chart by
month, week, day, fortnight, quarter… Each connection is a series, what its records
[sum](../README.md#sums-of-periods) in each step: what a calendar of the same
connection shows there.

```go
charts := dashcal.InstallChart(group)

d.Panel("follow").Instance(charts, "months", &dashcal.Chart{
	By: string(calendar.Month), Before: 3, After: 6, Total: true,
	Connections: dashcal.Connections{
		{ID: "done", Listing: "projects.tasks", Date: "DoneAt", Filter: "f_status=done", Color: "#2e7d32"},
		{ID: "open", Listing: "projects.tasks", Filter: "f_status=open", Color: "#a5d6a7"},
	},
})
```

The application migrates `dashcal.Chart` (the table `dashboard_charts`).

| `Chart` | |
|---|---|
| `By` | the step: `calendar.Month`, `Week` or `Day`, or several of a unit: `dashcal.Step{N: 3, Unit: dashcal.Months}.By()` |
| `Before`, `After` | how many steps around the one of today, at most 120 in all; with no `By`, 3 and 6 months |
| `Shape` | `Stacked` (what is below zero, under it), `Bars`, `Line` |
| `Total` | the sum of the connections turned on: a line, its value, and that of each step under its label |
| `Connections` | as the calendar's; `All` is of the chart alone |
| `Only` | the records of `All` it is of, their ids comma separated; none, every one |

- **The list beside it** turns each connection on and off, and the total is of
  those on. The browser keeps the choice, of each user and widget.
- **A step clicked** opens its records under the chart, in a calendar of the
  same connections. Closed, the chart is loaded again.
- **Values of several groups** (currencies) are never added up: a chart for
  each.
- **`Connection.All`** is of every record above the listing the user may list,
  and whose listing they may: on a panel of all the projects, the tasks of each
  one added up. A step clicked tells first what each has, and opens one. What
  is the panel's is the panel's, `All` or not. More than 200 records are
  refused, and said.
- **The total adds the connections up**: a record in two of them counts twice.
  The form says so when a listing is connected twice.
- **The steps are counted from January** of this year, and go on from there,
  after it and before it: a fortnight is half a month (1–15, 16 on), two weeks
  are 14 days from the week January 1 is in, 24 months are 2027–2028.
- **It is moved** a step back and on, back to today, or to begin at a day: then
  the steps are counted from January of the year of that day (2026: 2026–2027).
  Where it is is kept in the address of the page, not in its options: one goes
  back to it, and shares it (`TemplateBuilder.Stateful` of the dashboard).
- **Every chart offers** the day, the week, the fortnight, the month, two
  months, the quarter, the half-year and the year. `Steps`, in
  `InstallChart(g, func(t *dashcal.ChartBuilder) { t.Steps(…) })`, gives the
  ones of the application in their place, each with its name:
  `{Step: dashcal.Step{N: 24, Unit: dashcal.Months}, Name: "Biennial"}`; `StepName`, how
  each one is called in the axis ("1st quarter of 2027"). A chart keeps the
  step, not its name: one no longer there stays as it was.
- `Notice`, in `InstallChart(g, func(t *dashcal.ChartBuilder) { t.Notice(…) })`,
  is what the application says under it: what the listings do not have.

It makes a query for each connection and each record of `All`.

## Of the record of the panel

On the panel of a project, a listing under projects is of that project: its
parent is not asked, and wins over what was kept or sent. On another panel the
form asks for each record above the listing, one after the other.

## What it never does

- **Show more than was asked.** A filter, a tab, an option or a date the
  listing no longer has, a record above it that is gone: the connection says
  so, and nothing of it is read. The others are drawn.
- **Show what the user may not see.** Each is searched as its listing, by the
  user who looks at it: the program's widget shows each one their own. A
  listing they may not list is not there, nor said to be.
- **Send its filters to the browser.** Its events carry the name of the widget
  and read the options again.

## Limits

- On the panel of a record, the user must be able to read the records that one
  is under; without it, the events of the calendar answer that it is not
  available.
- It is not cached: each load reads the listings turned on.
