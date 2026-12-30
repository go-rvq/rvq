package sheetgad

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/gad-lang/gad"
	"github.com/gad-lang/gad/parser"
)

// At is an error of a code of gad: its message, without its place, and the
// place — its line and its column, from 1; the column in UTF-16 units, as an
// editor of the browser counts it (gad's are bytes). Line 0: gad tells none.
type At struct {
	Line, Column int
	Message      string
}

func (a At) Error() string { return a.Message }

// compiledAt ends the message of an error of the parser or of the compiler.
var compiledAt = regexp.MustCompile(`\n\tat ([^\n]*):(\d+):(\d+)$`)

// ErrorsOf is what is wrong with src, compiled or run as the file named file
// ("(main)", gad's own): every error of its form, or the one of the compiler,
// or the one of its running — at the innermost place of src that led to it.
func ErrorsOf(src, file string, err error) []At {
	var list parser.ErrorList
	if errors.As(err, &list) && len(list) > 0 {
		out := make([]At, len(list))
		for i, e := range list {
			out[i] = errorAt(src, file, e)
		}
		return out
	}
	return []At{errorAt(src, file, err)}
}

func errorAt(src, file string, err error) At {
	msg := panicText(err.Error())
	if m := compiledAt.FindStringSubmatch(msg); m != nil {
		at := At{Message: strings.TrimSuffix(msg, m[0])}
		if m[1] == file {
			line, _ := strconv.Atoi(m[2])
			column, _ := strconv.Atoi(m[3])
			at.Line, at.Column = line, columnOf(src, line, column)
		}
		return at
	}
	// a text thrown, an error of a function given: only what they say
	for _, p := range []string{"ErrCall: ", "error: "} {
		msg = strings.TrimPrefix(msg, p)
	}
	at := At{Message: strings.TrimSuffix(msg, ": ")}
	var re *gad.RuntimeError
	if errors.As(err, &re) {
		frames := re.Frames()
		for i := len(frames) - 1; i >= 0; i-- {
			if p := frames[i].Pos; p.File != nil && p.File.Name == file && p.Line > 0 {
				at.Line, at.Column = p.Line, columnOf(src, p.Line, p.Column)
				break
			}
		}
	}
	return at
}

// columnOf is the column of bytes of the line of src in UTF-16 units.
func columnOf(src string, line, column int) int {
	lines := strings.Split(src, "\n")
	if line < 1 || line > len(lines) || column < 1 {
		return max(column, 1)
	}
	l := lines[line-1]
	n := min(column-1, len(l))
	return units(l[:n]) + column - n
}

// units is the length of s in UTF-16 units.
func units(s string) int { return len(utf16.Encode([]rune(s))) }

// before is what a formula is compiled after: its place is its own, this out.
const before = "return ("

// foundEnd ends the message of a formula that ends early.
var foundEnd = regexp.MustCompile(`found '(\)|EOF)'$`)

// formulaError is err of the formula src, compiled as before + src + "\n)": at
// its place in src — its end, when it is of what closes it.
func formulaError(src string, err error) At {
	at := ErrorsOf(before+src+"\n)", "(main)", err)[0]
	at.Message = strings.TrimPrefix(at.Message, "sheetgad: ")
	if at.Line == 0 {
		return at
	}
	lines := strings.Split(src, "\n")
	if at.Line > len(lines) {
		at.Line = len(lines)
		at.Column = units(lines[at.Line-1]) + 1
		// what closes it is not its writer's
		if !strings.Contains(at.Message, "expected statement") {
			at.Message = foundEnd.ReplaceAllString(at.Message, "found the end")
		}
		return at
	}
	if at.Line == 1 {
		at.Column = max(at.Column-len(before), 1)
	}
	return at
}
