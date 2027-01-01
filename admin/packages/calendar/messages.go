package calendar

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/go-rvq/rvq/x/i18n"
	"golang.org/x/text/language"
)

// MessagesKey is the module of the words of the calendar.
const MessagesKey i18n.ModuleKey = "admin/packages/calendar"

// Messages are the words of the calendar.
type Messages struct {
	ModuleDescription string    `i18n:"hint='Says what the module is, for whoever translates its texts.'"`
	FirstWeekday      string    `i18n:"hint='The day a week begins on, a number: 0 Sunday, 1 Monday … 6 Saturday.'"`
	WeekdayNames      [7]string `i18n:"hint='The names of the days of the week, Sunday first.'"`
	AbbrWeekdayNames  [7]string `i18n:"label='Abbreviated weekday names', hint='The short names of the days of the week, Sunday first.'"`
	DayTitle          string    `i18n:"hint='A day, whole: {weekday}, {day}, {month} and {year}.'"`
	ShortDayTitle     string    `i18n:"hint='A day, short: {weekday} (its short name), {day} and {month} (its short name).'"`
	WeekTitle         string    `i18n:"hint='A week: {from} and {to}, its first and last days, and {year}.'"`
	WeekDay           string    `i18n:"hint='A day in the title of a week: {day} and {month} (its short name).'"`
	MonthTitle        string    `i18n:"hint='A month: {month} and {year}.'"`

	Day      string `i18n:"hint='Level of the calendar: a day.'"`
	Week     string `i18n:"hint='Level of the calendar: a week.'"`
	Month    string `i18n:"hint='Level of the calendar: a month.'"`
	Year     string `i18n:"hint='Level of the calendar: a year.'"`
	List     string `i18n:"hint='Level of the calendar: the records in a list, by date.'"`
	Table    string `i18n:"hint='Level of the calendar: the records in a table, with the columns of their listing.'"`
	NoTable  string `i18n:"hint='Why the table may not be shown: the calendars turned on are of different listings.'"`
	PageOf   string `i18n:"hint='Title of a page of the list: the records {from} to {to}, of {count}.'"`
	OpenIt   string `i18n:"hint='Button that opens a record of the table, for screen readers: {title}.'"`
	Levels   string `i18n:"hint='The group of the buttons of the levels, for screen readers.'"`
	Today    string `i18n:"hint='Button that goes to today.'"`
	Previous string `i18n:"hint='Button that goes to the previous period.'"`
	Next     string `i18n:"hint='Button that goes to the next period.'"`

	Empty   string `i18n:"hint='A period of no record.'"`
	More    string `i18n:"hint='The records of a day not shown: {count}.'"`
	Record  string `i18n:"hint='One record of a day or a month.'"`
	Records string `i18n:"hint='How many records a day or a month has: {count}.'"`
	Open    string `i18n:"hint='Button of the card of a record that opens it.'"`
	Error   string `i18n:"hint='Said in place of the calendar when it could not be read.'"`
	Denied  string `i18n:"hint='Said in place of the calendar to who may not see the records.'"`

	Layers       string `i18n:"hint='The list of the calendars drawn over each other, each turned on and off.'"`
	LayersOn     string `i18n:"hint='Button that opens that list: {on} turned on, of {count}.'"`
	AllLayers    string `i18n:"hint='Button that turns all of them on.'"`
	NoLayers     string `i18n:"hint='Button that turns all of them off.'"`
	OnlyLayer    string `i18n:"hint='Button that turns one on and the others off.'"`
	LayerError   string `i18n:"hint='Said of one of them that could not be read.'"`
	OtherListing string `i18n:"hint='Why a record may not be marked with those of another listing.'"`

	Select        string `i18n:"hint='Button that begins the choice of several records.'"`
	EndSelection  string `i18n:"hint='Button that leaves the choice of several records.'"`
	SelectedOne   string `i18n:"hint='One record is marked.'"`
	Selected      string `i18n:"hint='How many records are marked: {count}.'"`
	MarkRecord    string `i18n:"hint='The box that marks a record, for screen readers: {title}.'"`
	OtherGroup    string `i18n:"hint='Why a record may not be marked with the ones marked already.'"`
	NoYearMarking string `i18n:"hint='Said in a year, where no record is shown to be marked.'"`
}

