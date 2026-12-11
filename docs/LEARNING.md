# ForgeCode — Aprendizado de Go

Este documento explica a estrutura do projeto ForgeCode e os principais conceitos
da linguagem Go utilizados na implementação. Ele foi escrito pensando em quem está
aprendendo Go.

## 1. Estrutura de diretórios

A organização segue a convenção de pacotes do Go, separando interface, regras de
negócio e infraestrutura:

```
forgecode/
├── cmd/forgecode/          # main.go — ponto de entrada (package main)
├── internal/               # código interno (não importável por externos)
│   ├── cli/                # Interface de linha de comando (Cobra)
│   ├── tui/                # Interface de terminal (Bubble Tea)
│   ├── core/               # Regras de negócio e orquestração
│   ├── plugins/            # Sistema de plugins
│   ├── automation/         # Engine de automação
│   ├── doctor/             # Verificação de ferramentas do sistema
│   └── platform/           # Abstração de SO/arquitetura
├── templates/              # Templates de projetos
├── configs/                # Configurações YAML
├── docs/                   # Documentação (este arquivo)
├── .github/workflows/ci.yml # CI com GitHub Actions
├── go.mod                  # definição do módulo e dependências
├── Makefile                # atalhos de desenvolvimento
└── README.md
```

A palavra-chave `internal` significa que pacotes fora de `forgecode/...` não
podem importar esses pacotes. Isso encapsula detalhes de implementação.

## 2. Módulo Go (`go.mod`)

Um módulo Go é uma coleção de pacotes versionados juntos. O arquivo `go.mod`
declara:

- `module forgecode` — caminho do módulo (import path base)
- `go 1.24` — versão mínima do Go
- `require` — dependências diretas (cobra, bubbletea)
- `require (... // indirect)` — dependências transitórias (baixadas automaticamente)

Para ajustar dependências:

```bash
go mod tidy
```

## 3. Pacotes e visibilidade

Em Go, nomes que começam com letra maiúscula são **exportados** (visíveis fora
do pacote). Nomes com letra minúscula são **não exportados** (privados ao pacote).

Exemplo em `internal/platform/platform.go`:

```go
type Info struct {       // exportado
    OS string               // exportado
    os string             // não exportado (se existisse)
}
```

## 4. Ponteiros e estruturas (structs)

Go usa structs para agrupar dados. Ponteiros permitem compartilhar a mesma
instância sem copiar:

```go
app := core.New()   // New retorna *ForgeCode (ponteiro)
fmt.Println(app.VersionString())
```

`core.New()` aloca um `ForgeCode` e retorna um ponteiro. Assim, `app` e todas as
referências apontam para o mesmo objeto na memória.

## 5. Constantes e variáveis de pacote

`core.Version` e `core.AppName` são constantes de pacote. Constantes são
valores imutáveis conhecidos em tempo de compilação. Úteis para versões e nomes
fixos de aplicação.

## 6. Tratamento de erros

Go não tem exceções (`try/catch`). Erros são valores retornados normalmente:

```go
result, err := os.ReadFile("arquivo.txt")
if err != nil {
    // lida com o erro
}
```

Neste projeto:
- `doctor.Check()` retorna um `Tool` com campo `Available` e `Error` implícito
- `plugins.Manager.List()` retorna `([]Plugin, error)`
- A CLI imprime erros e sai com `os.Exit(1)` quando necessário

## 7. Interfaces (implícitas)

Em Go, uma interface é satisfeita implicitamente. Não há `implements`.

O Bubble Tea requer que o `Model` implemente `Init()`, `Update()` e `View()`.
Como nossos métodos têm a assinatura correta, o compilador aceita `Model` como
`tea.Model` sem declaração explícita.

Exemplo em `internal/tui/tui.go`:

```go
func (m Model) Init() tea.Cmd { return nil }
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) { ... }
func (m Model) View() string { ... }
```

## 8. Cobra — CLI

Cobra é uma biblioteca para criar aplicações de linha de comando. Principais
conceitos:

- `cobra.Command` — representa um comando (ex: `version`, `doctor`)
- `Use`, `Short`, `Long` — metadados de ajuda
- `Run` — função executada quando o comando é chamado
- `Execute()` — processa argumentos e dispara o comando correto

Cada subcomando é uma variável de pacote (`versionCmd`, `doctorCmd`, etc.)
registrada em `init()` via `rootCmd.AddCommand(...)`.

## 9. Testes (`go test`)

Arquivos de teste terminam em `_test.go` e usam o pacote `testing`.

Regras:
- Funções de teste começam com `Test`
- Recebem `*testing.T`
- Usam `t.Error`, `t.Errorf`, `t.Fatal` para reportar falhas

Executar todos os testes:

```bash
go test ./...
```

## 10. Formatação e vet

- `gofmt` — padroniza formatação (espaços, indentação). Obrigatório no CI.
- `go vet` — análise estática que detecta problemas comuns (ex: argumentos de
  `printf` inconsistentes).

## 11. Compilação multiplataforma

O Go compila estaticamente e permite cross-compilation via variáveis de ambiente:

