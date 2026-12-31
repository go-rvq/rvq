# history — revision history (git-like) for models

A generic history plugin for the `go-rvq/rvq` admin: each save of an activated model
records a **revision** of its versioned fields, with a content hash, an author, a
parent→child chain, a publication tag and an access counter. It provides comparison (a
diff per field, HTML and JSON included), navigation by field, and **revert** — whole, by
field and partial (by chunks) —, all from the admin UI.

Import: `history "github.com/go-rvq/rvq/admin/packages/history/admin"`
Models: `github.com/go-rvq/rvq/admin/packages/history/models`.

---

## Data model

Each versioned model gets a `<table>_revisions` table **of its own** (e.g.
`posts_revisions`) — with no `ModelName` column. A single Go struct, `Revision`, is mapped
to each table by `db.Table(name)`.

`models.Revision`:

| Field | Type | Role |
|-------|------|------|
| `Hash` | `models.Hash` (bytea, PK) | sha256(recordKey + canonical snapshot). Dedup: equal states → the same hash, no new revision. It is the PK and the id in the URL (hex, by `PrimarySlug`). |
| `RecordKey` | string (index) | the serialized PK of the record (e.g. `12_pt-BR`). |
| `Parent` | `models.Hash` | the hash of the previous revision of the record (chain/DAG); NULL in the first. |
| `Fields` | JSONB | the **full** `{field: value}` snapshot of the versioned fields. |
| `ChangedFields` | JSONB `[]string` | the fields that changed vs the parent (all of them in the first) and, of an object field (a map, a struct), the paths inside it that changed (`Settings.page.margins.top`; up to 200). Makes the history searchable by field and by inner path. |
| `CreatedAt` | time | when. |
| `CreatorID` / `Creator` | uuid / string | the author (never nil: the logged-in user or AnonymousID). |
| `Origin` | `models.Origin` (`origin_*` columns) | where the author made the revision from: IP, browser and — when the application locates addresses (`SetOriginFunc`) — country, region, city and approximate coordinates. Empty in the seed. |
| `Event` | string | what the revision records other than an edit: `deleted` (`EventDeleted`), the deletion of the record — the record as it was, who deleted it and from where —; empty in an edit. |
| `Tag` / `Published` | string / bool | the published revision (the "git tag"). |
| `AccessCount` / `LastAccess` | int64 / time | the access counter per revision (public). |

`models.Hash` is a `[]byte` with `String()` (hex), `Parse`, and `Value`/`Scan` (bytea).

---

## Usage

### 1. Install the plugin (once per admin)

```go
history.Configure(p, db) // p is the *presets.Builder
```

It installs the `Recorder` (access counter), connects the diff of the `activity_log` to
the revisions and registers the i18n messages.

### 2. Activate it per model

```go
history.New(db).
    Model(postM).            // *presets.ModelBuilder
    HTMLFields("Body").      // HTML diff
    WholeFields("Cover").    // reverted whole only (no chunks)
    Build()
```

`Build()` does, in this order:
1. resolves the `<table>_revisions` table and migrates it (`AutoMigrate`);
2. **backfills** `ChangedFields` in legacy revisions (older than the column);
3. makes the **initial seed** — for each record of the model with no revision, creates the
   first one as a mirror of the current record (see "Initial seed");
4. wraps the save (create **and** update) of the model to capture the revision;
5. mounts the NestedModel of the revisions (`/<model>/{id}/revisions`) and the
   publication hook.

Steps 2 and 3 are idempotent and best-effort (a failure is logged and does not block the
boot), so they run at every boot with no effect once applied.

### Fluent API (`*ModelHistory`)

