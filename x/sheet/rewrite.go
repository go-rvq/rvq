package sheet

import (
	"strconv"
	"strings"
)

// Axis is the rows or the columns of a table.
type Axis uint8

const (
	// Rows are the rows (the numbers of A1).
	Rows Axis = iota
	// Cols are the columns (the letters of A1).
	Cols
)

// Edit is an insertion (Count > 0) or a deletion (Count < 0) of rows or
// columns of a table, at At (0-based): Count of them inserted before At,
// or -Count deleted from At on.
type Edit struct {
	Axis  Axis
	At    int
	Count int
}

// Rewrite is the formula src after the edit: its A1 references moved (the
// absolute ones too, as Excel), a cell deleted #REF!, a range cut to what
// is left of it (all of it deleted: #REF!). Its texts and structured
// references as they are. A formula that cannot be read: as it is.
func Rewrite(src string, ed Edit) string {
	if ed.Count == 0 || !IsFormula(src) {
		return src
	}
	lead := src[:strings.Index(src, "=")+1]
	body := src[len(lead):]
	toks, err := lex(body)
	if err != nil {
		return src
	}
	var b strings.Builder
	b.WriteString(lead)
	last := 0
	for i := 0; i < len(toks); i++ {
		t := toks[i]
		if t.kind != tName {
			continue
		}
		a, ok := parseCell(t.text)
		if !ok || i+1 < len(toks) && toks[i+1].kind == tLParen {
			continue
		}
		// a range: A1 : B2
		if i+2 < len(toks) && toks[i+1].kind == tColon && toks[i+2].kind == tName {
			if c, ok := parseCell(toks[i+2].text); ok {
				b.WriteString(body[last:t.start])
				b.WriteString(rewriteRange(a, c, ed))
				last = toks[i+2].end
				i += 2
				continue
			}
		}
		b.WriteString(body[last:t.start])
		if n, ok := moveCell(a, ed); ok {
			b.WriteString(n.String())
		} else {
			b.WriteString(ErrRef)
		}
		last = t.end
	}
	b.WriteString(body[last:])
	return b.String()
}

// index is the row or column of c the axis is of.
func index(c *cellRef, ax Axis) *int {
	if ax == Rows {
		return &c.row
	}
	return &c.col
}

// moveCell is c after the edit; false, deleted.
func moveCell(c cellRef, ed Edit) (cellRef, bool) {
	p := index(&c, ed.Axis)
	switch {
	case ed.Count > 0:
		if *p >= ed.At {
			*p += ed.Count
		}
	case *p >= ed.At && *p < ed.At-ed.Count:
		return c, false
	case *p >= ed.At-ed.Count:
		*p += ed.Count
	}
	return c, true
}

func rewriteRange(a, c cellRef, ed Edit) string {
	pa, pc := index(&a, ed.Axis), index(&c, ed.Axis)
	lo, hi := pa, pc
	if *pa > *pc {
		lo, hi = pc, pa
	}
	if ed.Count > 0 {
		if *lo >= ed.At {
			*lo += ed.Count
		}
		if *hi >= ed.At {
			*hi += ed.Count
		}
		return a.String() + ":" + c.String()
	}
	from, to := ed.At, ed.At-ed.Count-1 // deleted, both included
	n := -ed.Count
	switch {
	case *lo >= from && *hi <= to:
		return ErrRef
	case *hi < from:
	case *lo > to:
		*lo -= n
		*hi -= n
	default:
		// cut: what is left of it
		if *lo >= from {
			*lo = from
		}
		if *hi <= to {
			*hi = from - 1
		} else {
			*hi -= n
		}
	}
	return a.String() + ":" + c.String()
}

