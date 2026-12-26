package sheet

import (
	"math"
	"strconv"
	"strings"
	"time"
)

// aliases are the names of the functions in Portuguese (Excel's), with and
// without their accents, to the English ones.
var aliases = map[string]string{
	"SOMA": "SUM", "MÉDIA": "AVERAGE", "MEDIA": "AVERAGE", "MÍNIMO": "MIN", "MINIMO": "MIN",
	"MÁXIMO": "MAX", "MAXIMO": "MAX", "CONT.NÚM": "COUNT", "CONT.NUM": "COUNT", "CONT.VALORES": "COUNTA",
	"CONT.SE": "COUNTIF", "SOMASE": "SUMIF", "ARRED": "ROUND", "SE": "IF", "E": "AND", "OU": "OR",
	"NÃO": "NOT", "NAO": "NOT", "TEXTO": "TEXT", "HOJE": "TODAY", "CONCATENAR": "CONCAT",
	"CONCATENATE": "CONCAT",
}

// Functions are the names of the functions understood (English), the help
// of the builder listing them.
var Functions = []string{"SUM", "AVERAGE", "MIN", "MAX", "COUNT", "COUNTA", "COUNTIF", "SUMIF", "ROUND",
	"ABS", "IF", "AND", "OR", "NOT", "CONCAT", "TEXT", "TODAY"}

// FunctionName is the English name of the function name (Portuguese or
// English, any case), "" when there is none.
func FunctionName(name string) string {
	n := strings.ToUpper(name)
	if a, ok := aliases[n]; ok {
		return a
	}
	for _, f := range Functions {
		if f == n {
			return f
		}
	}
	return ""
}

// flat are the values of the arguments, the arrays' one by one; ref says
// the value came from a reference or an array (its texts and booleans left
// out of the numbers, as Excel's).
type flatValue struct {
	v   Value
	ref bool
}

func flat(vs []Value) []flatValue {
	var out []flatValue
	for _, v := range vs {
		if v.Kind == Array {
			for _, row := range v.Rows {
				for _, x := range row {
					out = append(out, flatValue{x, true})
				}
			}
			continue
		}
		out = append(out, flatValue{v, false})
	}
	return out
}

