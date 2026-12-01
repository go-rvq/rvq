# Backup

A copy of the **whole application** — the database, the site's files, the
uploads, the program itself, its configuration —, each one a **state**. A
client downloads the state into a folder, and the application starts there.

A state is made on the server itself, the application running: the files
are linked (hard links), not copied — a state takes on the disk only what
changed since —, and a **manifest** lists each file with its sha256. The
client compares the manifest with what it already has and downloads only
what changed.

## A new state

**New** asks:

- **Description**: why this state ("before the 2.0 migration").
- **Sources**: what goes in. Without one, the state is **partial**: it
  recovers a part, but does not start the application by itself.
- **Keep**: the retention never removes it.

It is **queued** and **built** in the background; the list and the detail
show the progress of each source. It ends **ready**, or **failed** (the
error in the detail), or **canceled**.

A state is also made by itself, every day (origin **scheduled**). Of the
ready states, the 7 newest stay (and as many of the failed or canceled
ones); those marked **Keep** stay always.

## The detail

- **Status**, **Origin**, **Created by**, **Started** and **Finished**,
  **Files** and **Size**, **Manifest (sha256)**.
- **By source**: the files, the size, the time and the warnings of each
  source.
- **Download**: once ready, the link of the manifest and the **client
  routes**, with the id of the state.
- **Downloads**: the download sessions opened for it.

A state being built cannot be deleted: cancel it first. A state whose files
are gone (its folder removed on the server) is marked failed when the
application restarts.

## The files of a state

**Files**, in the detail of a ready state, opens its files in the explorer,
read only: browse the folders, see a text or an image, and download.

- The download icon of the bar downloads the folder open as `.tar.gz`;
  with items selected, what is selected.
- A file comes as it is; a folder, in a `.tar.gz`.
- More than one item: a menu lets you choose between **one `.tar.gz`** of
  them all and **one by one**.
- The context menu (right click) does the same: on the empty area, the
  folder open; on an item or the selection, what is selected.

Whoever can see the state can read all of its files.

## A link to download it all

**Download link (.tar.gz)**, in the detail, makes a link of 24 hours that
downloads the whole state with no login (see the action). The links made
are in **Links**, where they can be revoked.

## Downloading a state

A program downloads a state with an **access key** (your profile › **Access
keys**, by the **+** of the list: its code shows once). A key reaches only
what its lines grant: give it `admin:backup:*` (this page, with
**Download**) — and nothing else. The key
opens a **session**, which gives a **token**; the token downloads the
manifest and the files — and renews the session — for an hour.

```
ADMIN=https://your-site/admin
KEY=hck_…                                   # the access key

# the newest ready, complete state
curl -fsS -H "Authorization: Bearer $KEY" "$ADMIN/!backup/latest"
# → {"id":"…","created":"…","files":…,"bytes":…}

# a session: the token
curl -fsS -X POST -H "Authorization: Bearer $KEY" "$ADMIN/!backup/<id>/session"
# → {"token":"…","expires":"…","state":"<id>","manifest":"…","files":"…"}

# the manifest and each file, by the token
curl -fsS -H "Authorization: Bearer $TOKEN" "$ADMIN/!backup/<id>/manifest" -o manifest.gz
curl -fsS -H "Authorization: Bearer $TOKEN" "$ADMIN/!backup/<id>/files/<path>" -o <path>
```

A file takes **Range** (an interrupted download goes on where it stopped)
and **If-Match** with its sha256 (the ETag): if the file changed, the answer
is 412 instead of a mixed file.

The manifest is a compressed text (gzip), a line per entry, apart by tabs:
the sha256 (base64url, no `=`), the mode, the time, the size, the kind (`f`
file, `d` folder, `l` link) and the path.

## The client: `app backup pull`

The program of the application itself brings a state into a directory with
the real structure of the application — the binary, the configuration, the
dump of the database, the files of the site, the uploads. It runs with no
database and starts nothing.

```
BACKUP_URL='https://your-site/admin/!backup' BACKUP_KEY=hck_… \
  app backup pull --dest /srv/copy
```

- **`BACKUP_URL`** (or `--from`) is the address of the backup **as this
  machine reaches it** — through a proxy, from another container: its own.
  The routes of the server are relative to it. https only (http on this
  machine only; `--insecure-http` allows it).
- **`BACKUP_KEY`** is the access key — by the environment only, never a
  flag (it would show in the processes and the history).
- `--state <id>` brings a state; without it, the newest ready and complete.
- It compares with what the directory has by the sha256 (a cache in
  `.backup/sums.gz`): the same stays; only the mode or the time, fixed; a
  file moved is **copied here**, not downloaded; what is missing or differs
  is downloaded — in parallel (`--workers`), a download interrupted resumed.
