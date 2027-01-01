package calendar

import (
	"testing"
	"time"
)

func TestPeriods(t *testing.T) {
	day := func(s string) time.Time {
		d, err := time.Parse(dayLayout, s)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	for _, c := range []struct {
		l                  Level
		d                  string
		first              time.Weekday
		from, to           string
		gridFrom, gridTo   string
		parts              int
		stepBack, stepNext string
	}{
		{Day, "2027-01-01", 0, "2027-01-01", "2027-01-02", "2027-01-01", "2027-01-02", 1, "2026-12-31", "2027-01-02"},
		// across the year
		{Week, "2027-01-01", 0, "2026-12-27", "2027-01-03", "2026-12-27", "2027-01-03", 7, "2026-12-25", "2027-01-08"},
		{Week, "2027-01-03", 0, "2027-01-03", "2027-01-10", "2027-01-03", "2027-01-10", 7, "2026-12-27", "2027-01-10"},
		{Week, "2027-01-03", 1, "2026-12-28", "2027-01-04", "2026-12-28", "2027-01-04", 7, "2026-12-27", "2027-01-10"},
		{Month, "2027-01-31", 0, "2027-01-01", "2027-02-01", "2026-12-27", "2027-02-07", 42, "2026-12-31", "2027-02-28"},
		// four weeks, whole
		{Month, "2026-02-10", 0, "2026-02-01", "2026-03-01", "2026-02-01", "2026-03-01", 28, "2026-01-10", "2026-03-10"},
		// a leap year
		{Month, "2028-01-30", 1, "2028-01-01", "2028-02-01", "2027-12-27", "2028-02-07", 42, "2027-12-30", "2028-02-29"},
		{Year, "2028-02-29", 0, "2028-01-01", "2029-01-01", "2028-01-01", "2029-01-01", 12, "2027-02-28", "2029-02-28"},
	} {
		d := day(c.d)
		p := periodOf(c.l, d, c.first)
		g := gridOf(c.l, p, c.first)
		if p != (span{day(c.from), day(c.to)}) || g != (span{day(c.gridFrom), day(c.gridTo)}) {
			t.Errorf("%s of %s: %v, grid %v", c.l, c.d, p, g)
		}
		if n := len(bucketsOf(c.l, g)); n != c.parts {
			t.Errorf("%s of %s: %d parts", c.l, c.d, n)
		}
		if b, n := step(c.l, d, -1), step(c.l, d, 1); !b.Equal(day(c.stepBack)) || !n.Equal(day(c.stepNext)) {
			t.Errorf("%s of %s: %s, %s", c.l, c.d, b, n)
		}
	}

	open := span{from: day("2027-01-05")}
	if !open.has(day("2027-01-05")) || open.has(day("2027-01-04")) || !open.clamp(day("2026-01-01")).Equal(open.from) {
		t.Error("no end")
	}
	shut := span{to: day("2027-01-05")}
	if shut.has(day("2027-01-05")) || !shut.clamp(day("2027-02-01")).Equal(day("2027-01-04")) {
		t.Error("no beginning")
	}
	if _, ok := open.and(shut); ok {
		t.Error("nothing of both")
	}
}
