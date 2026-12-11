// Package tui implementa o assistente interativo de criação de projetos
// (forgecode init) usando Bubble Tea e componentes Bubbles.
//
// Fluxo do assistente:
//  1. Nome do projeto (texto)
//  2. Escolha da linguagem (seleção)
//  3. Inicializar Git? (sim/não)
//  4. Criar README? (sim/não)
//  5. Incluir CI? (sim/não)
//  6. Resumo e confirmação
//  7. Criação do projeto
//
// Bubble Tea segue o padrão Model-Update-View (The Elm Architecture).
package tui

import (
	"fmt"
	"strings"

	forgeinit "forgecode/internal/init"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Etapa identifica a etapa atual do assistente.
type Etapa int

const (
	// EtapaNome solicita o nome do projeto.
	EtapaNome Etapa = iota
	// EtapaLinguagem solicita a escolha da linguagem.
	EtapaLinguagem
	// EtapaGit pergunta se deseja inicializar Git.
	EtapaGit
	// EtapaReadme pergunta se deseja criar README.
	EtapaReadme
	// EtapaCI pergunta se deseja incluir CI.
	EtapaCI
	// EtapaResumo mostra o resumo e solicita confirmação.
	EtapaResumo
	// EtapaCriacao executa a criação do projeto.
	EtapaCriacao
	// EtapaConcluida mostra a mensagem de conclusão.
	EtapaConcluida
	// EtapaErro exibe um erro.
	EtapaErro
)

// SimNao representa uma escolha binária (sim/não).
type SimNao bool

const (
	Nao SimNao = false
	Sim SimNao = true
)

// Model é o estado do assistente de init.
type Model struct {
	// Etapa atual do assistente.
	Etapa Etapa
	// Templates disponíveis.
	Templates []forgeinit.Template
	// Índice do template selecionado.
	TemplateSelecionado int
	// Campo de texto para o nome do projeto.
	NomeInput textinput.Model
	// Escolhas binárias.
	Git       SimNao
	Readme    SimNao
	IncluirCI SimNao
	// Confirmação na etapa de resumo.
	Confirmar SimNao
	// Resultado da criação.
	Mensagem string
	Tipo     string // "success", "error", "info"
	// Erro ocorrido.
	Err error
	// Spinner para operações demoradas.
	Spinner spinner.Model
	// Quit indica que o assistente deve ser encerrado.
	Quit bool
	// Cancelado indica que o usuário cancelou com Escape.
	Cancelado bool
}

// NewModel cria um novo modelo do assistente de init.
func NewModel() Model {
	ti := textinput.New()
	ti.Placeholder = "meu-projeto"
	ti.Focus()
	ti.Prompt = "Nome do projeto: "
	ti.CharLimit = 100
	ti.Width = 40

	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("#D97706"))

	return Model{
		Etapa:               EtapaNome,
		Templates:           forgeinit.TemplatesDisponíveis(),
		TemplateSelecionado: 0,
		NomeInput:           ti,
		Git:                 Nao,
		Readme:              Sim,
		IncluirCI:           Nao,
		Confirmar:           Nao,
		Spinner:             s,
	}
}

// Init é o comando inicial do Bubble Tea.
func (m Model) Init() tea.Cmd {
	return textinput.Blink
}

// Update processa mensagens do Bubble Tea.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKeyMsg(msg)
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.Spinner, cmd = m.Spinner.Update(msg)
		return m, cmd
	case tea.WindowSizeMsg:
		// Ignorar redimensionamento; o assistente é simples.
		return m, nil
	case creationResultMsg:
		m.Etapa = EtapaConcluida
		if msg.err != nil {
			m.Etapa = EtapaErro
			m.Err = msg.err
			m.Tipo = "error"
			m.Mensagem = msg.err.Error()
		} else {
			m.Tipo = "success"
			m.Mensagem = "Projeto criado com sucesso!"
		}
		return m, nil
	}

	var cmd tea.Cmd
	switch m.Etapa {
	case EtapaNome:
		m.NomeInput, cmd = m.NomeInput.Update(msg)
	case EtapaCriacao:
		// Spinner gira durante a criação.
		m.Spinner, cmd = m.Spinner.Update(msg)
	}

	return m, cmd
}

