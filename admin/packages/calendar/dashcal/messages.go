package dashcal

import (
	"context"

	"github.com/go-rvq/rvq/x/i18n"
	"golang.org/x/text/language"
)

// MessagesKey is the module of the words of the widget.
const MessagesKey i18n.ModuleKey = "admin/packages/calendar/dashcal"

// Messages are the words of the widget.
type Messages struct {
	ModuleDescription string `i18n:"hint='Says what the module is, for whoever translates its texts.'"`
	Calendar          string `i18n:"hint='The widget: a calendar of several listings.'"`
	Calendars         string `i18n:"hint='The widget, plural.'"`

	CalendarTitle       string `i18n:"hint='Field: the title of the widget.'"`
	CalendarPeriod      string `i18n:"hint='Field: the days the widget is of.'"`
	From                string `i18n:"hint='Field: the first day.'"`
	To                  string `i18n:"hint='Field: the last day.'"`
	CalendarLevel       string `i18n:"hint='Field: how the calendar opens — a month, a week, a list….'"`
	CalendarConnections string `i18n:"hint='Field: the listings connected to the calendar.'"`

	PeriodAll        string `i18n:"hint='Period: all days.'"`
	PeriodOverdue    string `i18n:"hint='Period: the days before today.'"`
	PeriodWeek       string `i18n:"hint='Period: the week of today.'"`
	PeriodRestOfWeek string `i18n:"hint='Period: from today to the end of this week.'"`
	PeriodAfterWeek  string `i18n:"hint='Period: every day after this week.'"`
	PeriodNextWeeks  string `i18n:"hint='Period: the four weeks after this one.'"`
	Period7Days      string `i18n:"hint='Period: seven days, from today on.'"`
	Period30Days     string `i18n:"hint='Period: thirty days, from today on.'"`
	PeriodCustom     string `i18n:"hint='Period: from a day to another.'"`
	BadPeriod        string `i18n:"hint='Error: the last day is before the first.'"`

	Connect    string `i18n:"hint='Button that connects one more listing.'"`
	Disconnect string `i18n:"hint='Button that takes a listing out.'"`
	MoveUp     string `i18n:"hint='Button that moves a listing before another.'"`
	MoveDown   string `i18n:"hint='Button that moves a listing after another.'"`
	Listing    string `i18n:"hint='Field of a connection: the listing.'"`
	Name       string `i18n:"hint='Field of a connection: its name in the calendar.'"`
	Color      string `i18n:"hint='Field of a connection: its color in the calendar.'"`
	Automatic  string `i18n:"hint='The color chosen by the calendar.'"`
	Date       string `i18n:"hint='Field of a connection: the date its records are shown by.'"`
	Tab        string `i18n:"hint='Field of a connection: the tab of the listing.'"`
	NoTab      string `i18n:"hint='No tab of the listing: every record.'"`
	Filters    string `i18n:"hint='Field of a connection: the filters of the listing.'"`
	BeginsOn   string `i18n:"hint='Field of a connection: it begins turned on in the calendar.'"`

	Chart            string `i18n:"hint='The widget: a chart of several listings, by month, week, quarter….'"`
	Charts           string `i18n:"hint='The widget, plural.'"`
	ChartTitle       string `i18n:"hint='Field: the title of the chart.'"`
	ChartBy          string `i18n:"hint='Field: what each step of the chart is — a month, a week, a day.'"`
	ChartBefore      string `i18n:"hint='Field: how many steps the chart has before the one of today.'"`
	ChartAfter       string `i18n:"hint='Field: how many steps the chart has after the one of today.'"`
	ChartShape       string `i18n:"hint='Field: how the chart is drawn.'"`
	ChartTotal       string `i18n:"hint='Field: whether the chart shows the sum of its listings.'"`
	ChartOnly        string `i18n:"hint='Field: the records the chart is of, of those above its listings.'"`
	ChartConnections string `i18n:"hint='Field: the listings connected to the chart.'"`
	HalfMonth        string `i18n:"hint='A step of the chart: half a month, its first 15 days or the others.'"`
	PreviousStep     string `i18n:"hint='Button that moves the chart a step back.'"`
	NextStep         string `i18n:"hint='Button that moves the chart a step on.'"`
	Today            string `i18n:"hint='Button that moves the chart to today.'"`
	StartsAt         string `i18n:"hint='Field: the day the chart begins at.'"`
	TwoMonths        string `i18n:"hint='A step of the chart: two months.'"`
	Quarter          string `i18n:"hint='A step of the chart: three months.'"`
	HalfYear         string `i18n:"hint='A step of the chart: six months.'"`
	ShapeStacked     string `i18n:"hint='How the chart is drawn: bars one over the other.'"`
	ShapeBars        string `i18n:"hint='How the chart is drawn: bars side by side.'"`
	ShapeLine        string `i18n:"hint='How the chart is drawn: lines.'"`
	OnlyHint         string `i18n:"hint='Under the field of the records: none chosen, all of them.'"`
	TotalHint        string `i18n:"hint='Under the field of the total, when two connections are of one listing.'"`
	BadSteps         string `i18n:"hint='Error: too many steps, or fewer than none: {max}, how many there may be.'"`
	AllRecords       string `i18n:"hint='Field of a connection: of all the records above its listing: {title}, their model, plural.'"`
	TooMany          string `i18n:"hint='The listing is under more records than a chart adds up: {max}.'"`
	Sources          string `i18n:"hint='The title of the list of the listings of a chart.'"`
	AllSources       string `i18n:"hint='Button that turns on all the listings of a chart.'"`
	NoSources        string `i18n:"hint='Button that turns off all the listings of a chart.'"`
	Total            string `i18n:"hint='The sum of the listings of a chart.'"`
	TodayMark        string `i18n:"hint='Said of the step of today in a chart.'"`
	CloseDetail      string `i18n:"hint='Button that closes what was opened under a chart.'"`
	Back             string `i18n:"hint='Button that goes back to the totals of each record.'"`

	NoConnection  string `i18n:"hint='The calendar has no listing connected.'"`
	NoListing     string `i18n:"hint='Error: a connection of no listing.'"`
	NoAccess      string `i18n:"hint='Error: records the user may not see.'"`
	ListingGone   string `i18n:"hint='A connection of a listing that is no longer there.'"`
	DateGone      string `i18n:"hint='A connection by a date that is no longer there.'"`
	FilterGone    string `i18n:"hint='A connection with a filter the listing no longer has.'"`
	ParentGone    string `i18n:"hint='The record a connected listing is under is not found: {title}, its model.'"`
	ParentMissing string `i18n:"hint='The record a connected listing is under is to be chosen: {title}, its model.'"`
}

