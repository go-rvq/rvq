# Revert to this revision

Makes the record what it was in the revision chosen. The change is a new
save: it makes a new revision, so the revisions after the one chosen are not
lost, and a revert may itself be undone.

Open the revision, and choose **Revert to this revision** in its menu
(**⋯**).

Before anything is saved, the changes are shown as those of a git: on the
left the fields that change; on the right the one chosen, its value now and
its value after the revert side by side, aligned and scrolling together. The
arrows go to the next change and to the previous one. Nothing changes until
you confirm.

The right side is a proposal, and **what it shows is what is saved**:

- correct in it what the revision had: each field is edited as in the form of the
  record — a choice, a switch, the icon picker —, or as text (**<>**);
- the **checkbox** of each change says whether it is reverted: not checked, what
  the record has now stays there, and the change is still shown, dimmed, to be
  checked again;
- at each change, **›** copies what the record has now, and **‹** accepts what
  the revision had — the change is settled, and no longer marked;
- at the start of the bar, **»** keeps all of the current in the field, and
  **«** takes all of the revision again, what was typed left out;
- **Undo** and **Redo** go through all of them in a text;
- a rich text or a Markdown is compared in its own editor (the eye), its bar
  and its tools at hand: the paragraphs that changed are marked and stand side
  by side, each with the same checkbox, **‹** and **›**; **<>** shows it as text.
- the settings of a table, a diagram, tabs… (**Compare the settings**) are edited
  too, property by property; **Apply** takes them to the right side.

The fields have a checkbox too, in the tree and in their bar — a folder, for those
in it; **All the fields**, for all —: one not checked **stays as it is**. A dash
says that only some of its changes are. Fields that only make sense together, as
who may see a page and the list of them, have a link mark: they are checked, and
reverted, together. With nothing checked, nothing is saved.

A field that cannot be written as a text (a file, a record chosen) is restored
whole, or stays. What was typed is validated as the form of the record does: when
something is refused, the errors are shown and nothing is saved.

The fields come in the order and under the tabs of the form of the record; those
that the form does not have come last, under **Others**.

A field you may not edit is only compared, with a lock and a note: it stays as it
is. If someone changes the record while the preview is open, the revert is refused
— what they saved is not lost — and **Open the revert again** shows it with the
record as it is now.
