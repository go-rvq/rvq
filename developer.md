# Developing a package

A *package* here is anything that installs models into a host application's
`presets.Builder` without being the host: everything under `admin/packages/`,
the features under `admin/` (worker, note, activity, seo, pagebuilder), and
whatever an application adds from outside this repository.

The host owns the obvious names. A package that takes one takes it from an
application that will want it — and the clash is not caught at compile time, it
is caught at boot, or not at all.

## Tables carry the package prefix

Every table a package creates is named after the package:

```go
func (Organizacao) TableName() string { return "org_organizacoes" }
func (ShareInvite) TableName() string { return "shared_invites" }
func (MailSender) TableName() string  { return "mail_sender_settings" }
```

Never rely on the name gorm derives from the type — that name is the bare one
(`Category` → `categories`), and it is exactly the one the application wants.

The prefix is the package name in snake_case, with a trailing underscore:
`orgs` → `org_`, `shared` → `shared_`, `mail-sender` → `mail_sender_`.

**What it costs when you skip it.** The pagebuilder's `Category` and an
application's own `Category` both wanted `categories`. The two models were told
apart by `URIName` alone, so they shared the table name, the registration id
and the permission resource. Giving the pagebuilder's an id and a table of its
own was a breaking change, made long after the fact.

`people` (`people`) and `validators` (`validators`) predate the rule and are
the exception, not the pattern. Do not copy them.

## The registration id is not the table and not the URI

A model has three names, and they are not the same thing:

| | where it comes from | what it is used for |
| --- | --- | --- |
| id | snake_case of the plural label, or `presets.ModelWithID` | the menu key, the permission resource |
| URI name | `presets.ModelBuilder.URIName`, defaulting to the kebab of the id | the URL |
| table | `TableName()`, defaulting to gorm's plural of the type | the database |

A package sets the id explicitly, with the same prefix, instead of inheriting
whatever the type is called:

```go
mb := Model(b, &models.Organizacao{}, presets.ModelWithID(OrganizacaoModelID))
```

The id is unique across the whole admin: registering two models under one id is
an error, because the menu cannot show both and the permission tree cannot tell
them apart.

## A model that is not in the menu takes no key

A second builder over the same type — a dialog, an editor, a form — is not a
menu entry, and says so **at registration**, where the key is claimed:

```go
mb := b.Model(pm.NewModel(), presets.ModelNotInMenu()).
    URIName(pm.Info().URI() + "-version-list-dialog")
```

`InMenu(false)` says the same thing one call too late.

## Renaming carries the database

`AutoMigrate` does not rename: it creates the new table empty, adds the new
column beside the old one, and leaves every row where it was. A package that
renames a table or a field renames it in the database too, before AutoMigrate:

```go
func renameLegacy(db *gorm.DB) error {
	m := db.Migrator()
	if m.HasTable("qor_notes") && !m.HasTable("notes") {
		return m.RenameTable("qor_notes", "notes")
	}
	return nil
}
```

Guarded both ways — the old one exists, the new one does not — it is safe to
run on every boot, forever.

Remember what else moves with a rename: the registration id changes the menu
name the host writes and the permission resource any stored policy names.

## Menu group names are URL segments

A group is a path segment and a permission segment, so its name is URL-safe and
the human title is set apart:

```go
b.MenuGroup("page-builder").Title("Page Builder").Icon("mdi-view-quilt")
```

A name with a space reaches `http.ServeMux` as `/Page Builder/…`, which it
refuses to register — it reads the first word as a method.

See [the menu reference](admin/presets/docs/menu.md) for the tree itself.

## UUID fields are `model.UUID`

Every UUID field of a model — a foreign key above all — is a `model.UUID`
(`github.com/go-rvq/rvq/admin/model`):

```go
type Form struct {
	ID               uuid.UUID  `gorm:"type:uuid;primaryKey"`
	RedirectToPageID model.UUID `gorm:"type:uuid;index"` // optional: zero is none
	RedirectToPage   *PageConfig `gorm:"foreignKey:RedirectToPageID"`
}
```

Its zero is **none**, the same everywhere:

| Where | The zero is |
|---|---|
| the database (`Value`) | `NULL` — never `00000000-0000-0000-0000-000000000000` |
| reading (`Scan`) | what a `NULL` comes back as |
| Go | `IsZero()` (it is a `zeroer.Zeroer`), `model.Nil` |
| a form | `""` (the `web` decoder), so an emptied select clears it |
| text / JSON | `""` / `null` |

Not a pointer: an optional foreign key is a `model.UUID` that may be zero.
Test it with `IsZero()`, never `== nil`; pass it as it is — `Where("x = ?",
id)` — never `*id`.

