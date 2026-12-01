package user_docs

import (
	"github.com/go-rvq/rvq/admin/userdocs"
	"github.com/go-rvq/rvq/x/i18n"
)

// MessagesKey is the module of the words of the documentation of the package.
const MessagesKey i18n.ModuleKey = "rvq-admin/packages/workspace/user_docs"

// Messages are the words of the documentation of the package.
type Messages struct {
	userdocs.PackageMessages
}

var Messages_en_US = &Messages{
	PackageMessages: userdocs.PackageMessagesEn("Workspaces",
		"Views of the admin: the items of the menu each shows, how the menu opens, where it begins — a user's or of groups."),
}

var Messages_pt_BR = &Messages{
	PackageMessages: userdocs.PackageMessagesPtBR("Espaços de trabalho",
		"Visões do admin: os itens do menu que cada uma mostra, como o menu abre, onde começa — de um usuário ou de grupos."),
}
