// Package tui implementa a Interface de Terminal (TUI) do ForgeCode.
//
// Este arquivo contém a função View, que renderiza o modelo como texto
// para o terminal. Segue o padrão Model-Update-View (The Elm Architecture).
package tui

import (
	"strconv"
	"strings"

	"forgecode/internal/tui/styles"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
)

// View renderiza o modelo como uma string para exibição no terminal.
//
// A renderização é organizada da seguinte forma:
//   - Header: nome, versão, SO, arquitetura
//   - Corpo: depende da tela ativa (dashboard, pesquisa, doctor, plugins, about)
//   - Rodapé: atalhos de teclado
//
// O layout se adapta a terminais de tamanho reduzido.
func (m Model) View() string {
	if m.IsSmallTerminal() {
		return m.viewSmallTerminal()
	}

	switch m.Screen {
	case ScreenDashboard:
		return m.viewDashboard()
	case ScreenSearch:
		return m.viewSearch()
	case ScreenDoctor:
		return m.viewDoctor()
	case ScreenPlugins:
		return m.viewPlugins()
	case ScreenAbout:
		return m.viewAbout()
	default:
		return m.viewDashboard()
	}
}

// viewDashboard renderiza a tela principal do dashboard.
func (m Model) viewDashboard() string {
	// Header com identidade
	header := styles.RenderHeader(
		m.AppName(),
		"v"+m.Version(),
		m.OS(),
		m.Arch(),
	)

	// Status rápido (ferramentas e plugins)
	statusLine := m.buildStatusLine()

	// Itens do dashboard agrupados por categoria
	var body strings.Builder
	categories := m.Categories()

	for i, category := range categories {
		// Título da categoria
		body.WriteString(styles.CategoryStyle.Render(category))
		body.WriteString("\n")

		// Itens da categoria
		items := m.ItemsInCategory(category)
		for _, item := range items {
			var itemLine string
			if !item.Available {
				itemLine = styles.UnavailableStyle.Render("○ " + item.Title + "  [planejado]")
			} else {
				itemLine = styles.ItemStyle.Render("  " + item.Title)
			}

			if item.Description != "" {
				descStyle := lipgloss.NewStyle().
					Foreground(lipgloss.Color(styles.MutedColor)).
					PaddingLeft(4)
				itemLine += "\n" + descStyle.Render(item.Description)
			}

			body.WriteString(itemLine)
			body.WriteString("\n")
		}

		if i < len(categories)-1 {
			body.WriteString("\n")
		}
	}

	// Painel de status à direita (ou abaixo em terminais estreitos)
	statusPanel := m.buildStatusPanel()

	// Combina header, corpo e status
	main := lipgloss.JoinHorizontal(lipgloss.Top, body.String(), statusPanel)

	// Junta tudo
	result := lipgloss.JoinVertical(lipgloss.Left,
		header,
		statusLine,
		main,
		m.buildStatusMessage(),
		styles.Footer(),
	)

	return result
}

// viewSearch renderiza a tela de pesquisa.
func (m Model) viewSearch() string {
	title := styles.CategoryStyle.Render("Pesquisa")
	input := m.SearchInput.View()

	var results strings.Builder
	if m.SearchQuery == "" {
		results.WriteString(styles.MutedStyle.Render("Digite algo para pesquisar comandos, ferramentas e funcionalidades."))
	} else if len(m.SearchResults) == 0 {
		results.WriteString(styles.WarningStyle.Render("Nenhum resultado encontrado para \"" + m.SearchQuery + "\"."))
	} else {
		results.WriteString(styles.SubtitleStyle.Render("Resultados para \"" + m.SearchQuery + "\":"))
		results.WriteString("\n")
		for _, item := range m.SearchResults {
			var line string
			if item.Available {
				line = styles.ItemStyle.Render("  " + item.Title)
			} else {
				line = styles.UnavailableStyle.Render("○ " + item.Title + "  [planejado]")
			}
			results.WriteString(line)
			results.WriteString("\n")
			if item.Description != "" {
				descStyle := lipgloss.NewStyle().
					Foreground(lipgloss.Color(styles.MutedColor)).
					PaddingLeft(4)
				results.WriteString(descStyle.Render(item.Description))
				results.WriteString("\n")
			}
		}
	}

	body := lipgloss.JoinVertical(lipgloss.Left, title, input, "\n", results.String())

	return lipgloss.JoinVertical(lipgloss.Left,
		styles.RenderHeader(m.AppName(), "v"+m.Version(), m.OS(), m.Arch()),
		body,
		m.buildStatusMessage(),
		styles.Footer(),
	)
}

// viewDoctor renderiza a tela de verificação do sistema.
func (m Model) viewDoctor() string {
	title := styles.CategoryStyle.Render("Environment Doctor")

	var body strings.Builder
	body.WriteString(styles.SubtitleStyle.Render("Verificação de ferramentas instaladas:"))
	body.WriteString("\n\n")

	tools := []string{"git", "go", "python3", "python", "docker"}
	for _, name := range tools {
		t, ok := m.DoctorTools[name]
		if !ok {
			continue
		}
		statusIcon := "○"
		statusStyle := styles.UnavailableStyle
		if t.Available {
			statusIcon = "✓"
			statusStyle = styles.SuccessStyle
		}
		body.WriteString(statusStyle.Render(statusIcon + "  " + name))
		if t.Available && t.Version != "" {
			body.WriteString("  " + styles.MutedStyle.Render("("+t.Version+")"))
		}
		body.WriteString("\n")
	}

	body.WriteString("\n")
	body.WriteString(styles.SubtitleStyle.Render("Resumo: "))
	body.WriteString(styles.SuccessStyle.Render(
		strconv.Itoa(m.AvailableToolsCount()) + " de " + strconv.Itoa(m.TotalToolsCount()) + " ferramentas disponíveis",
	))

	return lipgloss.JoinVertical(lipgloss.Left,
		styles.RenderHeader(m.AppName(), "v"+m.Version(), m.OS(), m.Arch()),
		title,
		body.String(),
		m.buildStatusMessage(),
		styles.Footer(),
	)
}

