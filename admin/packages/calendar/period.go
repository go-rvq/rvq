package calendar

import (
	"slices"
	"time"
)

// Level is how much of the calendar is drawn at once.
type Level string

const (
	Day   Level = "day"
	Week  Level = "week"
	Month Level = "month"
	Year  Level = "year"
	// List are the records in the order of their dates, all of them, by pages.
	List Level = "list"
	// Table is the list with the columns of the listing: of records of one
	// listing alone.
	Table Level = "table"
)

// paged says the level is of pages of records, not of a period.
func (l Level) paged() bool { return l == List || l == Table }

// A day is a time.Time at midnight UTC, whatever the zone: a date, not an
// instant (Date).

const dayLayout = "2006-01-02"

// Date is the day y-m-d.
func Date(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

// dayOf is the day of t as its own zone writes it.
func dayOf(t time.Time) time.Time { return Date(t.Year(), t.Month(), t.Day()) }

// span are days: from, and to, the first one after them (zero: no end).
type span struct{ from, to time.Time }

func (s span) has(d time.Time) bool {
	return (s.from.IsZero() || !d.Before(s.from)) && (s.to.IsZero() || d.Before(s.to))
}

// and is what is of both s and o; ok false: nothing.
func (s span) and(o span) (r span, ok bool) {
	r = s
	if r.from.IsZero() || (!o.from.IsZero() && o.from.After(r.from)) {
		r.from = o.from
	}
	if r.to.IsZero() || (!o.to.IsZero() && o.to.Before(r.to)) {
		r.to = o.to
	}
	return r, r.from.IsZero() || r.to.IsZero() || r.from.Before(r.to)
}

// clamp is the day of s nearest to d.
func (s span) clamp(d time.Time) time.Time {
	if !s.from.IsZero() && d.Before(s.from) {
		return s.from
	}
	if !s.to.IsZero() && !d.Before(s.to) {
		return s.to.AddDate(0, 0, -1)
	}
	return d
}

// spans are the days of any of them; of none, all days.
type spans []span

func (ss spans) has(d time.Time) bool {
	return len(ss) == 0 || slices.ContainsFunc(ss, func(s span) bool { return s.has(d) })
}

// meets says some day of p is of them.
func (ss spans) meets(p span) bool {
	return len(ss) == 0 || slices.ContainsFunc(ss, func(s span) bool { _, ok := s.and(p); return ok })
}

// clamp is the day of them nearest to d.
func (ss spans) clamp(d time.Time) time.Time {
	if ss.has(d) {
		return d
	}
	best := ss[0].clamp(d)
	for _, s := range ss[1:] {
		if o := s.clamp(d); o.Sub(d).Abs() < best.Sub(d).Abs() {
			best = o
		}
	}
	return best
}

func weekStart(d time.Time, first time.Weekday) time.Time {
	return d.AddDate(0, 0, -int((d.Weekday()-first+7)%7))
}

// periodOf is the period of the level l the day d is in, a week beginning on
// first.
func periodOf(l Level, d time.Time, first time.Weekday) span {
	switch l {
	case Day:
		return span{d, d.AddDate(0, 0, 1)}
	case Week:
		w := weekStart(d, first)
		return span{w, w.AddDate(0, 0, 7)}
	case Year:
		return span{Date(d.Year(), 1, 1), Date(d.Year()+1, 1, 1)}
	default:
		return span{Date(d.Year(), d.Month(), 1), Date(d.Year(), d.Month()+1, 1)}
	}
}

// gridOf is what is drawn for the period p of l: of a month, its whole weeks.
func gridOf(l Level, p span, first time.Weekday) span {
	if l != Month {
		return p
	}
	return span{weekStart(p.from, first), weekStart(p.to.AddDate(0, 0, -1), first).AddDate(0, 0, 7)}
}

// step is the day of d n periods of l later; of a shorter month, its last
// day.
func step(l Level, d time.Time, n int) time.Time {
	switch l {
	case Day:
		return d.AddDate(0, 0, n)
	case Week:
		return d.AddDate(0, 0, 7*n)
	case Year:
		n *= 12
	}
	first := Date(d.Year(), d.Month()+time.Month(n), 1)
	last := first.AddDate(0, 1, -1)
	return Date(first.Year(), first.Month(), min(d.Day(), last.Day()))
}

// bucket is a part of a period with totals of its own: a day, a month.
type bucket struct {
	key string
	span
}

// bucketsOf are the parts of s: its days, its months of a year.
func bucketsOf(l Level, s span) (bs []bucket) {
	for d := s.from; d.Before(s.to); {
		next := d.AddDate(0, 0, 1)
		if l == Year {
			next = d.AddDate(0, 1, 0)
		}
		bs = append(bs, bucket{d.Format(dayLayout), span{d, next}})
		d = next
	}
	return
}
