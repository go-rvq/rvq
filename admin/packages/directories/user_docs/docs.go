// Package user_docs is the documentation of github.com/go-rvq/rvq/admin/packages/directories for whoever uses the
// admin (userdocs), in en/ and pt-BR/.
package user_docs

import (
	"embed"

	"github.com/go-rvq/rvq/admin/userdocs"
	"github.com/go-rvq/rvq/x/i18n"
	"golang.org/x/text/language"
)

// FS is the documents, in the directory of their language.
//
//go:embed en pt-BR
var FS embed.FS

// Package is the package documented.
const Package = "github.com/go-rvq/rvq/admin/packages/directories"

// Source is the documentation of the package.
func Source() *userdocs.Source {
	return &userdocs.Source{
		Package:     Package,
		FS:          FS,
		MessagesKey: MessagesKey,
		Messages: map[language.Tag]i18n.Messages{
			language.English:             Messages_en_US,
			language.BrazilianPortuguese: Messages_pt_BR,
		},
	}
}

// DocID is the node of the guide of the directories (its document:
// directories/README.md).
const DocID = "directories"

// Under is the guide of the directories as a document of the tree under the
// node parent — the model of the listing the navigator is in (the
// application's: userdocs.Builder.Custom) —, last among its children.
func Under(parent string) userdocs.Custom {
	return userdocs.Custom{Parent: parent, Nodes: []*userdocs.CustomNode{{ID: DocID, Icon: "mdi-folder-outline"}}}
}
