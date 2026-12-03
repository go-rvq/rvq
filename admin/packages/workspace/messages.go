package workspace

import (
	"context"

	"github.com/go-rvq/rvq/x/i18n"
	"golang.org/x/text/language"
)

// MessagesKey is the module of the words of the workspaces.
const MessagesKey i18n.ModuleKey = "admin/workspaces"

// GetMessages are the words of ctx.
func GetMessages(ctx context.Context) *Messages {
	return i18n.MustGetModuleMessages(ctx, MessagesKey, Messages_en_US).(*Messages)
}

// ConfigureMessages registers the words of the workspaces.
func ConfigureMessages(b *i18n.Builder) {
	b.RegisterForModule(language.English, MessagesKey, Messages_en_US).
		RegisterForModule(language.BrazilianPortuguese, MessagesKey, Messages_pt_BR)
}

type Messages struct {
	ModuleDescription string `i18n:"hint='Says what the module is, for whoever translates its texts.'"`

	Workspace        string `i18n:"hint='A workspace of groups (singular): a view of the admin its members see.'"`
	Workspaces       string `i18n:"hint='The workspaces of groups (plural: listing, menu).'"`
	Workspace_Desc   string `i18n:"hint='What a workspace of groups is.'"`
	MyWorkspace      string `i18n:"hint='One of the workspaces of the user (singular).'"`
	MyWorkspaces     string `i18n:"hint='The workspaces of the user: My workspaces.'"`
	MyWorkspace_Desc string `i18n:"hint='What My workspaces is.'"`

	WorkspaceName         string `i18n:"label='Name', hint='Label of the field Name of a workspace.'"`
	WorkspaceIcon         string `i18n:"label='Icon', hint='Label of the field Icon of a workspace.'"`
	WorkspaceMenu         string `i18n:"label='Menu', hint='Label of the field: how the menu opens in a workspace.'"`
	WorkspaceHome         string `i18n:"label='Home', hint='Label of the field: the page a workspace begins in.'"`
	WorkspaceItems        string `i18n:"label='Items', hint='Label of the field: the items of the menu a workspace shows.'"`
	WorkspaceItems_Desc   string `i18n:"hint='What the field Items of a workspace is.'"`
	WorkspaceGroups       string `i18n:"label='Groups', hint='Label of the field: the groups that see a workspace.'"`
	WorkspaceDefaultFor   string `i18n:"label='Default of its groups', hint='Label of the field: where a workspace of groups is the default of its groups.'"`
	WorkspaceSlug         string `i18n:"label='Address', hint='Label of the field: the name of a workspace in the address.'"`
	WorkspacePosition     string `i18n:"label='Position', hint='Label of the field Position of a workspace.'"`
	MyWorkspaceName       string `i18n:"label='Name', hint='Label of the field Name of one of my workspaces.'"`
	MyWorkspaceIcon       string `i18n:"label='Icon', hint='Label of the field Icon of one of my workspaces.'"`
	MyWorkspaceMenu       string `i18n:"label='Menu', hint='Label of the field Menu of one of my workspaces.'"`
	MyWorkspaceHome       string `i18n:"label='Home', hint='Label of the field Home of one of my workspaces.'"`
	MyWorkspaceItems      string `i18n:"label='Items', hint='Label of the field Items of one of my workspaces.'"`
	MyWorkspaceItems_Desc string `i18n:"hint='What the field Items of one of my workspaces is.'"`
	MyWorkspaceSlug       string `i18n:"label='Address', hint='Label of the field Address of one of my workspaces.'"`
	MyWorkspacePosition   string `i18n:"label='Position', hint='Label of the field Position of one of my workspaces.'"`

	MenuAsBrowser string `i18n:"hint='Choice of how the menu opens: as the browser keeps it.'"`
	MenuVisible   string `i18n:"hint='Choice of how the menu opens: visible.'"`
	MenuHidden    string `i18n:"hint='Choice of how the menu opens: hidden.'"`
	MenuRail      string `i18n:"hint='Choice of how the menu opens: its icons alone.'"`
	HomeFirst     string `i18n:"hint='Choice of the home of a workspace: the panel (none chosen).'"`

	Admin        string `i18n:"hint='The admin whole, as a workspace in the switcher.'"`
	SetDefault   string `i18n:"hint='Item of the switcher: opens the dialog of the defaults.'"`
	EditThis     string `i18n:"hint='Item of the switcher: edits the workspace open.'"`
	NewWorkspace string `i18n:"hint='Item of the switcher: a new workspace of the user.'"`
	Manage       string `i18n:"hint='Item of the switcher: the list of the workspaces of the user.'"`
	Switch       string `i18n:"hint='Title of the switcher of the workspaces (the button of the top bar).'"`

	DefaultsTitle  string `i18n:"hint='Title of the dialog of the defaults: {name} the workspace.'"`
	DefaultsHint   string `i18n:"hint='Text of the dialog of the defaults.'"`
	DeviceAny      string `i18n:"hint='Default: when entering, on any device.'"`
	DevicePhone    string `i18n:"hint='Default: on the phone.'"`
	DeviceTablet   string `i18n:"hint='Default: on the tablet.'"`
	DeviceComputer string `i18n:"hint='Default: on the computer.'"`
	ThisBrowser    string `i18n:"hint='Default: in this browser.'"`
	Save           string `i18n:"hint='Button that saves the defaults.'"`
	Cancel         string `i18n:"hint='Button that closes the dialog of the defaults.'"`
	DefaultsSaved  string `i18n:"hint='Said once the defaults were saved.'"`
	DefaultMark    string `i18n:"hint='Shown beside a workspace that is a default somewhere.'"`
	OfGroup        string `i18n:"hint='Shown beside a workspace of groups in the switcher.'"`
	OfSystem       string `i18n:"hint='Shown beside a workspace of the application (of every user) in the switcher.'"`
}

