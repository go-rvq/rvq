// Package steps cuts the time in steps — days, weeks, halves of a month,
// months, so many of them each — counted from January of a year: of the charts
// (admin/packages/calendar/dashcal), and of what an application counts by them.
package steps

import (
	"strconv"
	"strings"
	"time"
)

func date(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

// Unit is what a step is made of.
type Unit string

const (
	// Days are days, one after the other.
	Days Unit = "days"
	// Weeks are whole, from the day a week begins on.
	Weeks Unit = "weeks"
	// Halves are halves of a month: its first 15 days, and the others.
	Halves Unit = "halves"
	// Months are whole.
	Months Unit = "months"
)

// Units are the units of the steps, the smaller first.
var Units = []Unit{Days, Weeks, Halves, Months}

// Max is how many of them a step has at most.
func (u Unit) Max() int { return map[Unit]int{Days: 366, Weeks: 53, Halves: 24, Months: 600}[u] }

// Step is what the time is cut in: so many of a unit — 1 of Halves,
// a fortnight; 3 of Months, a quarter.
//
// The steps are counted from January of a year, the base: the first one begins
// on its first day — of weeks, in the week that day is in —, and they go on
// from there, after it and before it, never counted again at each year.
type Step struct {
	N    int
	Unit Unit
}

// By is the step as it is kept.
func (s Step) By() string {
	if s.N == 1 {
		switch s.Unit {
		case Days:
			return "day"
		case Weeks:
			return "week"
		case Months:
			return "month"
		}
	}
	return string(s.Unit) + ":" + strconv.Itoa(s.N)
}

// Valid says the step is one: of a unit, and not of too many of them.
func (s Step) Valid() bool { return s.N > 0 && s.N <= s.Unit.Max() }

// Of is the step by is (Step.By; "year" is twelve months); ok
// false, of none.
func Of(by string) (s Step, ok bool) {
	switch by {
	case "day":
		return Step{1, Days}, true
	case "week":
		return Step{1, Weeks}, true
	case "month":
		return Step{1, Months}, true
	case "year":
		return Step{12, Months}, true
	}
	unit, n, _ := strings.Cut(by, ":")
	s.Unit = Unit(unit)
	s.N, _ = strconv.Atoi(n)
	return s, s.Valid()
}

// At is the first day of the step the day is in, moved by so many steps,
// counted from January of the year base; first is the day a week begins on.
func (s Step) At(day time.Time, by, base int, first time.Weekday) time.Time {
	jan := date(base, time.January, 1)
	switch s.Unit {
	case Weeks:
		jan = jan.AddDate(0, 0, -((int(jan.Weekday()) - int(first) + 7) % 7))
		fallthrough
	case Days:
		n := s.N
		if s.Unit == Weeks {
			n *= 7
		}
		at := date(day.Year(), day.Month(), day.Day())
		return jan.AddDate(0, 0, (floorDiv(int(at.Sub(jan)/(24*time.Hour)), n)+by)*n)
	case Halves:
		n := (day.Year()-base)*24 + (int(day.Month())-1)*2
		if day.Day() > 15 {
			n++
		}
		n = (floorDiv(n, s.N) + by) * s.N
		return date(base, time.January+time.Month(floorDiv(n, 2)), 1+15*(n-2*floorDiv(n, 2)))
	}
	n := (day.Year()-base)*12 + int(day.Month()) - 1
	return date(base, time.January+time.Month((floorDiv(n, s.N)+by)*s.N), 1)
}

// End is the day after the step that begins on from.
func (s Step) End(from time.Time) time.Time {
	switch s.Unit {
	case Days:
		return from.AddDate(0, 0, s.N)
	case Weeks:
		return from.AddDate(0, 0, 7*s.N)
	case Halves:
		n := (int(from.Month())-1)*2 + s.N
		if from.Day() > 15 {
			n++
		}
		return date(from.Year(), time.January+time.Month(n/2), 1+15*(n%2))
	}
	return from.AddDate(0, s.N, 0)
}

func floorDiv(a, b int) int {
	q := a / b
	if a%b < 0 {
		q--
	}
	return q
}
