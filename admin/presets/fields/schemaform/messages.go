//go:build !formscore

package schemaform

import (
	"context"

	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/i18n"
)

// MessagesKey is the i18n module of the schemaform's messages: an application
// registers the languages it offers for it (i18n.Builder.RegisterForModule —
// Messages_pt_BR, Messages_en_US), English when none is.
const MessagesKey i18n.ModuleKey = "admin/presets/fields/schemaform"

// Messages are what the schemaform tells the one filling a form, or reading
// one: the errors of a value posted, the buttons, and — when the schema asks
// for what cannot be drawn — why a field is not there.
type Messages struct {
	ModuleDescription string `i18n:"hint='Says what the module is, for whoever translates its texts.'"`
	// RangeFrom and RangeTo: the bounds of a range (Range[T]).
	RangeFrom string `i18n:"label='Range: from', hint='Label of the first bound of a range.'"`
	RangeTo   string `i18n:"label='Range: to', hint='Label of the last bound of a range.'"`
	// NoSchema: a field drawn without a schema.
	NoSchema string `i18n:"hint='Error when a schema form field has no schema.'"`
	// FormWithoutSchema: a form field with no schema; %q is the field.
	FormWithoutSchema string `i18n:"label='Form without schema', hint='Error when a field is a form and has no schema.', fields=(;'%q'='the field\\'s name')"`
	// ItemsUnavailable: the values a field may hold could not be fetched; %q
	// the field, %v why.
	ItemsUnavailable string `i18n:"hint='Error when the values a field may hold could not be fetched.', fields=(;'%q'='the field', '%v'='the error')"`
	// NoItems: a field that is a closed list has nothing to choose; %q the
	// field.
	NoItems string `i18n:"hint='Error when a field has no values to choose from.', fields=(;'%q'='the field')"`
	// The picker of a dirChoice (`picker="grid"`): its button, its sample
	// text, its size, its search, its filter of every origin, its empty
	// choice, its choice none.
	PickerChoose  string `i18n:"hint='Button that opens the picker of a choice drawn in a grid (a family of fonts).'"`
	PickerSample  string `i18n:"hint='Label of the text the options of a picker are drawn with, which the user may change.'"`
	PickerSize    string `i18n:"hint='Label of the size the options of a picker are drawn at.'"`
	PickerSearch  string `i18n:"hint='Label of the search of the options of a picker.'"`
	PickerAll     string `i18n:"hint='The filter of a picker that shows the options of every origin.'"`
	PickerEmpty   string `i18n:"hint='The empty choice of an optional field in a picker (it inherits).'"`
	PickerNothing string `i18n:"hint='What a picker shows when nothing is chosen.'"`
	// ListTypeUnknown: a list's items are of a type with no component; %q the
	// type, %v the ones there are.
	ListTypeUnknown string `i18n:"label='List type unknown', hint='Error when a list asks for a type with no component and no enum.', fields=(;'%q'='the type', '%v'='the types there are')"`
	// FieldTypeUnknown: a field of a type with no component; %q the field,
	// %q the type, %v the ones there are.
	FieldTypeUnknown string `i18n:"hint='Error when a field asks for a type with no component and no enum.', fields=(;'%[1]q'='the field', '%[2]q'='the type', '%[3]v'='the types there are')"`

	// Yes and No: the choices of an optional bool (`x? bool`), a select.
	Yes string `i18n:"label='Bool: yes', hint='The choice yes of an optional yes-or-no field.'"`
	No  string `i18n:"label='Bool: no', hint='The choice no of an optional yes-or-no field.'"`
	// ChooseValue: a required choice was left empty.
	ChooseValue string `i18n:"hint='Placeholder of a field whose value is chosen from a list.'"`
	// NotAmongItems: a value the list does not offer; %q the value, %s the
	// ones it does.
	NotAmongItems string `i18n:"hint='Error when a value is not one of those a field may hold.', fields=(;'%q'='the value', '%s'='the values it may hold')"`
	// ItemsUnavailableOnSave: the values could not be fetched to check the one
	// posted (why follows it).
	ItemsUnavailableOnSave string `i18n:"label='Items unavailable on save', hint='Error on save when the values a field may hold could not be fetched.'"`

	// The errors of a value, by its limits, under its field: Required, left
	// empty; Invalid, not of its type; Min, Max (the limit), Step (the step);
	// TooShort, TooLong (the length); Pattern, off its format; Mask, off its
	// mask (the mask); RangeOrder, a range whose from is after its to.
	Required   string `i18n:"label='Error: required', hint='Under a field that must be filled.'"`
	Invalid    string `i18n:"label='Error: invalid', hint='Under a field whose value is not of its type.'"`
	Min        string `i18n:"label='Error: min', hint='Under a value under its min.', fields=(;'%s'='the min')"`
	Max        string `i18n:"label='Error: max', hint='Under a value over its max.', fields=(;'%s'='the max')"`
	Step       string `i18n:"label='Error: step', hint='Under a value off its step.', fields=(;'%s'='the step')"`
	TooShort   string `i18n:"label='Error: too short', hint='Under a text under its minlength.', fields=(;'%d'='the length')"`
	TooLong    string `i18n:"label='Error: too long', hint='Under a text over its maxlength.', fields=(;'%d'='the length')"`
	Pattern    string `i18n:"label='Error: pattern', hint='Under a text off its format.'"`
	Mask       string `i18n:"label='Error: mask', hint='Under a text off its mask.', fields=(;'%s'='the mask')"`
	RangeOrder string `i18n:"label='Error: range order', hint='Under a range whose from is after its to.'"`
	// ItemsMin, ItemsMax: a list of fewer, of more items than it takes (how
	// many).
	ItemsMin string `i18n:"label='Error: items min', hint='Under a list of fewer items than it takes.', fields=(;'%d'='how many')"`
	ItemsMax string `i18n:"label='Error: items max', hint='Under a list of more items than it takes.', fields=(;'%d'='how many')"`

	// Add is the button that adds an item to a list.
	Add string `i18n:"hint='Button that adds an item to a list of a form.'"`
	// ShowWhole is the hint of a listing cell cut with "…".
	ShowWhole string `i18n:"hint='Hint of a shortened text that shows all of it when clicked.'"`
	// OrderAsc, OrderDesc and OrderNone are the directions of a field of an
	// order: ascending, descending, not ordered.
	OrderAsc  string `i18n:"label='Order: ascending', hint='Short name of the ascending order of a sort.'"`
	OrderDesc string `i18n:"label='Order: descending', hint='Short name of the descending order of a sort.'"`
	OrderNone string `i18n:"label='Order: none', hint='Shown for a field that is not sorted.'"`

	// AddressNoKey: an address with no Google Maps key — only typed, no map.
	AddressNoKey string `i18n:"label='Address: no maps key', hint='Hint of an address field when no Google Maps key is set: the address is only typed.'"`
	// ResetDefault and ResetDefaultValue: the title of the button that puts
	// back a field's initial value (the default its class declares);
	// ResetDefaultValue of a value that is shown, %s it.
	ResetDefault      string `i18n:"hint='Title of the button that puts back the initial value of a field (a record, a list).'"`
	ResetDefaultValue string `i18n:"hint='Title of the button that puts back the initial value of a field.', fields=(;'%s'='the initial value')"`
	// AddressLoadError: Google Maps could not be loaded.
	AddressLoadError string `i18n:"label='Address: maps not loaded', hint='Error of an address field when Google Maps could not be loaded.'"`
	// AddressOnMap: the title of the link to the place of an address.
	AddressOnMap string `i18n:"label='Address: on the map', hint='Title of the link that opens the place of an address on Google Maps.'"`
}

