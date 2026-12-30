# Compare selected

Shows what changed between two revisions of a record, field by field: what
was removed in red, what was added in green.

The fields that changed are listed on the left, those inside a structured one
in a folder of its name; the one chosen is shown on the right, both versions
side by side: as its detail draws it (the eye) or as text (**<>**).

As when two folders are compared, a field that was empty is a new one (**A**),
one left empty was taken out (**D**), and any other was changed (**M**). A
structured field that only one of the versions has is not opened in folders: it
is shown whole.

A version with nothing in the field is all hatched, **Empty in this version** in
its middle. **No** and `0` are values, and a field left unsaid that has a default
shows the default.

In a rich text, what is no text to write is told apart: tables, Sheets, charts,
diagrams and videos as **cards**; tabs, buttons, formulas and link cards drawn
in a **frame** with their name. In a Markdown, their lines have a bar on the
left. When one of them changed, the button **Compare the settings**, in the
middle, opens the properties that changed in the same tree: `Cells/B3` of a
table, the source of a diagram, the title and the content of each tab. Of a
Sheet or a chart by reference, the options of the reference are compared; the
data has a history of its own.

When one of the two is the current revision, each field that may be reverted
alone has its button in the list.

Select two revisions in the listing of the revisions and choose **Compare
selected** among the bulk actions.

The older version is always on the left and the newer on the right; the button
with the two arrows swaps them. A plain text — of one line or of many — is
compared as text, what changed in it marked.