// RenameColumn is the formula src with the structured references to the
// column old (of any table: the names are the table's) named new.
func RenameColumn(src, old, new string) string {
	if !IsFormula(src) || strings.EqualFold(old, new) && old == new {
		return src
	}
	lead := src[:strings.Index(src, "=")+1]
	body := src[len(lead):]
	toks, err := lex(body)
	if err != nil {
		return src
	}
	var b strings.Builder
	b.WriteString(lead)
	last := 0
	for _, t := range toks {
		if t.kind != tStruct {
			continue
		}
		b.WriteString(body[last:t.start])
		b.WriteString(renameIn(t.text, old, new))
		last = t.end
	}
	b.WriteString(body[last:])
	return b.String()
}

// renameIn renames the column old in the structured reference s: as an
// item [old], or alone (T[old], [@old]).
func renameIn(s, old, new string) string {
	i := strings.IndexByte(s, '[')
	head, in := s[:i+1], s[i+1:len(s)-1]
	esc := escapeName(new)
	t := strings.TrimSpace(in)
	at := ""
	if strings.HasPrefix(t, "@") {
		at, t = "@", strings.TrimSpace(t[1:])
	}
	if !strings.HasPrefix(t, "[") {
		if strings.EqualFold(unescape(t), old) {
			return head + at + esc + "]"
		}
		return s
	}
	// items: each [name] that is old
	var b strings.Builder
	rs := []rune(in)
	for k := 0; k < len(rs); {
		if rs[k] != '[' {
			b.WriteRune(rs[k])
			k++
			continue
		}
		j, err := closeBracket(rs, k)
		if err != nil {
			return s
		}
		name := string(rs[k+1 : j-1])
		if strings.EqualFold(unescape(name), old) {
			name = esc
		}
		b.WriteString("[" + name + "]")
		k = j
	}
	return head + b.String() + "]"
}

// escapeName is a name of a column as written in a structured reference:
// ' before [ ] # ' (Excel's).
func escapeName(s string) string {
	var b strings.Builder
	for _, r := range s {
		if strings.ContainsRune("[]#'", r) {
			b.WriteRune('\'')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// DataToA1 is the formula src with its structured references to the data
// of the table (T[col], T[[a]:[b]], T[#Data]; of the table name, "" T) as
// ranges of A1 over its rows first..last (0-based) — the columns by their
// names in cols —: what a row out of the data (a total) says once its
// table is written plain, with no rows out of the data (a static Sheet).
// Its other references as they are; a formula that cannot be read, too.
func DataToA1(src, table string, cols []string, first, last int) string {
	if !IsFormula(src) || last < first {
		return src
	}
	if table == "" {
		table = "T"
	}
	at := map[string]int{}
	for i, c := range cols {
		if _, ok := at[strings.ToLower(c)]; !ok {
			at[strings.ToLower(c)] = i
		}
	}
	lead := src[:strings.Index(src, "=")+1]
	body := src[len(lead):]
	toks, err := lex(body)
	if err != nil {
		return src
	}
	var b strings.Builder
	b.WriteString(lead)
	last0 := 0
	for _, t := range toks {
		if t.kind != tStruct {
			continue
		}
		n, ok := parseStruct(t.text).(structNode)
		if !ok || n.bad || n.region != "data" || n.hasTable && !strings.EqualFold(n.table, table) {
			continue
		}
		c0, c1 := 0, len(cols)-1
		if n.from != "" {
			a, ok1 := at[strings.ToLower(n.from)]
			z, ok2 := at[strings.ToLower(n.to)]
			if !ok1 || !ok2 {
				continue
			}
			c0, c1 = min(a, z), max(a, z)
		}
		b.WriteString(body[last0:t.start])
		b.WriteString(letters(c0) + strconv.Itoa(first+1) + ":" + letters(c1) + strconv.Itoa(last+1))
		last0 = t.end
	}
	b.WriteString(body[last0:])
	return b.String()
}

// letters are the letters of the column c (0-based) in A1: A, Z, AA.
func letters(c int) string {
	s := ""
	for c++; c > 0; c = (c - 1) / 26 {
		s = string(rune('A'+(c-1)%26)) + s
	}
	return s
}
