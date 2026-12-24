package directories

import (
	"context"

	"github.com/go-rvq/rvq/x/i18n"
	"golang.org/x/text/language"
)

// I18nKey is the i18n module key of the directories.
const I18nKey i18n.ModuleKey = "Directories"

// Messages are the texts of the directories.
type Messages struct {
	ModuleDescription  string `i18n:"hint='Says what the module is, for whoever translates its texts.'"`
	TransferItem       string `i18n:"hint='Mode of a new owner of a directory: the directory alone (its subdirectories stay with the former owner).'"`
	TransferRecursive  string `i18n:"hint='Mode of a new owner of a directory: the directory, its subdirectories and the records the former owner owned in them.'"`
	Directory          string `i18n:"hint='Name of a directory (singular): the title of its page.'"`
	Directories        string `i18n:"hint='Title of the model of the directories.'"`
	DirectoryName      string `i18n:"label='Name', hint='Label of the name of a directory in its listing.'"`
	DirectoryUpdatedAt string `i18n:"label='Updated', hint='Label of when a directory changed last.'"`
	Root               string `i18n:"hint='The root of the tree of directories of a user, the first step of the way to a directory.'"`
	SharedWithMe       string `i18n:"hint='Heading of the directories shared with the user, not in their tree yet.'"`
	NewDirectory       string `i18n:"hint='Button and title: make a directory here.'"`
	Name               string `i18n:"hint='Label of the name of a directory.'"`
	Rename             string `i18n:"hint='Action: rename a directory.'"`
	RenameLocal        string `i18n:"hint='Hint of renaming a directory shared with the user.'"`
	MoveTo             string `i18n:"hint='Action: move records or a directory to another directory.'"`
	Share              string `i18n:"hint='Action: share a directory.'"`
	Accesses           string `i18n:"hint='Action: who reaches a directory.'"`
	TransferOwner      string `i18n:"hint='Action: make another user the owner of a directory.'"`
	AddToMine          string `i18n:"hint='Action: a shortcut to a directory shared with the user in their own tree.'"`
	Delete             string `i18n:"hint='Action: delete a directory (to the trash).'"`
	DeleteConfirm      string `i18n:"hint='Confirmation of deleting a directory.'"`
	RemoveLink         string `i18n:"hint='Action: remove a shortcut to a shared directory from the tree of the user.'"`
	RemoveLinkConfirm  string `i18n:"hint='Confirmation of removing a shortcut.'"`
	Trash              string `i18n:"hint='The directories deleted, to be restored.'"`
	TrashEmpty         string `i18n:"hint='The trash has no directory.'"`
	Restore            string `i18n:"hint='Action: bring a directory back from the trash.'"`
	NewSubdirectory    string `i18n:"hint='Field: a new directory under the chosen one, the destination.'"`
	Destination        string `i18n:"hint='Label of the directory chosen to move to.'"`
	Save               string `i18n:"hint='Button that saves the dialog.'"`
	Cancel             string `i18n:"hint='Button that closes the dialog.'"`
	Done               string `i18n:"hint='Message of an action done.'"`
	Items              string `i18n:"hint='After the count of the items in a directory.'"`
	Item               string `i18n:"hint='After the count 1 of the items in a directory.'"`
	Of                 string `i18n:"hint='Before the name of the owner of a directory shared: «of Ana».'"`
	SearchIn           string `i18n:"hint='Note above the results of a search in a directory.'"`
	DropHint           string `i18n:"hint='Hint of the navigator.'"`
	Shortcut           string `i18n:"hint='Tooltip: a shortcut to a directory shared with the user.'"`
	SharedIcon         string `i18n:"hint='Tooltip: a directory shared with others.'"`
	ErrName            string `i18n:"hint='Error: the name of a directory empty or too long.'"`
	ErrCycle           string `i18n:"hint='Error: moving a directory under itself.'"`
	ErrNotFound        string `i18n:"hint='Error: a directory gone or not reached.'"`
	ErrOrganize        string `i18n:"hint='Error: the role of the user does not organize the directory.'"`
	ErrRecord          string `i18n:"hint='Error: a record moved the user does not reach.'"`
}

