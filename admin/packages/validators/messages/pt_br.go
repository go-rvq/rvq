package messages

// Messages_pt_BR is the Brazilian Portuguese translation (module default).
var Messages_pt_BR = &Messages{
	ModuleDescription: "Os validadores: as regras contra as quais um valor é verificado.",
	Validators:        "Validadores",
	Validator:         "Validador",

	ValidatorName:        "Nome",
	ValidatorDescription: "Descrição",
	ValidatorDefaultLang: "Idioma padrão",
	ValidatorValue:       "Algoritmo",
	ValidatorDoc:         "Documentação",
	ValidatorMessages:    "Mensagens",

	ValueHint:          "Módulo em GAD; exporta `validation(value)`: retorna quando o valor está certo; senão, `throw error(\"chave\")`, a chave da mensagem. Pode exportar `mask` e `normalize(value)`. Apagado, volta a ser o registrado.",
	DocHint:            "Documentação em Markdown explicando o algoritmo. Vazio usa a documentação inicial.",
	MessagesHint:       "Mensagens de erro por idioma, no formato {idioma: {chave: texto}}. Vazio restaura as mensagens iniciais.",
	MessagesLang:       "Idioma",
	MessagesKey:        "Chave",
	MessagesValue:      "Mensagem",
	ValidatorAlgorithm: "Algoritmo de validação",
	EmptyResets:        "Deixe em branco para restaurar o valor inicial registrado.",

	ValidatorSystem: "Sistema",
	OfSystem:        "De sistema",
	SystemHint:      "Cadastrado pela aplicação: pode ser alterado, nunca excluído.",

	ErrNoValidation:   "O algoritmo precisa exportar `validation(value)`.",
	ErrMessagesFormat: "As mensagens devem estar no formato {idioma: {chave: texto}} com valores de texto.",
}