**Why.** A `uuid.UUID` has no zero of its own: left empty, it was written as
the zero UUID, which no record has, and the foreign key refused it (a form
saved with no page to redirect to). A `*uuid.UUID` reads `nil` as none, but
every use has to remember the pointer, and the form decoder wrote the zero
into a pointer that was set before.

**Converting.** `model.UUID(id)` from a `uuid.UUID`, `u.UUID()` back — for a
key that is still a `uuid.UUID`, a function that takes one, a map keyed by one.
`model.NewUUID()` is a new v7, `model.ParseUUID(s)` reads one (`""` is the
zero), and a `model.UUID` primary key gets its v7 from `uuidkey` as a
`uuid.UUID` one does.

**Associations: what is chosen is read.** A record made of its id alone and
saved through an association (a many-to-many's chips, a many select) is
written again by gorm with its other columns empty — `NULL` now, which a
`NOT NULL` foreign key refuses, before the conflict that used to swallow it. A
selector reads the records chosen (`helper` `fetchByID`); do the same when you
build one.

**Queries.** A zero argument is `NULL`: `Where("parent_id = ?", model.Nil)`
matches nothing — ask `IS NULL` for none.

Primary keys that are a `uuid.UUID` today stay so; a new model may use
`model.UUID` for its key too.

## Lines end by `\n`

A text is saved with its lines ended by `\n`, never `\r\n`. A browser posts
the lines of a `<textarea>` by `\r\n`: `web.EventContext.UnmarshalForm` makes
them `\n` in the request itself, so that what it decodes and what
`FormValue` reads after it are the same — a revision then compares the lines
that changed, not every one.

A handler that saves a text it read with no `UnmarshalForm` before does it
itself (`strings.ReplaceAll(v, "\r\n", "\n")`). The bytes of a file sent are
never changed.

## Tests against PostgreSQL

The applications run on PostgreSQL; SQLite in memory is what most tests use,
because it needs nothing. When what is tested depends on the database — a type
(`uuid`, `jsonb`, arrays), a constraint, a function, SQL that SQLite reads
differently — test it against PostgreSQL too, with `x/dbtest`:

```go
func testStore(t *testing.T) *Store {
	db := dbtest.Open(t) // PostgreSQL when RVQ_TEST_DB is set, else SQLite
	if err := AutoMigrate(db); err != nil {
		t.Fatal(err)
	}
	return &Store{DB: db}
}
```

| Call | The database |
|---|---|
| `dbtest.Open(t)` | PostgreSQL when `RVQ_TEST_DB` is set, else SQLite in memory — for code that is the same in both |
| `dbtest.Postgres(t)` | PostgreSQL, the test skipped when `RVQ_TEST_DB` is not set — for what only PostgreSQL has |
| `dbtest.SQLite(t)` | SQLite in memory, always |
| `dbtest.IsPostgres(db)` | whether a test runs on PostgreSQL (a check of its own) |

`RVQ_TEST_DB` holds the params of a PostgreSQL (a DSN of `key=value`):

```sh
RVQ_TEST_DB="user=rvq password=rvq dbname=rvq_test host=127.0.0.1 port=5432 sslmode=disable" \
	go test ./admin/packages/directories/
make check RVQ_TEST_DB="…"   # the whole gate, the tests of dbtest.Open on PostgreSQL
```

**Each test gets a schema of its own** (`dbtest_<random>`), made when it
starts and dropped with everything in it when it ends. Tests in parallel, and
packages run at once, never see each other's rows; nothing is left in the
database, which can be any you have (the test database of an application, a
container of your own).

**Never** open a PostgreSQL of your own in a test (`gorm.Open(postgres.Open(…))`
with a database of fixed tables): the rows of one test would be another's, a
run interrupted would leave them, and the next run would fail on them.

## Checklist for a new package

- [ ] Every `TableName()` starts with the package prefix.
- [ ] Every model registers with an explicit `presets.ModelWithID`, prefixed.
- [ ] Models that are not menu entries pass `presets.ModelNotInMenu()`.
- [ ] Every UUID field is a `model.UUID` — no `*uuid.UUID` —, tested with
      `IsZero()`.
- [ ] Menu group names are URL-safe, with `Title` for display.
- [ ] `AutoMigrate` runs behind a `renameLegacy` for anything you renamed.
- [ ] The i18n module ships `Messages_en_US` and `Messages_pt_BR`, both
      registered (see the [README](README.md) conventions).
- [ ] Its tests open their database by `x/dbtest` (`Open`, `Postgres`), never a
      PostgreSQL of fixed tables; run once with `RVQ_TEST_DB` set.
- [ ] `make check` passes.
