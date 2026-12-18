package sheet

import (
	"fmt"
	"strconv"
	"strings"
)

// node is a node of the tree of a formula.
type node interface{ isNode() }

type (
	litNode  struct{ v Value }
	cellNode struct{ ref cellRef }
	// rangeNode is A1:B2 (its corners, as written)
	rangeNode struct{ a, b cellRef }
	// structNode is a structured reference: of a table (empty: this one),
	// its columns (from, to: a range of them; none: all), its region
	structNode struct {
		table    string
		from, to string
		region   string // "data" (default), "all", "headers", "row" (@)
		bad      bool   // not understood: #REF!
		hasTable bool
	}
	unaryNode struct {
		op string
		x  node
	}
	binaryNode struct {
		op   string
		l, r node
	}
	callNode struct {
		name string
		args []node
	}
	nameNode struct{ name string } // a name that is no cell, nor TRUE/FALSE: #NAME?
)

func (litNode) isNode()    {}
func (cellNode) isNode()   {}
func (rangeNode) isNode()  {}
func (structNode) isNode() {}
func (unaryNode) isNode()  {}
func (binaryNode) isNode() {}
func (callNode) isNode()   {}
func (nameNode) isNode()   {}

// cellRef is a reference to a cell: its row and column (0-based), each
// absolute or not ($).
type cellRef struct {
	row, col       int
	absRow, absCol bool
}

// parseCell is the cell of A1 (or $A$1), if it is one.
func parseCell(s string) (cellRef, bool) {
	m := cellRe.FindStringSubmatch(s)
	if m == nil {
		return cellRef{}, false
	}
	col := 0
	for _, r := range strings.ToUpper(m[2]) {
		col = col*26 + int(r-'A'+1)
	}
	row, err := strconv.Atoi(m[4])
	// Excel's limits: 1048576 rows, 16384 columns (XFD)
	if err != nil || row < 1 || row > MaxRows || col > MaxCols {
		return cellRef{}, false
	}
	return cellRef{row: row - 1, col: col - 1, absCol: m[1] == "$", absRow: m[3] == "$"}, true
}

// MaxRows and MaxCols are the largest row and column a reference has (Excel's).
const (
	MaxRows = 1048576
	MaxCols = 16384
)

// maxDepth is how deep a formula nests (Excel's is 64).
const maxDepth = 100

// ColName is the letters of the column c (0-based): A, …, Z, AA…
func ColName(c int) string {
	s := ""
	for c++; c > 0; c = (c - 1) / 26 {
		s = string(rune('A'+(c-1)%26)) + s
	}
	return s
}

// String is the reference as written (A1, $B$2).
func (c cellRef) String() string {
	s := ""
	if c.absCol {
		s += "$"
	}
	s += ColName(c.col)
	if c.absRow {
		s += "$"
	}
	return s + strconv.Itoa(c.row+1)
}

// parser reads the tokens of a formula into its tree.
type parser struct {
	toks     []token
	i        int
	decComma bool
	depth    int
}

// Parse is the tree of the formula src (with or without its =).
func parse(src string) (node, error) {
	src = strings.TrimPrefix(strings.TrimSpace(src), "=")
	toks, err := lex(src)
	if err != nil {
		return nil, err
	}
	p := &parser{toks: toks, decComma: semicolons(src)}
	n, err := p.expr()
	if err != nil {
		return nil, err
	}
	if p.peek().kind != tEOF {
		return nil, fmt.Errorf("sheet: %q unexpected", p.peek().text)
	}
	return n, nil
}

func (p *parser) peek() token { return p.toks[p.i] }
func (p *parser) next() token { t := p.toks[p.i]; p.i++; return t }
func (p *parser) isOp(ops ...string) (string, bool) {
	t := p.peek()
	if t.kind != tOp {
		return "", false
	}
	for _, o := range ops {
		if t.text == o {
			return o, true
		}
	}
	return "", false
}

// expr: comparison, the lowest of the precedences
func (p *parser) expr() (node, error) {
	l, err := p.concat()
	if err != nil {
		return nil, err
	}
	for {
		op, ok := p.isOp("=", "<>", "<", ">", "<=", ">=")
		if !ok {
			return l, nil
		}
		p.next()
		r, err := p.concat()
		if err != nil {
			return nil, err
		}
		l = binaryNode{op: op, l: l, r: r}
	}
}

func (p *parser) concat() (node, error) {
	return p.binary([]string{"&"}, p.additive)
}

func (p *parser) additive() (node, error) {
	return p.binary([]string{"+", "-"}, p.multiplicative)
}

func (p *parser) multiplicative() (node, error) {
	return p.binary([]string{"*", "/"}, p.power)
}

func (p *parser) power() (node, error) {
	return p.binary([]string{"^"}, p.unary)
}

func (p *parser) binary(ops []string, sub func() (node, error)) (node, error) {
	l, err := sub()
	if err != nil {
		return nil, err
	}
	for {
		op, ok := p.isOp(ops...)
		if !ok {
			return l, nil
		}
		p.next()
		r, err := sub()
		if err != nil {
			return nil, err
		}
		l = binaryNode{op: op, l: l, r: r}
	}
}

