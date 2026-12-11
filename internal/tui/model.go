// Package tui implementa a Interface de Terminal (TUI) do ForgeCode,
// construída com Bubble Tea e componentes do ecossistema Charm.
//
// Esta é a reformulação 0.2 da TUI: um Developer Dashboard moderno,
// interativo e com identidade visual própria.
//
// Bubble Tea segue o padrão The Elm Architecture:
//   - Model: representa o estado atual da interface.
//   - Update: recebe mensagens e retorna um novo modelo e comandos.
//   - View: renderiza o modelo como texto para o terminal.
//
// Referência: https://github.com/charmbracelet/bubbletea
package tui

import (
	"forgecode/internal/core"
	"forgecode/internal/doctor"
	"forgecode/internal/plugins"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Screen identifica qual tela está ativa no dashboard.
type Screen int

// Telas disponíveis no dashboard.
const (
	// ScreenDashboard é a tela principal com categorias de funcionalidades.
	ScreenDashboard Screen = iota
	// ScreenSearch exibe o campo de pesquisa e resultados filtrados.
	ScreenSearch
	// ScreenDoctor mostra o status das ferramentas do sistema.
	ScreenDoctor
	// ScreenPlugins mostra a lista de plugins instalados.
	ScreenPlugins
	// ScreenAbout exibe informações sobre o ForgeCode.
	ScreenAbout
)

// Item representa um item de menu no dashboard.
type Item struct {
	// Title é o nome exibido ao usuário.
	Title string
	// Description é um texto curto abaixo do título.
	Description string
	// Category é a categoria à qual o item pertence.
	Category string
	// Available indica se a funcionalidade está implementada.
	Available bool
	// Screen é a tela para onde navegar ao selecionar (se houver).
	Screen Screen
}

// Model é a estrutura central da interface TUI.
// Armazena todo o estado necessário para renderizar e atualizar o dashboard.
type Model struct {
	// Quit indica que a aplicação deve ser encerrada.
	Quit bool
	// Screen é a tela atualmente ativa.
	Screen Screen
	// Items é a lista de itens de menu do dashboard.
	Items []Item
	// Selected é o índice do item atualmente selecionado.
	Selected int
	// SearchInput é o componente de entrada de texto para pesquisa.
	SearchInput textinput.Model
	// SearchQuery é o texto digitado na pesquisa.
	SearchQuery string
	// SearchResults são os itens que correspondem à pesquisa.
	SearchResults []Item
	// DoctorTools contém o status das ferramentas do sistema.
	DoctorTools map[string]doctor.Tool
	// Plugins contém os plugins instalados.
	Plugins []plugins.Plugin
	// StatusMessage é uma mensagem temporária (sucesso/erro/info).
	StatusMessage string
	// StatusType indica o tipo da mensagem: "success", "error", "info".
	StatusType string
	// Width e Height são as dimensões do terminal.
	Width, Height int
	// coreApp é a instância central do ForgeCode (regras de negócio).
	coreApp *core.ForgeCode
}

// NewModel cria um novo modelo TUI com valores iniciais.
// Integra com core, doctor e plugins para preencher o estado inicial.
func NewModel() Model {
	coreApp := core.New()

	// Carrega status das ferramentas do sistema (executado uma vez no início).
	doctorTools := doctor.CheckAll()

	// Carrega plugins locais (executado uma vez no início).
	pluginManager := plugins.NewManager(".forgecode/plugins")
	pluginsList, _ := pluginManager.List()

	model := Model{
		Quit:          false,
		Screen:        ScreenDashboard,
		Selected:      0,
		DoctorTools:   doctorTools,
		Plugins:       pluginsList,
		coreApp:       coreApp,
		SearchInput:   textinput.New(),
		SearchQuery:   "",
		StatusMessage: "",
		StatusType:    "info",
	}

	// Configura o campo de pesquisa.
	model.SearchInput.Placeholder = "Pesquisar comandos e funcionalidades..."
	model.SearchInput.Prompt = "/"
	model.SearchInput.Focus()

	// Define os itens do dashboard com suas categorias.
	// Itens não implementados são marcados como Available=false.
	model.Items = []Item{
		// WORKSPACE
		{Title: "Project Generator", Description: "Criar estrutura inicial de um projeto", Category: "WORKSPACE", Available: true, Screen: 0},
		{Title: "Project Manager", Description: "Gerenciar projetos existentes", Category: "WORKSPACE", Available: false},
		// DEVELOPMENT
		{Title: "Environment Doctor", Description: "Verificar ferramentas instaladas no sistema", Category: "DEVELOPMENT", Available: true, Screen: ScreenDoctor},
		{Title: "Developer Tools", Description: "Ferramentas de desenvolvedor", Category: "DEVELOPMENT", Available: false},
		{Title: "Automation Center", Description: "Engine de automação de tarefas", Category: "DEVELOPMENT", Available: false},
		// ECOSYSTEM
		{Title: "Plugin Manager", Description: "Gerenciar plugins instalados", Category: "ECOSYSTEM", Available: true, Screen: ScreenPlugins},
		{Title: "Community Plugins", Description: "Explorar plugins da comunidade", Category: "ECOSYSTEM", Available: false},
		// SYSTEM
		{Title: "Settings", Description: "Configurações do ForgeCode", Category: "SYSTEM", Available: false},
		{Title: "About ForgeCode", Description: "Informações sobre a aplicação", Category: "SYSTEM", Available: true, Screen: ScreenAbout},
	}

	return model
}

// Init é o comando inicial do Bubble Tea.
func (m Model) Init() tea.Cmd {
	return textinput.Blink
}

// AppName retorna o nome da aplicação.
func (m Model) AppName() string {
	return "ForgeCode"
}

// Version retorna a versão atual.
func (m Model) Version() string {
	return m.coreApp.Version
}

// OS returns the operating system.
func (m Model) OS() string {
	return m.coreApp.Platform.OS
}

// Arch returns the processor architecture.
func (m Model) Arch() string {
	return m.coreApp.Platform.Arch
}

// PluginCount retorna a quantidade de plugins instalados.
func (m Model) PluginCount() int {
	count := 0
	for _, p := range m.Plugins {
		if p.Loaded {
			count++
		}
	}
	return count
}

// AvailableToolsCount retorna quantas ferramentas estão disponíveis.
func (m Model) AvailableToolsCount() int {
	count := 0
	for _, t := range m.DoctorTools {
		if t.Available {
			count++
		}
	}
	return count
}

// TotalToolsCount retorna o total de ferramentas verificadas.
func (m Model) TotalToolsCount() int {
	return len(m.DoctorTools)
}

// CurrentItem retorna o item atualmente selecionado.
func (m Model) CurrentItem() Item {
	if len(m.Items) == 0 {
		return Item{}
	}
	selected := m.Selected
	if selected >= len(m.Items) {
		selected = len(m.Items) - 1
	}
	return m.Items[selected]
}

// Categories retorna as categorias únicas presentes nos itens.
func (m Model) Categories() []string {
	seen := make(map[string]bool)
	var categories []string
	for _, item := range m.Items {
		if !seen[item.Category] {
			seen[item.Category] = true
			categories = append(categories, item.Category)
		}
	}
	return categories
}

// ItemsInCategory retorna os itens de uma categoria específica.
func (m Model) ItemsInCategory(category string) []Item {
	var result []Item
	for _, item := range m.Items {
		if item.Category == category {
			result = append(result, item)
		}
	}
	return result
}

// EnsureSelectedInBounds ajusta o índice selecionado para ficar dentro dos limites.
func (m *Model) EnsureSelectedInBounds() {
	if len(m.Items) == 0 {
		m.Selected = 0
		return
	}
	if m.Selected < 0 {
		m.Selected = 0
	}
	if m.Selected >= len(m.Items) {
		m.Selected = len(m.Items) - 1
	}
}

// MoveSelectedDown move a seleção para o próximo item.
func (m *Model) MoveSelectedDown() {
	m.Selected++
	m.EnsureSelectedInBounds()
}

// MoveSelectedUp move a seleção para o item anterior.
func (m *Model) MoveSelectedUp() {
	m.Selected--
	m.EnsureSelectedInBounds()
}

// SetStatus define uma mensagem temporária de status.
func (m *Model) SetStatus(message, statusType string) {
	m.StatusMessage = message
	m.StatusType = statusType
}

// ClearStatus remove a mensagem de status.
func (m *Model) ClearStatus() {
	m.StatusMessage = ""
	m.StatusType = ""
}

// FilterItems filtra os itens com base na consulta de pesquisa.
func (m Model) FilterItems(query string) []Item {
	if query == "" {
		return m.Items
	}
	var results []Item
	for _, item := range m.Items {
		if containsIgnoreCase(item.Title, query) ||
			containsIgnoreCase(item.Description, query) ||
			containsIgnoreCase(item.Category, query) {
			results = append(results, item)
		}
	}
	return results
}

// containsIgnoreCase verifica se s contém substr, ignorando maiúsculas/minúsculas.
func containsIgnoreCase(s, substr string) bool {
	return containsLower(toLower(s), toLower(substr))
}

func toLower(s string) string {
	var result string
	for _, r := range s {
		if r >= 'A' && r <= 'Z' {
			result += string(r + 32)
		} else {
			result += string(r)
		}
	}
	return result
}

func containsLower(s, substr string) bool {
	if len(substr) == 0 {
		return true
	}
	if len(s) < len(substr) {
		return false
	}
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// TerminalSize retorna as dimensões atuais do terminal.
func (m Model) TerminalSize() (int, int) {
	return m.Width, m.Height
}

// IsSmallTerminal retorna true se o terminal for muito pequeno para o dashboard completo.
func (m Model) IsSmallTerminal() bool {
	return m.Width < 60 || m.Height < 20
}

// String retorna uma representação em string do estado atual do modelo,
// útil para depuração e testes.
func (m Model) String() string {
	return lipgloss.JoinVertical(lipgloss.Left,
		"Model{",
		"  Screen: "+string(rune(m.Screen)),
		"  Selected: "+string(rune(m.Selected)),
		"  Query: "+m.SearchQuery,
		"  Quit: "+fmtBool(m.Quit),
		"}",
	)
}

func fmtBool(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

// Compile-time checks for interfaces used.
var _ = textinput.New()