// handleKeyMsg processa teclas com base na etapa atual.
func (m Model) handleKeyMsg(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	// Teclas globais.
	switch key {
	case "q", "ctrl+c":
		m.Quit = true
		return m, tea.Quit
	case "esc":
		// Cancelar o assistente.
		m.Cancelado = true
		m.Quit = true
		return m, tea.Quit
	}

	switch m.Etapa {
	case EtapaNome:
		return m.handleNomeKeys(key)
	case EtapaLinguagem:
		return m.handleLinguagemKeys(key)
	case EtapaGit:
		return m.handleSimNaoGit(key)
	case EtapaReadme:
		return m.handleSimNaoReadme(key)
	case EtapaCI:
		return m.handleSimNaoCI(key)
	case EtapaResumo:
		return m.handleResumoKeys(key)
	case EtapaConcluida, EtapaErro:
		// Qualquer tecla encerra.
		m.Quit = true
		return m, tea.Quit
	}

	return m, nil
}

func (m Model) handleNomeKeys(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "enter":
		if err := forgeinit.ValidarNomeProjeto(m.NomeInput.Value()); err != nil {
			m.Mensagem = err.Error()
			m.Tipo = "error"
			return m, nil
		}
		m.Etapa = EtapaLinguagem
		return m, nil
	}
	return m, nil
}

func (m Model) handleLinguagemKeys(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "j", "down":
		m.TemplateSelecionado++
		if m.TemplateSelecionado >= len(m.Templates) {
			m.TemplateSelecionado = len(m.Templates) - 1
		}
	case "k", "up":
		m.TemplateSelecionado--
		if m.TemplateSelecionado < 0 {
			m.TemplateSelecionado = 0
		}
	case "enter":
		m.Etapa = EtapaGit
	}
	return m, nil
}

func (m *Model) handleSimNaoGit(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "left", "h":
		m.Git = Nao
	case "right", "l":
		m.Git = Sim
	case "enter":
		m.Etapa = EtapaReadme
	}
	return *m, nil
}

func (m *Model) handleSimNaoReadme(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "left", "h":
		m.Readme = Nao
	case "right", "l":
		m.Readme = Sim
	case "enter":
		m.Etapa = EtapaCI
	}
	return *m, nil
}

func (m *Model) handleSimNaoCI(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "left", "h":
		m.IncluirCI = Nao
	case "right", "l":
		m.IncluirCI = Sim
	case "enter":
		m.Etapa = EtapaResumo
	}
	return *m, nil
}

func (m Model) handleResumoKeys(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "left", "h":
		m.Confirmar = Nao
	case "right", "l":
		m.Confirmar = Sim
	case "enter":
		if m.Confirmar != Sim {
			m.Mensagem = "Confirme a criação antes de prosseguir."
			m.Tipo = "error"
			return m, nil
		}
		// Inicia a criação com spinner.
		m.Etapa = EtapaCriacao
		return m, criarProjetoCmd(m.NomeInput.Value(), m.Templates[m.TemplateSelecionado].ID, bool(m.Git), bool(m.Readme), bool(m.IncluirCI))
	case "backspace":
		// Voltar para a etapa anterior (CI).
		m.Etapa = EtapaCI
	}
	return m, nil
}

// View renderiza o assistente de init.
func (m Model) View() string {
	switch m.Etapa {
	case EtapaNome:
		return m.viewNome()
	case EtapaLinguagem:
		return m.viewLinguagem()
	case EtapaGit:
		return m.viewSimNao("Inicializar Git?", "Criar repositório Git no projeto?", &m.Git)
	case EtapaReadme:
		return m.viewSimNao("Criar README?", "Adicionar um arquivo README.md ao projeto?", &m.Readme)
	case EtapaCI:
		return m.viewSimNao("Incluir CI?", "Adicionar arquivo de integração contínua (GitHub Actions)?", &m.IncluirCI)
	case EtapaResumo:
		return m.viewResumo()
	case EtapaCriacao:
		return m.viewCriacao()
	case EtapaConcluida:
		return m.viewConcluida()
	case EtapaErro:
		return m.viewErro()
	default:
		return m.viewNome()
	}
}

