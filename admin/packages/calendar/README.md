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

The week begins on the day of the language (the message `FirstWeekday`), or
on `FirstWeekday(d)`.

## Source

A source is what one use of the calendar shows. It is called **each time the
calendar is drawn**, with the `Args` of `Show`, which go to the browser and
come back: check what they name, as any parameter. Its error is logged, and
the user is told only that the calendar could not be loaded.

- `From`, `To` (`calendar.Date(y, m, d)`; `To` is the first day out): the days
  out are grey, and ‹ › stop there.
- `Conditions`, besides those of the model's listing.
- `Parents`, of a nested model.
- `Mark` and `SelectionBar`: the choice of several, below.

The records come from the model's search, with its permissions and its scope:
nobody sees in the calendar what the listing would not show. Who may not list
them gets a message.

The state — level, date, source, arguments — is in the calendar's event, never
in the address of the page: several calendars on a page do not mix, each with
its `ID`.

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
