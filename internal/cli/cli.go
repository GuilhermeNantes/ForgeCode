// Package cli implementa a interface de linha de comando do ForgeCode utilizando Cobra.
//
// Cada subcomando (version, init, doctor, plugin) é um arquivo separado neste pacote,
// mantendo o código organizado e de fácil leitura — especialmente importante para
// aprendizado de Go.
//
// Referência Cobra: https://github.com/spf13/cobra
package cli

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"

	"forgecode/internal/config"
	"forgecode/internal/core"
	"forgecode/internal/doctor"
	inittui "forgecode/internal/init/tui"
	"forgecode/internal/plugins"
	"forgecode/internal/tui"

	"forgecode/internal/tui/styles"
)

// rootCmd é o comando raiz da CLI.
var rootCmd = &cobra.Command{
	Use:     "forgecode",
	Short:   "ForgeCode - Modular Developer Toolkit",
	Long:    config.AppName + " é uma plataforma modular de ferramentas para desenvolvedores,\ncombinando Developer Toolkit, Automation Engine e Development Environment Manager.",
	Version: config.Version,
}

// Execute inicializa e executa a CLI. Chamado por main.go.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	// Registra subcomandos
	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(helpCmd)
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(doctorCmd)
	rootCmd.AddCommand(pluginCmd)
	rootCmd.AddCommand(tuiCmd)
}

// versionCmd implementa: forgecode version
var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Exibe a versão do ForgeCode",
	Long:  "Exibe a versão atual, sistema operacional e arquitetura.",
	Run: func(cmd *cobra.Command, args []string) {
		app := core.New()
		fmt.Println(app.VersionString())
	},
}

// helpCmd implementa: forgecode help
var helpCmd = &cobra.Command{
	Use:   "help",
	Short: "Exibe ajuda sobre o ForgeCode",
	Long:  "Exibe a central de descoberta do ForgeCode com comandos, exemplos e documentação.",
	Run: func(cmd *cobra.Command, args []string) {
		renderHelp(os.Stdout)
	},
}

// renderHelp imprime a ajuda categorizada no writer fornecido.
func renderHelp(w io.Writer) {
	fmt.Fprintln(w, styles.RenderLogo(config.AppName, config.Version))
	fmt.Fprintln(w)

	fmt.Fprintln(w, categoryStyle.Render("DESCRIÇÃO"))
	fmt.Fprintln(w, mutedStyle.Render("ForgeCode é uma plataforma modular de ferramentas para desenvolvedores,"))
	fmt.Fprintln(w, mutedStyle.Render("combinando Developer Toolkit, Automation Engine e Development Environment Manager."))
	fmt.Fprintln(w)

	fmt.Fprintln(w, categoryStyle.Render("COMANDOS DISPONÍVEIS"))
	fmt.Fprintln(w)

	fmt.Fprintln(w, categoryStyle.Render("GETTING STARTED"))
	fmt.Fprintln(w, itemStyle.Render("  init          Cria a estrutura inicial de um projeto (assistente interativo)"))
	fmt.Fprintln(w, itemStyle.Render("  doctor        Verifica ferramentas instaladas no sistema (Git, Go, Python, Docker)"))
	fmt.Fprintln(w)

	fmt.Fprintln(w, categoryStyle.Render("DESENVOLVIMENTO"))
	fmt.Fprintln(w, itemStyle.Render("  automation    Engine de automação de tarefas (planejado)"))
	fmt.Fprintln(w, itemStyle.Render("  plugin        Gerencia plugins locais (subcomando: list)"))
	fmt.Fprintln(w)

	fmt.Fprintln(w, categoryStyle.Render("INFORMAÇÃO"))
	fmt.Fprintln(w, itemStyle.Render("  version       Exibe versão, SO e arquitetura"))
	fmt.Fprintln(w, itemStyle.Render("  help          Exibe esta central de descoberta"))
	fmt.Fprintln(w, itemStyle.Render("  docs          Abre a documentação oficial no navegador padrão"))
	fmt.Fprintln(w, itemStyle.Render("  tui           Inicia o Developer Dashboard (interface interativa)"))
	fmt.Fprintln(w)

	fmt.Fprintln(w, categoryStyle.Render("EXEMPLOS DE UTILIZAÇÃO"))
	fmt.Fprintln(w, exampleStyle.Render("  forgecode init            # Inicia o assistente de criação de projeto"))
	fmt.Fprintln(w, exampleStyle.Render("  forgecode doctor          # Verifica ferramentas do sistema"))
	fmt.Fprintln(w, exampleStyle.Render("  forgecode plugin list     # Lista plugins instalados"))
	fmt.Fprintln(w, exampleStyle.Render("  forgecode tui             # Abre o Developer Dashboard"))
	fmt.Fprintln(w, exampleStyle.Render("  forgecode docs            # Abre a Wiki oficial no navegador"))
	fmt.Fprintln(w)

	fmt.Fprintln(w, categoryStyle.Render("ATALHOS IMPORTANTES"))
	fmt.Fprintln(w, mutedStyle.Render("  /           Pesquisar no Developer Dashboard"))
	fmt.Fprintln(w, mutedStyle.Render("  Q / Ctrl+C  Sair da aplicação"))
	fmt.Fprintln(w, mutedStyle.Render("  Esc         Voltar à tela anterior"))
	fmt.Fprintln(w)

	fmt.Fprintln(w, categoryStyle.Render("DOCUMENTAÇÃO"))
	fmt.Fprintln(w, mutedStyle.Render("  Wiki oficial: "+config.DocURL))
	fmt.Fprintln(w, mutedStyle.Render("  Use 'forgecode docs' para abrir no navegador padrão."))
	fmt.Fprintln(w)
}