func (m Model) viewNome() string {
	title := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#D97706")).
		Bold(true).
		Render("Criar novo projeto")

	subtitle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#64748B")).
		Render("Passo 1 de 6 — Qual o nome do projeto?")

	input := m.NomeInput.View()

	hint := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#64748B")).
		Render("Digite o nome e pressione Enter. (Esc cancela)")

	var errorMsg string
	if m.Tipo == "error" && m.Mensagem != "" {
		errorMsg = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#EF4444")).
			Bold(true).
			Render("✗ " + m.Mensagem)
	}

	return lipgloss.JoinVertical(lipgloss.Left, title, subtitle, "", input, "", errorMsg, "", hint)
}

func (m Model) viewLinguagem() string {
	title := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#D97706")).
		Bold(true).
		Render("Escolher linguagem")

	subtitle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#64748B")).
		Render("Passo 2 de 6 — Qual linguagem o projeto vai usar?")

	var lines []string
	lines = append(lines, subtitle)
	lines = append(lines, "")
	for i, t := range m.Templates {
		prefix := "  "
		if i == m.TemplateSelecionado {
			prefix = "▸ "
		}
		style := lipgloss.NewStyle().PaddingLeft(2)
		if i == m.TemplateSelecionado {
			style = style.Foreground(lipgloss.Color("#D97706")).Bold(true)
		} else {
			style = style.Foreground(lipgloss.Color("#1F2937"))
		}
		line := style.Render(prefix + t.Nome + " — " + t.Descricao)
		lines = append(lines, line)
	}
	lines = append(lines, "", "Use ↑/↓ para navegar, Enter para continuar. (Esc cancela)")

	return lipgloss.JoinVertical(lipgloss.Left, title, strings.Join(lines, "\n"))
}

func (m Model) viewSimNao(titulo, pergunta string, escolha *SimNao) string {
	tStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#D97706")).
		Bold(true).
		Render(titulo)

	subtitle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#64748B")).
		Render(pergunta)

	// Etapa atual de 6.
	etapaNum := 3
	switch m.Etapa {
	case EtapaReadme:
		etapaNum = 4
	case EtapaCI:
		etapaNum = 5
	}
	passo := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#64748B")).
		Render(fmt.Sprintf("Passo %d de 6", etapaNum))

	// Renderiza sim/não com destaque na escolha.
	simStyle := lipgloss.NewStyle().PaddingLeft(2)
	naoStyle := lipgloss.NewStyle().PaddingLeft(2)
	if *escolha == Sim {
		simStyle = simStyle.Foreground(lipgloss.Color("#D97706")).Bold(true)
		naoStyle = naoStyle.Foreground(lipgloss.Color("#64748B"))
	} else {
		naoStyle = naoStyle.Foreground(lipgloss.Color("#D97706")).Bold(true)
		simStyle = simStyle.Foreground(lipgloss.Color("#64748B"))
	}

	opcoes := lipgloss.JoinHorizontal(lipgloss.Left,
		naoStyle.Render("  Não  "),
		simStyle.Render("  Sim  "),
	)

	hint := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#64748B")).
		Render("Use ←/→ para escolher, Enter para continuar. (Esc cancela)")

	return lipgloss.JoinVertical(lipgloss.Left, tStyle, passo, "", subtitle, "", opcoes, "", hint)
}

