# ForgeCode

Modular Developer Toolkit — uma plataforma de ferramentas para desenvolvedores,
desde iniciantes até profissionais.

## Filosofia

ForgeCode combina três conceitos:

- **Developer Toolkit** — ferramentas de desenvolvimento essenciais
- **Automation Engine** — automação de tarefas repetitivas
- **Development Environment Manager** — gerenciamento de ambientes de desenvolvimento

O projeto é modular, extensível e preparado para receber plugins desenvolvidos pela comunidade.

## Tecnologias

- [Go](https://go.dev/) como linguagem principal
- [Cobra](https://github.com/spf13/cobra) para CLI
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) para TUI
- [YAML](https://yaml.org/) para configurações
- [GitHub Actions](https://github.com/features/actions) para CI

## Estrutura do projeto

```
forgecode/
├── cmd/forgecode/          # Ponto de entrada da aplicação
├── internal/
│   ├── cli/                # Interface de linha de comando (Cobra)
│   ├── tui/                # Interface de terminal (Bubble Tea)
│   ├── core/               # Regras de negócio e orquestração
│   ├── plugins/            # Sistema de plugins
│   ├── automation/         # Engine de automação
│   ├── doctor/             # Verificação de ferramentas do sistema
│   └── platform/           # Abstração de plataforma (OS/arquitetura)
├── templates/              # Templates de projetos
├── configs/                # Arquivos de configuração YAML
├── docs/                   # Documentação
├── .github/workflows/ci.yml # Integração contínua
├── go.mod                  # Módulo Go
├── Makefile                # Comandos de desenvolvimento
├── README.md               # Este arquivo
└── LICENSE                 # Licença MIT
```

## Primeiros comandos

```bash
forgecode version   # Exibe versão, SO e arquitetura
forgecode help      # Exibe ajuda
forgecode init      # Cria estrutura inicial de um projeto
forgecode doctor    # Verifica ferramentas instaladas (Git, Go, Python, Docker)
forgecode plugin list  # Lista plugins locais
```

## Como executar

### Pré-requisitos

- Go 1.24 ou superior

### Executar localmente

```bash
# Clonar ou baixar o repositório
cd forgecode

# Baixar dependências
go mod tidy

# Executar
go run ./cmd/forgecode version
go run ./cmd/forgecode doctor

# Executar testes
go test ./...

# Construir binário
go build -o forgecode ./cmd/forgecode
```

### Usando o Makefile

```bash
make test     # Executa todos os testes
make build    # Constrói o binário
make fmt      # Formata o código
make vet      # Executa go vet
make ci       # Executa fmt, vet, test e build (como no CI)
```

## Documentação de aprendizado

Veja `docs/LEARNING.md` para uma explicação da estrutura do projeto e dos principais
conceitos de Go utilizados.

## Licença

[MIT](LICENSE)