// Estilos locais para a ajuda (usando o tema centralizado).
var (
	categoryStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(styles.PrimaryColor)).
			Bold(true).
			MarginLeft(2)

	itemStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(styles.TextColor)).
			MarginLeft(4)

	exampleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(styles.AccentColor)).
			Italic(true).
			MarginLeft(4)

	mutedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(styles.SecondaryColor)).
			MarginLeft(2)
)

// docsCmd implementa: forgecode docs
var docsCmd = &cobra.Command{
	Use:   "docs",
	Short: "Abre a documentação oficial no navegador",
	Long:  "Abre a Wiki oficial do ForgeCode no navegador padrão do sistema.",
	Run: func(cmd *cobra.Command, args []string) {
		if err := openBrowser(config.DocURL); err != nil {
			fmt.Println(styles.ErrorStyle.Render("Não foi possível abrir o navegador automaticamente."))
			fmt.Println(styles.MutedStyle.Render("Acesse manualmente: " + config.DocURL))
		}
	},
}

// openBrowser abre a URL no navegador padrão do sistema.
// É não-bloqueante: caso falhe, retorna um erro sem travar o terminal.
func openBrowser(url string) error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", url)
	default:
		return fmt.Errorf("sistema operacional não suportado para abertura automática de navegador")
	}

	return cmd.Start()
}

// initCmd implementa: forgecode init
var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Cria a estrutura inicial de um projeto (assistente interativo)",
	Long: `Inicia um assistente interativo para criar a estrutura inicial de um projeto.

O assistente solicita:
  1. Nome do projeto
  2. Linguagem (Python, Go, Node.js ou Projeto Vazio)
  3. Se deseja inicializar Git
  4. Se deseja criar README.md
  5. Se deseja incluir CI (GitHub Actions)
  6. Confirmação antes de criar

Não sobrescreve arquivos existentes e não instala dependências automaticamente.`,
	Run: func(cmd *cobra.Command, args []string) {
		model := inittui.NewModel()
		program := tea.NewProgram(model, tea.WithAltScreen())
		finalModel, err := program.Run()
		if err != nil {
			fmt.Println("Erro ao executar o assistente de init:", err)
			os.Exit(1)
		}
		if finalModel.(inittui.Model).Cancelado {
			fmt.Println("Operação cancelada pelo usuário.")
			return
		}
	},
}

// doctorCmd implementa: forgecode doctor
var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Verifica ferramentas instaladas no sistema",
	Long: `Verifica a presença de ferramentas essenciais no sistema:
Git, Go, Python e Docker.

Este comando apenas informa se cada ferramenta está disponível;
não instala nem modifica nada automaticamente.`,
	Run: func(cmd *cobra.Command, args []string) {
		tools := doctor.CheckAll()
		fmt.Println("ForgeCode Doctor - Verificação de ferramentas")
		fmt.Println("==============================================")
		fmt.Println(doctor.Summary(tools))
		fmt.Println("==============================================")
		fmt.Println("Nenhuma ferramenta foi instalada ou modificada.")
	},
}

// tuiCmd implementa: forgecode tui
var tuiCmd = &cobra.Command{
	Use:   "tui",
	Short: "Inicia a interface de terminal (Developer Dashboard)",
	Long:  "Inicia o Developer Dashboard do ForgeCode, uma interface interativa de terminal.",
	Run: func(cmd *cobra.Command, args []string) {
		if err := tui.Run(); err != nil {
			fmt.Println("Erro ao iniciar a TUI:", err)
			os.Exit(1)
		}
	},
}

// pluginCmd é o grupo de comandos de plugin.
var pluginCmd = &cobra.Command{
	Use:   "plugin",
	Short: "Gerencia plugins do ForgeCode",
	Long:  "Comandos para listar e gerenciar plugins locais do ForgeCode.",
}

// pluginListCmd implementa: forgecode plugin list
var pluginListCmd = &cobra.Command{
	Use:   "list",
	Short: "Lista plugins locais",
	Long:  "Lista todos os plugins instalados no diretório local de plugins.",
	Run: func(cmd *cobra.Command, args []string) {
		manager := plugins.NewManager(".forgecode/plugins")
		pluginsList, err := manager.List()
		if err != nil {
			fmt.Println("Erro ao listar plugins:", err)
			os.Exit(1)
		}
		if len(pluginsList) == 0 {
			fmt.Println("Nenhum plugin local encontrado.")
			return
		}
		fmt.Println("Plugins locais:")
		fmt.Println("================")
		for _, p := range pluginsList {
			if !p.Loaded {
				fmt.Printf("- %s (erro: %v)\n", p.Manifest.Name, p.Error)
				continue
			}
			status := "habilitado"
			if !p.Manifest.Enabled {
				status = "desabilitado"
			}
			fmt.Printf("- %s v%s (%s)\n", p.Manifest.Name, p.Manifest.Version, status)
		}
	},
}

func init() {
	pluginCmd.AddCommand(pluginListCmd)
}
