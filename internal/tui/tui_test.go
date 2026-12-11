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
	if m.Screen != ScreenDashboard {
		t.Error("tela inicial deve ser ScreenDashboard")
	}
	if m.AppName() != "ForgeCode" {
		t.Errorf("nome esperado 'ForgeCode', obteve %q", m.AppName())
	}
	if m.Version() == "" {
		t.Error("versão não deve estar vazia")
	}
	if m.OS() == "" {
		t.Error("SO não deve estar vazio")
	}
	if m.Arch() == "" {
		t.Error("arquitetura não deve estar vazia")
	}
	if len(m.Items) == 0 {
		t.Error("deve haver itens no dashboard")
	}
	if len(m.DoctorTools) == 0 {
		t.Error("deve haver ferramentas verificadas")
	}
}

func TestUpdateQuitKeys(t *testing.T) {
	m := NewModel()

	tests := []tea.KeyMsg{
		{Type: tea.KeyRunes, Runes: []rune{'q'}},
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
		t.Error("tecla 'enter' no dashboard não deve definir Quit=true")
	}
}

func TestView(t *testing.T) {
	m := NewModel()
	v := m.View()
	if !strings.Contains(v, "ForgeCode") {
		t.Error("View deve conter o nome da aplicação")
	}
	if !strings.Contains(v, m.OS()) {
		t.Error("View deve conter o SO")
	}
	if !strings.Contains(v, m.Arch()) {
		t.Error("View deve conter a arquitetura")
	}
}

func TestNavigationDownUp(t *testing.T) {
	m := NewModel()
	initial := m.Selected

	m.MoveSelectedDown()
	if m.Selected <= initial {
		t.Error("MoveSelectedDown deve aumentar o índice selecionado")
	}

	m.MoveSelectedUp()
	if m.Selected != initial {
		t.Error("MoveSelectedUp deve retornar ao índice anterior")
	}
}

func TestSelectionBounds(t *testing.T) {
	m := NewModel()
	m.Selected = -1
	m.EnsureSelectedInBounds()
	if m.Selected != 0 {
		t.Error("índice negativo deve ser corrigido para 0")
	}

	m.Selected = 1000
	m.EnsureSelectedInBounds()
	if m.Selected != len(m.Items)-1 {
		t.Error("índice acima do limite deve ser corrigido para o último item")
	}
}

func TestSearchFilter(t *testing.T) {
	m := NewModel()
	results := m.FilterItems("doctor")
	if len(results) == 0 {
		t.Error("pesquisa por 'doctor' deve retornar resultados")
	}
	found := false
	for _, r := range results {
		if r.Title == "Environment Doctor" {
			found = true
		}
	}
	if !found {
		t.Error("resultado esperado 'Environment Doctor'")
	}

	results = m.FilterItems("xyz-nada-12345")
	if len(results) != 0 {
		t.Error("pesquisa por termo inexistente deve retornar vazio")
	}
}

func TestDashboardItemSelection(t *testing.T) {
	m := NewModel()
	// Seleciona o primeiro item disponível com Screen definido
	m.Selected = 0
	item := m.CurrentItem()
	if item.Title == "" {
		t.Error("item atual não deve estar vazio")
	}
}

func TestStatusMessage(t *testing.T) {
	m := NewModel()
	m.SetStatus("teste de sucesso", "success")
	if m.StatusMessage != "teste de sucesso" {
		t.Error("StatusMessage deve ser atualizado")
	}
	if m.StatusType != "success" {
		t.Error("StatusType deve ser atualizado")
	}
	m.ClearStatus()
	if m.StatusMessage != "" {
		t.Error("ClearStatus deve limpar StatusMessage")
	}
}

func TestPluginCount(t *testing.T) {
	m := NewModel()
	count := m.PluginCount()
	if count < 0 {
		t.Error("PluginCount não deve ser negativo")
	}
}

func TestToolsCount(t *testing.T) {
	m := NewModel()
	available := m.AvailableToolsCount()
	total := m.TotalToolsCount()
	if available > total {
		t.Error("disponíveis não pode exceder o total")
	}
	if total == 0 {
		t.Error("total de ferramentas não deve ser zero")
	}
}

func TestIsSmallTerminal(t *testing.T) {
	m := NewModel()
	m.Width = 10
	m.Height = 10
	if !m.IsSmallTerminal() {
		t.Error("terminal 10x10 deve ser considerado pequeno")
	}

	m.Width = 100
	m.Height = 40
	if m.IsSmallTerminal() {
		t.Error("terminal 100x40 não deve ser considerado pequeno")
	}
}
