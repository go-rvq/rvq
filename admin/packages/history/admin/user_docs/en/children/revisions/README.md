# Revisions

Every save of a record makes a **revision**: what the record held, who saved
it, when and from where. The revisions are listed newest first.

- Open a revision to see the record as it was then, drawn by the detail of
  its own model. A bar atop says it is the detail of a revision (its hash,
  when, who; "Current" when it is the newest); the record deleted since, the
  notice of its deletion (the trash's, when it is there) — the revision still
  shown.
- In it, {%= admin.doc("actions/compare_revisions").link %} opens the
  revisions with it the reference.
- Each row has the compare button: with the reference, when there is one;
  with the current one, else.
- Select two revisions and choose
  **Compare selected** to see what changed between them — see
  {%= admin.doc("actions/Diff").link %}.
- Go back to a revision with {%= admin.doc("actions/revert").link %}.
- See where a revision was made with {%= admin.doc("actions/origin").link %}.
- A link with `?reference=<hash>` makes the revision the reference (told
  apart as by `highlight`).
- A link with `?highlight=<hash>` tells a revision apart (in blue; the
  current one is green) and opens the list on the page it is on.