var Messages_en_US = &Messages{
	ModuleDescription:   "The calendar of a dashboard: several listings, one over the other.",
	Calendar:            "Calendar",
	Calendars:           "Calendars",
	CalendarTitle:       "Title",
	CalendarPeriod:      "Period",
	From:                "From",
	To:                  "To",
	CalendarLevel:       "Opens as",
	CalendarConnections: "Connected listings",
	PeriodAll:           "All days",
	PeriodOverdue:       "Before today",
	PeriodWeek:          "This week",
	PeriodRestOfWeek:    "From today to the end of the week",
	PeriodAfterWeek:     "After this week",
	PeriodNextWeeks:     "Next 4 weeks",
	Period7Days:         "7 days from today",
	Period30Days:        "30 days from today",
	PeriodCustom:        "From a day to another",
	BadPeriod:           "The last day is before the first.",
	Connect:             "Connect a listing",
	Disconnect:          "Disconnect",
	MoveUp:              "Move up",
	MoveDown:            "Move down",
	Listing:             "Listing",
	Name:                "Name",
	Color:               "Color",
	Automatic:           "Automatic",
	Date:                "By the date",
	Tab:                 "Tab",
	NoTab:               "None",
	Filters:             "Filters",
	BeginsOn:            "Begins turned on",
	Chart:               "Chart",
	Charts:              "Charts",
	ChartTitle:          "Title",
	ChartBy:             "By",
	ChartBefore:         "Before the current one",
	ChartAfter:          "After the current one",
	ChartShape:          "Drawn as",
	ChartTotal:          "Show the total",
	ChartOnly:           "Only of",
	ChartConnections:    "Connected listings",
	HalfMonth:           "Fortnight",
	PreviousStep:        "Previous period",
	NextStep:            "Next period",
	Today:               "Today",
	StartsAt:            "Start date",
	TwoMonths:           "Two months",
	Quarter:             "Quarter",
	HalfYear:            "Half-year",
	ShapeStacked:        "Stacked bars",
	ShapeBars:           "Bars side by side",
	ShapeLine:           "Lines",
	OnlyHint:            "None chosen: all of them.",
	TotalHint:           "The total adds up the connections: a record in two of them counts twice.",
	BadSteps:            "From 0 on, and no more than {max} in all.",
	AllRecords:          "{title}: all of them, added up",
	TooMany:             "There are more than {max} records: choose some of them.",
	Sources:             "Sources",
	AllSources:          "All",
	NoSources:           "None",
	Total:               "Total",
	TodayMark:           "today",
	CloseDetail:         "Close",
	Back:                "Back",
	NoConnection:        "No listing is connected.",
	NoListing:           "Choose the listing of each connection.",
	NoAccess:            "You have no access to these records.",
	ListingGone:         "This listing is no longer available.",
	DateGone:            "This date is no longer available. Choose another.",
	FilterGone:          "The listing no longer has one of the chosen filters. Review them.",
	ParentGone:          "{title}: the chosen record was not found. Choose another.",
	ParentMissing:       "{title}: choose the record.",
}