var Messages_en_US = &Messages{
	ModuleDescription:  "Directories: folders of records, each user's, shared.",
	TransferItem:       "The directory only",
	TransferRecursive:  "The directory and everything in it",
	Directory:          "Directory",
	Directories:        "Directories",
	DirectoryName:      "Name",
	DirectoryUpdatedAt: "Updated",
	Root:               "Root",
	SharedWithMe:       "Shared with me",
	NewDirectory:       "New directory",
	Name:               "Name",
	Rename:             "Rename",
	RenameLocal:        "Only you will see this name; the original stays.",
	MoveTo:             "Move to…",
	Share:              "Share",
	Accesses:           "Accesses",
	TransferOwner:      "Transfer ownership",
	AddToMine:          "Add to my directories",
	Delete:             "Delete",
	DeleteConfirm:      "The directory and its subdirectories go to the trash; its records go up to the directory above. No record is deleted.",
	RemoveLink:         "Remove shortcut",
	RemoveLinkConfirm:  "Only the shortcut leaves your directories; the shared directory stays.",
	Trash:              "Trash",
	TrashEmpty:         "The trash is empty.",
	Restore:            "Restore",
	NewSubdirectory:    "Make a subdirectory here (optional)",
	Destination:        "Destination",
	Save:               "Save",
	Cancel:             "Cancel",
	Done:               "Done.",
	Items:              "items",
	Item:               "item",
	Of:                 "of",
	SearchIn:           "Searching this directory and its subdirectories",
	DropHint:           "Drag records or directories onto a directory or the path to move them.",
	Shortcut:           "Shortcut",
	SharedIcon:         "Shared",
	ErrName:            "Give a name of up to 200 characters.",
	ErrCycle:           "A directory cannot go inside itself.",
	ErrNotFound:        "Directory not found.",
	ErrOrganize:        "You may not organize this directory.",
	ErrRecord:          "You do not reach one of the records.",
}

var Messages_pt_BR = &Messages{
	ModuleDescription:  "Diretórios: pastas de registros, de cada usuário, compartilhadas.",
	TransferItem:       "Só o diretório",
	TransferRecursive:  "O diretório e tudo o que há nele",
	Directory:          "Diretório",
	Directories:        "Diretórios",
	DirectoryName:      "Nome",
	DirectoryUpdatedAt: "Alterado",
	Root:               "Raiz",
	SharedWithMe:       "Compartilhados comigo",
	NewDirectory:       "Novo diretório",
	Name:               "Nome",
	Rename:             "Renomear",
	RenameLocal:        "Só você verá este nome; o original não muda.",
	MoveTo:             "Mover para…",
	Share:              "Compartilhar",
	Accesses:           "Acessos",
	TransferOwner:      "Transferir propriedade",
	AddToMine:          "Adicionar aos meus diretórios",
	Delete:             "Excluir",
	DeleteConfirm:      "O diretório e os subdiretórios vão para a lixeira; os registros dele sobem para o diretório acima. Nenhum registro é excluído.",
	RemoveLink:         "Remover atalho",
	RemoveLinkConfirm:  "Só o atalho sai dos seus diretórios; o diretório compartilhado não muda.",
	Trash:              "Lixeira",
	TrashEmpty:         "A lixeira está vazia.",
	Restore:            "Restaurar",
	NewSubdirectory:    "Criar um subdiretório aqui (opcional)",
	Destination:        "Destino",
	Save:               "Salvar",
	Cancel:             "Cancelar",
	Done:               "Feito.",
	Items:              "itens",
	Item:               "item",
	Of:                 "de",
	SearchIn:           "Procurando neste diretório e nos subdiretórios",
	DropHint:           "Arraste registros ou diretórios até um diretório ou até o caminho para movê-los.",
	Shortcut:           "Atalho",
	SharedIcon:         "Compartilhado",
	ErrName:            "Dê um nome de até 200 caracteres.",
	ErrCycle:           "Um diretório não pode ir para dentro dele mesmo.",
	ErrNotFound:        "Diretório não encontrado.",
	ErrOrganize:        "Você não pode organizar este diretório.",
	ErrRecord:          "Você não alcança um dos registros.",
}

// RegisterMessages registers the texts of the directories in b.
func RegisterMessages(b *i18n.Builder) {
	b.RegisterForModules(language.English, I18nKey, Messages_en_US)
	b.RegisterForModules(language.BrazilianPortuguese, I18nKey, Messages_pt_BR)
}

func msgs(ctx context.Context) *Messages {
	return i18n.MustGetModuleMessages(ctx, I18nKey, Messages_en_US).(*Messages)
}
