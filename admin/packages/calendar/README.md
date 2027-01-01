# calendar

Draws the records of a model in a calendar, by a date of theirs. It is a
plugin of the model (`mb.Use`); what shows it — a widget of a dashboard, a
page, a tab — asks for its component. The model's listing does not change.

```go
cal := calendar.New().
	Date("DueAt").
	Levels(calendar.Month, calendar.Week, calendar.Day, calendar.Year).
	Item(func(c *calendar.Context, obj any) calendar.Item {
		t := obj.(*Task)
		return calendar.Item{Text: t.Title, Detail: t.Price(), Color: "error", Actions: doneButton(t, c.Reload())}
	}).
	TotalBase("price", "tasks.price").
	Total("price", presets.Sum("price")).
	Source("open", func(ctx *web.EventContext, args url.Values) (*calendar.Source, error) { … })
tasks.Use(cal)

// where it is shown
cal.Component(ctx, calendar.Show{ID: "my-tasks", Source: "open", Args: url.Values{"team": {"7"}}})
```

A whole one is in [example_test.go](example_test.go).

## Levels

| Level | Shows | A click |
|---|---|---|
| `Day` | its records, with their actions | opens the record |
| `Week` | seven days, each with its records and totals | on the day: `Day` |
| `Month` | a grid; of each day some records (`MonthItems`, 3) and "+n" | on a record: its card, with the actions; on the day: `Day` |
| `Year` | twelve months, how many records and their totals, no record | on the month: `Month` |
| `List` | the records in the order of their dates, 25 a page | opens the record |
| `Table` | the list, with the columns of the model's listing | opens the record |

`List` and `Table` have no period: ‹ › change the page, and the first one is at
the first record. They have no totals, and a late page reads the ones before
it. `Table` is of one listing: with layers of several turned on, it is not
offered, and a calendar that was at it shows the list.

The first of `Levels` is the one it opens at, in the period of the record
nearest to today. Changing the level keeps the date. An empty period keeps the
grid and the navigation.

Narrower than 560px — the calendar, not the screen — a month shows marks, and
under it the list of the day touched.

## The day of a record

- A column `DATE` is a day, the same for everyone.
- Any other is an instant: its day is the one in the zone of who uses the
  calendar (`presets.Builder.TimeLocationFunc`), as "today" is.
- `InZone(loc)`: a timestamp that keeps days, as their midnight in `loc`.
- `WholeDays(bool)` says which one, where the type of the column does not.
- Both are of the calendar's `Date`; with names of fields after
  (`InZone(loc, "DoneAt")`), of those a `Source.Date` names.

The week begins on the day of the language (the message `FirstWeekday`), or
on `FirstWeekday(d)`.

## Source

A source is what one use of the calendar shows. It is called **each time the
calendar is drawn**, with the `Args` of `Show`, which go to the browser and
come back: check what they name, as any parameter. Its error is logged, and
the user is told only that the calendar could not be loaded.

- `Date`: the field of the date, when it is not the calendar's.
- `From`, `To` (`calendar.Date(y, m, d)`; `To` is the first day out): the days
  out are grey, and ‹ › stop there.
- `Conditions`, besides those of the model's listing.
- `Filter`: a filter of that listing, as its address has it
  (`"f_status=open&active_filter_tab=late"`). One the listing no longer has is
  an error, not ignored: more would be shown than was asked.
- `Parents`, of a nested model.
- `Mark` and `SelectionBar`: the choice of several, below.

The records come from the model's search, with its permissions and its scope:
nobody sees in the calendar what the listing would not show. Who may not list
them gets a message.

The state — level, date, source, arguments — is in the calendar's event, never
in the address of the page: several calendars on a page do not mix, each with
its `ID`.

## What a calendar says for all its sources

- `Dates("DueAt", "DoneAt")`: the fields its days may be by. The first is its
  date; the others are offered where who uses it chooses one.
- `Mark` and `SelectionBar`, of the sources with no `Mark` of their own.

`calendar.Of(mb)` is the calendar installed in a model: what lets others show
it — the widget of [dashcal](dashcal/README.md), where the user connects the
listings.

## Several calendars, one over the other

`Layers(name, f)` is a source of several calendars — layers —, each with its
name and its color, that who uses it turns on and off. It is shown as any
source, by its name.

```go
cal.Layers("team", func(ctx *web.EventContext, args url.Values) ([]*calendar.Layer, error) {
	return []*calendar.Layer{
		{ID: "open", Label: "To do", Color: "primary", Source: &calendar.Source{Conditions: open}},
		{ID: "done", Label: "Done", Color: "success", Off: true,
			Source: &calendar.Source{Date: "DoneAt", Conditions: done}},
		{ID: "meetings", Label: "Meetings", Group: "Others", Calendar: meetingsCal},
	}, nil
})
```

| `Layer` | |
|---|---|
| `ID` | letters, digits, `_` and `-`; unique |
| `Label`, `Icon` | in the list, and on its records |
| `Color` | of the theme (`primary`, `error`…) or `#rrggbb`; none: one of a palette, by the `ID` |
| `Group` | the title it is under in the list |
| `Off` | it begins turned off |
| `Calendar` | the calendar of another model, installed in it; none: this one |
| `Source` | what it shows |
| `Totals` | its totals in the days and the months too |
| `Problem` | why it may not be shown (a setting no longer good): it is said, and nothing of it is read |