var Messages_en_US = &Messages{
	ModuleDescription: "The workspaces: views of the admin, each with the items of the menu it shows.",

	Workspace:        "Workspace",
	Workspaces:       "Workspaces",
	Workspace_Desc:   "Views of the admin for groups of users: the items of the menu each shows, how the menu opens, where it begins.",
	MyWorkspace:      "My workspace",
	MyWorkspaces:     "My workspaces",
	MyWorkspace_Desc: "Your views of the admin: the items of the menu each shows, how the menu opens, where it begins.",

	WorkspaceName:         "Name",
	WorkspaceIcon:         "Icon",
	WorkspaceMenu:         "Menu when opened",
	WorkspaceHome:         "Home",
	WorkspaceItems:        "Items of the menu",
	WorkspaceItems_Desc:   "What it shows of the menu (of what each user may see): a group checked whole — what is created in it later too.",
	WorkspaceGroups:       "Groups",
	WorkspaceDefaultFor:   "Default of its groups",
	WorkspaceSlug:         "Address",
	WorkspacePosition:     "Position",
	MyWorkspaceName:       "Name",
	MyWorkspaceIcon:       "Icon",
	MyWorkspaceMenu:       "Menu when opened",
	MyWorkspaceHome:       "Home",
	MyWorkspaceItems:      "Items of the menu",
	MyWorkspaceItems_Desc: "What it shows of the menu (of what you may see): a group checked whole — what is created in it later too.",
	MyWorkspaceSlug:       "Address",
	MyWorkspacePosition:   "Position",

	MenuAsBrowser: "As the browser keeps it",
	MenuVisible:   "Visible",
	MenuHidden:    "Hidden",
	MenuRail:      "Icons only",
	HomeFirst:     "The panel",

	Admin:        "Administration",
	SetDefault:   "Set as default…",
	EditThis:     "Edit this workspace",
	NewWorkspace: "New workspace…",
	Manage:       "Manage workspaces",
	Switch:       "Workspace",

	DefaultsTitle:  "Where {name} opens",
	DefaultsHint:   "Opening the admin (its home), on:",
	DeviceAny:      "Any device",
	DevicePhone:    "The phone",
	DeviceTablet:   "The tablet",
	DeviceComputer: "The computer",
	ThisBrowser:    "This browser",
	Save:           "Save",
	Cancel:         "Cancel",
	DefaultsSaved:  "Defaults saved",
	DefaultMark:    "default",
	OfGroup:        "group",
	OfSystem:       "system",
}

var Messages_pt_BR = &Messages{
	ModuleDescription: "Os espaços de trabalho: visões do admin, cada uma com os itens do menu que mostra.",

	Workspace:        "Espaço de trabalho",
	Workspaces:       "Espaços de trabalho",
	Workspace_Desc:   "Visões do admin para grupos de usuários: os itens do menu que cada uma mostra, como o menu abre, onde começa.",
	MyWorkspace:      "Meu espaço",
	MyWorkspaces:     "Meus espaços",
	MyWorkspace_Desc: "Suas visões do admin: os itens do menu que cada uma mostra, como o menu abre, onde começa.",

	WorkspaceName:         "Nome",
	WorkspaceIcon:         "Ícone",
	WorkspaceMenu:         "Menu ao abrir",
	WorkspaceHome:         "Página inicial",
	WorkspaceItems:        "Itens do menu",
	WorkspaceItems_Desc:   "O que ele mostra do menu (do que cada usuário pode ver): um grupo marcado inteiro — o que for criado nele depois também.",
	WorkspaceGroups:       "Grupos",
	WorkspaceDefaultFor:   "Padrão dos seus grupos",
	WorkspaceSlug:         "Endereço",
	WorkspacePosition:     "Posição",
	MyWorkspaceName:       "Nome",
	MyWorkspaceIcon:       "Ícone",
	MyWorkspaceMenu:       "Menu ao abrir",
	MyWorkspaceHome:       "Página inicial",
	MyWorkspaceItems:      "Itens do menu",
	MyWorkspaceItems_Desc: "O que ele mostra do menu (do que você pode ver): um grupo marcado inteiro — o que for criado nele depois também.",
	MyWorkspaceSlug:       "Endereço",
	MyWorkspacePosition:   "Posição",

	MenuAsBrowser: "Como o navegador guarda",
	MenuVisible:   "Visível",
	MenuHidden:    "Oculto",
	MenuRail:      "Só ícones",
	HomeFirst:     "O painel",

	Admin:        "Administração",
	SetDefault:   "Definir como padrão…",
	EditThis:     "Editar este espaço",
	NewWorkspace: "Novo espaço…",
	Manage:       "Gerenciar espaços",
	Switch:       "Espaço de trabalho",

	DefaultsTitle:  "Onde {name} abre",
	DefaultsHint:   "Ao abrir o admin (o início dele), em:",
	DeviceAny:      "Qualquer dispositivo",
	DevicePhone:    "No celular",
	DeviceTablet:   "No tablet",
	DeviceComputer: "No computador",
	ThisBrowser:    "Neste navegador",
	Save:           "Salvar",
	Cancel:         "Cancelar",
	DefaultsSaved:  "Padrões salvos",
	DefaultMark:    "padrão",
	OfGroup:        "grupo",
	OfSystem:       "sistema",
}