var Messages_en_US = &Messages{
	ModuleDescription: "The calendar of the records of a model.",
	FirstWeekday:      "0",
	WeekdayNames:      [7]string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"},
	AbbrWeekdayNames:  [7]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"},
	DayTitle:          "{weekday}, {month} {day}, {year}",
	ShortDayTitle:     "{weekday}, {month} {day}",
	WeekTitle:         "{from} – {to}, {year}",
	WeekDay:           "{month} {day}",
	MonthTitle:        "{month} {year}",
	Day:               "Day",
	Week:              "Week",
	Month:             "Month",
	Year:              "Year",
	List:              "List",
	Table:             "Table",
	NoTable:           "A table is of one listing: turn on only calendars of the same one.",
	PageOf:            "{from}–{to} of {count}",
	OpenIt:            "Open {title}",
	Levels:            "Show by",
	Today:             "Today",
	Previous:          "Previous",
	Next:              "Next",
	Empty:             "Nothing in this period.",
	More:              "+{count}",
	Record:            "1 record",
	Records:           "{count} records",
	Open:              "Open",
	Error:             "The calendar could not be loaded.",
	Denied:            "You have no access to these records.",
	Layers:            "Calendars",
	LayersOn:          "Calendars {on}/{count}",
	AllLayers:         "All",
	NoLayers:          "None",
	OnlyLayer:         "Only this",
	LayerError:        "This calendar could not be loaded.",
	OtherListing:      "It is of another listing than the ones marked.",
	Select:            "Select several",
	EndSelection:      "Leave the selection",
	SelectedOne:       "1 selected",
	Selected:          "{count} selected",
	MarkRecord:        "Mark {title}",
	OtherGroup:        "It does not go with the ones marked.",
	NoYearMarking:     "Open a month to mark records.",
}

var Messages_pt_BR = &Messages{
	ModuleDescription: "O calendário dos registros de um modelo.",
	FirstWeekday:      "0",
	WeekdayNames:      [7]string{"domingo", "segunda-feira", "terça-feira", "quarta-feira", "quinta-feira", "sexta-feira", "sábado"},
	AbbrWeekdayNames:  [7]string{"dom", "seg", "ter", "qua", "qui", "sex", "sáb"},
	DayTitle:          "{weekday}, {day} de {month} de {year}",
	ShortDayTitle:     "{weekday}, {day} de {month}",
	WeekTitle:         "{from} a {to} de {year}",
	WeekDay:           "{day} de {month}",
	MonthTitle:        "{month} de {year}",
	Day:               "Dia",
	Week:              "Semana",
	Month:             "Mês",
	Year:              "Ano",
	List:              "Lista",
	Table:             "Tabela",
	NoTable:           "A tabela é de uma listagem só: deixe ligadas apenas agendas da mesma.",
	PageOf:            "{from}–{to} de {count}",
	OpenIt:            "Abrir {title}",
	Levels:            "Mostrar por",
	Today:             "Hoje",
	Previous:          "Anterior",
	Next:              "Próximo",
	Empty:             "Nada neste período.",
	More:              "+{count}",
	Record:            "1 registro",
	Records:           "{count} registros",
	Open:              "Abrir",
	Error:             "Não foi possível carregar o calendário.",
	Denied:            "Você não tem acesso a estes registros.",
	Layers:            "Agendas",
	LayersOn:          "Agendas {on}/{count}",
	AllLayers:         "Todas",
	NoLayers:          "Nenhuma",
	OnlyLayer:         "Só esta",
	LayerError:        "Não foi possível carregar esta agenda.",
	OtherListing:      "É de outra listagem que a dos já marcados.",
	Select:            "Selecionar vários",
	EndSelection:      "Sair da seleção",
	SelectedOne:       "1 selecionado",
	Selected:          "{count} selecionados",
	MarkRecord:        "Marcar {title}",
	OtherGroup:        "Não combina com os já marcados.",
	NoYearMarking:     "Abra um mês para marcar registros.",
}

