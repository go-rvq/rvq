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
	ModuleDescription string `i18n:"hint='Says what the module is, for whoever translates its texts.'"`
	TransferItem      string `i18n:"hint='Mode of a new owner of a directory: the directory alone (its subdirectories stay with the former owner).'"`
	TransferRecursive string `i18n:"hint='Mode of a new owner of a directory: the directory, its subdirectories and the records the former owner owned in them.'"`
}

var Messages_en_US = &Messages{
	ModuleDescription: "Directories: folders of records, each user's, shared.",
	TransferItem:      "The directory only",
	TransferRecursive: "The directory and everything in it",
}

var Messages_pt_BR = &Messages{
	ModuleDescription: "Diretórios: pastas de registros, de cada usuário, compartilhadas.",
	TransferItem:      "Só o diretório",
	TransferRecursive: "O diretório e tudo o que há nele",
}

// RegisterMessages registers the texts of the directories in b.
func RegisterMessages(b *i18n.Builder) {
	b.RegisterForModules(language.English, I18nKey, Messages_en_US)
	b.RegisterForModules(language.BrazilianPortuguese, I18nKey, Messages_pt_BR)
}

func msgs(ctx context.Context) *Messages {
	return i18n.MustGetModuleMessages(ctx, I18nKey, Messages_en_US).(*Messages)
}
