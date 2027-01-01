package calendar

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/data"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/perm"
	"github.com/go-rvq/rvq/x/ui/vuetifyx"
)

// Unit is how the measure of a group (TotalsGroupBy: a currency) is told from
// the others', and written.
type Unit struct {
	Label  string
	Number vuetifyx.VXChartNumber
}

// Measure is what a chart sums of the records (Sums): its SQL an aggregate of
// the columns of the base (TotalBase), "SUM(amount)" — one number, where the
// totals the calendar shows may be several. unit says how it is written, of
// each group; nil: as a number. Without a Measure, how many records there are.
func (b *Builder) Measure(expr string, unit func(ctx *web.EventContext, group string) Unit) *Builder {
	b.measure, b.unitOf = expr, unit
	return b
}

// UnitOf is the unit of the measure of group.
func (b *Builder) UnitOf(ctx *web.EventContext, group string) Unit {
	if b.measure == "" || b.unitOf == nil {
		return Unit{Label: group, Number: vuetifyx.VXChartNumber{Thousands: " "}}
	}
	return b.unitOf(ctx, group)
}

// Sum is the measure of the records of a group, in each of the periods asked:
// as the database writes it, "" of none.
type Sum struct {
	Group  string
	Values []string
}

// Sums are the measures of the records of the source s in the periods that
// begin on each of the days at — the last one is the end of the last period
// —, by group: no record is read. They are those the calendar shows there:
// searched as the listing of the model, by the user of ctx (who may not list
// them: perm.PermissionDenied), within the days of the source.
func (b *Builder) Sums(ctx *web.EventContext, s *Source, at ...time.Time) ([]Sum, error) {
	if b.mb == nil {
		return nil, errors.New("calendar: not installed in a model (Use)")
	}
	if len(at) < 2 {
		return nil, errors.New("calendar: the sums of no period")
	}
	s = b.withDefaults(s)
	if b.Denied(ctx, s.Parents...) {
		return nil, perm.PermissionDenied
	}
	c := &Context{EventContext: under(ctx, s.Parents), Builder: b, Source: s, Today: b.Today(ctx), msgs: GetMessages(ctx.Context())}
	c.root = c
	if err := c.filterBy(); err != nil {
		return nil, err
	}
	col, err := c.column()
	if err != nil {
		return nil, err
	}
	parts := make([]bucket, len(at)-1)
	for i := range parts {
		parts[i] = bucket{fmt.Sprint(i), span{dayOf(at[i]), dayOf(at[i+1])}}
		if !parts[i].from.Before(parts[i].to) {
			return nil, fmt.Errorf("calendar: the periods of the sums are not in order: %s, %s", at[i].Format(dayLayout), at[i+1].Format(dayLayout))
		}
	}
	days, ok := span{parts[0].from, parts[len(parts)-1].to}.and(c.span())
	if !ok {
		return nil, nil
	}
	expr := b.measure
	if expr == "" {
		expr = "COUNT(*)"
	}
	const name = "__measure"
	q := &data.AggregateQuery{Base: b.base, Items: []data.NamedExpr{{Name: name, Expr: expr}}, GroupBy: col.bucket(parts)}
	if b.groupBy != "" && b.measure != "" {
		q.GroupBy = col.concat(q.GroupBy, col.text(b.groupBy))
	}
	_, p, err := c.search(col, days, func(p *presets.SearchParams) { p.MustCount, p.Aggregates = true, q })
	if err != nil {
		return nil, err
	}
	var out []Sum
	for _, r := range p.AggregateRows {
		if r.Null || r.Name != name {
			continue
		}
		key, group, _ := strings.Cut(r.Group, "|")
		var i int
		if _, err := fmt.Sscan(key, &i); err != nil || i < 0 || i >= len(parts) {
			continue
		}
		k := slices.IndexFunc(out, func(s Sum) bool { return s.Group == group })
		if k < 0 {
			k = len(out)
			out = append(out, Sum{Group: group, Values: make([]string, len(parts))})
		}
		out[k].Values[i] = r.Value
	}
	slices.SortFunc(out, func(a, b Sum) int { return strings.Compare(a.Group, b.Group) })
	return out, nil
}