// ConfigureMessages registers the words.
func ConfigureMessages(b *i18n.Builder) {
	b.RegisterForModules(language.English, MessagesKey, Messages_en_US).
		RegisterForModules(language.BrazilianPortuguese, MessagesKey, Messages_pt_BR)
}

// GetMessages are the words in the language of ctx.
func GetMessages(ctx context.Context) *Messages {
	return i18n.MustGetModuleMessages(ctx, MessagesKey, Messages_en_US).(*Messages)
}

func (m *Messages) firstWeekday() time.Weekday {
	n, _ := strconv.Atoi(strings.TrimSpace(m.FirstWeekday))
	return time.Weekday(((n % 7) + 7) % 7)
}

func (m *Messages) level(l Level) string {
	return map[Level]string{Day: m.Day, Week: m.Week, Month: m.Month, Year: m.Year, List: m.List, Table: m.Table}[l]
}

// LevelName is the name of the level l.
func (m *Messages) LevelName(l Level) string { return m.level(l) }

func (m *Messages) count(n int) string {
	if n == 1 {
		return m.Record
	}
	return strings.ReplaceAll(m.Records, "{count}", strconv.Itoa(n))
}

func (m *Messages) pageOf(from, to, count int) string {
	return strings.NewReplacer("{from}", strconv.Itoa(from), "{to}", strconv.Itoa(to), "{count}", strconv.Itoa(count)).Replace(m.PageOf)
}

func put(s string, d time.Time, weekday, month string) string {
	return strings.NewReplacer("{weekday}", weekday, "{month}", month,
		"{day}", strconv.Itoa(d.Day()), "{year}", strconv.Itoa(d.Year())).Replace(s)
}

func (m *Messages) day(ctx context.Context, d time.Time) string {
	return put(m.DayTitle, d, m.WeekdayNames[d.Weekday()], i18n.GetMessages(ctx).MonthNames[d.Month()])
}

func (m *Messages) shortDay(ctx context.Context, d time.Time) string {
	return put(m.ShortDayTitle, d, m.AbbrWeekdayNames[d.Weekday()], i18n.GetMessages(ctx).AbbrMonthNames[d.Month()])
}

// period is the title of the period p of l.
func (m *Messages) period(ctx context.Context, l Level, p span) string {
	months := i18n.GetMessages(ctx)
	switch l {
	case Day:
		return m.day(ctx, p.from)
	case Year:
		return strconv.Itoa(p.from.Year())
	case Week:
		last := p.to.AddDate(0, 0, -1)
		wd := func(d time.Time) string { return put(m.WeekDay, d, "", months.AbbrMonthNames[d.Month()]) }
		return strings.NewReplacer("{from}", wd(p.from), "{to}", wd(last), "{year}", strconv.Itoa(last.Year())).Replace(m.WeekTitle)
	}
	return put(m.MonthTitle, p.from, "", months.MonthNames[p.from.Month()])
}

// PeriodName is the title of the day, the week, the month or the year (l) that
// begins on from.
func (m *Messages) PeriodName(ctx context.Context, l Level, from time.Time) string {
	from = dayOf(from)
	to := step(l, from, 1)
	return m.period(ctx, l, span{from, to})
}

// ShortPeriodName is PeriodName for an axis: a month is "Jan 27", a week and a
// day their first day.
func (m *Messages) ShortPeriodName(ctx context.Context, l Level, from time.Time) string {
	months := i18n.GetMessages(ctx).AbbrMonthNames
	switch l {
	case Year:
		return strconv.Itoa(from.Year())
	case Month:
		return months[from.Month()] + " " + from.Format("06")
	}
	return put(m.WeekDay, from, "", months[from.Month()])
}

func monthNames(ctx context.Context) [13]string { return i18n.GetMessages(ctx).MonthNames }
