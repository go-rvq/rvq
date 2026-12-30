package admin

import (
	"context"

	"github.com/go-rvq/rvq/x/i18n"
	"golang.org/x/text/language"
)

const MessagesKey i18n.ModuleKey = "admin/packages/history"

func getMessages(ctx context.Context) *Messages {
	return i18n.MustGetModuleMessages(ctx, MessagesKey, Messages_en_US).(*Messages)
}

// GetMessages exposes this package's localized messages so an application can
// reuse the same labels (e.g. link to a model's revisions from elsewhere).
func GetMessages(ctx context.Context) *Messages { return getMessages(ctx) }

type Messages struct {
	ModuleDescription string `i18n:"hint='Says what the module is, for whoever translates its texts.'"`
	History           string `i18n:"hint='Title of a record\\'s history (its revisions).'"`
	Revisions         string `i18n:"hint='Name of the revisions model in the plural (tab, listing title).'"`
	HistoryEmpty      string `i18n:"hint='Shown when a record has no revision yet.'"`
	Hash              string `i18n:"hint='Column with the short identifier of a revision.'"`
	Published         string `i18n:"hint='Column with whether a revision was published.'"`
	Tag               string `i18n:"hint='Column with the name given to a published revision.'"`
	Accesses          string `i18n:"hint='Column with how many times a published revision was accessed.'"`
	InitialRevision   string `i18n:"hint='Shown for the first revision of a record.'"`
	Unchanged         string `i18n:"hint='Shown for a field the revision did not change.'"`
	Old               string `i18n:"label='Before', hint='Column with a field\\'s value before a change.'"`
	New               string `i18n:"label='After', hint='Column with a field\\'s value after a change.'"`

	Revision string `i18n:"hint='Name of the revisions model in the singular (detail title).'"`
	// RevisionSnapshot is the detail's field of the record as of the revision.
	RevisionSnapshot string `i18n:"label='Snapshot', hint='Label of the record as of a revision.'"`
	Author           string `i18n:"hint='Column with who made a revision.'"`
	Origin           string `i18n:"hint='Column with where a revision was made from, with the action that shows it on a map.'"`
	// EventDeleted marks the revision of a record's deletion.
	EventDeleted        string `i18n:"label='Event: deleted', hint='Mark of the revision of a record\\'s deletion.'"`
	OriginIP            string `i18n:"label='Origin: address', hint='Label of the address a revision was made from.'"`
	OriginBrowser       string `i18n:"label='Origin: browser', hint='Label of the browser a revision was made from.'"`
	OriginPlace         string `i18n:"label='Origin: place', hint='Label of the place a revision was made from.'"`
	OriginCoordinates   string `i18n:"label='Origin: coordinates', hint='Label of the coordinates of that place.'"`
	OriginNoMap         string `i18n:"label='Origin: no map', hint='Shown when the place of the address is not known, so there is no map.'"`
	When                string `i18n:"hint='Column with when a revision was made.'"`
	Status              string `i18n:"hint='Column with the state of a revision.'"`
	Compare             string `i18n:"label='Compare selected', hint='Button that compares the two revisions selected.'"`
	CompareCurrent      string `i18n:"hint='Button that compares a revision with the record as it is.'"`
	SelectTwoHint       string `i18n:"label='Select two: hint', hint='Hint of how to compare revisions.'"`
	PickToCompare       string `i18n:"hint='Shown before revisions were picked to compare.'"`
	Merged              string `i18n:"hint='Button that shows the two versions of a field merged, what changed marked.'"`
	Revert              string `i18n:"label='Revert to this revision', hint='Action that brings the record back to a revision.'"`
	Reverted            string `i18n:"hint='Shown once the record was reverted.'"`
	Field               string `i18n:"hint='Column with the field of a change.'"`
	Changes             string `i18n:"hint='Column with what a revision changed.'"`
	RevertSelected      string `i18n:"hint='Button that reverts only the changes selected.'"`
	PartialRevert       string `i18n:"hint='Title of the revert of only some changes of a field.'"`
	PartialRevertHint   string `i18n:"label='Partial revert: hint', hint='How to choose the changes of a partial revert.'"`
	RevertField         string `i18n:"label='Revert: one field', hint='Button that takes one field back to what a revision had.'"`
	KeepCurrent         string `i18n:"label='Revert: keep the current', hint='Button of a change that keeps, after the revert, what the record has now.'"`
	AcceptReverted      string `i18n:"label='Revert: accept a change', hint='Button of a change that takes what the revert leaves as settled.'"`
	RestoreRevision     string `i18n:"label='Revert: restore the text', hint='Button that gives a field, in the preview, all of what the revision had.'"`
	KeepAllCurrent      string `i18n:"label='Revert: keep all of the current', hint='Button of a field that keeps, after the revert, all of what the record has now.'"`
	RevertPart          string `i18n:"label='Revert: checkbox of a change', hint='Checkbox of a change of a field; not checked, what the record has now stays there.'"`
	RevertThisField     string `i18n:"label='Revert: checkbox of a field', hint='Checkbox of a field, or of a group of them; not checked, it stays as it is.'"`
	RevertAllFields     string `i18n:"label='Revert: all the fields', hint='Checkbox of all the fields of a revert.'"`
	FieldKept           string `i18n:"label='Revert: field kept', hint='Said of a field not checked: the revert leaves it as it is.'"`
	RevertTogether      string `i18n:"label='Revert: fields together', hint='Mark of the fields that are reverted together, or none of them.'"`
	RevertUnitSplit     string `i18n:"label='Revert: fields split', hint='Error of a revert of some of the fields that go together (%s, one of them).'"`
	RevertNothingChosen string `i18n:"label='Revert: nothing chosen', hint='Error of a revert that would leave the record as it is.'"`
	InvalidValue        string `i18n:"label='Invalid value', hint='Said of a value edited in the preview of a revert that can not be read.'"`
	RevertConfirmHint   string `i18n:"label='Revert: confirmation', hint='Title of the list of changes a revert will undo.'"`
	// RevertFieldDenied is over a field of a revert the user may not edit;
	// RevertDenied, the refusal of a revert that names some (%s).
	RevertFieldDenied string `i18n:"label='Revert: field not editable', hint='Shown over a field the user may not edit, in the preview of a revert: it is only compared.'"`
	RevertDenied      string `i18n:"label='Revert: refused', hint='Error of a revert that asks for fields the user may not edit (%s, their names).'"`
	RevertReopen      string `i18n:"label='Revert: open again', hint='Button that opens a revert again after the record was changed by someone else.'"`
	OtherFields       string `i18n:"label='Fields out of the form', hint='Folder of the fields that changed and the form of the record does not have.'"`
	ToggleAll         string `i18n:"label='Toggle all', hint='Button that selects or clears every change.'"`
	Current           string `i18n:"hint='Mark of the record as it is now, in a comparison.'"`
	AfterRevert       string `i18n:"label='After the revert', hint='Mark of the side that shows the values as a revert leaves them.'"`
	ViewDetail        string `i18n:"label='View: as the detail', hint='Button that shows a field compared as the detail of the record draws it.'"`
	ViewText          string `i18n:"label='View: as text', hint='Button that shows a field compared as text, side by side.'"`
	NoHunks           string `i18n:"label='No hunks', hint='Shown when a field is the same as now.'"`
	NoChanges         string `i18n:"hint='Shown when the revisions compared do not differ.'"`
	Invert            string `i18n:"label='Invert comparison', hint='Button that swaps the two sides of a comparison.'"`
	// RevisionDetail heads the detail of a revision: the record as it was.
	RevisionDetail string `i18n:"label='Revision detail', hint='Start of the bar atop the detail of a revision (its hash, when, by whom follow).'"`
	// RecordDeleted says, atop the detail of a revision, that the record is
	// deleted; RecordDeletedAt, when and by whom (%s, %s).
	RecordDeleted   string `i18n:"label='Record deleted', hint='Shown atop the detail of a revision of a record that was deleted.'"`
	RecordDeletedAt string `i18n:"label='Record deleted: when', hint='The same, with when (first %s) and by whom (second %s).'"`
	// CompareRevisions is the action of the detail of a revision that opens
	// the revisions with it as the reference; CompareReference, the button
	// of a revision there that compares it with the reference.
	CompareRevisions string `i18n:"label='Compare with other revisions', hint='Button atop the detail of a revision: the revisions, this one the reference.'"`
	CompareReference string `i18n:"label='Compare with the reference', hint='Button of a revision that compares it with the reference revision.'"`
}

