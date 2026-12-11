// Package styles define o sistema visual do ForgeCode TUI
//
// Utiliza lipgloss para cores, bordas, tipografia e layout
// A paleta é minimalista e profissional, com contraste adequado
// e componentes consistentes entre telas.
package styles

import (
	"github.com/charmbracelet/lipgloss"
)

// Cores da paleta ForgeCode
// Essas cores foram escolhidas para oferecer boa legibilidade em
// terminais escuros e claros, com contraste suficiente para acessibilidade
const (
	// Cor primária: azul profundo, usada para títulos e elementos principais.
	PrimaryColor = "#7D56F4"
	// Cor secundária: cinza neutro para texto secundário e bordas sutis.
	SecondaryColor = "#8A8A8A"
	// Cor de destaque: verde para status positivo e sucesso.
	SuccessColor = "#0FBC84"
	// Cor de alerta: amarelo para itens planejados ou indisponíveis.
	WarningColor = "#F2B84C"
	// Cor de erro: vermelho para status negativo e falhas.
	ErrorColor = "#E5484D"
	// Cor de fundo: cinza muito escuro para painéis laterais.
	BackgroundColor = "#1E1E2E"
	// Cor de superfície: cinza ligeiramente mais claro para cards.
	SurfaceColor = "#2A2A3A"
	// Cor do texto principal.
	TextColor = "#FFFFFF"
	// Cor do texto secundário.
	MutedColor = "#A6A6A6"
)

// Espaçamentos padrão usados em todo o dashboard
const (
	PaddingHorizontal = 2
	PaddingVertical   = 1
	Gap               = 1
)

// Estilos reutilizáveis. Cada estilo é um lipgloss.Style configurado
// uma única vez e reutilizado na renderização para melhor desempenho

// TitleStyle é usado para o nome da aplicação no header
var TitleStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color(PrimaryColor)).
	Bold(true).
	MarginLeft(PaddingHorizontal)

// SubtitleStyle é usado para a versão e informações do sistema no header
var SubtitleStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color(MutedColor)).
	MarginLeft(PaddingHorizontal)

// CategoryStyle é usado para os títulos das categorias no dashboard
var CategoryStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color(PrimaryColor)).
	Bold(true).
	MarginLeft(PaddingHorizontal).
	MarginTop(1)

// ItemStyle é o estilo padrão para itens da lista de navegação
var ItemStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color(TextColor)).
	PaddingLeft(PaddingHorizontal)

// SelectedItemStyle é usado para o item atualmente selecionado
var SelectedItemStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color(PrimaryColor)).
	Bold(true).
	PaddingLeft(PaddingHorizontal-1).
	Border(lipgloss.RoundedBorder(), false, false, false, true).
	BorderForeground(lipgloss.Color(PrimaryColor))

// UnavailableStyle é usado para itens ainda não implementados
var UnavailableStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color(WarningColor)).
	Italic(true).
	PaddingLeft(PaddingHorizontal)

// HeaderStyle estiliza o cabeçalho superior do dashboard
var HeaderStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color(TextColor)).
	Background(lipgloss.Color(BackgroundColor)).
	Padding(PaddingVertical, PaddingHorizontal).
	Width(80)

// FooterStyle estiliza o rodapé com atalhos de teclado
var FooterStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color(MutedColor)).
	Background(lipgloss.Color(BackgroundColor)).
	Padding(PaddingVertical, PaddingHorizontal).
	Width(80)

// BorderStyle define a borda usada em cards e painéis
var BorderStyle = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	BorderForeground(lipgloss.Color(SecondaryColor)).
	Padding(1, 2)

// SuccessStyle é usado para mensagens de sucesso
var SuccessStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color(SuccessColor)).
	Bold(true).
	PaddingLeft(PaddingHorizontal)

// ErrorStyle é usado para mensagens de erro
var ErrorStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color(ErrorColor)).
	Bold(true).
	PaddingLeft(PaddingHorizontal)

// MutedStyle é usado para texto secundário e informações sutis
var MutedStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color(MutedColor)).
	PaddingLeft(PaddingHorizontal)

// WarningStyle é usado para avisos e itens indisponíveis
var WarningStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color(WarningColor)).
	Bold(true).
	PaddingLeft(PaddingHorizontal)

// SearchStyle estiliza o campo de pesquisa
var SearchStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color(TextColor)).
	Background(lipgloss.Color(SurfaceColor)).
	PaddingLeft(PaddingHorizontal).
	Border(lipgloss.RoundedBorder()).
	BorderForeground(lipgloss.Color(PrimaryColor))

// RenderHeader renderiza o cabeçalho com nome, versão, SO e arquitetura
func RenderHeader(appName, version, os, arch string) string {
	title := TitleStyle.Render(appName)
	subtitle := SubtitleStyle.Render(version + "  |  " + os + "/" + arch)
	return lipgloss.JoinVertical(lipgloss.Left, title, subtitle)
}

// RenderFooter renderiza o rodapé com atalhos de teclado
func Footer() string {
	return FooterStyle.Render(
		"↑/↓ navegar  •  Enter selecionar  •  / pesquisar  •  Esc voltar  •  Q sair",
	)
}
