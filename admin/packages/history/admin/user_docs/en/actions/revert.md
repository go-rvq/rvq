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
