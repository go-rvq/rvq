# Conventions

What the models of an admin do the same way, so a user meets one behavior
everywhere.

## The record a record belongs to: a chip at the top

A record that belongs to another — the parent of a hierarchy, the record it
came from, the first of a series it is a member of — shows that record **at
the top of its detailing and of its editing**: a field with the label of the
relation and, as its value, the **chip of the record** (its title).

- **The chip is the helper's** — `helper.RecordChip`
  ([go-rvq/rvq#50](https://github.com/go-rvq/rvq/issues/50)) —, the same chip
  the read-only `ModelSelectorBuilder` draws in the detailing
  (`ReadonlyComponentOfRecord`). Never a link or a chip of its own: one chip,
  one behavior.
- **Its click opens the record's detail in the overlay after the current
  one** — a page: a right drawer; a drawer: a dialog; a dialog: no click —,
  else its form when the model has no detailing; its middle click (or
  Ctrl/Cmd) opens the address of its detail in a new tab
  (`ModelInfo.DetailingHref`, which follows `SetDetailingHrefFunc`). In a form,
  the detail opens over the form, which keeps what was typed.
- **Without read permission** on that record, the chip is its title alone,
  no click.
- **First in the layout**, above the tabs (`FieldsGroup`s), so it is seen
  before the record's own fields; in the editing it is read-only — the
  relation is changed where it is made, not by this field.
- **Only when it applies**: a record that belongs to none shows no field (its
  component returns nil). What only the owner of the relation has — a tab
  that manages the members, say — has a `FieldsGroup.Condition` and is not
  drawn in the members.
- **More about the relation goes beside the chip** (the position of the
  member, "3 of 12"; a state), as text or chips of its own, never in the
  record chip's text — that is the record's title.

```go
// the first field of the detailing and of the editing of an item: the
// series it is a member of
series := func(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
	it := field.Obj.(*Item)
	if it.SeriesID == 0 {
		return nil
	}
	chip := helper.RecordChip(ctx, seriesModel, seriesModel.MustParseRecordID(it.SeriesID), it.SeriesTitle)
	return vx.VXReadonlyField(h.Div(chip, h.Text(fmt.Sprintf(" %d of %d", it.Number, it.SeriesSize)))).
		Label(field.Label)
}
items.Detailing().Field("Series").ComponentFunc(series)
items.Editing().Field("Series").ComponentFunc(series).
	SetterFunc(func(obj any, field *presets.FieldContext, ctx *web.EventContext) error { return nil }) // read-only
```
