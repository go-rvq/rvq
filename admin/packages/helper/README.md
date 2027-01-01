# package helper

Higher-level building blocks on top of the presets admin
(`github.com/go-rvq/rvq/admin/presets`) for editing **associations** from a
parent form.

## What's here

| File | Purpose |
|------|---------|
| `nestedslice.go` | `NestedSlice` / `NestedSliceBuilder` — edit a parent's **has-many** or **many-to-many** field as a list of related records (with a model selector for m2m). |
| `model_select.go` | `ModelSelectorBuilder` — a **belongs-to** (foreign-key) single/multi select bound to the owner's foreign-key column(s), chosen in a dialog. |
| `model_filter.go` | `ModelFilterItem` — a filter item of a listing by records of a model, chosen in the same dialog. |
| `association.go` | `AssociationManagerBuilder` — wires a data operator for an association field. |
| `inline_edit.go` | `InlineEdit` / `InlineEditModel` — edit a child record inline in the parent form. |
| `fields.go` | field / admin-tag helpers (`AdminTag`, `KeyValueArray`). |
| `messages.go`, `errors.go`, `url_params.go` | i18n messages, error mapping, URL-parameter helpers. |

## Primary keys: any type, composite supported

None of these helpers assume an integer column named `id`. Key columns are read
from the schema and used as their own type, so **integer, UUID and other key
types** all work, and **composite keys (two or more columns)** are supported.

### `NestedSlice` (has-many / many-to-many)

It registers the records of a relation as a child model; how to use it:
[child models](../../presets/docs/children.md).

- Related rows are **listed** through a filter built from the relationship
  references — `hasManyParentFilter` (`<fk> = ? [AND ...]`) and `m2mParentFilter`
  (an `EXISTS(...)` correlated subquery over the join table). Every reference
  participates, so composite foreign/related keys are matched in full and the
  bound values come from the parent id (`parentFilterArgs`).
- Related rows are **linked / unlinked** through gorm's Association API
  (`associationAppend` → `Association(field).Append`, `associationDeleter` →
  `Association(field).Delete`). gorm manages the join table for any key type,
  composite keys and duplicate links. Unlinking removes only the join row, never
  the related record.
- A legacy single-key link query (`m2mInsertQuery`) is still exposed on
  `NestedSliceBuilderInfo.LinkInsertQuery` for callers that read it; the actual
  link/unlink no longer depends on it.

### `ModelSelectorBuilder` (belongs-to)

- The owner's **foreign-key columns** are resolved from the relationship
  (`foreignKeyFieldsOf`) in related-primary-key order, falling back to the
  `<Field>ID` convention for a single key or a non-gorm operator.
- When a record is selected, **all** foreign-key columns are written
  (`model.ID.Related(schema, fkFields...).SetTo(owner)`); clearing the selection
  zeroes them all. So a composite foreign key is persisted in full.
- Selected values are exchanged as `model.ID` strings (composite keys join their
  parts with `_`; see `presets.ParseRecordID`).
- **The record is chosen in a dialog** by default (`SelectDialog`): the
  `VXAdvancedSelect` with `Dialog(true)`.
  - The dialog is a `VXDialog` (it expands and closes) with the search, a page
    of the records and the pages, all from the `presets_ListData` event of the
    listing of the foreign model, at the parents of the request.
  - The chosen record shows with its change as an icon on its right.
  - `SetSelectMode(SelectAutocomplete)` goes back to the autocomplete.
