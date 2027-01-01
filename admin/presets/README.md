# presets

`presets` is the core of the `go-rvq/rvq` admin: it turns a Go model into a full
CRUD resource — **listing**, **editing**, **creating** and **detailing** — driven
by a declarative **fields** layer, with pluggable **data operators**,
**permissions** and **i18n**.

## Quick start

```go
import (
    "github.com/go-rvq/rvq/admin/presets"
    "github.com/go-rvq/rvq/admin/presets/gorm2op"
    "github.com/go-rvq/rvq/x/i18n"
)

b := presets.New(i18n.New())             // the admin Builder
b.DataOperator(gorm2op.DataOperator(db)) // default persistence (GORM)

post := b.Model(&Post{})                 // register a resource
post.Listing("Title", "Status")          // list columns
post.Editing("Title", "Body", "Status")  // edit form fields
post.Detailing("Title", "Body")          // detail view
```

Mount `b` as an `http.Handler`.

## Concepts

| Type | Role |
| --- | --- |
| `Builder` | The admin. Holds models, i18n, permissions, the default data operator; created with `New(i18n.Builder)`. |
| `ModelBuilder` | One resource. Exposes `Listing` / `Editing` / `Creating` / `Detailing`. |
| `ListingBuilder` | The index list (read-only table) — columns, filters, bulk actions, pagination. |
| `EditingBuilder` / `CreatingBuilder` | The edit / create form — fields, validators, save hooks. |
| `DetailingBuilder` | The read-only detail view — fields, actions, tabs. |
| `FieldsBuilder` / `FieldBuilder` | The fields layer: which fields, their layout, component and setter. |
| `FieldContext` | Per-render field state (obj, form key, mode, label, errors…). |
| `DataOperator` | Persistence abstraction (search/fetch/save/delete); `gorm2op` is the GORM impl. |
| `Plugin` | A unit installed with `b.Use(...)` (e.g. `activity`, `login`, packages). |

## Messages of an event

What an event says to the user goes in its context, and is shown once:

```go
mb.RegisterEventFunc("archive", func(ctx *web.EventContext) (r web.EventResponse, err error) {
	n, err := archive(ctx)
	if err != nil {
		return r, err // the event ends: its error is shown
	}
	ctx.ShowMessage(fmt.Sprintf("%d archived", n)) // of success
	if n > 100 {
		ctx.ShowMessage("The index is rebuilt in a few minutes", "warning")
	}
	r.Reload = true
	return
})
```

- `ctx.ShowMessage(msg, color...)` adds a text, a `*web.FlashMessage` or an
  error to `ctx.Flash`, and returns the message (`SetDetail`, `Persistent`,
  `Body`…). `ctx.ShowError(err)` adds an error, the event going on.
- Only the `EventHandlerWrapper` draws them, in the portal `flash` — the
  application's, outside the page: a reload or a push state of the event does
  not take the message away. Every event runs in one — the models', the
  pages', those registered in the `web.Builder`. A layout of your own has a
  `presets.PageFlash(ctx)`: the message that comes with a whole page (after a
  redirect), by its cookie.
- An action, a bulk action, a save, a delete has a default message, shown when
  `ctx.Flash` is empty.
- A message means done: the dialog of the action closes. An error keeps it
  open and is shown in it. `*web.ValidationErrors` come before any message:
  the form is shown again, with them.
- `vars.presetsMessage` is of what is born in the browser (a request that
  failed, a file refused as it is dropped): no Go code writes it for a message
  of the server (`TestOneWayOfMessages`).

| Before | Now |
|---|---|
| `presets.ShowMessage(&r, text, "")` | `ctx.ShowMessage(text)` |
| `presets.ShowMessage(&r, err.Error(), "error"); return r, nil` | `return r, err` |
| `ctx.FlashMessage(text)` | `ctx.ShowMessage(text)` |
| `presets.AddFlashMessage(ctx, m)` | `ctx.ShowMessage(m)` |
| `ListingDoBulkActionOptions.Flash = text` | `ctx.ShowMessage(text)` |
| `ctx.Flash = err.Error()` in a bulk action | `return err` |
| `presets.RespondFlash(&r, m)`, `presets.RenderFlash(m)` | `ctx.ShowMessage(m)`, `presets.PageFlash(ctx)` |

## Documentation

Detailed docs live under [`docs/`](docs/):

- [Getting started](docs/getting-started.md) — the Builder, registering models, plugins, data operator.
- [Models](docs/models.md) — Listing / Editing / Creating / Detailing.
- [Child models](docs/children.md) — the records of a record as a model under it: registering (`NewNestedSliceBuilder`, `TakeFieldAsChild`, `AddChild`), read only (`SetReadonly`), actions in the row, labels from the messages.
- [Fields](docs/fields.md) — FieldsBuilder, FieldBuilder, FieldContext, the default component funcs, and `MustInput`.
- [List editor & tables](docs/list-editor.md) — nested slices, the client-side list editor, and the table renderer.
- [Record IDs](docs/record-id.md) — how primary keys are encoded/parsed.
- [Record paths](docs/record-path.md) — a record, page or action as text, its admin address, and the page of an action.
- [Listing filters](docs/listing-filters.md) — filter items, tabs, and filters fixed by the URL (`f_!key` locked, `f_!!key` hidden; `FixFilter`, `FixFilterTab`).
- [Field views and filling forms](docs/field-view.md) — a field edited apart with the field's permissions (`FieldView`), and a form that fills its area (`Fill`).
- [Conventions](docs/conventions.md) — what the models do the same way (the record a record belongs to: a chip at the top of its detailing and editing).

## Feature map

```
Builder (New)
  Model
    Listing        — columns, Filter Menu/Tabs, Bulk Actions (UpdateForm/UpdateFunc), pagination
    Editing        — fields, validators, SaveFunc; multiple forms by name
    Creating       — the create form (derived from Editing)
    Detailing      — fields, Actions (UpdateForm/UpdateFunc), tabs
  Fields           — FieldsBuilder / FieldBuilder / FieldContext, nested (slice/struct)
  DataOperator     — gorm2op (search/fetch/save/delete + callbacks)
  Use(Plugin...)   — activity, login helpers, packages
```
