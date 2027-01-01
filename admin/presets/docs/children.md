# Child models

A record often has records of its own: the installments of a movement, the
labels of an issue, the messages of a locale. Register the **struct of the
child** as a `ModelBuilder` under its parent and configure it as any other model
— its layouts, its actions, its restrictions. Nothing else is needed: the
address, the parent's menu, the breadcrumb, the permissions and the labels come
with it. Do not draw a table of links in the parent's detail by hand.

## Registering a child

Three ways, from the most to the least automatic.

### The records of a relation: `helper.NewNestedSliceBuilder`

For a has-many or a many-to-many field of the parent
(`admin/packages/helper`):

```go
type Order struct {
    ID    uuid.UUID
    Items []*OrderItem `gorm:"foreignKey:OrderID"`
}

orders := b.Model(&Order{})
helper.NewNestedSliceBuilder(orders, "Items").
    SetCallback(func(items *presets.ModelBuilder) {
        items.Label("OrderItem").SetPluralLabel("OrderItems").MenuIcon("mdi-cart-outline")
        items.Listing("Product", "Quantity", "Price").OrderBy("position")
        items.Detailing("Product", "Quantity", "Price", "Note")
    }).
    Build()
```

It makes the child of the type of the field, with the address of its name
(`Items` → `/orders/{id}/items`), lists only the records of the parent, fills
the foreign key of a new one and, in a many-to-many, links and unlinks instead
of creating and deleting. Keys of any type, composite too, are supported.
Configure the child **in the callback**, which runs before the defaults of the
relation are applied.

### The type of a field: `TakeFieldAsChild`

`mb.TakeFieldAsChild("Items", func(items *presets.ModelBuilder) { … })` makes
the child of the field, with its address, but leaves its records unfiltered: the
data operator is yours. A field that is not a slice makes a **singleton** child.

### Any model: `AddChild`

```go
notes := presets.NewModelBuilder(b, &Note{}, presets.ModelWithID("order-notes")).URIName("notes")
orders.AddChild(notes) // /orders/{id}/notes
```

`AddChildH(child, func(mb *presets.ModelBuilder) { … })` configures it in the
same call. The records are unfiltered here too: read them by the parent.

A child may have children: each level adds its record and its model to the
address.

## The parent of a request

`presets.ParentsModelID(ctx.R)` is the ids of the parents in the path, the
outermost first; `.Last()` is the immediate one.

The filter of `NewNestedSliceBuilder` is the **listing's**. A single record is
fetched by its key alone, so the address of a parent with the id of a record of
another opens it. Where that matters, filter every read:

```go
items.UpdateDataOperator(func(do presets.DataOperator) presets.DataOperator {
    return do.(*gorm2op.DataOperatorBuilder).
        WithReadCallbacks(func(cb *gorm2op.Callbacks[*gorm2op.DataOperatorBuilder]) {
            cb.Pre(func(state *gorm2op.CallbackState) error {
                state.DB = state.DB.Where("order_id = ?", presets.ParentsModelID(state.Ctx.R).Last().Value())
                return nil
            })
        })
})
```

## What comes with it

- **The menu.** The child is an item of the row menu and of the detail's menu of
  the parent, opening its listing in a dialog — shown to who may list it. Out of
  the menu: `presets.ModelNotInMenu()` among the options of `NewModelBuilder`.
- **The permissions.** The child is a resource under its parent's: see
  [menu.md](menu.md).
- **The labels.** They come from the messages of the module, in the language of
  the context, by the label of the model. Add the keys; no function of a label is
  needed:

  | What | Key | Example |
  |---|---|---|
  | the model | `<Label>` | `OrderItem` |
  | its plural (menu, listing) | `<PluralLabel>` | `OrderItems` |
  | a field, a column | `<Label><Field>` | `OrderItemQuantity` |
  | the hint of a field | `<Label><Field>_Hint` | `OrderItemQuantity_Hint` |
  | an action | `<Label>_Action_<name>` | `OrderItem_Action_replace` |

  Models with the same fields may share a `Label` — and so the keys of their
  fields —, each with its own `PluralLabel`. A key that is missing is logged with
  the line to copy to the messages.
- **The title of a record**: its `PageTitle() string`, its
  `ContextString(ctx *web.EventContext) string` or its `String()`.

## Read only

`SetReadonly(true)` takes the creation and the edit away: no New, no Edit, and a
click on a row opens the detail. The deletion has its own switch:

```go
items.SetReadonly(true).SetDeletingDisabled(true)
```

The records are then changed only by who owns them (the parent's form) and by
the actions of the child, which stay available.

## Actions

An action of the detail is in its menu. `ShowInList()` puts it in the row menu of
the listing too, and `Inline(true)` makes it an icon of the row, at the left of
the menu:

```go
items.Detailing().Action("replace").
    Icon("mdi-swap-horizontal").
    ShowInList().Inline(true).
    SetEnabledObj(func(obj any, id string, ctx *web.EventContext) (bool, error) {
        return obj.(*OrderItem).Replaceable(), nil
    })
```

It asks the permission `presets.ActionPerm("replace")`, and where `SetEnabledObj`
says no it is not shown. Do not put a button with an event of your own in a
field: the action has the dialog, the permission and the refresh of what is
open.

When the record cannot take the action, say why with a notice on top of the
detail:

```go
items.Detailing().AppendNoticeFunc(func(obj any, ctx *web.EventContext) h.HTMLComponent {
    if obj.(*OrderItem).Replaceable() {
        return nil
    }
    return v.VAlert(h.Text("Already shipped: it cannot be replaced.")).Type("info")
})
```

## A few records inside the parent

A child is for records with an address of their own. To show or edit a short list
**within** the parent's detail or form, nest the field and draw it as a table:

```go
lines := presets.NewModelBuilder(b, &OrderItem{}, presets.ModelWithID("order-lines")).Label("OrderItem")

// in the detail: read only
ld := lines.Detailing("Product", "Quantity", "Price")
orders.Detailing().Field("Items").Nested(presets.NestedSlice(lines, &ld.FieldsBuilder).
    SetComponentBuilder(presets.NewListEditorTableBuilder()))

// in the form: edited with the order
le := lines.Editing("Product", "Quantity", "Price")
orders.Editing().Field("Items").Nested(presets.NestedSlice(lines, &le.FieldsBuilder).
    SetComponentBuilder(presets.NewListEditorTableBuilder()))
```

In a detail the list has no add, no delete and no sorter: nothing to configure.
See [list-editor.md](list-editor.md). Both may be used for the same relation: the
short list in the parent, the whole of it in the child.
