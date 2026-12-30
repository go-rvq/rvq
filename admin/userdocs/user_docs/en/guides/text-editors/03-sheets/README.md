# Sheets: tables with formulas

A **Sheet** is a table of the table builder with formulas: a cell that
begins with `=` is calculated, as in a spreadsheet. It works in both editors
— [rich text](../01-rich-text/README.md) and
[Markdown](../02-markdown/README.md) — and is shown on the site, in the
details and in the outputs with its values calculated.

## Writing a formula

- In a cell of the builder, write `=` and the formula: `=B2*C2`,
  `=SUM(B2:B10)`.
- The cell shows the **value**; while you write in it, the **formula**.
- The **formula bar**, above the sheet, shows the chosen cell (`B2`) and its
  formula, to write it with more room.
- An error is shown in red; why shows under the formula bar of the cell
  chosen, and when you hover the cell.
- In the **Gad style** the bar is a code editor: the place of the error is
  underlined in it, and why starts with its **line** and its **column**
  (`Line 1, column 6: …`). Shift+Enter writes another line.
- The calculation is made in the browser. At the first formula, the builder
  loads the calculation (once; then it is cached) and shows its loading bar
  meanwhile.

The **fx** button of the table bar opens the Sheet's menu:

- **Formulas**: the style of all the Sheet's formulas — **Spreadsheet** (as
  Excel, the default) or **Gad**. They are not mixed.
- **Name of the Sheet**: the name the structured references use (`T` when
  empty).
- **Internal names of the columns**: each column's name in the formulas,
  when it should not be the text of the header (e.g. `price` for the column
  "Price (US$)").
