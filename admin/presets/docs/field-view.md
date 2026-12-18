# Field views and forms that fill their area

Two tools for a field too big for the form of its record — a long text, the
SEO of a page — (go-rvq/rvq#41).

## `FieldView`: a field edited apart

```go
mb.FieldView("Body", "content").Label("Content")
```

makes a child of `mb` that is the field `Body` of `mb`'s record, a singleton:

| Address | What |
| --- | --- |
| `…/{id}/content` | its detail (the field alone) |
| `…/{id}/content/edit` | its form (the field alone) |

- **No permission of its own.** It is not in the permission tree; reading it,
  editing it… is asked of the field of the parent's record (`#Body`): who reads
  the field sees the view, who may update the field edits it.
- **The parent's record, the parent's save.** Its record is the parent's of
  the path, fetched by the parent's fetchers, and it is saved by the parent's
  `Saver` — the same as a POST of the parent's Save with that field alone: the
  same validation, record stamp, revisions and activity. The other fields stay
  as they are.
- **The parent's field.** Its component and its setter are the parent's field's
  until changed (`child.Editing().Field("Body")…`).
- It is in the menu of the parent's detail and of the parent's rows to whoever
  reads the field. `ViewedField()` tells the field a model is a view of.

## `Fill`: a form that fills its area

```go
ed := child.Editing().Fill(true)
ed.Field("Body").Fill(true)
child.Detailing().Fill(true)
```

- `EditingBuilder.Fill` / `DetailingBuilder.Fill`: the body of the dialog
  (opened expanded), of the drawer and of the page is a column the height of
  it (`.vx-fill-body`, `.rvq-page--fill` — `presets.PageFillClass`).
- `FieldBuilder.Fill`: that field takes the room left
  (`.rvq-field-fill` — `presets.FieldFillClass`); the other fields are as tall
  as they are.
- A component that fills its field: `vx-tiptap-editor` with `fill`
  (`vuetifyx.VXTipTapEditor(…).Fill(true)`) — no max height, the scroll in the
  text, its panels (go-rvq/rvq#37) the whole height.
