# dashboard

Dashboards of an admin: groups of widgets, registered by any package, and
panels that take them — the home page, a page of a record (a team, a project),
the profile's. Each user customizes every panel. The package's Go
documentation has the whole of it; this is a guide to the **templates**: the
widgets that are made, by the user or by the program, out of one definition
with options.

## A template

A template is a widget with options. Its options are a gorm model that embeds
`InstanceBase`; their form is that model's.

```go
type TaskList struct {
	dashboard.InstanceBase
	TeamID    model.UUID `gorm:"type:uuid"`
	ProjectID model.UUID `gorm:"type:uuid"`
	LabelID   model.UUID `gorm:"type:uuid"`
	Filter    string
	Mode      string
}

group.Template("list", &TaskList{}, func(t *dashboard.TemplateBuilder) {
	t.Title(msg("Tasks")).
		Scope("TeamID", teams).Scope("ProjectID", projects).
		ScopeDependents("LabelID").
		AllowedFor(func(r *http.Request, obj dashboard.Instance) bool { … }).
		Load(func(ctx *web.EventContext, p dashboard.Period) ([]dashboard.Block, error) {
			o := dashboard.OptionsOf[*TaskList](ctx)
			…
		})
	t.Model().Editing("Filter", "Mode", "LabelID", "Title")
})
```

The application migrates the table of the options, as any of its models.

## The program's instances

A panel is born with widgets of a template, each with its options:

```go
tpl := group.GetTemplate("list")
d.Panel("follow").
	Instance(tpl, "overdue", &TaskList{Filter: "overdue", Mode: "list"}, func(i *dashboard.InstanceBuilder) {
		i.Title(msg("Overdue")).Size(dashboard.Half)
	}).
	Instance(tpl, "later", &TaskList{Filter: "later", Mode: "calendar"}, func(i *dashboard.InstanceBuilder) {
		i.Title(msg("Coming weeks")).Size(dashboard.Full)
	}).
	Record(projects, "/follow")
```

- They are there for everyone, in the order given. Do not rename one: what each
  user did with it is kept by its name.
- `i.Order(n)` places one among the widgets of the template's group; without
  it, all have the order of the template.
- The page of the group (`Panel.GroupPage`) shows them too, as their user
  configured them, with the ones the user made.
- **Configure** keeps a copy of the options that is the user's alone — on the
  panel of a record, for that record alone. **Restore the default** drops it.
  The options the form does not show keep the program's values.
- They are removed and added back, never deleted.
- The panel takes the template: a user makes others there.

The layout (the order, the widths, what was removed) is one for all the records
of a panel, as for any widget.

## The context

`Scope` says an option is the record the widget is loaded for. Give the fields
from the top down, as the models are one under the other.

| The panel is | `TeamID` | `ProjectID` |
|---|---|---|
| of a project | the panel's | the panel's |
| of a team | the panel's | asked |
| global (the home) | asked | asked, once the team is chosen |

- What is the panel's is shown in the form, read only, and always wins over
  what was kept or sent.
- What is asked is required. When there is one record alone to choose, it is
  chosen. Changing a field clears the ones under it and the `ScopeDependents`.
- A record chosen is read again — by the user, under its parents — when saved,
  when drawn and before each action. One of another parent is refused; one the
  user no longer reaches is not drawn, and is back when the access is.
- An instance of the program's with something still to choose (on a global
  panel) is drawn, and asks to be configured.

`Records` lets a template with no such option be on the panels of some records;
its `Load` reads the record by `ScopeOf`. In `Allowed` and `AllowedFor`, use
`ScopeOfRequest`.

`Anywhere` lets it be on every panel, global or of a record of any model: of a
template that finds by itself what its options are of. `ScopeRecords` are the
models and the ids of the record of the panel and of those it is under.

## Events of a template

- **Of what it draws.** An event of the application's has no panel. In `Load`,
  `Ref(ctx)` names the widget; send it with the event, and `Resolve(ctx, ref)`
  is the context `Load` had — the scope, the options —, or an error. It reads
  all of it again, as the user of the request: a ref is no right.
- **Of its form.** `FormEvent(name, f)` changes the options as they are in the
  form, unsaved, and the form is drawn again; `FormEventScript(ctx, name)`
  asks for it.

The [calendar of listings](../packages/calendar/dashcal/README.md) uses them.

## Where the user is in it

The period a chart was moved to is not an option: it is where one user is, now. A
widget that has such a state says so — `Stateful()`, of a template or of a widget —,
and its state is in the address of the page: reloaded, gone back to or shared, it is
the same.

- `State(ctx)`, in `Load`, is the state: a short string of the widget's own. It comes
  from the address, so anyone may write it: parse it, and take one of no good as none.
- `StateEvent(ctx, state)` is the script that gives it another one and draws the widget
  again; `state` is a string, or a `web.Var`. `""` takes it out of the address. It is
  nil where there is no widget being loaded.

```go
start := dashboard.State(ctx)            // "", or "2027-01-01"
v.VBtn("Next").Attr("@click", dashboard.StateEvent(ctx, next).Go())
```

What is drawn with a state is never kept in the cache.

## Options no longer good

When an option names something that is gone, do not ignore it: the widget would
show more than was asked. Return `NeedsConfiguring("The label is gone.")` from
`Load`: the widget says it, and where to change it.