- **Fix the data**, **Update the data**, **Release the data**: see
  [The data](#the-data).

Rows and columns put or taken out rewrite the references of the formulas (a
cell taken out becomes `#REF!`); a header's text changed renames the column
in the formulas.

## Spreadsheet style

### References

| Written | What it is |
|---|---|
| `B2` | the cell of column B, row 2 (row 1 is the table's first, the header included) |
| `B2:C10` | the range from B2 to C10 |
| `$B$2`, `$B2`, `B$2` | absolute: in the builder, references move the same way when rows and columns are put or taken out |

### Structured references

By the names of the columns — the header's text, or the internal name —
and the name of the Sheet (`T` by default):

| Written | What it is |
|---|---|
| `T[price]` | the column `price`, its data (no header) |
| `[@price]` or `T[@price]` | the cell of column `price` in the formula's row |
| `T[[#This Row],[price]]` | the same as `[@price]` |
| `T[#Data]` | all the data |
| `T[#All]` | the whole table, the header included |
| `T[#Headers]` | the header |
| `T[[price]:[quantity]]` | the columns from `price` to `quantity` |

A name with `[`, `]`, `#` or `'` takes a `'` before that character.

### Operators

`+ - * / ^` (power), `&` (joins texts), `%` (percent: `10%` is `0.1`) and the
comparisons `= <> < > <= >=`.

Over ranges, arithmetic is made **row by row**:
`=SUM(T[price]*T[quantity])` multiplies each price by its quantity and sums
it all.

### Functions

The names work in English or Portuguese, with or without accents, in any
case.

| English | Portuguese | What it does |
|---|---|---|
| `SUM` | `SOMA` | sums the numbers |
| `AVERAGE` | `MÉDIA` | the average of the numbers (`#DIV/0!` with none) |
| `MIN`, `MAX` | `MÍNIMO`, `MÁXIMO` | the smallest and the largest number |
| `COUNT` | `CONT.NÚM` | how many numbers |
| `COUNTA` | `CONT.VALORES` | how many cells not empty |
| `COUNTIF(range, criterion)` | `CONT.SE` | how many cells meet the criterion |
| `SUMIF(range, criterion, [sum])` | `SOMASE` | sums the ones that meet it |
| `ROUND(x, [digits])` | `ARRED` | rounds |
| `ABS(x)` | `ABS` | the absolute value |
| `IF(test, if yes, [if not])` | `SE` | one or the other |
| `AND`, `OR`, `NOT` | `E`, `OU`, `NÃO` | logic |
| `CONCAT` | `CONCATENAR` | joins the texts |
| `TEXT(value, format)` | `TEXTO` | the value written in a format |
| `TODAY()` | `HOJE()` | today's date |

- **Criterion** of `COUNTIF` and `SUMIF`: `">5"`, `"<>x"`, `"=x"`, `"x"`, a
  number; texts regardless of case; `*` and `?` as wildcards (`"a*"`).
- **Format** of `TEXT`: `"0"`, `"0.00"`, `"#,##0.00"` or `"#.##0,00"` (a
  decimal comma), `"0%"`, and dates: `"dd/mm/yyyy"`, `"yyyy-mm-dd"`.
- Between arguments, `,` or `;`. With `;`, a number may have a decimal
  comma: `=SUM(1;2,5)`.

The numbers of the cells are read in either form: `1,234.56` and `1.234,56`,
`10%`.

### Errors

| Error | When |
|---|---|
| `#DIV/0!` | a division by zero |
| `#NAME?` | an unknown function or name, or a formula not understood |
| `#REF!` | a reference that does not exist (a cell taken out, a column with no such name) |
| `#VALUE!` | a value of the wrong kind (text in arithmetic) |
| `#CIRC!` | a cell that depends on itself (every cell of the cycle) |

A formula in the same column it sums (`=SUM(T[price])` inside `price`)
depends on itself: write the totals in a column of their own, or out of the
data.

## Gad style

Each formula is an expression of the gad language, with what the Sheet
gives it:

| Name | What it is |
|---|---|
| `rows` | the rows of the data, each by the names of its columns: `r.price`, `r["price"]` |
| `row` | the formula's row |
| `col.price` | the values of the column (a name with a space: `col["unit price"]`) |
| `cell("B2")` | the value of a cell |
| `range("B2:C9")` | the values of a range (one row or column: a list; more, a list of rows) |
| `sum`, `avg`, `min`, `max`, `count` | over lists (gad has no sum of its own) |

Examples:

```text
=row.price * row.quantity
=sum([r.price * r.quantity for r in rows])
=avg(col.grade)
=count(filter(col.status, func(s) { return s == "paid" }))
```

- A number is a float; an empty cell is `nil`.
- Only part of gad's builtins is available — no files, output, `eval`,
  waiting, nor the text functions that make large texts.
- A formula has limited time and memory; beyond them, `#VALUE!`. A very deep
  chain of formulas reading one another also gives `#VALUE!`: for running
  totals, use the Spreadsheet style.

## The data

Each formula's value is saved beside the formula, and the site shows the
saved values, with no calculation again:

- **Fix the data** (📌): the values stay as they are — never calculated
  again, neither in the builder nor on the site.
- **Update the data**: calculates a fixed Sheet once more and keeps it fixed.
- **Release the data**: calculates again at each change.

The server calculates a Sheet not fixed only when it must: when a formula
uses `TODAY()` (the day changes) or a value is missing (a text saved
without the editor).

## Collapse in the editor

A large table (a Sheet, or any table) may be **collapsed in the editor**: the
**Collapse in the editor** switch of the Sheet's menu. The builder hints it
for tables of more than 200 cells.

- In the editor, the table is a **card** — its title, size, formulas, the
  start of its header —, its rows not drawn: the text stays light.
- **Open in the builder** edits it; **Show here** shows it whole for this
  edit only; **Do not collapse** takes the mark out.
- In the builder, on the published page and in the details (the review
  too), the table is whole.
- In Markdown, its lines are folded into the card; the editor's preview
  shows the card.

## In the text

- **Rich text**: the table shows the values; each cell keeps its formula.
  Click the table and the **table** button to open the Sheet in the builder.
- **Markdown**: a formula cell is written `<!--=formula-->value`, and the
  Sheet's options in a comment on the line before the table:

```markdown
<!--table name=Sales cols=price,quantity-->
| Price (US$) | Quantity | Total |
| --- | --- | --- |
| 10 | 3 | <!--=[@price]*[@quantity]-->30 |
| 5 | 4 | <!--=[@price]*[@quantity]-->20 |
```
