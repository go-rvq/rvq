package datachart

import (
	"math"
	"strconv"
	"strings"
)

// scale is a linear scale made nice: its ends, its ticks, the decimals of
// their numbers.
type scale struct {
	lo, hi   float64
	ticks    []float64
	decimals int
}

// niceScale is the scale of lo…hi with about n ticks, on round numbers
// (1, 2, 2.5, 5 × 10ⁿ); zero inside when the values are all of a sign.
func niceScale(lo, hi float64, n int) scale {
	if lo > hi {
		lo, hi = hi, lo
	}
	if lo == hi {
		if lo == 0 {
			hi = 1
		} else {
			lo, hi = math.Min(0, lo), math.Max(0, hi)
			if lo == hi {
				hi = lo + 1
			}
		}
	}
	step := niceStep((hi - lo) / float64(max(n, 1)))
	nlo := math.Floor(lo/step) * step
	nhi := math.Ceil(hi/step) * step
	if nhi == nlo {
		nhi = nlo + step
	}
	sc := scale{lo: nlo, hi: nhi, decimals: decimalsOfStep(step)}
	for v, i := nlo, 0; v <= nhi+step/2 && i < 50; v, i = nlo+step*float64(i+1), i+1 {
		sc.ticks = append(sc.ticks, math.Round(v/step)*step)
	}
	return sc
}

// niceStep is the round step near raw.
func niceStep(raw float64) float64 {
	if raw <= 0 || math.IsNaN(raw) || math.IsInf(raw, 0) {
		return 1
	}
	exp := math.Floor(math.Log10(raw))
	base := math.Pow(10, exp)
	frac := raw / base
	var nice float64
	switch {
	case frac <= 1:
		nice = 1
	case frac <= 2:
		nice = 2
	case frac <= 2.5:
		nice = 2.5
	case frac <= 5:
		nice = 5
	default:
		nice = 10
	}
	return nice * base
}

// decimalsOfStep are the decimals the ticks of step need.
func decimalsOfStep(step float64) int {
	d := 0
	for d < 6 && math.Abs(step*math.Pow(10, float64(d))-math.Round(step*math.Pow(10, float64(d)))) > 1e-9 {
		d++
	}
	return d
}

// decimalsOf are the decimals a value is written with (two at most).
func decimalsOf(v float64) int {
	for d := 0; d < 2; d++ {
		p := math.Pow(10, float64(d))
		if math.Abs(v*p-math.Round(v*p)) < 1e-9 {
			return d
		}
	}
	return 2
}

// numFormat is how a language writes numbers: its decimal and thousands
// separators.
type numFormat struct{ dec, group string }

// formatOf is the format of the locale: a comma for the decimals in pt, es,
// fr, de, it…; else a point.
func formatOf(locale string) numFormat {
	l := strings.ToLower(locale)
	if i := strings.IndexAny(l, "-_"); i > 0 {
		l = l[:i]
	}
	switch l {
	case "pt", "es", "fr", "de", "it", "nl", "ru", "pl", "tr", "id", "da", "nb", "sv", "fi", "cs", "ro":
		g := "."
		if l == "fr" || l == "ru" || l == "pl" || l == "sv" || l == "fi" || l == "cs" || l == "nb" {
			g = " "
		}
		return numFormat{dec: ",", group: g}
	}
	return numFormat{dec: ".", group: ","}
}

// format writes v with decimals, its thousands grouped.
func (nf numFormat) format(v float64, decimals int) string {
	s := strconv.FormatFloat(math.Abs(v), 'f', decimals, 64)
	if math.Round(v*math.Pow(10, float64(decimals))) == 0 {
		v = 0
	}
	intPart, frac, _ := strings.Cut(s, ".")
	var b strings.Builder
	if v < 0 {
		b.WriteString("-")
	}
	for i, r := range intPart {
		if i > 0 && (len(intPart)-i)%3 == 0 {
			b.WriteString(nf.group)
		}
		b.WriteRune(r)
	}
	if frac != "" {
		b.WriteString(nf.dec + frac)
	}
	return b.String()
}
