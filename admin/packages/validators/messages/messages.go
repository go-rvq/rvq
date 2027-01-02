package messages

// Messages holds the validators admin UI labels. The pt-BR and en-US variants
// must keep all fields filled (see TestMessagesCompleteness).
type Messages struct {
	ModuleDescription string `i18n:"hint='Says what the module is, for whoever translates its texts.'"`
	// Validators is the menu group / resource title.
	Validators string `i18n:"hint='Name of the validators model in the plural (menu, listing title).'"`
	Validator  string `i18n:"hint='Name of the validators model in the singular (detail and form titles).'"`

	ValidatorName        string `i18n:"hint='Label of a validator\\'s name.'"`
	ValidatorDescription string `i18n:"hint='Label of a validator\\'s description.'"`
	ValidatorDefaultLang string `i18n:"label='Default language', hint='Label of the language of a validator\\'s messages used when the user\\'s has none.'"`
	ValidatorValue       string `i18n:"label='Algorithm', hint='Label of the field with a validator\\'s algorithm.'"`
	ValidatorDoc         string `i18n:"label='Documentation', hint='Label of the field with a validator\\'s documentation.'"`
	ValidatorSystem      string `i18n:"hint='Label of the mark of a validator of the system.'"`
	ValidatorMessages    string `i18n:"hint='Label of the field with a validator\\'s error messages, per language.'"`

	// hints / detail
	ValueHint          string `i18n:"label='Algorithm: hint', hint='Hint of the algorithm field: what the GAD script receives and returns.'"`
	DocHint            string `i18n:"label='Documentation: hint', hint='Hint of the documentation field (Markdown).'"`
	MessagesHint       string `i18n:"label='Messages: hint', hint='Hint of the messages field: their shape, {language: {key: text}}.'"`
	MessagesLang       string `i18n:"label='Messages: language', hint='Column with the language of a validator\\'s message.'"`
	MessagesKey        string `i18n:"label='Messages: key', hint='Column with the key of a validator\\'s message.'"`
	MessagesValue      string `i18n:"label='Messages: text', hint='Column with the text of a validator\\'s message.'"`
	ValidatorAlgorithm string `i18n:"label='Algorithm (detail)', hint='Title of the algorithm in a validator\\'s detail.'"`
	EmptyResets        string `i18n:"label='Empty resets', hint='Hint that leaving a field empty restores its registered initial value.'"`

	// OfSystem marks one of the application, SystemHint says what it is
	OfSystem   string `i18n:"hint='Mark of a validator of the system.'"`
	SystemHint string `i18n:"label='Of the system: hint', hint='What a validator of the system is: changed, never deleted.'"`

	// validation errors
	ErrNoValidation   string `i18n:"hint='Error of an algorithm that exports no validation function.'"`
	ErrMessagesFormat string `i18n:"hint='Error when the messages are not in the shape {language: {key: text}}.'"`
}