func (m Model) viewResumo() string {
	title := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#D97706")).
		Bold(true).
		Render("Confirmação")

	subtitle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#64748B")).
		Render("Passo 6 de 6 — Revise e confirme a criação:")

	opcoes := forgeinit.Opcoes{
		NomeProjeto:    m.NomeInput.Value(),
		TemplateID:     m.Templates[m.TemplateSelecionado].ID,
		InicializarGit: bool(m.Git),
		CriarREADME:    bool(m.Readme),
		IncluirCI:      bool(m.IncluirCI),
	}
	resumo := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#1F2937")).
		PaddingLeft(2).
		Render(forgeinit.ResumoExibicao(opcoes))

	var lines []string
	lines = append(lines, subtitle)
	lines = append(lines, "")
	lines = append(lines, resumo)
	lines = append(lines, "")

	simStyle := lipgloss.NewStyle().PaddingLeft(2)
	naoStyle := lipgloss.NewStyle().PaddingLeft(2)
	if m.Confirmar == Sim {
		simStyle = simStyle.Foreground(lipgloss.Color("#D97706")).Bold(true)
		naoStyle = naoStyle.Foreground(lipgloss.Color("#64748B"))
	} else {
		naoStyle = naoStyle.Foreground(lipgloss.Color("#D97706")).Bold(true)
		simStyle = simStyle.Foreground(lipgloss.Color("#64748B"))
	}

	opcoesLine := lipgloss.JoinHorizontal(lipgloss.Left,
		naoStyle.Render("  Não  "),
		simStyle.Render("  Sim  "),
	)
	lines = append(lines, "Criar o projeto agora?")
	lines = append(lines, opcoesLine)
	lines = append(lines, "")
	lines = append(lines, "Use ←/→ para escolher, Enter para confirmar. (← para voltar, Esc cancela)")

	var errorMsg string
	if m.Tipo == "error" && m.Mensagem != "" {
		errorMsg = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#EF4444")).
			Bold(true).
			Render("✗ " + m.Mensagem)
		lines = append(lines, "", errorMsg)
	}

	return lipgloss.JoinVertical(lipgloss.Left, title, strings.Join(lines, "\n"))
}

func (m Model) viewCriacao() string {
	title := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#D97706")).
		Bold(true).
		Render("Criando projeto...")

	subtitle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#64748B")).
		Render("Aguarde enquanto a estrutura é criada.")

	spin := m.Spinner.View() + "  "

	return lipgloss.JoinVertical(lipgloss.Left, title, "", spin, "", subtitle)
}

func (m Model) viewConcluida() string {
	title := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#22C55E")).
		Bold(true).
		Render("✓ Projeto criado com sucesso!")

	opcoes := forgeinit.Opcoes{
		NomeProjeto:    m.NomeInput.Value(),
		TemplateID:     m.Templates[m.TemplateSelecionado].ID,
		InicializarGit: bool(m.Git),
		CriarREADME:    bool(m.Readme),
		IncluirCI:      bool(m.IncluirCI),
	}
	resumo := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#1F2937")).
		PaddingLeft(2).
		Render(forgeinit.ResumoExibicao(opcoes))

	next := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#64748B")).
		Render("Qualquer tecla para sair.")

	return lipgloss.JoinVertical(lipgloss.Left, title, "", resumo, "", next)
}

func (m Model) viewErro() string {
	title := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#EF4444")).
		Bold(true).
		Render("✗ Erro ao criar projeto")

	msg := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#1F2937")).
		PaddingLeft(2).
		Render(m.Mensagem)

	next := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#64748B")).
		Render("Qualquer tecla para sair.")

	return lipgloss.JoinVertical(lipgloss.Left, title, "", msg, "", next)
}

// creationResultMsg é enviada quando a criação do projeto termina.
type creationResultMsg struct {
	err error
}

// criarProjetoCmd retorna um tea.Cmd que executa a criação do projeto
// em uma goroutine, enviando o resultado como mensagem ao Bubble Tea.
func criarProjetoCmd(nomeProjeto, templateID string, git, readme, ci bool) tea.Cmd {
	return func() tea.Msg {
		opcoes := forgeinit.Opcoes{
			NomeProjeto:    nomeProjeto,
			TemplateID:     templateID,
			InicializarGit: git,
			CriarREADME:    readme,
			IncluirCI:      ci,
		}
		if err := forgeinit.CriarProjeto(opcoes); err != nil {
			return creationResultMsg{err: err}
		}
		return creationResultMsg{}
	}
}

// Compile-time checks.
var _ = textinput.New()
var _ = spinner.New()
