// Package tui é a base da Interface de Terminal (Text User Interface) do ForgeCode,
// construída com Bubble Tea.
//
// Nesta primeira versão, o pacote apenas declara a estrutura base do modelo
// Bubble Tea e a função de inicialização. Telas específicas (ex: gerenciador de
// plugins, visualizador de doctor) serão adicionadas em versões futuras.
//
// Bubble Tea segue o padrão The Elm Architecture:
//   - Model: representa o estado atual da interface.
//   - Update: função que recebe mensagens e retorna um novo modelo e possíveis comandos.
//   - View: função que renderiza o modelo como texto para o terminal.
//
// Referência: https://github.com/charmbracelet/bubbletea
package tui

import (
	tea "github.com/charmbracelet/bubbletea"
)

// Model é a estrutura base da interface TUI do ForgeCode.
// Armazena o estado atual que será renderizado na tela.
type Model struct {
	// Quit indica que a aplicação TUI deve ser encerrada.
	Quit bool
	// Content é o texto principal a ser exibido na view.
	Content string
}

// NewModel cria um novo modelo TUI com valores iniciais.
func NewModel() Model {
	return Model{
		Quit:    false,
		Content: "Bem-vindo ao ForgeCode",
	}
}

// Init é o comando inicial do Bubble Tea. Retorna nil pois não há comandos
// de inicialização assíncrona nesta versão.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update processa mensagens do Bubble Tea e retorna um novo modelo.
//
// Nesta versão, apenas a tecla 'q' ou 'Esc' encerra a aplicação.
// Qualquer outra tecla é ignorada.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "esc", "ctrl+c":
			m.Quit = true
			return m, tea.Quit
		}
	}
	return m, nil
}

// View renderiza o modelo como uma string para exibição no terminal.
func (m Model) View() string {
	if m.Quit {
		return "Até logo!\n"
	}
	return m.Content + "\n(pressione 'q' para sair)\n"
}
