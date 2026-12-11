package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestNewModel(t *testing.T) {
	m := NewModel()
	if m.Quit {
		t.Error("modelo novo não deve estar em estado de quit")
	}
	if m.Content == "" {
		t.Error("content não deve estar vazio")
	}
}

func TestUpdateQuitKeys(t *testing.T) {
	m := NewModel()

	tests := []tea.KeyMsg{
		{Type: tea.KeyRunes, Runes: []rune{'q'}},
		{Type: tea.KeyEsc},
		{Type: tea.KeyCtrlC},
	}

	for _, msg := range tests {
		model, _ := m.Update(msg)
		if model.(Model).Quit != true {
			t.Errorf("tecla %v deve definir Quit=true", msg.String())
		}
	}
}

func TestUpdateOtherKeysIgnore(t *testing.T) {
	m := NewModel()
	msg := tea.KeyMsg{Type: tea.KeyEnter}
	model, _ := m.Update(msg)
	if model.(Model).Quit {
		t.Error("tecla 'enter' não deve definir Quit=true")
	}
}

func TestView(t *testing.T) {
	m := NewModel()
	v := m.View()
	if !strings.Contains(v, m.Content) {
		t.Error("View deve conter o Content do modelo")
	}
	if !strings.Contains(v, "q") {
		t.Error("View deve informar a tecla de saída")
	}
}
