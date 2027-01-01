# presets docs

Reference notes for the `presets` admin package. See the package
[README](../README.md) for the high-level overview.

- [Getting started](getting-started.md) — the `Builder`, registering models with
  `Model`, installing plugins with `Use`, and wiring the data operator.
- [Models](models.md) — `ModelBuilder` and its `Listing` / `Editing` /
  `Creating` / `Detailing` builders.
- [Child models](children.md) — a struct registered as a model under its parent
  (`helper.NewNestedSliceBuilder`, `TakeFieldAsChild`, `AddChild`): its address,
  its place in the parent's menu, the keys of its labels, the parents of a
  request, `SetReadonly`, and its actions (`ShowInList`, `Inline`,
  `AppendNoticeFunc`).
- [Menu](menu.md) — the side menu as one tree: the key of an entry
  (`m:`/`p:`/`g:`), reserving a place before registration, moving an entry,
  the group chain that is also the URL and the permission, and the resources
  of a permission — through the groups (`site/:seo/:`) and by the unique name,
  which decides first —, `@permission`, `!action`, `<id>`, and the tree of
  them all (`Permissions()`).
- [Breadcrumb](breadcrumb.md) — the steps that open over the page (a
  listing's, a record's, a page's dialog; an iframe), the record and Edit of a
  form, a page in a dialog (`presets_PageDialog`, `Dialog(false)`), the names
  of its portals nested in its base (`PortalsOf`) and its events
  (`web.EventBase`).
- [Fields](fields.md) — `FieldsBuilder`, `FieldBuilder`, `FieldContext`, the
  default component funcs, and `MustInput` (bare inputs for table cells).
- [List editor & tables](list-editor.md) — nested slices, the client-side list
  editor (`__pos`/`__new`/`__deleted`), and the table renderer
  (`ListEditorTableBuilder`).
- [Listing filters](listing-filters.md) — the filter items (`f_<key>`, their
  modifiers), the tabs (`active_filter_tab`), and the filters fixed by the URL
  (`f_!key` locked, `f_!!key` hidden; a tab `!id`/`!!id`; `FixFilter`,
  `FixFilterTab`).
- [Field views and filling forms](field-view.md) — `FieldView` (a field of a
  record edited apart: the field's permissions, the parent's save) and `Fill`
  (a dialog, a drawer or a page whose form fills it, a field taking the room).
- [Conventions](conventions.md) — what the models do the same way: the
  record a record belongs to as a chip at the top of its detailing and
  editing (`helper.RecordChip`, the read-only `ModelSelectorBuilder`'s).
- [Form host](form-host.md) — how a page opens and destroys its edit/create
  overlays with a single variable (`VAR.show = true|false`): the NEW / row
  DETAIL-EDIT / detailing EDIT flows, the dialog & drawer closer, the re-renders
  on validation errors and list-editor add/remove, and driving the form from your
  own buttons.
- [Closer](closer.md) — the object that drives every overlay: `show` and its
  `openCallbacks`/`closeCallbacks`, where a closer comes from (and how adoption
  avoids duplicating them), and the clean page address an open overlay puts in
  the address bar (LIFO, Back closes the top one).
- [The trash](trash.md) — the `TRASH` mode (`LIST | TRASH`, `DETAIL | TRASH`,
  in the request's context), saying where the trash is (`SetInTrashFunc`,
  `SetDeletedFunc`), where an action is available (`TrashPolicy`), what the
  trash offers and what the server refuses: a deleted record is read only.
- [Forms as JSON](form-json.md) — the save of the edit and of the new as JSON
  (an API) and multipart with its files (`{"$file": "part"}`), the JSON as the
  form's values (`FormValuesOf`: strict, by the convention; a list editor's
  items by their key, its order the list's; `[]`/`null` empties a list,
  omitted leaves it), the answers in JSON, and the New filled in
  (`new_values`, `NewForm`).
- [Record stamp](record-stamp.md) — the edit form refuses to overwrite what
  somebody else saved while it was open: the signed `__formSign` field it
  carries (`RVQ_FORM_SECRET`), the check before any validation, and the message
  saying when the record changed and by whom (`UpdatedByID`).
- [Post-save refresh](post-save-refresh.md) — what is refreshed after a
  successful save (`onSaveCallbacks`): the listing behind a NEW, the detail and
  the listing that opened it after an EDIT, the detail PAGE and its `<title>`
  without a reload, and the singleton cases.
- [Embedding the admin](embedding.md) — the admin in another page's iframe
  (`name="rvq-embedded"`, `EmbeddedWindowName`): it starts with the side menu
  closed, the toolbar's button opens it; loading it on the first opening; the
  same origin and the framing headers.
- [Record paths](record-path.md) — a record, listing, page or action as text
  (`admin:posts:<id>:`, the resource of the permissions without the groups):
  making one (`RecordPath`, `PagePath`, `ActionPath`), reading it back
  (`ParseRecordPath`, `RecordPathHref`), the page of an action
  (`/action:<name>`) and the actions of the menu of a detail page.
- [Aggregates](aggregates.md) — totals of all the records of the filter of a
  listing as chips above the table, sent with the serialized records
  (`Aggregate`, `AggregateBase`, `AggregatesGroupBy`, `When`); the aggregates
  in the select of the count (a WITH of the filter), the select of the
  records as it was.
- [Record IDs](record-id.md) — how a model's primary key is encoded into a
  record id, parsed back (`ParseRecordID` / `ParseRecordIDTo`), the supported
  key types (basic kinds, `uuid.UUID`, a `Parse` method, `sql.Scanner`) and the
  `IdParserFallback` extension point for custom id types.