var Messages_pt_BR = &Messages{
	ModuleDescription:   "O calendário de um painel: várias listagens, uma sobre a outra.",
	Calendar:            "Calendário",
	Calendars:           "Calendários",
	CalendarTitle:       "Título",
	CalendarPeriod:      "Período",
	From:                "De",
	To:                  "Até",
	CalendarLevel:       "Abre como",
	CalendarConnections: "Listagens conectadas",
	PeriodAll:           "Todos os dias",
	PeriodOverdue:       "Antes de hoje",
	PeriodWeek:          "Esta semana",
	PeriodRestOfWeek:    "De hoje ao fim da semana",
	PeriodAfterWeek:     "Depois desta semana",
	PeriodNextWeeks:     "Próximas 4 semanas",
	Period7Days:         "7 dias a partir de hoje",
	Period30Days:        "30 dias a partir de hoje",
	PeriodCustom:        "De um dia a outro",
	BadPeriod:           "O último dia é anterior ao primeiro.",
	Connect:             "Conectar listagem",
	Disconnect:          "Desconectar",
	MoveUp:              "Mover para cima",
	MoveDown:            "Mover para baixo",
	Listing:             "Listagem",
	Name:                "Nome",
	Color:               "Cor",
	Automatic:           "Automática",
	Date:                "Pela data",
	Tab:                 "Aba",
	NoTab:               "Nenhuma",
	Filters:             "Filtros",
	BeginsOn:            "Começa ligada",
	Chart:               "Gráfico",
	Charts:              "Gráficos",
	ChartTitle:          "Título",
	ChartBy:             "Por",
	ChartBefore:         "Antes do atual",
	ChartAfter:          "Depois do atual",
	ChartShape:          "Desenhar como",
	ChartTotal:          "Mostrar o total",
	ChartOnly:           "Somente de",
	ChartConnections:    "Listagens conectadas",
	HalfMonth:           "Quinzena",
	PreviousStep:        "Período anterior",
	NextStep:            "Próximo período",
	Today:               "Hoje",
	StartsAt:            "Data de começo",
	TwoMonths:           "Bimestre",
	Quarter:             "Trimestre",
	HalfYear:            "Semestre",
	ShapeStacked:        "Barras empilhadas",
	ShapeBars:           "Barras lado a lado",
	ShapeLine:           "Linhas",
	OnlyHint:            "Nenhum escolhido: todos.",
	TotalHint:           "O total soma as conexões: um registro que está em duas conta duas vezes.",
	BadSteps:            "De 0 em diante, e no máximo {max} ao todo.",
	AllRecords:          "{title}: todos, somados",
	TooMany:             "Há mais de {max} registros: escolha alguns.",
	Sources:             "Fontes",
	AllSources:          "Todas",
	NoSources:           "Nenhuma",
	Total:               "Total",
	TodayMark:           "hoje",
	CloseDetail:         "Fechar",
	Back:                "Voltar",
	NoConnection:        "Nenhuma listagem está conectada.",
	NoListing:           "Escolha a listagem de cada conexão.",
	NoAccess:            "Você não tem acesso a estes registros.",
	ListingGone:         "Esta listagem não está mais disponível.",
	DateGone:            "Esta data não está mais disponível. Escolha outra.",
	FilterGone:          "A listagem não tem mais um dos filtros escolhidos. Revise-os.",
	ParentGone:          "{title}: o registro escolhido não foi encontrado. Escolha outro.",
	ParentMissing:       "{title}: escolha o registro.",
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

func (m *Messages) period(p string) string {
	return map[string]string{All: m.PeriodAll, Overdue: m.PeriodOverdue, ThisWeek: m.PeriodWeek, NextWeeks: m.PeriodNextWeeks,
		RestOfWeek: m.PeriodRestOfWeek, AfterWeek: m.PeriodAfterWeek,
		Days7: m.Period7Days, Days30: m.Period30Days, Custom: m.PeriodCustom}[p]
}
