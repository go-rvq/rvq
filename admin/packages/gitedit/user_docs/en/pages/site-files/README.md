# Site files

The files the site is made of — its templates, styles, scripts and images —
edited here, in a **draft** of your own: the site changes only when you
**publish**.

![The tab Your draft: where the draft stands, the actions, the changes and the history](images/page.png)

Step by step, with the local development: the guide {%= admin.doc("guides/site-files").link %} — also the page's **Help** button.

In the menu, under **Site files**, are its pages:

- **Files** is the editor: the tree of the files, and each file open in a
  tab. Saving changes your draft only.
- **Sharing**: whom your draft is shared with, and **Share**/**Revoke** (see
  {%= admin.doc("guides/site-files/09-sharing").link %}).
- **Drafts**: the drafts of others shared with you — and, to whoever may,
  every user's.

The page itself has the tabs:

- **Your draft** — the first — says where it stands: commits to publish,
  commits others published that it does not have; and holds the actions
  below, the changes and the history.
- **Git**: your draft and the site by git — each with its address, the
  clone, the permissions it asks (✓ the ones you have, ✗ the ones you do
  not) and the hook that signs the commits (see
  {%= admin.doc("guides/site-files/08-git").link %}).
- **Open the editor**, at the right of the others, opens the editor in a tab
  of the browser of its own, the whole window; the page stays on the tab it
  was on. At its top, a header: the admin's logo and name, your login,
  **Admin panel** (back to the admin), **Sign out** and the button of the
  light or dark theme — the choice is kept in the browser.

![The page Files: the editor](images/files.png)

In **Your draft**:

- **Changes not committed** lists each file changed since the last commit;
  open it to see what changed. **Discard** drops the changes of a file.
- **Commit** records the changes, with a message saying what they are; the
  commit carries your name.
- **Update** brings into your draft what others published: your commits go
  on top of theirs, your changes are kept.
- **Publish** puts your commits on the site.
- **Preview the site** opens the site as your draft makes it: navigate it,
  nothing of it is seen by the visitors.
- **Start over** drops your draft: a new one is made from the site.

## When it is available

- **Commit** and **Publish** check the draft first: if the site, as the
  draft makes it, shows an error — a template that does not compile —, nothing
  is committed nor published, and the error is shown.
- **Publish** needs every change committed, and the draft updated with what
  others published.
- If a file of the site was changed out of this editor, **Publish** overwrites
  nothing and says so.

## Stable paths

The repositories of this page are at git's protocol address — the `.git`
at the end tells them from a page, with no `!` as the other services have
(see the guide **Stable paths**) — and do not change with the menu: a
`git remote` keeps them. `<admin>` is the address of the admin
(`https://your-site/admin`).

| Method | Path | Access | What it is |
| --- | --- | --- | --- |
| GET, POST | `<admin>/site-files.git/…` | HTTP Basic, `!git` (and `!publish` to push) | the site: a push publishes |
| GET, POST | `<admin>/site-files-draft.git/…` | HTTP Basic, `!git` | your draft |
| GET, POST | `<admin>/site-files-drafts/<key>.git/…` | HTTP Basic, `!git` | another user's draft, by its owner's key |
| GET | `<admin>/…/site-files/commit-msg` | session | the hook `commit-msg` with your `Site-User:` (a path of the page itself) |

The login is `git`'s own (HTTP Basic): your admin e-mail and an access key
in place of the password (see **By git**).

## Permissions

Each action is a permission of the page: seeing it (`@get`), changing the
files of the draft (`!edit`), `!commit`, `!update`, `!publish`, `!discard`,
`!reset` and `!preview`; by releases, `!rollback` (going back to a release) —
publishing can be given to fewer people than editing.