var Messages_en_US = &Messages{
	ModuleDescription:      "The forms made from a schema, and their errors.",
	NoSchema:               "schemaform: the field has no schema",
	RangeFrom:              "From",
	RangeTo:                "To",
	FormWithoutSchema:      "schemaform: the field %q is a form with no schema",
	ItemsUnavailable:       "the values of %q could not be fetched: %v",
	NoItems:                "the field %q has no values to choose from",
	PickerChoose:           "Choose",
	ResetDefault:           "Back to the initial value",
	ResetDefaultValue:      "Back to the initial value: %s",
	PickerSample:           "Sample text",
	PickerSize:             "Size",
	PickerSearch:           "Search",
	PickerAll:              "All",
	PickerEmpty:            "Empty (inherits)",
	PickerNothing:          "None chosen",
	ListTypeUnknown:        "schemaform: the list asks for the type %q, which has no component and is no enum (there are: %v)",
	FieldTypeUnknown:       "schemaform: the field %q asks for the type %q, which has no component and is no enum (there are: %v)",
	Yes:                    "Yes",
	No:                     "No",
	ChooseValue:            "choose a value",
	Required:               "fill this field",
	Invalid:                "this value is not valid",
	Min:                    "the smallest value is %s",
	Max:                    "the largest value is %s",
	Step:                   "use steps of %s",
	TooShort:               "at least %d characters",
	TooLong:                "at most %d characters",
	Pattern:                "this does not follow the format asked",
	Mask:                   "use the format %s",
	RangeOrder:             "the start cannot be after the end",
	ItemsMin:               "at least %d",
	ItemsMax:               "at most %d",
	NotAmongItems:          "%q is not one of the values it may hold (%s)",
	ItemsUnavailableOnSave: "the values it may hold could not be fetched",
	Add:                    "Add",
	ShowWhole:              "click to see it whole",
	OrderAsc:               "ASC",
	OrderDesc:              "DESC",
	OrderNone:              "—",
	AddressNoKey:           "Set the Google Maps key (SEO settings) to find the address and see it on the map.",
	AddressLoadError:       "The map could not be loaded.",
	AddressOnMap:           "See it on the map",
}

