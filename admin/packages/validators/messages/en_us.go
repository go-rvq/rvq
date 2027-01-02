package messages

// Messages_en_US is the American English translation.
var Messages_en_US = &Messages{
	ModuleDescription: "The validators: the rules a value is checked against.",
	Validators:        "Validators",
	Validator:         "Validator",

	ValidatorName:        "Name",
	ValidatorDescription: "Description",
	ValidatorDefaultLang: "Default language",
	ValidatorValue:       "Algorithm",
	ValidatorDoc:         "Documentation",
	ValidatorMessages:    "Messages",

	ValueHint:          "GAD module; exports `validation(value)`: returns when the value is right, else `throw error(\"key\")`, the key of the message. It may export `mask` and `normalize(value)`. Cleared, it is the registered one again.",
	DocHint:            "Markdown documentation explaining the algorithm. Empty uses the initial documentation.",
	MessagesHint:       "Per-language error messages, in the shape {language: {key: text}}. Empty restores the initial messages.",
	MessagesLang:       "Language",
	MessagesKey:        "Key",
	MessagesValue:      "Message",
	ValidatorAlgorithm: "Validation algorithm",
	EmptyResets:        "Leave empty to restore the registered initial value.",

	ValidatorSystem: "System",
	OfSystem:        "System",
	SystemHint:      "Registered by the application: it may be changed, never deleted.",

	ErrNoValidation:   "The algorithm must export `validation(value)`.",
	ErrMessagesFormat: "Messages must be in the shape {language: {key: text}} with string values.",
}
