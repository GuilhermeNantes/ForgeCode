// Package tui implementa a Interface de Terminal (TUI) do ForgeCode.
//
// Este arquivo contém a função Update, que processa mensagens do Bubble Tea
// e retorna um novo modelo e possíveis comandos. Segue o padrão
// Model-Update-View (The Elm Architecture).
package tui

import (
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

// Update processa mensagens do Bubble Tea e retorna um novo modelo.
//
// Esta é a função central de atualização da interface. Ela lida com:
//   - Navegação por teclado (setas, Enter, Esc, Q, Ctrl+C)
//   - Pesquisa interativa (atalho /, digitação em tempo real)
//   - Seleção de funcionalidades
//   - Transições entre telas
//   - Redimensionamento de terminal
//
// A função é pura em relação ao modelo: não modifica o modelo original,
// mas retorna uma cópia atualizada.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	// Mensagem de tecla pressionada.
	case tea.KeyMsg:
		return m.handleKeyMsg(msg)

	// Mensagem de redimensionamento de terminal.
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		return m, nil
	}

	var cmd tea.Cmd
	m.SearchInput, cmd = m.SearchInput.Update(msg)
	m.SearchQuery = m.SearchInput.Value()

	if m.Screen == ScreenSearch {
		m.SearchResults = m.FilterItems(m.SearchQuery)
	}

	return m, cmd
}

// handleKeyMsg processa mensagens de tecla com base na tela ativa.
func (m Model) handleKeyMsg(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	// Teclas globais (funcionam em qualquer tela).
	switch key {
	case "q", "ctrl+c":
		m.Quit = true
		return m, tea.Quit
	}

	switch m.Screen {
	case ScreenDashboard:
		return m.handleDashboardKeys(key)
	case ScreenSearch:
		return m.handleSearchKeys(key)
	case ScreenDoctor:
		return m.handleDoctorKeys(key)
	case ScreenPlugins:
		return m.handlePluginsKeys(key)
	case ScreenAbout:
		return m.handleAboutKeys(key)
	}

	return m, nil
}

// handleDashboardKeys processa teclas na tela do dashboard.
func (m Model) handleDashboardKeys(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "enter":
		item := m.CurrentItem()
		if item.Screen != ScreenDashboard {
			m.Screen = item.Screen
			m.Selected = 0
		} else if item.Available {
			m.SetStatusPtr("Funcionalidade selecionada: "+item.Title, "info")
		} else {
			m.SetStatusPtr("Funcionalidade não implementada: "+item.Title, "error")
		}
		return m, nil

	case "/":
		// Abre a pesquisa.
		m.Screen = ScreenSearch
		m.SearchInput.Focus()
		m.SearchQuery = ""
		m.SearchResults = nil
		return m, textinput.Blink

	case "j", "down":
		m.MoveSelectedDownPtr()
		return m, nil

	case "k", "up":
		m.MoveSelectedUpPtr()
		return m, nil

	case "esc":
		m.ClearStatusPtr()
		return m, nil
	}

	return m, nil
}

// handleSearchKeys processa teclas na tela de pesquisa.
func (m Model) handleSearchKeys(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "enter":
		if len(m.SearchResults) > 0 && m.Selected < len(m.SearchResults) {
			item := m.SearchResults[m.Selected]
			if item.Screen != ScreenDashboard {
				m.Screen = item.Screen
				m.Selected = 0
			} else if item.Available {
				m.SetStatusPtr("Selecionado: "+item.Title, "info")
			} else {
				m.SetStatusPtr("Não implementado: "+item.Title, "error")
			}
		}
		m.Screen = ScreenDashboard
		m.ClearStatusPtr()
		return m, nil

	case "esc":
		// Volta para o dashboard sem selecionar nada.
		m.Screen = ScreenDashboard
		m.SearchInput.Reset()
		m.SearchQuery = ""
		m.SearchResults = nil
		m.ClearStatusPtr()
		return m, nil

	case "j", "down":
		if len(m.SearchResults) > 0 {
			m.Selected++
			if m.Selected >= len(m.SearchResults) {
				m.Selected = len(m.SearchResults) - 1
			}
		}
		return m, nil

	case "k", "up":
		if len(m.SearchResults) > 0 {
			m.Selected--
			if m.Selected < 0 {
				m.Selected = 0
			}
		}
		return m, nil
	}

	return m, nil
}

// handleDoctorKeys processa teclas na tela do doctor.
func (m Model) handleDoctorKeys(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc", "enter":
		m.Screen = ScreenDashboard
		m.Selected = 0
		m.ClearStatusPtr()
		return m, nil
	}
	return m, nil
}

// handlePluginsKeys processa teclas na tela de plugins.
func (m Model) handlePluginsKeys(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc", "enter":
		m.Screen = ScreenDashboard
		m.Selected = 0
		m.ClearStatusPtr()
		return m, nil
	}
	return m, nil
}

// handleAboutKeys processa teclas na tela sobre.
func (m Model) handleAboutKeys(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc", "enter":
		m.Screen = ScreenDashboard
		m.Selected = 0
		m.ClearStatusPtr()
		return m, nil
	}
	return m, nil
}

// SetStatusPtr define uma mensagem temporária de status (receiver ponteiro para persisti no modelo).
func (m *Model) SetStatusPtr(message, statusType string) {
	m.StatusMessage = message
	m.StatusType = statusType
}

// ClearStatusPtr remove a mensagem de status.
func (m *Model) ClearStatusPtr() {
	m.StatusMessage = ""
	m.StatusType = ""
}

// MoveSelectedDownPtr move a seleção para o próximo item.
func (m *Model) MoveSelectedDownPtr() {
	m.Selected++
	m.EnsureSelectedInBounds()
}

// MoveSelectedUpPtr move a seleção para o item anterior.
func (m *Model) MoveSelectedUpPtr() {
	m.Selected--
	m.EnsureSelectedInBounds()
}
