# Listing filters, tabs and fixed filters

The filters of a listing come from its query: the filter bar writes them
there, and links or the searcher of a select can give them too. A filter can
be **fixed by the URL**: applied, but not cleared nor changed by the user.

## Filter items

`ListingBuilder.FilterDataFunc` declares the filter items. Each item's key
goes in the query with the prefix `f_` (`FilterKeyPrefix`), and a modifier
after a dot:

```go
l.FilterDataFunc(func(ctx *web.EventContext) vx.FilterData {
	return vx.FilterData{
		{Key: "kind", Label: "Kind", ItemType: vx.ItemTypeSelect, SQLCondition: `kind %s ?`, Options: kinds},
		{Key: "year", Label: "Year", ItemType: vx.ItemTypeNumber, SQLCondition: `year %s ?`},
	}
})
// ?f_kind=system  ?f_year.gte=2020  ?f_codigo.ilike=1.1.%
```

- `FilterQueryValue(ctx, key, mod...)` reads the value of an item in the
  request (no prefix). It sees a fixed filter's value too:

  ```go
  // ?f_year.gte=2020  or  ?f_!!year.gte=2020
  from := presets.FilterQueryValue(ctx, "year", "gte") // "2020"
  ```

- `Invisible: true` keeps an item out of the bar while still applying it:

  ```go
  {Key: "owner", ItemType: vx.ItemTypeString, SQLCondition: `owner_id %s ?`, Invisible: true}
  ```

## Filter tabs

`ListingBuilder.FilterTabsFunc` declares tabs, each a set of filters (its
`Query`, keys without the prefix).

- A tab with an `ID` goes in the URL by its name alone,
  `active_filter_tab=<ID>` (`ActiveFilterTabQueryKey`). Its filters are
  applied by the server and never written in the URL.
- A tab with no `ID` goes in the URL by its filters.
- `Default: true` is the tab of a request that picks none.

```go
l.FilterTabsFunc(func(ctx *web.EventContext) []*presets.FilterTab {
	return []*presets.FilterTab{
		{ID: "all", Label: "Todas"},
		{ID: "consolidado", Label: "Consolidado", Query: url.Values{"consolidado": {"true"}}, Default: true},
		{ID: "aberto", Label: "Não Consolidado", Query: url.Values{"consolidado": {"false"}}},
	}
})
// ?active_filter_tab=aberto  → applies f_consolidado=false
```

## Fixed filters

A mark after the prefix fixes a filter:

| Query | Applied as | In the filter bar |
|---|---|---|
| `f_!key=v` | `f_key=v` | locked: a chip with a lock, no ×, no menu; "clear filters" keeps it |
| `f_!!key=v` | `f_key=v` | hidden |
| `f_!key.mod=v`, `f_!!key.mod=v` | `f_key.mod=v` | as above (the modifier kept) |

The same marks fix a tab:

| Query | Tab |
|---|---|
| `active_filter_tab=!id` | the only tab shown, not clicked |
| `active_filter_tab=!!id` | applied, no tabs shown |

Precedence:

- A fixed filter is applied over any value of its key: over the user's
  (`f_key`, `f_key.mod`) and over the active tab's.
- The listing's own requests keep it: the search, the pages, the order, the
  filter bar and the tabs merge their keys into the URL, so `f_!key` stays.

Build them on a `web.VueEventTagBuilder`:

```go
presets.FixFilter(tb, "tb_peso", relatorio.TbPesoID, true)       // f_!!tb_peso=…  hidden
presets.FixFilter(tb, "kind", "system", false)                    // f_!kind=system locked
presets.FixFilterTab(tb, "consolidado", false)                    // active_filter_tab=!consolidado
```

The query they make, and what the listing shows:

```text
/admin/coletas?active_filter_tab=!consolidado&f_!!tb_peso=4&f_ano=2024
  → applied: the tab "consolidado" (alone, not clicked), f_tb_peso=4 (hidden),
    f_ano=2024 (the user's, in the bar as usual)

/admin/notes?f_!kind=system&f_kind=text
  → applied: f_kind=system — the fixed one over the user's; its chip locked
```

A link to a listing with a filter fixed:

```go
href := mb.Info().ListingHref() + "?" + url.Values{
	presets.FilterKeyPrefix + presets.FilterFixedMark + "owner": {userID},
}.Encode() // /admin/notes?f_%21owner=…  (the "!" escaped: the same key)
```

Their place is the searcher of a select: what the listing of its dialog may
show (see [helper](../../packages/helper/README.md), `ModelSelectorBuilder`).

```go
helper.NewModelSelectorBuilder(mb, "PrecoAnterior").
	SetItemsSearcher(func(field *presets.FieldContext, tb *web.VueEventTagBuilder) *web.VueEventTagBuilder {
		rel := presets.GetParentsRecord(field.EventContext).First().(*models.Relatorio)
		presets.FixFilterTab(tb, "consolidado", false)
		return presets.FixFilter(tb, "tb_peso", rel.TbPesoID, true)
	}).
	Build()
```

The searcher of a list of related records (`NestedSliceBuilder`) and of a
select of several (`VXSelectMany`) the same:

```go
helper.NewNestedSliceBuilder(Itens, "Produtos").
	SetWrapItemsSearcher(func(field *presets.FieldContext, b *web.VueEventTagBuilder) *web.VueEventTagBuilder {
		item := presets.GetParentsRecord(field.EventContext)[2].(*models.AggItem)
		return presets.FixFilter(b, "codigo.ilike", item.Codigo+".%", true) // f_!!codigo.ilike
	})

searcher := web.GET().EventFunc(actions.ListData).URL(coletas.Info().ListingHref())
presets.FixFilter(searcher, "tb_peso", col.TbPesoID, true)
vx.VXSelectMany().ItemsSearcher(searcher)
```

**A fixed filter limits what is shown, not what is saved.** A request can be
written without it. The save must validate the choice: for example, that the
record chosen is of the table the parent says.

```go
e.Validators.AppendFunc(func(obj any, _ presets.FieldModeStack, ctx *web.EventContext) (verr web.ValidationErrors) {
	calc := obj.(*models.Calculo)
	rel := presets.GetParentsRecord(ctx).First().(*models.Relatorio)
	var col models.Coleta
	if db.First(&col, calc.PrecoAnteriorID).Error == nil && col.TbPesoID != rel.TbPesoID {
		verr.FieldError("PrecoAnterior", "Coleta de outra Tabela de Pesos/Quantidades que a do Relatório.")
	}
	return
})
```

Code: `filter_fixed.go` (`FixFilter`, `FixFilterTab`, the normalization of
the query), `listing.go` (`filterQuery`, the tabs), `listing_component.go`
(the items locked or hidden), vuetifyx `FilterItem.Locked` and its chip.
Tests: `filter_fixed_test.go`, `integration/filter_fixed_test.go`, vuetifyx
`FilterLocked.spec.ts`.
