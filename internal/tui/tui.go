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
	tea "github.com/charmbracelet/bubbletea"
)

// Run inicia o programa Bubble Tea com o modelo padrão.
// Esta função bloqueia até que a aplicação seja encerrada.
func Run() error {
	model := NewModel()
	program := tea.NewProgram(model, tea.WithAltScreen())
	_, err := program.Run()
	return err
}
