# Forms as JSON — the save of an API, the New filled in

A form of the presets can be given as **JSON**: the save of the edit and of
the new (`presets_Update`, `presets_Create`) takes a JSON body — or a
multipart one with its files —, and the form **New** opens filled in by a JSON
of its address. Both go through the very save of the form: the JSON becomes
the values the browser would post (`FormValuesOf`), and from there on it is
the same — the conversion of each field by its setter, the validators, the
permissions, `CanSave`, the [record stamp](record-stamp.md).

## The JSON and the form: `FormValuesOf`

```go
conv, err := presets.FormValuesOf(&mb.Editing().FieldsBuilder, v) // conv.Values url.Values; conv.Files
```

The setters read what the browser posts, under the keys of the presets'
convention. `FormValuesOf` writes those keys from a JSON object of the
record's fields, **led by the form** (the layout of each `FieldsBuilder`, its
nested ones, its suffixes) and **by the convention alone**: it reads no
record. The JSON is **strict** — it says what the browser would post, and
nothing is inferred but what is structural.

| JSON | posted as |
|---|---|
| `"Name": "Ana"` | `Name=Ana` |
| `"Active": true`, `"Amount": 12.5`, `"Notes": null` | `Active=true`, `Amount=12.5` (as written: no float in between), `Notes=` (empty) |
| `"Date": "2026-12-15"` | as it comes — the field's setter reads it |
| `"Address": {"City": "Viçosa"}` (a nested struct) | `Address.City=Viçosa` |
| `"Tags": ["a", "b"]` (a list of values: a select of many) | `Tags[0]=a`, `Tags[1]=b` |
| `"Tags": []` or `"Tags": null` | `Tags` carried, empty: **its values cleared** (omitted: left as it is) |
| `"Type": 2` (a field with `FormKeySuffixes("ID")`) | `TypeID=2` — and `"TypeID": 2` is taken too |
| `"Items": [{…}, {…}]` (a list editor) | `Items.__present=1`; each item `Items[i].…`, `Items[i].__index=i`, `Items[i].__pos=i` |
| `"Items": {"$append": […], …}` (a patch) | a part of the items (below) |
| `"Items": []` or `"Items": null` | `Items.__present=1`, no item: **the list emptied, the record's items removed** (omitted: left as it is) |
| `"__formSign": "…"`, `"__new": true` — a name starting with `__`, at any level | as it comes: a control value of the form |
| `{"$file": "part"}`, `{"$file": ["a", "b"]}` | a file of the request (below) |

A field **absent** from the JSON is left as it is (an update is a merge, as a
form that does not carry a field). `[]` and `null` are not absent: the field
is carried, empty.

### A list editor

```json
{"Items": [
  {"ID": 2, "Label": "B, now first"},
  {"Label": "new, second", "__new": true},
  {"ID": 1, "__deleted": true}
]}
```

- **the order of the list is the order it ends with** — the converter writes
  each item's `__pos` (and `__index`) by its place; the JSON has no `__pos`;
- an item of the record comes with its primary key (`"ID": 2`): the save takes
  it **by its key, not by its place** — the list may come in any order, a new
  item anywhere in it;
- a new item says so (`"__new": true`); an item removed says so
  (`"__deleted": true`) — the flags the list editor posts;
- `[]` (or `null`): the list present and empty — every item of the record
  removed;
- **to leave the list as it is, omit the field**;
- a list in an item: the same at each level (`Items[0].Parts[1].Name`).

### A part of the items: the patch

To add, change or remove some items without giving the whole list, the list
editor's field takes an object of operators instead of a list:

```json
{"Items": {
  "$prepend": [{"Label": "first"}, {"Label": "second"}],
  "$append":  [{"Label": "last"}],
  "$update":  [{"ID": 3, "Label": "another name"}],
  "$remove":  [2, 5],
  "$move":    [{"ID": 4, "after": 7}, {"ID": 8, "before": 3}, {"ID": 9, "to": "start"}]
}}
```

