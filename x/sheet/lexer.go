package sheet

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

// tokKind is the kind of a token of a formula.
type tokKind uint8

const (
	tEOF tokKind = iota
	tNumber
	tString
	tName   // a name: a function, TRUE, a table, a cell (A1, $B$2)
	tStruct // a structured reference: T[…] or […] (its text whole)
	tError  // an error written (#REF!)
	tOp     // + - * / ^ & = <> < > <= >= %
	tLParen
	tRParen
	tSep // , or ; (between arguments)
	tColon
)

// token is a token of a formula: its text and where it is (bytes of the
// formula, its = left out).
type token struct {
	kind       tokKind
	text       string
	start, end int
}

var (
	cellRe  = regexp.MustCompile(`^(\$?)([A-Za-z]{1,3})(\$?)([0-9]+)$`)
	errorRe = regexp.MustCompile(`^#(?:DIV/0!|NAME\?|REF!|VALUE!|CIRC!|N/A|NUM!|NULL!)`)
)

// semicolons says the arguments of src are separated by ; (outside its
// texts and brackets): its numbers may have a decimal comma (1,5) then.
func semicolons(src string) bool {
	inStr, depth := false, 0
	for _, r := range src {
		switch {
		case r == '"':
			inStr = !inStr
		case inStr:
		case r == '[':
			depth++
		case r == ']':
			depth--
		case r == ';' && depth == 0:
			return true
		}
	}
	return false
}

func isNameStart(r rune) bool { return unicode.IsLetter(r) || r == '_' || r == '$' || r == '\\' }
func isNameRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '.' || r == '$' || r == '\\'
}

// MaxFormula is the longest formula read (bytes); longer: an error.
const MaxFormula = 8192

// lex is the tokens of the formula src (no =).
func lex(src string) ([]token, error) {
	if len(src) > MaxFormula {
		return nil, fmt.Errorf("sheet: a formula longer than %d bytes", MaxFormula)
	}
	decComma := semicolons(src)
	var out []token
	rs := []rune(src)
	// byte offsets of each rune
	off := make([]int, len(rs)+1)
	for i, b := 0, 0; i < len(rs); i++ {
		off[i] = b
		b += len(string(rs[i]))
		off[i+1] = b
	}
	add := func(k tokKind, i, j int) {
		out = append(out, token{kind: k, text: string(rs[i:j]), start: off[i], end: off[j]})
	}
	i := 0
	for i < len(rs) {
		r := rs[i]
		switch {
		case unicode.IsSpace(r):
			i++
		case r >= '0' && r <= '9' || r == '.' && i+1 < len(rs) && rs[i+1] >= '0' && rs[i+1] <= '9':
			j := i
			for j < len(rs) && (rs[j] >= '0' && rs[j] <= '9' || rs[j] == '.' || decComma && rs[j] == ',' && j+1 < len(rs) && rs[j+1] >= '0' && rs[j+1] <= '9') {
				j++
			}
			if j < len(rs) && (rs[j] == 'e' || rs[j] == 'E') {
				k := j + 1
				if k < len(rs) && (rs[k] == '+' || rs[k] == '-') {
					k++
				}
				if k < len(rs) && rs[k] >= '0' && rs[k] <= '9' {
					for k < len(rs) && rs[k] >= '0' && rs[k] <= '9' {
						k++
					}
					j = k
				}
			}
			// a cell of a number of columns? no: digits first are a number
			add(tNumber, i, j)
			i = j
		case r == '"':
			j := i + 1
			for {
				if j >= len(rs) {
					return nil, fmt.Errorf("sheet: a text not closed at %d", off[i])
				}
				if rs[j] == '"' {
					if j+1 < len(rs) && rs[j+1] == '"' {
						j += 2
						continue
					}
					break
				}
				j++
			}
			add(tString, i, j+1)
			i = j + 1
		case r == '#':
			// the longest error is 7 runes: a window of them, not the rest
			m := errorRe.FindString(strings.ToUpper(string(rs[i:min(i+8, len(rs))])))
			if m == "" {
				return nil, fmt.Errorf("sheet: %q at %d", string(rs[i:min(i+8, len(rs))]), off[i])
			}
			n := len([]rune(m))
			add(tError, i, i+n)
			i += n
		case r == '[':
			j, err := closeBracket(rs, i)
			if err != nil {
				return nil, err
			}
			add(tStruct, i, j)
			i = j
		case isNameStart(r):
			j := i
			for j < len(rs) && isNameRune(rs[j]) {
				j++
			}
			if j < len(rs) && rs[j] == '[' { // a table's: T[…]
				k, err := closeBracket(rs, j)
				if err != nil {
					return nil, err
				}
				add(tStruct, i, k)
				i = k
				continue
			}
			add(tName, i, j)
			i = j
		case r == '(':
			add(tLParen, i, i+1)
			i++
		case r == ')':
			add(tRParen, i, i+1)
			i++
		case r == ',' || r == ';':
			add(tSep, i, i+1)
			i++
		case r == ':':
			add(tColon, i, i+1)
			i++
		case r == '<' && i+1 < len(rs) && (rs[i+1] == '>' || rs[i+1] == '='), r == '>' && i+1 < len(rs) && rs[i+1] == '=':
			add(tOp, i, i+2)
			i += 2
		case strings.ContainsRune("+-*/^&=<>%", r):
			add(tOp, i, i+1)
			i++
		default:
			return nil, fmt.Errorf("sheet: %q at %d", string(r), off[i])
		}
	}
	out = append(out, token{kind: tEOF, start: len(src), end: len(src)})
	return out, nil
}

// closeBracket is where the bracket opened at i closes (after it), nested
// ones too ([[a]:[b]]); ' escapes the next rune (Excel's).
func closeBracket(rs []rune, i int) (int, error) {
	depth := 0
	for j := i; j < len(rs); j++ {
		switch rs[j] {
		case '\'':
			j++
		case '[':
			depth++
		case ']':
			depth--
			if depth == 0 {
				return j + 1, nil
			}
		}
	}
	return 0, fmt.Errorf("sheet: a bracket not closed")
}
