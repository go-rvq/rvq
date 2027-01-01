package calendar

import (
	"context"
	"database/sql/driver"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/data"
	"github.com/go-rvq/rvq/admin/presets/gorm2op"
	"github.com/go-rvq/rvq/web"
	"gorm.io/gorm"
)

// TotalBuilder is a total of the records of a period, of each of its days, of
// each month of a year: made by the database.
type TotalBuilder struct {
	name, expr string
	label      func(ctx *web.EventContext) string
	format     func(ctx *web.EventContext, v TotalValue) string
	color      func(v TotalValue) string
}

// TotalValue is a total: of a group (TotalsGroupBy), when grouped.
type TotalValue struct {
	Name, Label string
	// Group is the value of the group, GroupLabel its text.
	Group, GroupLabel string
	// Raw is the number, as the database writes it.
	Raw string
	// Text is what is shown, in Color.
	Text, Color string
}

// Total is the total name, its SQL an aggregate of the columns of the base
// (TotalBase): presets.Sum("amount"), presets.SumIf("amount", "amount < 0").
// A null one is not shown.
func (b *Builder) Total(name, expr string, configure ...func(t *TotalBuilder)) *Builder {
	t := &TotalBuilder{name: name, expr: expr}
	for _, f := range configure {
		f(t)
	}
	b.totals = append(b.totals, t)
	return b
}

// Label is its label, its tooltip.
func (t *TotalBuilder) Label(f func(ctx *web.EventContext) string) *TotalBuilder {
	t.label = f
	return t
}

// Format is its text (none: the number).
func (t *TotalBuilder) Format(f func(ctx *web.EventContext, v TotalValue) string) *TotalBuilder {
	t.format = f
	return t
}

// Color is its color, of the theme.
func (t *TotalBuilder) Color(f func(v TotalValue) string) *TotalBuilder { t.color = f; return t }

// TotalBase is a column the totals read: an SQL expression of a record.
func (b *Builder) TotalBase(name, expr string) *Builder {
	b.base = append(b.base, data.NamedExpr{Name: name, Expr: expr})
	return b
}

// TotalsGroupBy makes a total for each value of expr (a currency, say),
// label its text (none: itself).
func (b *Builder) TotalsGroupBy(expr string, label func(ctx *web.EventContext, key string) string) *Builder {
	b.groupBy, b.groupOf = expr, label
	return b
}

const (
	countName = "__count"
	// what a day shows at most, where it is shown whole
	dayMax  = 500
	weekMax = 50
)

// column is the SQL of the date of a record and how a day is written beside
// it.
type column struct {
	expr    string
	literal func(d time.Time) string
	dialect string
}

// operator is the database of the model, nil of another kind of operator.
func (b *Builder) operator() *gorm.DB {
	if op, ok := b.mb.CurrentDataOperator().(interface{ DB() *gorm.DB }); ok {
		return op.DB()
	}
	return nil
}

// whole says the date of a record is a day, not an instant.
func (b *Builder) whole() bool {
	if b.days != nil {
		return *b.days
	}
	db := b.operator()
	if db == nil {
		return false
	}
	stmt := &gorm.Statement{DB: db}
	if stmt.Parse(b.mb.NewModel()) != nil {
		return false
	}
	f := stmt.Schema.LookUpField(b.date)
	return f != nil && (strings.EqualFold(string(f.DataType), "date") || strings.EqualFold(f.TagSettings["TYPE"], "date"))
}

func (b *Builder) zoneOf(ctx *web.EventContext) *time.Location {
	if b.zone != nil {
		return b.zone
	}
	return presets.TimeLocationOf(ctx)
}