- **The searcher of the select** (`SetItemsSearcher`; else the foreign model's
  `SetDetaultItemsSearch`) is the request of both the search and the dialog:
  the dialog opens the listing from it — its URL, its queries, its parents.
  - Its URL has the places of the parents (`{parent_N_id}`), each given by
    `parent(N, …)` from the page's. The searcher may give another: a child
    model of a record the page does not have, for example
    `tb.Parent(0, report.TbPesoID)` for the relations of a table.
  - The choice given back reads its records under those parents (the
    searcher's over the page's).
  - Its queries filter the listing of the dialog. Fix them so the user can
    neither clear nor change them: `presets.FixFilter(tb, key, v, hidden)`,
    `presets.FixFilterTab(tb, id, hidden)`
    ([listing filters](../../presets/docs/listing-filters.md)). The save still
    validates the choice.

  ```go
  // the collections of the report's table, consolidated: the tab alone, the
  // table's filter hidden
  helper.NewModelSelectorBuilder(mb, "PrecoAnterior").
  	SetItemsSearcher(func(field *presets.FieldContext, tb *web.VueEventTagBuilder) *web.VueEventTagBuilder {
  		rel := presets.GetParentsRecord(field.EventContext).First().(*models.Relatorio)
  		presets.FixFilterTab(tb, "consolidado", false)          // active_filter_tab=!consolidado
  		return presets.FixFilter(tb, "tb_peso", rel.TbPesoID, true) // f_!!tb_peso=…
  	}).
  	Build()

  // a child model of a record the page has not: its parent given (rewritten)
  // — the listing /tabelas-de-pesos/{parent_0_id}/relacoes of the report's table
  helper.NewModelSelectorBuilder(mb, "RelPesos").
  	SetForeignModel(tbPesos.GetChildByID("Relacoes")).
  	SetItemsSearcher(func(field *presets.FieldContext, tb *web.VueEventTagBuilder) *web.VueEventTagBuilder {
  		rel := presets.GetParentsRecord(field.EventContext).First().(*models.Relatorio)
  		return tb.Parent(0, rel.TbPesoID)
  	}).
  	Build()

  // a parent from the form: the value chosen in another field
  tb.Parent(0, web.Var("form.TbPeso"))
  ```

  The request of the dialog, then:

  ```text
  POST /admin/coletas?__execute_event__=presets_OpenListingDialogForSelection
       &active_filter_tab=!consolidado&f_!!tb_peso=4&selectedEvent=helper_recordsChosen&…
  POST /admin/tabelas-de-pesos/4/relacoes?__execute_event__=presets_OpenListingDialogForSelection&…
  ```
- **The chip of a chosen record** in the read-only mode is `RecordChip`
  ([go-rvq/rvq#50](https://github.com/go-rvq/rvq/issues/50)) — and the chips
  of the read-only select of a dialog open the same way
  (`RecordOpenEvent`): the click, the record's detail (else its form) in a
  dialog; the link (middle click), the address of its detail
  (`DetailingHref`, `SetDetailingHrefFunc` followed), under the parents of
  the request cut to the model's depth. No read permission: its title alone.
  A detailing or a form that shows, at its top, the record this one belongs
  to uses the same chip — the
  [convention](../../presets/docs/conventions.md#the-record-a-record-belongs-to-a-chip-at-the-top).
- **`ModelFilterItem(mb, ctx, key, label, column, many)`** is the filter item of
  a listing by records of `mb`, chosen in the same dialog
  (`vx.ItemTypeRecordPicker`).
  - The condition is `column IN (?)`, and the value goes in the query as
    `f_<key>.in=a,b`.
  - The records chosen in the request come as its options, so the filter
    shows their titles.

## Related

The presets **list editor** itself (`presets.NestedSlice` +
`gorm2op.SaveHasManyAssociation`) reconciles has-many children (create / update /
delete) and also supports composite primary keys — a separate, lower layer from
these selector-oriented builders. See `admin/presets/listeditor_partition.go` and
`admin/presets/tests/listeditor/`.

## Tests

- `nestedslice_test.go` — non-integer (UUID-like) m2m link; composite related-key
  m2m filter + link/unlink via the Association API.
- `record_chip_test.go` — `RecordChip`: its link and event, nested parents
  (the request's cut, the ones given), `SetDetailingHrefFunc`, the form when
  no detail, no permission; `ReadonlyComponentOfRecord` drawing it.
- `model_select_test.go` — composite belongs-to foreign-key resolution and the
  `model.ID.Related` mapping onto the owner columns.

See `docs/keys.md` for the key-handling rationale and a worked example.
