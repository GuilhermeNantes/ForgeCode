// Package styles define o sistema visual do ForgeCode.
//
// Centraliza as cores e estilos reutilizáveis em um único local,
// evitando códigos ANSI espalhados pelo projeto. Toda identidade
// visual (cores, bordas, tipografia, layout) é definida aqui.
//
// Paleta temática de forja/mineração/construção:
//   - Primary:   #D97706 (laranja) — elementos principais, títulos
//   - Accent:    #F59E0B (âmbar)   — destaques, acentos
//   - Surface:   #334155           — painéis, cards, superfícies
//   - Secondary: #64748B           — texto secundário, bordas sutis
//   - Success:   #22C55E           — sucesso, confirmações
//   - Error:     #EF4444           — erros, alertas críticos
package styles

import (
	"github.com/charmbracelet/lipgloss"
)

// Cores da paleta ForgeCode (versão 0.3).
const (
	PrimaryColor   = "#D97706" // laranja — forja, calor, metal
	AccentColor    = "#F59E0B" // âmbar — destaque, faísca
	SurfaceColor   = "#334155" // cinza-azulado escuro — superfície de trabalho
	SecondaryColor = "#64748B" // cinza-azulado médio — texto secundário
	SuccessColor   = "#22C55E" // verde — sucesso, ferramenta disponível
	ErrorColor     = "#EF4444" // vermelho — erro, indisponível

	// Cores adaptáveis ao terminal
	BackgroundColor = "0"  // preto do terminal (padrão)
	TextColor       = "15" // branco brilhante
	MutedColor      = "8"  // cinza
)

// SupportsColorReport indica se o terminal suporta cores.
// Pode ser consultado antes de aplicar estilos coloridos.
var SupportsColorReport = true

// Espaçamentos padrão.
const (
	PaddingHorizontal = 2
	PaddingVertical   = 1
	Gap               = 1
)

// Estilos reutilizáveis. Cada estilo é configurado uma única vez.

// TitleStyle é usado para o nome da aplicação (FORGECODE).
var TitleStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color(PrimaryColor)).
	Bold(true).
	MarginLeft(PaddingHorizontal)

// SubtitleStyle é usado para versão e informações do sistema.
var SubtitleStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color(AccentColor)).
	MarginLeft(PaddingHorizontal)

// CategoryStyle é usado para títulos de categorias no dashboard.
var CategoryStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color(PrimaryColor)).
	Bold(true).
	MarginLeft(PaddingHorizontal).
	MarginTop(1)

// ItemStyle é o estilo padrão para itens de lista.
var ItemStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color(TextColor)).
	PaddingLeft(PaddingHorizontal)

// SelectedItemStyle é usado para o item atualmente selecionado.
var SelectedItemStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color(PrimaryColor)).
	Bold(true).
	PaddingLeft(PaddingHorizontal-1).
	Border(lipgloss.RoundedBorder(), false, false, false, true).
	BorderForeground(lipgloss.Color(PrimaryColor))

// UnavailableStyle é usado para itens ainda não implementados.
var UnavailableStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color(AccentColor)).
	Italic(true).
	PaddingLeft(PaddingHorizontal)

// HeaderStyle estiliza o cabeçalho superior.
var HeaderStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color(TextColor)).
	Background(lipgloss.Color(BackgroundColor)).
	Padding(PaddingVertical, PaddingHorizontal).
	Width(80)

// FooterStyle estiliza o rodapé com atalhos.
var FooterStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color(SecondaryColor)).
	Background(lipgloss.Color(BackgroundColor)).
	Padding(PaddingVertical, PaddingHorizontal).
	Width(80)

// BorderStyle define a borda usada em cards e painéis.
var BorderStyle = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	BorderForeground(lipgloss.Color(SecondaryColor)).
	Padding(1, 2)

// SuccessStyle é usado para mensagens de sucesso.
var SuccessStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color(SuccessColor)).
	Bold(true).
	PaddingLeft(PaddingHorizontal)

// ErrorStyle é usado para mensagens de erro.
var ErrorStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color(ErrorColor)).
	Bold(true).
	PaddingLeft(PaddingHorizontal)

// MutedStyle é usado para texto secundário e informações sutis.
var MutedStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color(MutedColor)).
	PaddingLeft(PaddingHorizontal)

// WarningStyle é usado para avisos e itens indisponíveis.
var WarningStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color(AccentColor)).
	Bold(true).
	PaddingLeft(PaddingHorizontal)

// SearchStyle estiliza o campo de pesquisa.
var SearchStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color(TextColor)).
	Background(lipgloss.Color(SurfaceColor)).
	PaddingLeft(PaddingHorizontal).
	Border(lipgloss.RoundedBorder()).
	BorderForeground(lipgloss.Color(PrimaryColor))

// PanelStyle estiliza painéis de informações.
var PanelStyle = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	BorderForeground(lipgloss.Color(PrimaryColor)).
	Padding(1, 2)

// RenderHeader renderiza o cabeçalho com nome, versão, SO e arquitetura.
func RenderHeader(appName, version, os, arch string) string {
	title := TitleStyle.Render(appName)
	subtitle := SubtitleStyle.Render(version + "  |  " + os + "/" + arch)
	return lipgloss.JoinVertical(lipgloss.Left, title, subtitle)
}

// RenderFooter renderiza o rodapé com atalhos de teclado.
func Footer() string {
	return FooterStyle.Render(
		"↑/↓ navegar  •  Enter selecionar  •  / pesquisar  •  Esc voltar  •  Q sair",
	)
}

// RenderMascot renderiza o mascote ASCII do ForgeCode.
// O mascote temática de forja/mineração ocupa pouco espaço vertical.
func RenderMascot() string {
	mascot := `
   ___           ___           ___
  /  /\         /  /\         /  /\
 /  / /        /  / /        /  / /
/  / /__      /  / /__      /  / /__
\  \/  /      \  \/  /      \  \/  /
 \  / /        \  / /        \  / /
  \/_/          \/_/          \/_/
`
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color(PrimaryColor)).
		Bold(true).
		Render(mascot)
}

// RenderLogo renderiza a apresentação completa: mascote, nome, versão,
// descrição e mensagem de boas-vindas.
func RenderLogo(appName, version string) string {
	mascot := RenderMascot()
	name := TitleStyle.Render(appName)
	ver := SubtitleStyle.Render("v" + version)
	desc := MutedStyle.Render("Modular Developer Toolkit — ferramentas para desenvolvedores")
	welcome := SuccessStyle.Render("Bem-vindo ao ForgeCode")

	return lipgloss.JoinVertical(lipgloss.Left, mascot, name, ver, desc, welcome)
}