// column is the date in the SQL: compared as text of one form — the literals
// are ours, of days alone.
func (b *Builder) column(ctx *web.EventContext) (c column, err error) {
	var f model.Field
	for _, it := range b.mb.Schema().Fields() {
		if it.Name() == b.date {
			f = it
		}
	}
	if f == nil {
		return c, fmt.Errorf("calendar: no column of %s", b.date)
	}
	c.expr = f.QuotedFullDBName()
	if db := b.operator(); db != nil {
		c.dialect = db.Dialector.Name()
	}
	if b.whole() {
		c.literal = func(d time.Time) string { return "'" + d.Format(dayLayout) + "'" }
		if c.dialect == "sqlite" {
			c.expr = "substr(" + c.expr + ", 1, 10)"
		}
		return
	}
	loc := b.zoneOf(ctx)
	instant := func(d time.Time) time.Time {
		return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, loc).UTC()
	}
	c.literal = func(d time.Time) string { return "'" + instant(d).Format("2006-01-02 15:04:05") + "+00'" }
	switch c.dialect {
	case "sqlite":
		// (its instants are texts, each of its zone: all in UTC)
		c.expr = "datetime(" + c.expr + ")"
		fallthrough
	case "mysql":
		c.literal = func(d time.Time) string { return "'" + instant(d).Format("2006-01-02 15:04:05") + "'" }
	}
	return
}

// within is the condition of the days s.
func (c column) within(s span) *presets.SQLCondition {
	var q []string
	if !s.from.IsZero() {
		q = append(q, c.expr+" >= "+c.literal(s.from))
	}
	if !s.to.IsZero() {
		q = append(q, c.expr+" < "+c.literal(s.to))
	}
	if len(q) == 0 {
		q = append(q, c.expr+" IS NOT NULL")
	}
	return &presets.SQLCondition{Query: strings.Join(q, " AND ")}
}

// bucket is the key of the part bs (in order, of days within them) a record
// is in: compared with their limits — a day of the clocks changed is one.
func (c column) bucket(bs []bucket) string {
	var q strings.Builder
	q.WriteString("CASE")
	for _, b := range bs {
		q.WriteString(" WHEN " + c.expr + " < " + c.literal(b.to) + " THEN '" + b.key + "'")
	}
	return q.String() + " END"
}

func (c column) text(expr string) string {
	if c.dialect == "mysql" {
		return "COALESCE(CAST(" + expr + " AS CHAR), '')"
	}
	return "COALESCE(CAST(" + expr + " AS TEXT), '')"
}

func (c column) concat(a, b string) string {
	if c.dialect == "mysql" {
		return "CONCAT(" + a + ", '|', " + b + ")"
	}
	return "(" + a + ") || '|' || " + b
}

// search is a search of the model's — its listing's, with its permissions and
// its scope —, of the records of the source in the days s.
func (c *Context) search(col column, s span, adjust func(p *presets.SearchParams)) ([]any, *presets.SearchParams, error) {
	lb := c.Builder.mb.Listing()
	p := &presets.SearchParams{Context: c.R.Context(), Page: 1}
	p.SQLConditions = append(p.SQLConditions, lb.GetConditions()...)
	p.SQLConditions = append(p.SQLConditions, c.Source.Conditions...)
	p.SQLConditions = append(p.SQLConditions, col.within(s))
	adjust(p)
	ctx := *c.EventContext
	ctx.R = c.R.WithContext(context.WithValue(c.R.Context(), presets.ParentsModelIDKey, model.IDSlice(c.Source.Parents)))
	recs, _, err := lb.Searcher(c.Builder.mb.NewModelSlice(), p, &ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("calendar: the records: %w", err)
	}
	v := reflect.ValueOf(recs)
	for v.Kind() == reflect.Pointer {
		v = v.Elem()
	}
	var out []any
	if v.Kind() == reflect.Slice {
		for i := range v.Len() {
			e := v.Index(i)
			if e.Kind() == reflect.Struct {
				e = e.Addr()
			}
			out = append(out, e.Interface())
		}
	}
	return out, p, nil
}

func (b *Builder) orderOf() string {
	if b.order != "" {
		return b.order
	}
	return strings.Join(b.mb.Schema().PrimaryFields().QuotedFullDBNames(), ", ")
}

