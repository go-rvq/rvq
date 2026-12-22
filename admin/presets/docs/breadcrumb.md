# The breadcrumb: steps that open over the page

Every step of the breadcrumb is a link (`<a href>`): a plain click **goes to
it**, in the same window; the middle button (and Shift) are the browser's — a
new tab, a new window —, and so is "copy the address". **Ctrl+click** (⌘+click
on a Mac) opens the step **over the page**, without leaving it (go-rvq/rvq#46):
on the form of a record, its detail opens over it and nothing typed is lost.
The link's title says so ("Ctrl+click: open over the page",
`Messages.BreadcrumbOpenOver`).

## What each step opens

`Breadcrumb.Click` is the JavaScript of Ctrl+click, put on the link as
`@click.ctrl.exact.prevent` and `@click.meta.exact.prevent` (a plain click, the
link's).

| Step | Ctrl+click |
|---|---|
| Home | navigates |
| A model's listing | its dialog (`mb.ListingDialogClick`, `presets_OpenListingDialog`) |
| A record (a parent; the record of a form) | its detail's dialog (`mb.DetailDialogClick`, `presets_Detailing`) |
| A page of `Layout`, `RecordLayout`, `RecordIDLayout` (a menu group's index, a `Sub` page, a page of a record) | its dialog of its own (`PageDialogClick`, `presets_PageDialog`) |
| A page of `Raw`, of a handler, of `Dialog(false)`; a listing or a detail of a `PageFunc` of its own | an iframe (`FrameDialogClick`) |

Who may not list or read it gets no click: the link answers, as ever.

The form of a record ends the trail with the record — its detail — and
**Edit**, the form itself (`BreadcrumbsBuilder.Current`): the title of the
form and of the window stay "Editing ‹Model› Record".

## A page in a dialog (`presets_PageDialog`)

Registered on every page of a layout of the presets, at its own address: its
path parameters, its permission, its record (`RecordLayout`), its events are
the page's. It runs the page's chain with `IsPageDialog(ctx)` — the
`DefaultLayout` gives the content, no layout around it — and puts the body, the
title and the actions of the bar in a dialog of the portal
`PageDialogPortalName` (the dialogs it opens, an action's, a confirmation's,
over it).

`PageBuilder.Dialog(false)` sends a page that does not fit a dialog to the
iframe.

### The names of the portals: nested in the base

Two parameters, two roles:

- `target_portal` (`ParamTargetPortal`): where the answer of an event goes.
- `portal_id` (`ParamPortalID`): the base of a content — the name of the portal
  it is drawn in. Its portals are names nested in it, `<base>--<name>`: the ones
  it draws again, and the ones it makes to open something (a dialog's target).
  The listing does the same (`ListingPortals`: `Main()` the base, `--DataTable`,
  `--Temp`).

The content of a page in a dialog is in `<target_portal>--page`, its base. The
page names its portals with `presets.PortalsOf(ctx).New("nav")`:
`<base>--nav` in a dialog, `nav` opened as a page — nothing changes there. A
name fixed would be taken by the same name of the page under the dialog
(`window.__goplaid.portals` is global).

A dialog opened from the page targets a portal nested in the base
(`<base>--shared`), whose `web.Portal()` is in the content — never the base
itself, which the answer would take the place of.

### The events of the content: `web.EventBase`

The content is in a `go-plaid-event-base` (`web.EventBase`): an event in it of
no address of its own goes to the page with the base (`portal_id`); one with
its own address (`.URL(…)`) keeps it. Its children take its `plaid` in its
slot; the components inside it (portals), by injection; the `plaid` of a
`RunScript` of an answer, the one of the event.

A reload in it — an event of none (`web.GET().Reload()`), a `PushState(true)`
of a query, `plaid().reload()` — is `presets_PageDialog` again: the dialog
drawn again with the query of the reload, nothing in the window's history.

What the names and the base do not cover — `window.location` read or
reloaded by a script, what the page keeps in `vars` (the window's) — is a case
of `Dialog(false)`.

## The iframe

The layout has a dialog (90% of the screen, expandable) of an iframe named
`EmbeddedWindowName` (the admin in it with its menu closed, see
[Embedding](embedding.md)), opened by `vars.presetsFrame = {show, src, title}`
(`FrameDialogClick`); the iframe exists only while it is open.