- the list it ends with: the `$prepend` items (in the JSON's order), the
  record's each in its place — those of `$update` changed there, those of
  `$remove` removed —, the `$append` items (in the JSON's order); the
  record's other items as they are;
- posted as: `Items.__patch=1`; the new of `$prepend`/`$append` with `__new`
  and where they go (`__at=start` / `__at=end`); those of `$update` with
  their key; those of `$remove` their key and `__deleted` — a composite key,
  an object (`"$remove": [{"OrgID": 1, "Code": "x"}]`);
- `$move`: an item of the record, by its key, to `"to": "start"` / `"end"`,
  or `"after"` / `"before"` another by its key (a composite key, an object);
  one place each; applied in the JSON's order, over the list the other
  operators make — an item may be updated and moved (`$update` and `$move`
  of one key), not removed and moved, nor moved twice, nor by itself;
  posted as `__move` (`start`, `end`, `after`, `before`) and
  `__moveRef.<key field>`;
- rules: the operators together, each optional, one at least; another `$…`
  an error; a new item has no key, one of `$update`/`$remove` has it (a model
  of items with no primary key has no patch); a key in `$update` and
  `$remove`, an error; a key of no item of the record, refused by the saver;
- not yet: the patch of a list of values (`Tags`).

The save's side (`setWithChildFromObjs`): an item of the form with its primary
key is the record's item of that key, at the place it came; one with none, a
new one; the record's items the form did not carry are not kept. A model of
items with no primary key goes by the place, as before.

### Errors

- a name that is no field of the form — at the root or in a nested object or
  item —: `*FormJSONUnknownError` (`Names`, their keys: `Bogus`,
  `Items[0].Pos`); nothing is written;
- a value its field does not take (an object in a text, an object for a
  list): `*FormJSONError` (`Path`, `Msg`): `Items: expected a list`.

## The save of an API

```sh
# the stamp of the edit (the optimistic lock: required by the update)
curl -X POST -H 'Accept: application/json' \
  'https://…/admin/products?__execute_event__=presets_Edit&id=1'
# {"data": {"id": "1", "stamp": "…"}, …}

# the update
curl -X POST -H 'Content-Type: application/json' \
  'https://…/admin/products?__execute_event__=presets_Update&id=1' \
  -d '{"__formSign": "…", "Name": "P2",
       "Items": [{"ID": 2, "Label": "B2"}, {"Label": "C", "__new": true}, {"ID": 1, "__deleted": true}]}'
# {"data": {"id": "1", "stamp": "…next…"}, …}

# a new one
curl -X POST -H 'Content-Type: application/json' \
  'https://…/admin/products?__execute_event__=presets_Create' \
  -d '{"Name": "N", "Items": [{"Label": "x", "__new": true}]}'
```

- A request is of JSON when its body is `application/json`, a multipart one
  has the part `__json`, or it asks for JSON (`Accept: application/json`). It
  is answered in JSON, in `data` (`FormJSONResponse`).
- Saved: `{"id": "…", "stamp": "…"}` — the stamp of the record as saved, for
  the next update.
- Refused: `{"errors": {"Items[1].Label": ["…"]}, "global": ["…"],
  "unknown": ["…"]}`, by the keys of the form, and the status:

  | status | why |
  |---|---|
  | 400 | the JSON the form does not take: names not of it (`unknown`), a value of a wrong type, a file part missing or left over, a JSON not well formed |
  | 422 | what the validation refused, a stamp missing or of a record changed |
  | 403 | no permission |

- The edit requires the record's stamp (`__formSign`, see
  [record stamp](record-stamp.md)) as the form does: the `Edit` asked as JSON
  gives it, and each save gives the next.
- Authentication: the session (SameSite=Strict; a POST of JSON from another
  origin goes through CORS' preflight), or an access key for a script.

### Files: the JSON and its parts

```
POST …?__execute_event__=presets_Create   (multipart/form-data)
  part "__json"  {"Name": "Ana", "Photo": {"$file": "photo1"},
                  "Attachments": [{"File": {"$file": "a"}, "__new": true}]}
  part "photo1"  (image/jpeg) …
  part "a"       (application/pdf) …
```

- A field takes a file by the name of its part (`{"$file": "photo1"}`), several
  by a list of them.
- Or **embedded**, in the JSON itself — no multipart:
  `{"$file": {"name": "a.png", "type": "image/png", "data": "<base64>"}}`
  (`type` optional: `application/octet-stream`; a name with no path). It is
  made a part of a multipart body in memory (a `*multipart.FileHeader` comes
  of it alone), under the editing's `maxPostSize`. A list may mix parts and
  embedded files. Base64 makes the body a third bigger: for large files, the
  parts. Each part referred to is put under its field's key
  (`Photo`, `Attachments[0].File`) — where the field's setter finds it, as the
  one of a form.
- Refused (400): a reference to a part not sent; a part no field refers to.
- The converter knows no field of files (the convention alone): a `$file` in a
  field that reads none is not read by its setter.
- Limits: the editing's `maxPostSize`; a JSON body over it is refused.

## The New filled in

```go
// the call that opens the New of mb in a dialog, filled in
presets.NewForm(mb).
	Parents(orgID).
	Values(map[string]any{"Name": "Ana", "Document": "123"}).
	Portal("my-portal").        // a portal of the caller's (not the dialog it opens from)
	OnSave("reload($ID$)").     // run after it is saved; $ID$, its id
	Go()

// the portal, placed by the caller: in a form of its own, so the New saves
// its fields alone (a portal inside a dialog shares the dialog's form)
presets.NewForm(mb).Portal("my-portal").PortalComponent()
```

- `ParamNewValues` (`new_values`): the JSON of the address of the New
  (`FormValuesOf` of the form of creating), set over the new record by the
  setters — after the model's `New` — and drawn **without validation errors**:
  it is validated at its save, as ever.
- A JSON the form does not take is logged, and the New opens empty. No files
  (it is an address).
- The permission of creating is checked as before.
- The New of a listing (its **+**, also in the dialog a select chooses a
  record in) takes the text searched when the listing says which field it
  fills: `mb.Listing().NewFromKeyword("Name")` — who searched "Ana" and found
  none creates it with the name already in — the text typed in the search
  box, searched (Enter) or not yet (kept in `vars`, which the New's loader
  reads). In a dialog, a search draws the
  bar again with the host of its New around it (`actionsWithNewHost`): the
  New opens by the address as it is then, with the text searched.