// day is the day of obj; ok false: of none.
func (c *Context) day(obj any) (time.Time, bool) {
	v := reflect.Indirect(reflect.ValueOf(obj)).FieldByName(c.Builder.date)
	for v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return time.Time{}, false
		}
		v = v.Elem()
	}
	var t time.Time
	switch x := v.Interface().(type) {
	case time.Time:
		t = x
	default:
		if tt := reflect.TypeOf(t); v.CanConvert(tt) {
			t = v.Convert(tt).Interface().(time.Time)
		} else if dv, ok := x.(driver.Valuer); ok {
			if val, err := dv.Value(); err == nil {
				t, _ = val.(time.Time)
			}
		}
	}
	if t.IsZero() {
		return t, false
	}
	if !c.Builder.whole() {
		t = t.In(c.Builder.zoneOf(c.EventContext))
	}
	return dayOf(t), true
}

// nearest is the day of the record nearest to today (none: today).
func (b *Builder) nearest(c *Context) (time.Time, error) {
	col, err := b.column(c.EventContext)
	if err != nil {
		return c.Today, err
	}
	one := func(s span, dir string) (time.Time, bool, error) {
		s, ok := s.and(c.limits())
		if !ok {
			return time.Time{}, false, nil
		}
		recs, _, err := c.search(col, s, func(p *presets.SearchParams) { p.PerPage, p.OrderBy = 1, col.expr+" "+dir })
		if err != nil || len(recs) == 0 {
			return time.Time{}, false, err
		}
		d, ok := c.day(recs[0])
		return d, ok, nil
	}
	next, hasNext, err := one(span{from: c.Today}, "ASC")
	if err != nil || (hasNext && next.Equal(c.Today)) {
		return c.Today, err
	}
	last, hasLast, err := one(span{to: c.Today}, "DESC")
	switch {
	case err != nil || (!hasNext && !hasLast):
		return c.Today, err
	case !hasLast || (hasNext && next.Sub(c.Today) <= c.Today.Sub(last)):
		return next, nil
	}
	return last, nil
}

// page is what the calendar shows: of each part its records (some), how many
// it has, its totals; those of the period.
type page struct {
	period, grid span
	records      map[string][]any
	counts       map[string]int
	totals       map[string][]TotalValue
	total        []TotalValue
	count        int
}

func (c *Context) load() (*page, error) {
	b := c.Builder
	first := c.firstWeekday()
	pg := &page{period: periodOf(c.Level, c.Date, first), records: map[string][]any{}}
	pg.grid = gridOf(c.Level, pg.period, first)
	col, err := b.column(c.EventContext)
	if err != nil {
		return nil, err
	}
	shown, ok := pg.grid.and(c.limits())
	if !ok {
		return pg, nil
	}
	parts := bucketsOf(c.Level, pg.grid)
	if pg.counts, pg.totals, err = c.sums(col, shown, parts); err != nil {
		return nil, err
	}
	// the period's own: a total is not the sum of its days' (an average), and
	// the grid of a month has days of others
	if period, ok := pg.period.and(c.limits()); ok {
		counts, totals, err := c.sums(col, period, []bucket{{"", pg.period}})
		if err != nil {
			return nil, err
		}
		pg.count, pg.total = counts[""], totals[""]
	}
	if c.Level == Year {
		return pg, nil
	}
	rows, whole := dayMax, ""
	switch c.Level {
	case Week:
		rows = weekMax
	case Month:
		// the day it is at, whole: its list, on a narrow screen
		rows, whole = b.monthRows, c.Date.Format(dayLayout)
	}
	recs, _, err := c.search(col, shown, func(p *presets.SearchParams) {
		p.OrderBy = col.expr + " ASC, " + b.orderOf()
		if b.operator() != nil {
			p.Context = gorm2op.AddCallbacksToContext(p.Context, c.firstOfEach(col, parts, rows, whole))
		}
	})
	if err != nil {
		return nil, err
	}
	for _, r := range recs {
		if d, ok := c.day(r); ok {
			k := d.Format(dayLayout)
			if n := len(pg.records[k]); n < rows || (k == whole && n < weekMax) {
				pg.records[k] = append(pg.records[k], r)
			}
		}
	}
	return pg, nil
}