| Method | Effect |
|--------|--------|
| `Model(mb)` | the model to version (required). |
| `Fields("A","B")` | explicit versioned fields (default: those of the EDIT mode). |
| `AllFields()` | versions every field of the schema. |
| `ExtraFields("Seo")` | adds fields beyond the resolved set — for values edited **outside** the form (e.g. an SEO managed by a nested model). |
| `HTMLFields("Body")` | treats them as HTML (diff and partial revert by block). |
| `FieldLanguage(field, lang)` | the language (a Prism grammar) of a text field that is code. |
| `WholeFields("Cover")` | reverted whole only (never by chunks) — for FKs and structured values. |
| `NoRevertFields("Status")` | versioned and compared, but never restored by a revert. |
| `Together("Mode","IDs")` | fields (paths) that only make sense together: in a revert they are chosen together — checking or unchecking one takes the others — and the server refuses a split unit. One call per unit; the name of a field includes everything inside it. |
| `Group(path, members…)` | the field at `path` is one value, kept in the members beside it: compared and reverted as one. |
| `ReferenceFields("Author")` | forces the treatment as a reference (see Diff); relations are detected from the gorm schema. |
| `FieldDiffHandler(field, fn)` | a diff handler of its own for a field (see Diff). |
| `Access(fn)` | whether the user of the request may read, compare and revert the history of a record (by its key): a model whose records are not for every user of its routes (a user's own, shared ones) answers through it; on an error, that record has no history (as one that does not exist). Without it, whoever reaches the routes of the model reads. |
| `FieldSubPaths(field, fn)` | (not needed by a field with a `PathOpener`) the paths inside a map field that the "Field" filter offers, with their words (`page.margins.top — Page › Margins › Top`), of the current record: the search of the filter finds an inner path ("top") and lists the revisions that changed it. |
| `FieldContentHandler(field, lang, codec)` | a text codec for a structured field (see Partial revert of a structured field): makes a JSON map take part in the partial revert, edited as text (e.g. YAML). Registering a codec enables `AcceptsPartial` on the field. |
| `Fetcher(fn)` | how to reload the record before the snapshot (default: the Editing fetcher of the model, which applies its preloads). |
| `SeedOmit(columns…)` | columns the initial seed does not load (the bytes of a file). |
| `NotInMenu()` | leaves the revisions out of the menu of the record: the model opens them by an action of its own. |
| `Build()` | applies everything. |
| `Record(obj, creatorID, creator, r)` | records the revision of a record changed **outside** the forms of the admin (a site, a job, a command), with its author and its origin (the request `r`; nil: none); `obj` fully loaded. Nothing when it did not change (dedup). |

`Build()` returns the `*ModelHistory` — chain `FieldDiffHandler`/`FieldContentHandler`
**after** `Build()`.

---

## Capture

At each save (create or update), `capture`:
1. reloads the record with the `Fetcher` (preloads) — avoids null associations in the snapshot;
2. serializes the versioned fields → snapshot + hash `sha256(recordKey + canonical(snapshot))`;
3. does nothing if a revision with that (hash, recordKey) already exists (**dedup**);
4. computes `ChangedFields` vs the parent and saves the `Revision` with `Parent` = the current revision;
5. notes it in the request (`activity.WithRevisionRef`) so that the `activity_log` references the revision instead of duplicating the diff.

Both creation and update are captured (the admin uses a separate `Saver` and `Creator`;
both are wrapped), so creating a record already saves its first revision.

### Outside the admin: `Record`

A record that changes by a way other than the forms of the admin — a site that lets
authors edit their own comments, a job — saves its revision with `Record`, after saving,
with the record reloaded and its author:

```go
mh := history.New(db).Model(commentM).Fields("Body").Build()

// in the handler of the site, after saving
var c PostComment
db.First(&c, "id = ?", id)
mh.Record(&c, user.ID, user.Name, r) // r: the request, the origin of the revision
```

The revision is the same as that of a save in the admin: it joins the chain, is
deduplicated and shows in the history of the record (`/<model>/{id}/revisions`).

### The origin of a revision

Each revision keeps where its author made it from (`Revision.Origin`): the address —
behind a reverse proxy, the first of `X-Forwarded-For` (or `X-Real-Ip`) — and the browser,
taken from the request of the save (or the one given to `Record`). Where the address is,
the history does not know: an application that locates addresses (a GeoIP database) says
it, by replacing the function that makes the origin:

```go
history.SetOriginFunc(func(r *http.Request) histmodels.Origin {
    o := history.DefaultOrigin(r) // the address and the browser
    loc := geo.Lookup(o.IP)       // the application's
    o.Country, o.CountryName, o.Region, o.City = loc.Country, loc.CountryName, loc.Region, loc.City
    return o
})
```

The listing of the revisions shows the origin ("Viçosa, Minas Gerais, Brazil
(200.1.2.3)", the browser on hover).

The origin belongs to the package `admin/origin` (`origin.Origin`, `origin.SetFunc`,
`origin.Of`): `SetOriginFunc` replaces the function for everyone who uses it — the history
and the trash (`perms`), which keeps where a record was deleted from.

### Deletions

The deletion of a record in the admin (the `Delete` of the gorm2op data operator) is a
revision of its own — `Event` `deleted`, never deduplicated —: the record as it was
before, who deleted it and from where. The listing of the revisions marks it ("Deleted").
Outside the admin — a site, a job —, `RecordDeletion(obj, creatorID, creator, r)` saves the
same revision, with `obj` fully loaded.

---

## Initial seed (a database with records already)

When the history is activated on a database that **already has records** (older than the
revisions table), those records would have no baseline to compare with or revert to. At
boot, `SeedInitialRevisions()` (called by `Build`) creates, for each record **with no
revision**, the first one as a **mirror of the current record** (root), loading its
associations with the `Fetcher` for a faithful snapshot. It is idempotent (records that
already have a revision are skipped) and best-effort per record. The author is empty (a
system seed).

---

## Diff

The diff of the model is the **sum** of the diffs of its changed fields (one panel per
field). Each field is diffed by a **handler**; the default is chosen by the value, and can
be overridden with `FieldDiffHandler(field, fn)`.

Reusable handlers (signature `FieldDiffFunc`):

| Handler | When (default) | What it does |
|---------|----------------|--------------|
| `PrismDiff(lang)` | HTML, JSON (struct/slice/map), plain text and gad templates | **the default of every field with a text form**. Rendered side by side with Prism (`json`, `html`/`markup`, `yaml`, `gad`/`gadt`/`gadx`, `css`, …): line numbers, added/removed lines marked and — GoLand/IntelliJ style — the **changed content highlighted within each line** (char by char). `JSONDiff` = `PrismDiff("json")`. |
| `BoolDiff` | a bool field | before/after icons. |
| `ReferenceDiff` | an FK/relation (detected) and M2M | compares by exact value; a belongs-to shows the rendered record + its id (chip); a to-many lists the items, marking those added/removed. |

`PrismDiffComponents(lang, oldTxt, newTxt) (oldC, newC)` is the reusable core: it receives
both texts ready (e.g. YAML) and returns the two sides. Useful in a `FieldDiffHandler` to
show a field in another language — e.g. a JSON map as YAML:

```go
mh.FieldDiffHandler("Data", func(in *history.FieldDiffInput) (o, n, m h.HTMLComponent, ok bool) {
    o, n = history.PrismDiffComponents("yaml", jsonToYAML(in.OldSnap["Data"]), jsonToYAML(in.NewSnap["Data"]))
    return o, n, nil, true
})
```

Programmatic queries:
- `Diff(recordKey, aHash, bHash) []FieldChange` — the fields that differ.
- `FieldDiff(recordKey, field, aHash, bHash) (old, now)` — one field.
- `FieldHistory(recordKey, field) []FieldRevision` — the timeline of a field (the revisions that changed it).
- `Chain(recordKey)` / `Revision(recordKey, hash)` — the chain, and reading one.

---

## Revert

Every revert creates a **new** revision (`git revert` style, without rewriting history)
and saves through the editing pipeline (logged in activity + history). In the UI it goes
through a **confirmation** that groups by field and shows the changes to revert.

The preview is editable (`admin/revert_edit.go`): the "After the revert" side of each field
whose text becomes the value again (text, code, HTML, Markdown, number, boolean, JSON,
codec) goes in the form of the confirmation (`edited.<field>`), is validated as the form of
the record is (`EditingBuilder.ValidateObj`) and is what gets saved. `WholeFields`,
relations and fields the user may not write are restored whole.

The comparison is a **mode of the fields** (`presets/docs/fields.md`, "Two versions of a
value"): `mb.Diffing()` (compare, read only) and `mb.Diffing().Reverting()` (revert: the
detail on the left, the editor on the right). The history knows no field: it finds the
value by its path (`presets.PathNode` — fields, nested structs and lists, and what the
`PathOpener` of the field opens: a schemaform, by its schema, with the labels and options
in the language of the request) and draws it with the component of the field or of the type
in that mode. A newly registered type shows here without changing the history. Rich text
and Markdown are compared in their own editor (`FieldDiff.Editors`, `vx-editor-compare`).

A JSON field compared and reverted value by value (the `PathOpener`, with examples):
**[docs/JSON_FIELDS.md](docs/JSON_FIELDS.md)**.

The tree follows the **layout of Editing** — order, tabs and groups —, read at the request
(`Diffing().LayoutFunc` replaces it); what changed and is not in it goes last, under
"Others".

A side with no value is a hatched panel (`vx.DiffEmpty`): no value is the empty of JSON, or
what the type says (`zeroer`: `IsZero() bool`) — `false` and `0` are values —, with no
default to show (`PathNode.Shown`).

The older revision is on the left and the newer on the right (`compare`); only the swap
button changes the sides, and each carries its name. A plain text — whose detail is the
text itself, of one line or of a textarea — opens in the merge view (`plainText`); in a
revert, the input of the form is under the eye button.

**Permission** (`admin/revert_guard.go`), per field and for those inside it: what the user
may not edit is only compared, with a note and a padlock, and stays as it is; what they may
not read is not shown. On submit everything is checked again: asking for a denied field (by
name, edited, or in the list the preview showed) is an error, and nothing is saved.

**Two screens**: the preview carries the signature of the form of the record (`__formSign`)
— and, for a model with no `UpdatedAt`, that of the state of the fields of the history
(`__revertSign`). If the record changed after it was opened, the revert is refused, with
the button that opens it again. Whoever calls the action over HTTP reads both from the
preview, as those of the form.

- `RevertRecord(obj, hash, ctx)` — every versioned field.
- `RevertFields(obj, hash, fields, ctx)` — a subset.
- `RevertField(obj, hash, field, ctx)` — one whole field (always available).
- `RevertFieldPartial` / hunks — only selected chunks of a field that accepts partial
  reverts. Fields in `WholeFields` and references/relations refuse them
  (`AcceptsPartial(field) == false`) — **except** when they have a registered codec (see
  below), which always accepts.

In the UI, the diff by chunks is **clickable**:
- **HTML** (e.g. `Post.Body`): `vx-diff-hunks`, hunks by block (`<p>…</p>`).
- **text / fields with a codec**: the **`vx-code`** panel (Prism) — each changed chunk is a
  segment of the `changed` slot, clickable, with a ✓ and a stronger highlight when
  selected. A "Select / clear all changes" button and a selected/total counter.

`vx-code` exposes the slot `changed` (`ChangedSlot`) with the scope
`{ text, line, start, end, hunk, kind, added }`, which allows making each chunk interactive
(this is how the partial revert builds the hunk toggles).

### Partial revert of a structured field (a JSON map as YAML)

A field whose value is a **JSON map** is not a string, so by default it is whole-only. A
**`FieldContentCodec`** adapts it to the text flow of the partial revert:

- `ToText(rawJSON)` → editable text (e.g. YAML);
- `Apply(obj, text)` → writes the field back from the text (e.g. parses the YAML into the map).

Registered with `FieldContentHandler(field, "yaml", codec)`, the field accepts partial
reverts: it is diffed/edited as YAML (Prism + in-line highlight), and when the selected
hunks are applied the text is parsed back into the map and saved (a new revision). The
whole flow (panel, preview and apply) is codec-aware.

The full example (`history.ExampleYAMLConfigHistory`, in `admin/example.go`) activates
history + YAML diff + codec on a singleton configuration model — it is in the docgo
documentation (group *Building Admin → History*, by the snippet
`HistoryYAMLConfigExample`).

### Singleton

A singleton model (with no `{id}` in its route) is supported: the comparator resolves the
`record_key` by the model itself (`GetSingleton()` + fetcher → `MustRecordID`), not by the
path.

---

## Access counter

`Configure` creates a `Recorder` (an in-memory counter, flushed in batches). In the public
handler, count one access of the current published revision:

```go
history.DefaultRecorder().Hit("posts_revisions", postID+"_"+locale)
```

`RevisionTableFor(db, &models.Post{})` gives the name of the table.

---

## Connection with activity_log

When `activity` is on, the edit log **references** the revision
(`RevisionTable`/`RevisionHash`) instead of duplicating the diff; the view of the log
derives the diff from the revision (by `activity.RevisionDiffFunc`, set by `Configure`).

---

## Files

- `models/` — `Revision`, `Hash`, `Origin`.
- `admin/model.go` — fluent API, capture, backfill and initial seed.
- `admin/builder.go` — the plugin (`Configure`/`Install`), Recorder, linkage.
- `admin/diff.go`, `admin/field_diff.go`, `admin/compare.go` — diff and comparison
  (`PrismDiff`/`PrismDiffComponents`, line and in-line highlight).
- `admin/field_history.go` — history by field.
- `admin/revert.go`, `admin/hunks.go`, `admin/hunks_code.go`,
  `admin/revert_confirm.go` — revert (whole/fields/field/partial). `hunks.go` is the
  partial of HTML (`vx-diff-hunks`); `hunks_code.go` is the partial in `vx-code` (text and
  fields with a codec) + the content codecs.
- `admin/nested.go` — the NestedModel of the revisions, its listing (the "Changes" column,
  the tree filter of fields), the detail per revision, the resolution of `record_key`
  (singleton included).
- `admin/access.go` — Recorder. `admin/publish.go` — the tag on publication.
- `admin/example.go` — the documented example (YAML config), extracted by snippetgo.
- `admin/messages.go` — i18n (en, pt-BR).
- `docs/JSON_FIELDS.md` — a JSON field value by value, with examples that run.

See `PLAN.md` for the original design and the decisions.
