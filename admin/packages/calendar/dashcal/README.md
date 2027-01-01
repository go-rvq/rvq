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
