package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestNewModel(t *testing.T) {
	m := NewModel()
	if m.Etapa != EtapaNome {
		t.Errorf("etapa inicial deve ser EtapaNome, obteve %v", m.Etapa)
	}
	if len(m.Templates) == 0 {
		t.Error("deve haver templates disponíveis")
	}
	if !m.NomeInput.Focused() {
		t.Error("campo de nome deve estar focado inicialmente")
	}
	if m.Quit {
		t.Error("modelo novo não deve estar em estado de quit")
	}
	if m.Cancelado {
		t.Error("modelo novo não deve estar cancelado")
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

func TestUpdateEscapeCancela(t *testing.T) {
	m := NewModel()
	model, _ := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if model.(Model).Cancelado != true {
		t.Error("Escape deve definir Cancelado=true")
	}
	if model.(Model).Quit != true {
		t.Error("Escape deve definir Quit=true")
	}
}

func TestUpdateNomeValidoAvançaEtapa(t *testing.T) {
	m := NewModel()
	m.NomeInput.SetValue("meu-projeto")
	model, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if model.(Model).Etapa != EtapaLinguagem {
		t.Errorf("nome válido deve avançar para EtapaLinguagem, obteve %v", model.(Model).Etapa)
	}
}

func TestUpdateNomeInvalidoNãoAvança(t *testing.T) {
	m := NewModel()
	m.NomeInput.SetValue("")
	model, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if model.(Model).Etapa != EtapaNome {
		t.Error("nome inválido não deve avançar de etapa")
	}
	if model.(Model).Tipo != "error" {
		t.Error("nome inválido deve gerar erro")
	}
}

func TestNavegacaoLinguagem(t *testing.T) {
	m := NewModel()
	m.Etapa = EtapaLinguagem
	total := len(m.Templates)

	// Vai para baixo.
	model, _ := m.Update(tea.KeyMsg{Type: tea.KeyDown})
	if model.(Model).TemplateSelecionado != 1 {
		t.Errorf("down deve selecionar índice 1, obteve %d", model.(Model).TemplateSelecionado)
	}

	// Vai para cima de volta.
	next, _ := model.(Model).Update(tea.KeyMsg{Type: tea.KeyUp})
	model = next
	if model.(Model).TemplateSelecionado != 0 {
		t.Errorf("up deve selecionar índice 0, obteve %d", model.(Model).TemplateSelecionado)
	}

	// Último índice.
	next, _ = model.(Model).Update(tea.KeyMsg{Type: tea.KeyDown})
	model = next
	next, _ = model.(Model).Update(tea.KeyMsg{Type: tea.KeyDown})
	model = next
	next, _ = model.(Model).Update(tea.KeyMsg{Type: tea.KeyDown})
	model = next
	if model.(Model).TemplateSelecionado != total-1 {
		t.Errorf("down deve parar no último índice %d, obteve %d", total-1, model.(Model).TemplateSelecionado)
	}
}

func TestSimNaoSelecao(t *testing.T) {
	m := NewModel()
	m.Etapa = EtapaGit
	m.Git = Nao

	// Escolhe Sim.
	model, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'l'}})
	if model.(Model).Git != Sim {
		t.Error("→ deve selecionar Sim")
	}

	// Escolhe Não.
	next, _ := model.(Model).Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'h'}})
	model = next
	if model.(Model).Git != Nao {
		t.Error("← deve selecionar Não")
	}
}

func TestSimNaoEnterAvança(t *testing.T) {
	m := NewModel()
	m.Etapa = EtapaGit
	m.Git = Sim

	model, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if model.(Model).Etapa != EtapaReadme {
		t.Errorf("Enter deve avançar para EtapaReadme, obteve %v", model.(Model).Etapa)
	}
}

func TestResumoConfirmacaoNaoCria(t *testing.T) {
	m := NewModel()
	m.Etapa = EtapaResumo
	m.Confirmar = Nao
	m.NomeInput.SetValue("meu-projeto")

	model, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if model.(Model).Etapa != EtapaResumo {
		t.Error("sem confirmação, não deve criar")
	}
	if model.(Model).Tipo != "error" {
		t.Error("deve gerar erro quando não confirmado")
	}
}

func TestResumoConfirmacaoSimAvançaCriacao(t *testing.T) {
	m := NewModel()
	m.Etapa = EtapaResumo
	m.Confirmar = Sim
	m.NomeInput.SetValue("meu-projeto")
	m.TemplateSelecionado = 1 // go

	model, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if model.(Model).Etapa != EtapaCriacao {
		t.Errorf("com confirmação, deve avançar para EtapaCriacao, obteve %v", model.(Model).Etapa)
	}
	if cmd == nil {
		t.Error("deve retornar um comando de criação")
	}
}

func TestEtapaCriacaoSpinner(t *testing.T) {
	m := NewModel()
	m.Etapa = EtapaCriacao

	// O spinner deve ter frames definidos.
	if len(m.Spinner.Spinner.Frames) == 0 {
		t.Error("spinner deve ter frames definidos na etapa de criação")
	}

	// Uma atualização na etapa de criação não deve retornar erro.
	model, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	_ = model
}

func TestViewRenderizaSemPanico(t *testing.T) {
	m := NewModel()
	// Todas as etapas devem renderizar sem panico.
	etapas := []Etapa{EtapaNome, EtapaLinguagem, EtapaGit, EtapaReadme, EtapaCI, EtapaResumo, EtapaCriacao, EtapaConcluida, EtapaErro}
	for _, e := range etapas {
		m.Etapa = e
		m.View() // não deve panicar
	}
}
