# validators

A reusable rvq package for **named validation rules whose algorithm is a script**
written in [GAD](https://github.com/gad-lang/gad), with **per-language error
messages**. Records are seeded by the application; end users may only tune the
algorithm, its documentation and the messages — and the detail view renders the
documentation (Markdown) that explains the algorithm.

```
github.com/go-rvq/rvq/admin/packages/validators
├── models/   the Validator model, the GAD engine and the store helpers
├── admin/    the presets CRUD (Markdown detail, Messages editor, field validator)
└── messages/ the admin i18n (pt-BR default, en-US)
```

## The idea

A `Validator` couples:

- a **GAD algorithm** (`Value`, defaulting to `InitialValue`) that analyzes a
  string value and returns whether it is valid;
- **Markdown documentation** (`Doc` / `InitialDoc`) explaining the algorithm,
  rendered in the detail view;
- **translated error messages** (`Messages` / `InitialMessages`), a
  `{LANG: {KEY: VALUE}}` map, with a `DefaultLang` fallback.

The application seeds validators (their `Initial*`); users override `Value`,
`Doc` and `Messages`. **Clearing an override and saving resets it to the
registered default** (an empty override falls back to `Initial*`).

## The GAD contract

The script is a **module**. It exports:

| Export | |
|---|---|
| `validation(value)` | required: returns when the value is **valid**; **throws a message key** — `throw error("cpf")` — when it is not |
| `mask` | how the value is written: `#` a digit, `A` a letter, `*` either |
| `normalize(value)` | the value alone — no punctuation, one case —: two ways of writing the same value give the same |

The engine translates the key via the validator's `Messages` for the user's
language (falling back to `DefaultLang`, then to the key itself). Any other
compile/runtime error (a `TypeError`, a division by zero) is a real script
error, not a failure of the value. As in a form, a key may be returned instead
of thrown, and `false` is a generic failure (key `invalid`). A run is stopped
after `models.RunTimeout`.

```gad
export mask = "#####-###"

export normalize(value) {
    out := ""

    for _, c in value {
        if c != '-' {
            out += str(c)
        }
    }

    return out
}

export validation(value) {
    if len(normalize(value)) != 8 {
        throw error("cep") // translated via Messages["<lang>"]["cep"]
    }

    return nil
}
```

`validation` and `mask` are what the metadata of a schemaform field of the same
names take, so the module is the metadata of a field as it is:
`[label="CPF", **validators.cpf] cpf str` — where the application gives the
modules to its forms.

A script of before this contract — a main with `param value`, that returns
`true` or throws the key — still runs: an override a user wrote is not lost.

## Using validators from Go

```go
import validators "github.com/go-rvq/rvq/admin/packages/validators/models"

// look up + run, getting a translated error when invalid:
if err := validators.Check(db, "cpf", document, "pt-BR"); err != nil {
    // err.Error() == "CPF inválido."
}

// or lower level:
v, _ := validators.Get(db, "cpf")
ok, msgKey, err := v.Eval(document) // ok=false, msgKey="cpf" when invalid
```

## As an admin field validator (`FieldBuilder.Validators`)

Validate a form field through a registered validator, so the error is translated
and the algorithm is editable by users:

```go
ed.Field("Document").Validator(presets.FieldValidatorFunc(
    func(field *presets.FieldContext) (verr web.ValidationErrors) {
        doc, _ := field.Value().(string)
        if doc == "" { return }
        if err := validators.Check(db, "cpf", doc, lang); err != nil {
            verr.FieldError(field.Name, err.Error())
        }
        return
    }))
```

The **people** package does exactly this for CPF/CNPJ (see
[people](../people)); the **finance** module reuses it for holder/payer
documents.

## Mounting (the plugin builder)

`admin.Builder` implements `presets.Plugin`; apply it with `pb.Use(...)`. Use it
to seed validators and expose the CRUD:

```go
import validatorsadmin "github.com/go-rvq/rvq/admin/packages/validators/admin"

pb.Use(validatorsadmin.New(db).
    Register(myValidator1, myValidator2)) // seeds them (upsert), exposes the CRUD

// or the convenience:
validatorsadmin.Configure(pb, db)
```

`ExposeCRUD(false)` seeds without registering the admin resource.

The **people** package's `admin.Builder` is likewise a `presets.Plugin` that
registers its CPF/CNPJ document validators and lets you add more per document
type — see [people](../people).

## Admin

The `admin.Builder` registers the `validators` resource:

- **create/delete are disabled** — records are seeded by the application;
- a seeded one is **of the system** (`System`, a mark in the list): it may be
  changed, never deleted — the model refuses it too (`ErrSystemDelete`);
- only **Value**, **Doc** and **Messages** are editable;
- **Value** is edited in the admin's GAD editor (`vx-gad-code`: format,
  structure, documentation), filled with the algorithm in use; saved as it is
  registered, it is no override. An algorithm that does not compile, or exports
  no `validation`, is an error of the field;
- **Messages** is edited as a `{LANG: {KEY: VALUE}}` map, with a field validator
  enforcing the shape;
- the **detail view** renders the effective algorithm and the documentation
  (Markdown).

## Performance: the Bytecode cache

Each `Validator` has a `Bytecode` column (not shown in the UI). On save
(`BeforeSave`) the effective algorithm is compiled and its bytecode cached, so
validation runs the cached bytecode instead of recompiling every call. A stale
cache falls back to compiling the source.

## Developing a new validator

See [docs/developing.md](docs/developing.md) for the full guide: writing and
testing the GAD algorithm, choosing message keys, seeding the registration and
wiring it as a field validator.
