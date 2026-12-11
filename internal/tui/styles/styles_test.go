package styles

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestCoresDefinidas(t *testing.T) {
	if PrimaryColor != "#D97706" {
		t.Errorf("PrimaryColor esperado #D97706, obteve %s", PrimaryColor)
	}
	if AccentColor != "#F59E0B" {
		t.Errorf("AccentColor esperado #F59E0B, obteve %s", AccentColor)
	}
	if SuccessColor != "#22C55E" {
		t.Errorf("SuccessColor esperado #22C55E, obteve %s", SuccessColor)
	}
	if ErrorColor != "#EF4444" {
		t.Errorf("ErrorColor esperado #EF4444, obteve %s", ErrorColor)
	}
	if SurfaceColor != "#334155" {
		t.Errorf("SurfaceColor esperado #334155, obteve %s", SurfaceColor)
	}
	if SecondaryColor != "#64748B" {
		t.Errorf("SecondaryColor esperado #64748B, obteve %s", SecondaryColor)
	}
}

func TestRenderHeaderContemInformacoes(t *testing.T) {
	result := RenderHeader("ForgeCode", "v0.3.0", "linux", "amd64")
	if !strings.Contains(result, "ForgeCode") {
		t.Error("header deve conter o nome da aplicação")
	}
	if !strings.Contains(result, "v0.3.0") {
		t.Error("header deve conter a versão")
	}
	if !strings.Contains(result, "linux/amd64") {
		t.Error("header deve conter SO/arquitetura")
	}
}

func TestRenderMascotNaoVazio(t *testing.T) {
	result := RenderMascot()
	if result == "" {
		t.Error("mascote não deve estar vazio")
	}
}

func TestRenderLogoContemElementos(t *testing.T) {
	result := RenderLogo("ForgeCode", "0.3.0")
	if !strings.Contains(result, "ForgeCode") {
		t.Error("logo deve conter o nome")
	}
	if !strings.Contains(result, "v0.3.0") {
		t.Error("logo deve conter a versão")
	}
	if !strings.Contains(result, "Bem-vindo") {
		t.Error("logo deve conter mensagem de boas-vindas")
	}
}

func TestFooterNaoVazio(t *testing.T) {
	result := Footer()
	if result == "" {
		t.Error("footer não deve estar vazio")
	}
	if !strings.Contains(result, "Q sair") {
		t.Error("footer deve conter atalho de sair")
	}
}

func TestEstilosRenderizamSemPanico(t *testing.T) {
	// Cada estilo deve renderizar texto sem panico.
	estilos := []struct {
		nome   string
		estilo lipgloss.Style
	}{
		{"TitleStyle", TitleStyle},
		{"ItemStyle", ItemStyle},
		{"SuccessStyle", SuccessStyle},
		{"ErrorStyle", ErrorStyle},
	}
	for _, e := range estilos {
		if e.estilo.Render("teste") == "" {
			t.Errorf("%s.Render deve retornar texto não vazio", e.nome)
		}
	}
}