```bash
GOOS=linux   GOARCH=amd64 go build -o dist/forgecode-linux-amd64   ./cmd/forgecode
GOOS=windows GOARCH=amd64 go build -o dist/forgecode-windows-amd64.exe ./cmd/forgecode
GOOS=darwin  GOARCH=amd64 go build -o dist/forgecode-darwin-amd64  ./cmd/forgecode
```

## 12. Pacotes principais deste projeto

| Pacote | Responsabilidade |
|--------|------------------|
| `core` | Versão da app, informações da plataforma |
| `platform` | Dados de SO, arquitetura, versão do Go |
| `doctor` | Verifica ferramentas (git, go, python, docker) |
| `plugins` | Descoberta e listagem de plugins locais (manifesto YAML) |
| `automation` | Modelos de tarefas e pipelines de automação |
| `tui` | Modelo base Bubble Tea para interface de terminal |
| `cli` | Comandos Cobra (version, help, init, doctor, plugin) |

## 13. TUI — Interface de Terminal com Bubble Tea

A TUI do ForgeCode (versão 0.2) é um Developer Dashboard construído com
[Bubble Tea](https://github.com/charmbracelet/bubbletea), parte do ecossistema
Charm. Ela utiliza também [Bubbles](https://github.com/charmbracelet/bubbles)
(componentes prontos como `textinput`) e [Lipgloss](https://github.com/charmbracelet/lipgloss)
(estilos e layout).

### O padrão Model-Update-View

Bubble Tea segue a arquitetura Elm (Model-Update-View):

- **Model**: struct que armazena todo o estado da interface (tela ativa, seleção,
  consulta de pesquisa, status das ferramentas, plugins, dimensões do terminal).
- **Update**: função que recebe mensagens (`tea.Msg`) e retorna um novo modelo e
  comandos opcionais (`tea.Cmd`). É pura: não modifica o modelo original.
- **View**: função que renderiza o modelo como string para exibição no terminal.

Exemplo do fluxo:

```go
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {
    case tea.KeyMsg:
        return m.handleKeyMsg(msg)
    case tea.WindowSizeMsg:
        m.Width = msg.Width
        m.Height = msg.Height
        return m, nil
    }
    return m, nil
}
```

### Como funciona o estado da interface

O `Model` (em `internal/tui/model.go`) concentra o estado:

- `Screen`: tela ativa (Dashboard, Search, Doctor, Plugins, About).
- `Selected`: índice do item selecionado na lista.
- `SearchInput` / `SearchQuery`: estado do campo de pesquisa.
- `DoctorTools`: status das ferramentas (git, go, python, docker).
- `Plugins`: plugins instalados.
- `StatusMessage` / `StatusType`: mensagem temporária de feedback.

O estado é pré-carregado uma vez no `NewModel()` integrando com `internal/core`,
`internal/doctor` e `internal/plugins`, evitando verificações pesadas durante a
renderização.

### Como funciona a pesquisa

A pesquisa é acionada com a tecla `/` em qualquer tela do dashboard. Ela:

1. Foca o componente `textinput` (do pacote `bubbles/textinput`).
2. Filtra os itens do dashboard em tempo real à medida que o usuário digita.
3. Permite navegação com setas entre os resultados.
4. `Enter` seleciona um resultado; `Esc` volta ao dashboard sem selecionar.
5. A filtragem ignora maiúsculas/minúsculas e busca em título, descrição e categoria.

### Como os componentes são organizados

O pacote `internal/tui` está dividido por responsabilidade:

| Arquivo | Responsabilidade |
|---------|------------------|
| `tui.go` | Ponto de entrada e `Run()` do programa Bubble Tea |
| `model.go` | Estrutura `Model`, construtor `NewModel()`, getters, navegação |
| `update.go` | Lógica de `Update()` e handlers de teclado por tela |
| `view.go` | Renderização de cada tela (dashboard, pesquisa, doctor, plugins, about) |
| `styles/styles.go` | Paleta de cores, estilos `lipgloss`, header, footer, cards |

### Telas do dashboard

- **WORKSPACE**: Project Generator (implementado), Project Manager (planejado)
- **DEVELOPMENT**: Environment Doctor (implementado), Developer Tools (planejado), Automation Center (planejado)
- **ECOSYSTEM**: Plugin Manager (implementado), Community Plugins (planejado)
- **SYSTEM**: Settings (planejado), About ForgeCode (implementado)

Itens marcados como `Available: false` são exibidos como "[planejado]" e não
executam funcionalidades fictícias.

## 14. Convenções adotadas

- Comentários em documentação começam com o nome do tipo/função:
  `// Version é a versão atual do ForgeCode.`
- Nomes em inglês para código (padrão da comunidade Go)
- Um comando por arquivo dentro de `internal/cli`
- Nenhuma funcionalidade fictícia: só o que está implementado e testado

## 15. Próximos passos sugeridos

Para continuar aprendendo Go com este projeto:

1. Adicionar um novo subcomando Cobra (ex: `forgecode config`)
2. Implementar a execução real de tarefas em `internal/automation`
3. Implementar instalação de plugins via manifesto YAML
4. Adicionar testes de integração para os comandos CLI
5. Adicionar mais telas TUI para as funcionalidades planejadas