var Messages_pt_BR = &Messages{
	ModuleDescription:      "Os formulários gerados a partir de um schema, e seus erros.",
	NoSchema:               "schemaform: o campo não tem schema",
	RangeFrom:              "De",
	RangeTo:                "Até",
	FormWithoutSchema:      "schemaform: o campo %q é um form sem schema",
	ItemsUnavailable:       "os valores de %q não puderam ser obtidos: %v",
	NoItems:                "o campo %q não tem valores para escolher",
	PickerChoose:           "Escolher",
	ResetDefault:           "Voltar ao valor inicial",
	ResetDefaultValue:      "Voltar ao valor inicial: %s",
	PickerSample:           "Texto de amostra",
	PickerSize:             "Tamanho",
	PickerSearch:           "Buscar",
	PickerAll:              "Todas",
	PickerEmpty:            "Vazia (herda)",
	PickerNothing:          "Nenhuma escolhida",
	ListTypeUnknown:        "schemaform: a lista pede o type %q, que não tem componente registrado nem é enum (há: %v)",
	FieldTypeUnknown:       "schemaform: o campo %q pede o type %q, que não tem componente registrado nem é enum (há: %v)",
	Yes:                    "Sim",
	No:                     "Não",
	ChooseValue:            "escolha um valor",
	Required:               "preencha este campo",
	Invalid:                "este valor não é válido",
	Min:                    "o menor valor é %s",
	Max:                    "o maior valor é %s",
	Step:                   "use passos de %s",
	TooShort:               "no mínimo %d caracteres",
	TooLong:                "no máximo %d caracteres",
	Pattern:                "não segue o formato pedido",
	Mask:                   "use o formato %s",
	RangeOrder:             "o início não pode ser depois do fim",
	ItemsMin:               "no mínimo %d",
	ItemsMax:               "no máximo %d",
	NotAmongItems:          "%q não está entre os valores possíveis (%s)",
	ItemsUnavailableOnSave: "os valores possíveis não puderam ser obtidos",
	Add:                    "Adicionar",
	ShowWhole:              "clique para ver inteiro",
	OrderAsc:               "ASC",
	OrderDesc:              "DESC",
	OrderNone:              "—",
	AddressNoKey:           "Configure a chave do Google Maps (Configurações de SEO) para encontrar o endereço e vê-lo no mapa.",
	AddressLoadError:       "Não foi possível carregar o mapa.",
	AddressOnMap:           "Ver no mapa",
}

// GetMessages are the schemaform's messages in the language of ctx.
func GetMessages(ctx context.Context) *Messages {
	if ctx == nil {
		ctx = context.Background()
	}
	return i18n.MustGetModuleMessages(ctx, MessagesKey, Messages_en_US).(*Messages)
}

// messagesOf are the messages in the language of the request being answered.
func messagesOf(ev *web.EventContext) *Messages {
	if ev == nil || ev.R == nil {
		// no request: the default language's
		return GetMessages(context.Background())
	}
	return GetMessages(ev.R.Context())
}

// Messages are the schemaform's messages in the language of the request.
func (c *Context) Messages() *Messages { return messagesOf(c.Event) }