With one layer alone no list is drawn, and it is always on. A calendar with no
`Date` may be installed for its `Layers` alone, each then with its `Calendar`.

As `Source`, `f` is called each time the calendar is drawn: the layers may be
of the user, of their permissions, of the database.

- **The color tells the records of a layer in every level**: the background
  and the bar of a record, the mark of a day on a narrow calendar, the count of
  a month in a `Year`. `Item.Color` is then of the icon and the detail alone.
  The card of a record and a screen reader say the name of its layer.
- **Each layer is searched as its model's listing**, with its permissions. One
  whose records the user may not list is not there. Only those on are read.
- **An error is of one layer**: it is logged, the list says so, the others are
  drawn. An error of `f`, an `ID` bad or repeated, is of the calendar.
- A day shows first the records of whole days, then by the hour, then in the
  order of the layers; "+n" counts all of them.
- **Totals are not summed across layers** — a record may be in two. The list
  has those of each; the days and the months, of the layers with `Totals`, or
  of the only one on.
- The days out of every layer on are grey.
- **The marked are of one listing** (a model, under the same parents): the
  first marked says which, and `SelectionBar` is the one of its layer. The
  layers of one listing share theirs: the first with a `SelectionBar` gives
  it. Turning off the layers a record was marked in unmarks it.

Narrower than 800px, the list opens by its button.

What is on is kept by the browser (`localStorage`), for the user and the
calendar (`Show.ID`), only where it differs from how the layers begin: a new
layer is as `Off` says. A page opened with another choice is then drawn twice.
`LayersState(load, save)` keeps it in a place of the application's, and the
page is drawn once.

## Sums of periods

`Measure(expr, unit)` is the one number a chart sums of the records, where the
totals above may be several. `unit` says how it is written, of each group of
`TotalsGroupBy`. Without a `Measure`, it is how many records there are.

```go
tasks.Use(calendar.New().Date("DueAt").
	TotalBase("price", "tasks.price").
	TotalsGroupBy("tasks.currency", nil).
	Measure("SUM(price)", func(ctx *web.EventContext, currency string) calendar.Unit {
		return calendar.Unit{Label: currency, Number: vuetifyx.VXChartNumber{Prefix: "$", Thousands: ",", Decimal: ".", Decimals: 2}}
	}))
```

`Sums(ctx, source, days…)` are its values in the consecutive periods that begin
on each of the days, the last one the end: one query, no record read, and the
same search of the calendar — its rights, its conditions, its days. The widget
[chart](dashcal/README.md#the-chart) is made of them.

## Totals

`Total(name, expr)` is an aggregate over the columns of `TotalBase`, made by
the database for the period, for each of its days, for each month of a year.
`TotalsGroupBy(expr, label)` makes one of each value — amounts of two
currencies are never summed. `Label`, `Format` and `Color` say how it is shown.

A `Year` reads no record, a `Month` only those it shows.

## Actions

`Item.Actions` are buttons of yours, in the line of a day or a week and in the
card of a month. `c.Reload()` is the script that draws the calendar again where
it is. `Item.Open` is the script that opens a record; without it, its detail
opens in a dialog, for who may read it, and a save there draws the calendar
again.

What an action opens goes out of the calendar, which may be drawn again under
it:

- `c.Do(script, then…)` runs a script that opens its dialog in the portal
  `c.DialogPortal()`; done there, every calendar of the page is drawn again,
  each where it is, after the scripts `then` (`c.EndSelection()`);
- `c.New(listing, query, then…)` opens the form of a new record of any
  listing, by its address; `query`, an expression, is the query of it, which
  that form reads. A bill with the tasks marked:
  `c.New("/admin/bills", "'tasks=' + "+c.SelectedIDs()+".join(',')", c.EndSelection())`.

- `c.Redraw()` draws the calendars again now: for an action that changes a
  record by itself, with no dialog.

`OnDone(js)` of the calendar runs after them: for what else of the page shows
what was changed.

In a layer, and in a source with `Parents`, `c` is a request under them: what
draws a record finds there whose it is, on any page.

## Marking several

With `Source.Mark` the calendar has a button that begins the choice; Esc
leaves it. `Mark` says whether a record may be marked:

- `Reason`: why not — shown on the record;
- `Group`, `GroupReason`: only records of one group go together, the one of
  the first marked;
- `Data`: kept with it, for a sum in the bar.

What is marked is kept across periods and levels. In a `Year` nothing is
marked. `SelectionBar` are the buttons of what is marked: `c.SelectedIDs()` is
the expression of the ids, `c.Selection()` of `{on, items: {id: {group,
data}}}`, `c.EndSelection()` the script that leaves it.

**The event that acts on them checks each one again**: `Mark` is for the
screen. `Show.Selection` names a reactive object of the page's own, to share
what is marked with other components.

## Keyboard

In the grid of a month: arrows, a day and a week; Home and End, the week; Page
Up and Page Down, a month; Enter, the day.

## Texts

`ConfigureMessages` registers the words in English and Portuguese (Brazil);
another language translates the module `admin/packages/calendar`. Every text of
a record is drawn inert, never as a template of the page.

## Databases

Tested on SQLite and PostgreSQL. A month uses a window function
(`ROW_NUMBER`).
