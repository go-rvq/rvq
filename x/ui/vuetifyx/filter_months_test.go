package vuetifyx

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// A month among the options of a filter of chips (SelectItemConfig.Months):
// its days, in the time zone, or the condition of an option.
func TestFilterMonths(t *testing.T) {
	loc := time.FixedZone("x", -3*3600)
	filter := func(months bool) FilterData {
		return FilterData{{
			Key: "due", ItemType: ItemTypeMultipleSelect, Config: &SelectItemConfig{Chips: true, Months: months}, SQLCondition: "due {op} ?",
			Options: []*SelectItem{{Text: "Overdue", Value: "overdue", SQLCondition: "due < now()"}},
		}}
	}
	from, to := time.Date(2026, 12, 1, 0, 0, 0, 0, loc), time.Date(2027, 1, 1, 0, 0, 0, 0, loc)
	for _, c := range []struct {
		name, query, cond string
		months            bool
		args              []any
	}{
		{"a month", "due.in=2026-12", "((due >= ? AND due < ?))", true, []any{from, to}},
		{"or an option", "due.in=overdue,2026-12", "((due < now()) OR (due >= ? AND due < ?))", true, []any{from, to}},
		{"not in it", "due.notIn=2026-12", "NOT ((due >= ? AND due < ?))", true, []any{from, to}},
		{"no month", "due.in=overdue,2026-13", "((due < now()))", true, nil},
		{"none asked", "due.in=overdue,2026-12", "((due < now()))", false, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			cond, args := filter(c.months).SetByQueryStringIn(c.query, loc)
			require.Equal(t, c.cond, cond)
			require.Equal(t, c.args, args)
		})
	}
}