var (
	Messages_en_US = &Messages{
		ModuleDescription:   "The history of revisions of records: comparing and restoring them.",
		History:             "History",
		Revisions:           "Revisions",
		HistoryEmpty:        "No revisions yet.",
		Hash:                "Hash",
		Published:           "Published",
		Tag:                 "Tag",
		Accesses:            "Accesses",
		InitialRevision:     "Initial revision",
		Unchanged:           "unchanged",
		Old:                 "Before",
		New:                 "After",
		Revision:            "Revision",
		RevisionSnapshot:    "Snapshot",
		Author:              "Author",
		Origin:              "Origin",
		EventDeleted:        "Deleted",
		OriginIP:            "IP address",
		OriginBrowser:       "Browser",
		OriginPlace:         "Place",
		OriginCoordinates:   "Coordinates",
		OriginNoMap:         "Where the address is is not known: no map.",
		When:                "When",
		Status:              "Status",
		Compare:             "Compare selected",
		CompareCurrent:      "Compare with current",
		SelectTwoHint:       "Select two revisions to compare, or use “Compare with current”.",
		PickToCompare:       "Pick revisions above to see the differences here.",
		Merged:              "Merged",
		Revert:              "Revert to this revision",
		Reverted:            "Reverted to the selected revision",
		Field:               "Field",
		Changes:             "Changes",
		RevertSelected:      "Revert selected",
		PartialRevert:       "Partial revert",
		PartialRevertHint:   "Click the highlighted changes to select what to revert; the selected regions are restored to this revision.",
		RevertField:         "Revert this field",
		KeepCurrent:         "Keep the current here",
		AcceptReverted:      "Accept this change",
		RestoreRevision:     "Take all of the revision",
		KeepAllCurrent:      "Keep all of the current",
		RevertPart:          "Revert this change",
		RevertThisField:     "Revert this field",
		RevertAllFields:     "All the fields",
		FieldKept:           "Keeps the current",
		RevertTogether:      "Reverted together with the others of this mark in its group",
		RevertUnitSplit:     "%s can only be reverted together with the fields it goes with. Nothing was reverted.",
		RevertNothingChosen: "Nothing to revert: everything keeps what the record has now.",
		InvalidValue:        "the value can not be read",
		RevertConfirmHint:   "These changes will be reverted. Uncheck what is to stay as it is, or edit the right side: what is checked there is what is saved.",
		RevertFieldDenied:   "You do not have permission to edit this field. It will not be reverted.",
		RevertDenied:        "You do not have permission to edit: %s. Nothing was reverted.",
		RevertReopen:        "Open the revert again",
		OtherFields:         "Others",
		ToggleAll:           "Select / clear all changes",
		Current:             "Current",
		AfterRevert:         "After the revert",
		ViewDetail:          "As the detail shows it",
		ViewText:            "As text",
		NoHunks:             "This field is identical to the current value.",
		NoChanges:           "No differences between the selected revisions.",
		Invert:              "Invert comparison",
		RevisionDetail:      "Revision detail",
		RecordDeleted:       "This record was deleted.",
		RecordDeletedAt:     "This record was deleted on %s by %s.",
		CompareRevisions:    "Compare with other revisions",
		CompareReference:    "Compare with the reference",
	}

	Messages_pt_BR = &Messages{
		ModuleDescription:   "O histórico de revisões dos registros: comparar e restaurar.",
		History:             "Histórico",
		Revisions:           "Revisões",
		HistoryEmpty:        "Ainda não há revisões.",
		Hash:                "Hash",
		Published:           "Publicada",
		Tag:                 "Tag",
		Accesses:            "Acessos",
		InitialRevision:     "Revisão inicial",
		Unchanged:           "sem alteração",
		Old:                 "Antes",
		New:                 "Depois",
		Revision:            "Revisão",
		RevisionSnapshot:    "Registro nesta revisão",
		Author:              "Autor",
		Origin:              "Origem",
		EventDeleted:        "Exclusão",
		OriginIP:            "Endereço IP",
		OriginBrowser:       "Navegador",
		OriginPlace:         "Local",
		OriginCoordinates:   "Coordenadas",
		OriginNoMap:         "Não se sabe onde fica o endereço: sem mapa.",
		When:                "Quando",
		Status:              "Situação",
		Compare:             "Comparar selecionadas",
		CompareCurrent:      "Comparar com a atual",
		SelectTwoHint:       "Selecione duas revisões para comparar, ou use “Comparar com a atual”.",
		PickToCompare:       "Escolha revisões acima para ver as diferenças aqui.",
		Merged:              "Mesclado",
		Revert:              "Reverter para esta revisão",
		Reverted:            "Revertido para a revisão selecionada",
		Field:               "Campo",
		Changes:             "Alterações",
		RevertSelected:      "Reverter selecionados",
		PartialRevert:       "Reversão parcial",
		PartialRevertHint:   "Clique nas alterações destacadas para escolher o que reverter; as regiões marcadas voltam ao valor desta revisão.",
		RevertField:         "Reverter este campo",
		KeepCurrent:         "Manter o atual aqui",
		AcceptReverted:      "Aceitar esta alteração",
		RestoreRevision:     "Usar tudo da revisão",
		KeepAllCurrent:      "Manter tudo do atual",
		RevertPart:          "Reverter esta alteração",
		RevertThisField:     "Reverter este campo",
		RevertAllFields:     "Todos os campos",
		FieldKept:           "Mantém o atual",
		RevertTogether:      "Revertido junto com os outros campos do grupo que têm esta marca",
		RevertUnitSplit:     "%s só pode ser revertido junto com os campos que o acompanham. Nada foi revertido.",
		RevertNothingChosen: "Nada a reverter: tudo mantém o que o registro tem agora.",
		InvalidValue:        "o valor não pode ser lido",
		RevertConfirmHint:   "Estas alterações serão revertidas. Desmarque o que deve ficar como está, ou edite o lado direito: o que estiver marcado nele é o que será salvo.",
		RevertFieldDenied:   "Você não tem permissão para editar este campo. Ele não será revertido.",
		RevertDenied:        "Você não tem permissão para editar: %s. Nada foi revertido.",
		RevertReopen:        "Abrir a reversão de novo",
		OtherFields:         "Outros",
		ToggleAll:           "Marcar / desmarcar todas as alterações",
		Current:             "Atual",
		AfterRevert:         "Depois de reverter",
		ViewDetail:          "Como o detalhe mostra",
		ViewText:            "Como texto",
		NoHunks:             "Este campo é idêntico ao valor atual.",
		NoChanges:           "Sem diferenças entre as revisões selecionadas.",
		Invert:              "Inverter comparação",
		RevisionDetail:      "Detalhe da revisão",
		RecordDeleted:       "Este registro foi excluído.",
		RecordDeletedAt:     "Este registro foi excluído em %s por %s.",
		CompareRevisions:    "Comparar com outras revisões",
		CompareReference:    "Comparar com a referência",
	}
)

func ConfigureMessages(b *i18n.Builder) {
	b.RegisterForModules(language.English, MessagesKey, Messages_en_US).
		RegisterForModules(language.BrazilianPortuguese, MessagesKey, Messages_pt_BR)
}