func (p *parser) unary() (node, error) {
	// every nesting passes here: (…), f(…), - -
	if p.depth++; p.depth > maxDepth {
		return nil, fmt.Errorf("sheet: a formula nested more than %d levels", maxDepth)
	}
	defer func() { p.depth-- }()
	if op, ok := p.isOp("-", "+"); ok {
		p.next()
		x, err := p.unary()
		if err != nil {
			return nil, err
		}
		return unaryNode{op: op, x: x}, nil
	}
	x, err := p.primary()
	if err != nil {
		return nil, err
	}
	for {
		if _, ok := p.isOp("%"); !ok {
			return x, nil
		}
		p.next()
		x = unaryNode{op: "%", x: x}
	}
}

func (p *parser) primary() (node, error) {
	t := p.next()
	switch t.kind {
	case tNumber:
		s := t.text
		if p.decComma {
			s = strings.Replace(s, ",", ".", 1)
		}
		f, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return nil, fmt.Errorf("sheet: the number %q", t.text)
		}
		return litNode{NumberOf(f)}, nil
	case tString:
		return litNode{TextOf(strings.ReplaceAll(t.text[1:len(t.text)-1], `""`, `"`))}, nil
	case tError:
		return litNode{ErrorOf(strings.ToUpper(t.text))}, nil
	case tStruct:
		return parseStruct(t.text), nil
	case tLParen:
		n, err := p.expr()
		if err != nil {
			return nil, err
		}
		if p.next().kind != tRParen {
			return nil, fmt.Errorf("sheet: ) missing")
		}
		return n, nil
	case tName:
		if p.peek().kind == tLParen {
			p.next()
			var args []node
			if p.peek().kind != tRParen {
				for {
					if k := p.peek().kind; k == tSep || k == tRParen { // an argument left empty
						args = append(args, litNode{Value{}})
					} else {
						a, err := p.expr()
						if err != nil {
							return nil, err
						}
						args = append(args, a)
					}
					if p.peek().kind != tSep {
						break
					}
					p.next()
				}
			}
			if p.next().kind != tRParen {
				return nil, fmt.Errorf("sheet: ) missing after the arguments of %s", t.text)
			}
			return callNode{name: strings.ToUpper(t.text), args: args}, nil
		}
		if c, ok := parseCell(t.text); ok {
			if p.peek().kind == tColon {
				p.next()
				u := p.next()
				d, ok := parseCell(u.text)
				if u.kind != tName || !ok {
					return nil, fmt.Errorf("sheet: the range %s:%s", t.text, u.text)
				}
				return rangeNode{a: c, b: d}, nil
			}
			return cellNode{c}, nil
		}
		switch strings.ToUpper(t.text) {
		case "TRUE", "VERDADEIRO":
			return litNode{BoolOf(true)}, nil
		case "FALSE", "FALSO":
			return litNode{BoolOf(false)}, nil
		}
		return nameNode{t.text}, nil
	case tEOF:
		return nil, fmt.Errorf("sheet: the formula ends early")
	}
	return nil, fmt.Errorf("sheet: %q unexpected", t.text)
}

// parseStruct reads a structured reference: T[col], T[@col], [@col],
// T[#Data], T[#All], T[#Headers], T[[a]:[b]], T[[#This Row],[col]],
// T[[#Data],[a]:[b]]; T alone ([]) the data.
func parseStruct(s string) node {
	n := structNode{region: "data"}
	b := strings.IndexByte(s, '[')
	n.table = strings.TrimSpace(s[:b])
	n.hasTable = n.table != ""
	in := s[b+1 : len(s)-1]
	// the items: [a], [b] or the text alone (col, @col, #Data)
	var items []string
	if strings.HasPrefix(strings.TrimSpace(in), "[") || strings.HasPrefix(strings.TrimSpace(in), "@[") {
		at := strings.HasPrefix(strings.TrimSpace(in), "@")
		if at {
			in = strings.TrimSpace(in)[1:]
			n.region = "row"
		}
		rs := []rune(in)
		for i := 0; i < len(rs); {
			switch rs[i] {
			case '[':
				j, err := closeBracket(rs, i)
				if err != nil {
					n.bad = true
					return n
				}
				items = append(items, string(rs[i+1:j-1]))
				i = j
			case ':':
				items = append(items, ":")
				i++
			case ',', ' ':
				i++
			default:
				n.bad = true
				return n
			}
		}
	} else if t := strings.TrimSpace(in); t != "" {
		if strings.HasPrefix(t, "@") {
			n.region = "row"
			t = strings.TrimSpace(t[1:])
		}
		if t != "" {
			items = []string{t}
		}
	}
	var cols []string
	colon := false
	for _, it := range items {
		switch strings.ToLower(unescape(it)) {
		case ":":
			colon = true
			continue
		case "#data":
			n.region = "data"
			continue
		case "#all":
			n.region = "all"
			continue
		case "#headers":
			n.region = "headers"
			continue
		case "#this row":
			n.region = "row"
			continue
		}
		cols = append(cols, unescape(it))
	}
	switch {
	case len(cols) == 1 && !colon:
		n.from, n.to = cols[0], cols[0]
	case len(cols) == 2 && colon:
		n.from, n.to = cols[0], cols[1]
	case len(cols) == 0 && !colon:
	default:
		n.bad = true
	}
	return n
}

// unescape takes out Excel's ' escapes of a name of a column.
func unescape(s string) string {
	if !strings.Contains(s, "'") {
		return strings.TrimSpace(s)
	}
	var b strings.Builder
	rs := []rune(s)
	for i := 0; i < len(rs); i++ {
		if rs[i] == '\'' && i+1 < len(rs) {
			i++
		}
		b.WriteRune(rs[i])
	}
	return strings.TrimSpace(b.String())
}