// firstOfEach keeps of a search the first n records of each part (of the one
// whole, more): a month reads what it shows.
func (c *Context) firstOfEach(col column, parts []bucket, n int, whole string) *gorm2op.CallbacksRegistrator[*gorm2op.DataOperatorBuilder] {
	r := gorm2op.NewCallbacksRegistrator()
	r.SearchCallbacks().Pre(func(state *gorm2op.CallbackState) error {
		pks := c.Builder.mb.Schema().PrimaryFields()
		bucket := col.bucket(parts)
		sub := state.DB.Session(&gorm.Session{})
		sub = sub.Select(strings.Join(pks.QuotedFullDBNames(), ", ") +
			", ROW_NUMBER() OVER (PARTITION BY " + bucket + " ORDER BY " + col.expr + ", " + c.Builder.orderOf() + ") AS cal_n, " +
			bucket + " AS cal_day")
		sub.Statement.Preloads = map[string][]any{}
		names := make([]string, len(pks))
		for i, f := range pks {
			names[i] = f.QuotedDBName()
		}
		cond := fmt.Sprintf("cal_n <= %d", n)
		if whole != "" {
			cond += fmt.Sprintf(" OR (cal_day = '%s' AND cal_n <= %d)", whole, weekMax)
		}
		state.DB = state.DB.Where("("+strings.Join(pks.QuotedFullDBNames(), ", ")+") IN (SELECT "+
			strings.Join(names, ", ")+" FROM (?) cal_first WHERE "+cond+")", sub)
		return nil
	})
	return r
}

// sums are how many records each of the parts has in the days s, and their
// totals: no record is read.
func (c *Context) sums(col column, s span, parts []bucket) (counts map[string]int, totals map[string][]TotalValue, err error) {
	b := c.Builder
	q := &data.AggregateQuery{Base: b.base, Items: []data.NamedExpr{{Name: countName, Expr: "COUNT(*)"}}}
	for _, t := range b.totals {
		q.Items = append(q.Items, data.NamedExpr{Name: t.name, Expr: t.expr})
	}
	q.GroupBy = col.bucket(parts)
	if b.groupBy != "" {
		q.GroupBy = col.concat(q.GroupBy, col.text(b.groupBy))
	}
	_, p, err := c.search(col, s, func(p *presets.SearchParams) { p.MustCount, p.Aggregates = true, q })
	if err != nil {
		return nil, nil, err
	}
	counts, totals = map[string]int{}, map[string][]TotalValue{}
	values := map[string]map[string][]TotalValue{}
	for _, r := range p.AggregateRows {
		key, group, _ := strings.Cut(r.Group, "|")
		if r.Name == countName {
			var n int
			_, _ = fmt.Sscan(r.Value, &n)
			counts[key] += n
			continue
		}
		if r.Null {
			continue
		}
		if values[key] == nil {
			values[key] = map[string][]TotalValue{}
		}
		values[key][r.Name] = append(values[key][r.Name], TotalValue{Name: r.Name, Group: group, GroupLabel: group, Raw: r.Value})
	}
	for key, byName := range values {
		for _, t := range b.totals {
			// (the database says them in no order)
			slices.SortFunc(byName[t.name], func(a, b TotalValue) int { return strings.Compare(a.Group, b.Group) })
			for _, v := range byName[t.name] {
				if b.groupOf != nil {
					v.GroupLabel = b.groupOf(c.EventContext, v.Group)
				}
				if t.label != nil {
					v.Label = t.label(c.EventContext)
				}
				v.Text = v.Raw
				if t.format != nil {
					v.Text = t.format(c.EventContext, v)
				}
				if t.color != nil {
					v.Color = t.color(v)
				}
				totals[key] = append(totals[key], v)
			}
		}
	}
	return
}
