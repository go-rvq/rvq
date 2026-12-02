# Publish

**Publish** puts the commits of your draft on the site: the visitors see the
site as it makes it. New styles and scripts reach the browsers at once — their
address changes with the version.

Publishing needs three things, and says when one is missing:

- **Every change committed** — commit or discard what is left.
- **The draft up to date with the site** — if someone published after your
  draft was made, use **Update**: their commits come into your draft, yours go
  on top, and your changes not committed stay. If both changed the same part of
  a file, the update is undone and the draft stays as it was: agree with the
  other person, or **Start over**.
- **The site with no changes made outside** — if a file of the site was
  changed out of this editor, nothing is overwritten: whoever runs the server
  has to look.

The draft is checked again before publishing, as for a commit.

## Releases: going back

Where the site is served **by releases** (the server's configuration),
each publishing — by the page or by a push — makes the **release** of the
commit published, a read-only folder of its files, and swaps the site to it
**at once**: a visitor sees the site of before or of after whole, never a
mix. The files of the site never change outside, and the third item above
is never missing.

The tab **Releases** of the page lists the releases kept (the last ones,
the current and the one before always): the commit of each, who made it and
since when it is the one served. **Go back to this one** makes the site
serve one of them at once (`!rollback`). The branch does not move: the page
says it is ahead, and the next publishing makes the release of its commit.