- What is in the folders of the state and left it goes to
  **`.backup/trash/<date>/`**; nothing else of the directory is touched.
- The **files of the site** come as the repository (the `.git`) and what
  was not committed; the client writes the rest of the worktree from the
  index (it needs `git`). It never uses the config, the hooks or the
  filters of the server's `.git`: it makes a repository of its own in
  `.backup/git/`. Do not run `git` straight on the copy's `.git` without
  checking its config.
- Run it again whenever: only what changed comes.
- **`app backup verify --dest /srv/copy`** checks the copy against the
  state: every file read (`--fast` takes the cache), the folders, the
  links, the worktree against the index, and nothing more in the folders
  of the state. It ends with an error when something does not match;
  `--metadata` shows the mode and the time too.

### The self-update: `--self-update`

`--self-update` first makes the program the binary of the state and runs
again. The binary is run, so it is taken only:

- **signed** by a key the program running trusts — the key of who builds,
  never the server's (one that took the server would sign what it wished);
- **newer** than the program running: the signature says when it was
  issued, and the client keeps its binary's beside it (`app.sig`). An older
  binary — signed in its day and served again — is refused;
- of the same platform, and over https only.

Who builds makes the key once and keeps it off the server:

```
app backup keygen --out ~/.keys/backup-sign.key   # says the public key
```

The public key goes into the program as it is built:

```
go build -ldflags "-X github.com/go-rvq/rvq/x/packages/backup/client.TrustedKeys=<public key>" …
```

and each binary is signed before it goes to the server — `app.sig` beside
it, which the backup takes with it:

```
app backup sign --key ~/.keys/backup-sign.key ./app
```

A program with no key, a binary with no signature or signed by another
key: the update is refused (an error) and nothing changes.

The tabs **Client (app)**, **Bash (curl)** and **Python** of the detail of
a state have the command and two scripts ready, with the id of the state.

## The copy running

The `app.yml` that comes in the state is **production's** (the database,
the secrets). A copy starts only with its own **`app.backup.yml`**, beside
it, read over it: the database of the copy, its port.

```yaml
# /srv/copy/app.backup.yml — yours, never the server's
env:
  DB_PARAMS: "user=… password=… dbname=copy host=localhost port=5432"
  SERVER_ADDR: "127.0.0.1:9030"
```

- **`app backup restore-db --dest /srv/copy`** loads the dump of the state
  into the database of the `app.backup.yml` (`pg_restore --clean`;
  `PG_RESTORE` chooses the program). It refuses the database of the
  `app.yml` (production's) and an `app.backup.yml` that came from the
  server.
- With no `app.backup.yml`, the copy **does not start** (its `app.yml` is
  production's).
- The copy starts in **standby**: nothing goes out of it — no jobs, no
  mails, no reading of the inbox; the top of the admin says **Standby**.
  Promoting it is `HERMON_STANDBY=0`.
- One logs in to the copy with the **accounts and passwords of the source
  database**. What the server had only in the environment of its process
  (the `compose`, systemd), not in its `app.yml`, does not come —
  `LOGIN_INITIAL_USER_PASSWORD`, say: put in the `app.backup.yml` what is
  missing.

## Permissions

- **View** the page: the list, the detail, the page **Files** (read and download a state's files), the manifest through the admin.
- **Create**, **Edit** (the description, **Keep**), **Delete**, **Cancel**.
- **Download** (`!download`): the client (the manifest and the files by an
  access key) and the **Download link** — all the data and secrets of the
  application. Grant it with care.

## Stable paths

The client uses the service `!backup`, out of the pages of the menu and of
the admin's login (see the guide **Stable paths**). The addresses do not
change with the menu. `<admin>` is the address of the admin.

| Method | Path | Access | What it gives |
| --- | --- | --- | --- |
| GET | `<admin>/!backup/latest` | access key | the id of the newest ready, complete state |
| POST | `<admin>/!backup/{id}/session` | access key, or the token (renews) | a session: its token, the addresses of the manifest and the files |
| GET | `<admin>/!backup/{id}/manifest` | token, or the admin's session | the manifest |
| GET | `<admin>/!backup/{id}/files/{path}` | token | a file of the manifest (Range, If-Match) |
| GET | `<admin>/!backup/{id}/archive/{token}.tar.gz` | link | the whole state as `.tar.gz` (24 hours; no Range) |
| GET | `<admin>/!backup/{id}/fs/api/fs/{op}?path=…` | session | the explorer of the page Files: list, read, download (read only) |

The download link asks no `Authorization`: the link itself is the access. On the other paths, with no `Authorization` header a request goes to the admin: by the admin's
session, only the manifest (the link of the detail). Errors are JSON
(`{"error": "…"}`): 401 with no key or a refused one, 403 when the key may
not download, 404 when the state does not exist, 409 when it is not ready
yet.