// numbers are the numbers of the arguments (an error: the first one).
func numbers(vs []Value) ([]float64, *Value) {
	var out []float64
	for _, f := range flat(vs) {
		if f.v.Kind == Error {
			return nil, &f.v
		}
		if f.ref {
			if f.v.Kind == Number {
				out = append(out, f.v.Num)
			}
			continue
		}
		if f.v.Kind == Empty {
			continue
		}
		n, err := toNumber(f.v)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, nil
}

// call is the value of a function's call; IF evaluates only the branch
// taken.
func (e *evaluator) call(n callNode, r, c int) Value {
	name := FunctionName(n.name)
	if name == "" {
		return ErrorOf(ErrName)
	}
	arg := func(i int) Value { return e.eval(n.args[i], r, c) }
	if name == "IF" {
		if len(n.args) < 2 || len(n.args) > 3 {
			return ErrorOf(ErrValue)
		}
		b, err := toBool(scalarArg(arg(0)))
		if err != nil {
			return *err
		}
		if b {
			return arg(1)
		}
		if len(n.args) == 3 {
			return arg(2)
		}
		return BoolOf(false)
	}
	args := make([]Value, len(n.args))
	for i := range n.args {
		args[i] = arg(i)
	}
	return e.apply(name, args)
}

// scalarArg is the value of an argument that takes one value: an array of
// one, its value; of more, #VALUE!.
func scalarArg(v Value) Value {
	if v.Kind == Array {
		return ErrorOf(ErrValue)
	}
	return v
}

func (e *evaluator) apply(name string, args []Value) Value {
	count := func(lo, hi int) bool { return len(args) >= lo && (hi < 0 || len(args) <= hi) }
	switch name {
	case "SUM", "AVERAGE", "MIN", "MAX":
		if !count(1, -1) {
			return ErrorOf(ErrValue)
		}
		ns, err := numbers(args)
		if err != nil {
			return *err
		}
		switch name {
		case "SUM":
			s := 0.0
			for _, x := range ns {
				s += x
			}
			return NumberOf(s)
		case "AVERAGE":
			if len(ns) == 0 {
				return ErrorOf(ErrDiv0)
			}
			s := 0.0
			for _, x := range ns {
				s += x
			}
			return NumberOf(s / float64(len(ns)))
		}
		if len(ns) == 0 {
			return NumberOf(0)
		}
		m := ns[0]
		for _, x := range ns[1:] {
			if name == "MIN" && x < m || name == "MAX" && x > m {
				m = x
			}
		}
		return NumberOf(m)
	case "COUNT":
		n := 0
		for _, f := range flat(args) {
			if f.v.Kind == Number {
				n++
			} else if !f.ref && f.v.Kind == Text {
				if _, ok := parseNumber(strings.TrimSpace(f.v.Str)); ok {
					n++
				}
			}
		}
		return NumberOf(float64(n))
	case "COUNTA":
		n := 0
		for _, f := range flat(args) {
			if f.v.Kind != Empty {
				n++
			}
		}
		return NumberOf(float64(n))
	case "COUNTIF", "SUMIF":
		if name == "COUNTIF" && !count(2, 2) || name == "SUMIF" && !count(2, 3) {
			return ErrorOf(ErrValue)
		}
		crit := scalarArg(args[1])
		if crit.IsError() {
			return crit
		}
		match := criterion(crit)
		rng := cells(args[0])
		sumRng := rng
		if len(args) == 3 {
			sumRng = cells(args[2])
		}
		n, s := 0, 0.0
		for i, v := range rng {
			if !match(v) {
				continue
			}
			n++
			if i < len(sumRng) && sumRng[i].Kind == Number {
				s += sumRng[i].Num
			}
		}
		if name == "COUNTIF" {
			return NumberOf(float64(n))
		}
		return NumberOf(s)
	case "ROUND":
		if !count(1, 2) {
			return ErrorOf(ErrValue)
		}
		x, err := toNumber(scalarArg(args[0]))
		if err != nil {
			return *err
		}
		d := 0.0
		if len(args) == 2 {
			if d, err = toNumber(scalarArg(args[1])); err != nil {
				return *err
			}
		}
		p := math.Pow(10, math.Trunc(d))
		return NumberOf(math.Round(x*p) / p)
	case "ABS":
		if !count(1, 1) {
			return ErrorOf(ErrValue)
		}
		x, err := toNumber(scalarArg(args[0]))
		if err != nil {
			return *err
		}
		return NumberOf(math.Abs(x))
	case "AND", "OR":
		if !count(1, -1) {
			return ErrorOf(ErrValue)
		}
		res, any := name == "AND", false
		for _, f := range flat(args) {
			if f.v.Kind == Error {
				return f.v
			}
			if f.ref && f.v.Kind != Bool && f.v.Kind != Number {
				continue
			}
			b, err := toBool(f.v)
			if err != nil {
				return *err
			}
			any = true
			if name == "AND" {
				res = res && b
			} else {
				res = res || b
			}
		}
		if !any {
			return ErrorOf(ErrValue)
		}
		return BoolOf(res)
	case "NOT":
		if !count(1, 1) {
			return ErrorOf(ErrValue)
		}
		b, err := toBool(scalarArg(args[0]))
		if err != nil {
			return *err
		}
		return BoolOf(!b)
	case "CONCAT":
		var sb strings.Builder
		for _, f := range flat(args) {
			s, err := toText(f.v)
			if err != nil {
				return *err
			}
			if sb.Len()+len(s) > MaxText || !e.spend(len(s)) {
				return ErrorOf(ErrValue)
			}
			sb.WriteString(s)
		}
		return TextOf(sb.String())
	case "TEXT":
		if !count(2, 2) {
			return ErrorOf(ErrValue)
		}
		v, f := scalarArg(args[0]), scalarArg(args[1])
		if v.IsError() {
			return v
		}
		if f.IsError() {
			return f
		}
		return TextOf(formatText(v, f.String()))
	case "TODAY":
		if !count(0, 0) {
			return ErrorOf(ErrValue)
		}
		return NumberOf(serialOf(e.today()))
	}
	return ErrorOf(ErrName)
}

// cells are the values of a range, one by one (a value alone: itself).
func cells(v Value) []Value {
	if v.Kind != Array {
		return []Value{v}
	}
	var out []Value
	for _, row := range v.Rows {
		out = append(out, row...)
	}
	return out
}

// criterion is the test of COUNTIF and SUMIF's criterion: ">5", "<>x",
// "=x", "x", a number; texts regardless of case, * and ? as wildcards.
func criterion(c Value) func(Value) bool {
	if c.Kind != Text {
		return func(v Value) bool { return v.Kind != Empty && compare(v, c) == 0 }
	}
	s, op := c.Str, "="
	for _, o := range []string{"<>", "<=", ">=", "<", ">", "="} {
		if strings.HasPrefix(s, o) {
			op, s = o, s[len(o):]
			break
		}
	}
	want := ParseLiteral(s)
	if want.Kind == Text && (op == "=" || op == "<>") && strings.ContainsAny(s, "*?") {
		pat := strings.ToLower(s)
		return func(v Value) bool {
			ok := v.Kind == Text && wildcard(pat, strings.ToLower(v.Str))
			return ok == (op == "=")
		}
	}
	return func(v Value) bool {
		if want.Kind == Empty {
			empty := v.Kind == Empty || v.Kind == Text && v.Str == ""
			return empty == (op == "=")
		}
		if v.Kind == Empty || (want.Kind == Number) != (v.Kind == Number) {
			return op == "<>"
		}
		k := compare(v, want)
		switch op {
		case "=":
			return k == 0
		case "<>":
			return k != 0
		case "<":
			return k < 0
		case ">":
			return k > 0
		case "<=":
			return k <= 0
		}
		return k >= 0
	}
}

// wildcard matches s against pat (* any runes, ? one): greedy, going back
// only to the last * (linear in the lengths, whatever the pattern).
func wildcard(pat, s string) bool {
	p, t := []rune(pat), []rune(s)
	i, j, star, mark := 0, 0, -1, 0
	for j < len(t) {
		switch {
		case i < len(p) && (p[i] == '?' || p[i] == t[j]):
			i++
			j++
		case i < len(p) && p[i] == '*':
			star, mark = i, j
			i++
		case star >= 0:
			i = star + 1
			mark++
			j = mark
		default:
			return false
		}
	}
	for i < len(p) && p[i] == '*' {
		i++
	}
	return i == len(p)
}

// excelEpoch is the day 0 of Excel's dates (its serial numbers).
var excelEpoch = time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)

