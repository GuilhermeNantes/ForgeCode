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
	"os"

	"github.com/spf13/cobra"

	"forgecode/internal/core"
	"forgecode/internal/doctor"
	"forgecode/internal/plugins"
	"forgecode/internal/tui"
)

// rootCmd é o comando raiz da CLI.
var rootCmd = &cobra.Command{
	Use:   "forgecode",
	Short: "ForgeCode - Modular Developer Toolkit",
	Long: `ForgeCode é uma plataforma modular de ferramentas para desenvolvedores,
combinando Developer Toolkit, Automation Engine e Development Environment Manager.`,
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
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("ForgeCode - Modular Developer Toolkit")
		fmt.Println()
		fmt.Println("Comandos disponíveis:")
		fmt.Println("  version        Exibe versão, SO e arquitetura")
		fmt.Println("  help           Exibe esta ajuda")
		fmt.Println("  init           Cria a estrutura inicial de um projeto")
		fmt.Println("  doctor         Verifica ferramentas instaladas no sistema")
		fmt.Println("  plugin list    Lista plugins locais")
		fmt.Println("  tui            Inicia o Developer Dashboard")
	},
}

// initCmd implementa: forgecode init
var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Cria a estrutura inicial de um projeto",
	Long: `Cria a estrutura inicial de um projeto ForgeCode no diretório atual.

Estrutura criada:
  .forgecode/
    config.yaml
`,
	Run: func(cmd *cobra.Command, args []string) {
		const dirName = ".forgecode"
		if err := os.MkdirAll(dirName, 0o755); err != nil {
			fmt.Println("Erro ao criar diretório:", err)
			os.Exit(1)
		}
		configPath := dirName + "/config.yaml"
		configContent := `# ForgeCode - Configuração do Projeto
name: meu-projeto
version: "0.1.0"
`
		if err := os.WriteFile(configPath, []byte(configContent), 0o644); err != nil {
			fmt.Println("Erro ao criar arquivo de configuração:", err)
			os.Exit(1)
		}
		fmt.Println("Estrutura inicial criada com sucesso em", dirName)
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