// viewPlugins renderiza a tela de plugins instalados.
func (m Model) viewPlugins() string {
	title := styles.CategoryStyle.Render("Plugin Manager")

	var body strings.Builder
	body.WriteString(styles.SubtitleStyle.Render("Plugins instalados:"))
	body.WriteString("\n\n")

	if len(m.Plugins) == 0 {
		body.WriteString(styles.MutedStyle.Render("Nenhum plugin instalado."))
	} else {
		for _, p := range m.Plugins {
			if !p.Loaded {
				body.WriteString(styles.ErrorStyle.Render("○ " + p.Manifest.Name + " [erro ao carregar]"))
				body.WriteString("\n")
				continue
			}
			status := "habilitado"
			if !p.Manifest.Enabled {
				status = "desabilitado"
			}
			body.WriteString(styles.SuccessStyle.Render("✓ " + p.Manifest.Name + " v" + p.Manifest.Version))
			body.WriteString("  " + styles.MutedStyle.Render("("+status+")"))
			body.WriteString("\n")
		}
	}

	return lipgloss.JoinVertical(lipgloss.Left,
		styles.RenderHeader(m.AppName(), "v"+m.Version(), m.OS(), m.Arch()),
		title,
		body.String(),
		m.buildStatusMessage(),
		styles.Footer(),
	)
}

// viewAbout renderiza a tela sobre o ForgeCode.
func (m Model) viewAbout() string {
	title := styles.CategoryStyle.Render("About ForgeCode")

	body := lipgloss.NewStyle().
		PaddingLeft(2).
		Render(
			"ForgeCode — Modular Developer Toolkit\n" +
				"\nVersão: " + m.Version() +
				"\nSistema: " + m.OS() + "/" + m.Arch() +
				"\nLicença: MIT\n" +
				"\nForgeCode combina três conceitos:\n" +
				"  • Developer Toolkit\n" +
				"  • Automation Engine\n" +
				"  • Development Environment Manager\n" +
				"\nModular, extensível e preparado para plugins da comunidade.",
		)

	return lipgloss.JoinVertical(lipgloss.Left,
		styles.RenderHeader(m.AppName(), "v"+m.Version(), m.OS(), m.Arch()),
		title,
		body,
		m.buildStatusMessage(),
		styles.Footer(),
	)
}

// viewSmallTerminal renderiza uma versão simplificada para terminais pequenos.
func (m Model) viewSmallTerminal() string {
	return lipgloss.JoinVertical(lipgloss.Left,
		styles.RenderHeader(m.AppName(), "v"+m.Version(), m.OS(), m.Arch()),
		styles.WarningStyle.Render("Terminal muito pequeno para o dashboard completo."),
		styles.MutedStyle.Render("Redimensione o terminal para pelo menos 60x20."),
		styles.Footer(),
	)
}

// buildStatusLine retorna uma linha de status rápida abaixo do header.
func (m Model) buildStatusLine() string {
	tools := styles.SuccessStyle.Render(
		strconv.Itoa(m.AvailableToolsCount()) + "/" + strconv.Itoa(m.TotalToolsCount()) + " tools",
	)
	plugins := styles.SuccessStyle.Render(strconv.Itoa(m.PluginCount()) + " plugins")
	return styles.MutedStyle.Render("  " + tools + "  •  " + plugins)
}

// buildStatusPanel retorna um painel com informações detalhadas do sistema.
func (m Model) buildStatusPanel() string {
	var panel strings.Builder
	panel.WriteString(styles.CategoryStyle.Render("Sistema"))
	panel.WriteString("\n")
	panel.WriteString(styles.ItemStyle.Render("Versão: " + m.Version()))
	panel.WriteString("\n")
	panel.WriteString(styles.ItemStyle.Render("Plataforma: " + m.OS() + "/" + m.Arch()))
	panel.WriteString("\n")
	panel.WriteString(styles.ItemStyle.Render("Ferramentas: " + strconv.Itoa(m.AvailableToolsCount()) + "/" + strconv.Itoa(m.TotalToolsCount())))
	panel.WriteString("\n")
	panel.WriteString(styles.ItemStyle.Render("Plugins: " + strconv.Itoa(m.PluginCount())))

	return styles.BorderStyle.Render(panel.String())
}

// buildStatusMessage renderiza uma mensagem de status temporária (sucesso/erro/info).
func (m Model) buildStatusMessage() string {
	if m.StatusMessage == "" {
		return ""
	}
	switch m.StatusType {
	case "success":
		return styles.SuccessStyle.Render("✓ " + m.StatusMessage)
	case "error":
		return styles.ErrorStyle.Render("✗ " + m.StatusMessage)
	default:
		return styles.MutedStyle.Render("• " + m.StatusMessage)
	}
}

// Compile-time checks for interfaces used.
var _ = textinput.New()