func serialOf(t time.Time) float64 {
	d := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	return math.Round(d.Sub(excelEpoch).Hours() / 24)
}

func timeOf(serial float64) time.Time {
	return excelEpoch.AddDate(0, 0, int(math.Floor(serial)))
}

// formatText is TEXT(v, f): a date (d, m, y in f: dd/mm/yyyy, yyyy-mm-dd),
// a percentage (0%, 0.0%), a number by its decimals (0, 0.00) and its
// thousands (#,##0.00); a comma decimal mark in f (0,00) writes the number
// so (1.234,50).
func formatText(v Value, f string) string {
	x, err := toNumber(v)
	if err != nil {
		return v.String()
	}
	lf := strings.ToLower(f)
	if strings.ContainsAny(lf, "dy") || strings.Contains(lf, "mm") && !strings.ContainsAny(lf, "0#") {
		t := timeOf(x)
		r := strings.NewReplacer("yyyy", "2006", "yy", "06", "dd", "02", "mm", "01", "d", "2", "m", "1")
		return t.Format(r.Replace(lf))
	}
	pct := strings.Contains(f, "%")
	if pct {
		x *= 100
	}
	// the decimal mark: the last of . or , followed only by 0 and #
	comma := false
	dec := 0
	body := strings.TrimSuffix(strings.TrimSpace(f), "%")
	if i := strings.LastIndexAny(body, ".,"); i >= 0 && strings.Trim(body[i+1:], "0#") == "" && len(body[i+1:]) > 0 {
		comma = body[i] == ','
		dec = len(body[i+1:])
		body = body[:i]
	}
	thousands := strings.ContainsAny(body, ".,")
	s := strconv.FormatFloat(math.Abs(x), 'f', dec, 64)
	ip, fp, _ := strings.Cut(s, ".")
	if thousands {
		sep := ","
		if comma {
			sep = "."
		}
		var b strings.Builder
		for i, r := range ip {
			if i > 0 && (len(ip)-i)%3 == 0 {
				b.WriteString(sep)
			}
			b.WriteRune(r)
		}
		ip = b.String()
	}
	out := ip
	if fp != "" {
		if comma {
			out += "," + fp
		} else {
			out += "." + fp
		}
	}
	if x < 0 && strings.Trim(out, "0.,") != "" {
		out = "-" + out
	}
	if pct {
		out += "%"
	}
	return out
}
