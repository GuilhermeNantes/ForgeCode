// Package init contém a lógica de negócio para criação interativa de projetos.
//
// Esta é uma camada pura de regras de negócio: não depende de interfaces de
// usuário (CLI/TUI) e pode ser consumida por qualquer consumidor. Ela define:
//   - Templates de projeto disponíveis (linguagens).
//   - Validação do nome do projeto.
//   - Criação da estrutura de arquivos.
//   - Proteção contra sobrescrita de arquivos existentes.
package init

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Template representa um modelo de projeto que pode ser criado.
type Template struct {
	// ID é o identificador único do template (ex: "python", "go", "node").
	ID string
	// Nome é o nome exibido ao usuário.
	Nome string
	// Descricao é uma descrição curta do template.
	Descricao string
	// Arquivos é a lista de arquivos a serem criados com seu conteúdo inicial.
	Arquivos map[string]string
}

// TemplatesDisponíveis retorna os templates de projeto suportados.
// Novos templates podem ser adicionados aqui para extender o suporte a
// linguagens no futuro.
func TemplatesDisponíveis() []Template {
	return []Template{
		{
			ID:        "python",
			Nome:      "Python",
			Descricao: "Projeto Python com estrutura básica",
			Arquivos:  arquivosPython(),
		},
		{
			ID:        "go",
			Nome:      "Go",
			Descricao: "Projeto Go com módulo e exemplo",
			Arquivos:  arquivosGo(),
		},
		{
			ID:        "node",
			Nome:      "Node.js",
			Descricao: "Projeto Node.js com package.json",
			Arquivos:  arquivosNode(),
		},
		{
			ID:        "empty",
			Nome:      "Projeto Vazio",
			Descricao: "Estrutura mínima sem dependências",
			Arquivos:  arquivosVazio(),
		},
	}
}

// BuscarTemplate retorna o template com o ID informado, ou nil se não encontrado.
func BuscarTemplate(id string) *Template {
	for _, t := range TemplatesDisponíveis() {
		if t.ID == id {
			return &t
		}
	}
	return nil
}

// Opcoes representa as escolhas do usuário durante o assistente de init.
type Opcoes struct {
	// NomeProjeto é o nome do projeto a ser criado.
	NomeProjeto string
	// TemplateID é o ID do template escolhido (ex: "python", "go").
	TemplateID string
	// InicializarGit indica se o Git deve ser inicializado.
	InicializarGit bool
	// CriarREADME indica se um README.md deve ser criado.
	CriarREADME bool
	// IncluirCI indica se um arquivo de CI deve ser incluído.
	IncluirCI bool
}

// ValidarNomeProjeto valida se o nome do projeto é adequado.
// Retorna nil se válido, ou um erro descrevendo o problema.
func ValidarNomeProjeto(nome string) error {
	if strings.TrimSpace(nome) == "" {
		return errors.New("o nome do projeto não pode estar vazio")
	}
	if len(nome) > 100 {
		return errors.New("o nome do projeto é muito longo (máximo 100 caracteres)")
	}
	// Caracteres permitidos: letras, dígitos, hífen, underline
	for _, r := range nome {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') || r == '-' || r == '_') {
			return errors.New("o nome do projeto contém caracteres inválidos (use apenas letras, dígitos, hífen e underline)")
		}
	}
	return nil
}

// CriarProjeto cria a estrutura do projeto com base nas opções fornecidas.
// Não sobrescreve arquivos existentes sem autorização.
// Não executa comandos destrutivos nem instala dependências automaticamente.
func CriarProjeto(opcoes Opcoes) error {
	if err := ValidarNomeProjeto(opcoes.NomeProjeto); err != nil {
		return err
	}

	template := BuscarTemplate(opcoes.TemplateID)
	if template == nil {
		return fmt.Errorf("template não encontrado: %s", opcoes.TemplateID)
	}

	// Determina o diretório do projeto (diretório atual + nome do projeto).
	dirProjeto := filepath.Join(".", opcoes.NomeProjeto)

	// Verifica se o diretório já existe.
	if _, err := os.Stat(dirProjeto); err == nil {
		return fmt.Errorf("o diretório '%s' já existe", dirProjeto)
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("não foi possível verificar o diretório '%s': %w", dirProjeto, err)
	}

	// Cria o diretório do projeto.
	if err := os.MkdirAll(dirProjeto, 0o755); err != nil {
		return fmt.Errorf("não foi possível criar o diretório '%s': %w", dirProjeto, err)
	}

	// Cria os arquivos do template (substituindo {{NOME_PROJETO}} pelo nome real).
	for nomeArquivo, conteudo := range template.Arquivos {
		caminho := filepath.Join(dirProjeto, nomeArquivo)
		if existe, _ := arquivoExiste(caminho); existe {
			return fmt.Errorf("arquivo já existe e não será sobrescrito: %s", caminho)
		}
		conteudo = strings.ReplaceAll(conteudo, "{{NOME_PROJETO}}", opcoes.NomeProjeto)
		if err := os.WriteFile(caminho, []byte(conteudo), 0o644); err != nil {
			return fmt.Errorf("não foi possível criar o arquivo '%s': %w", caminho, err)
		}
	}

	// Cria README se solicitado.
	if opcoes.CriarREADME {
		caminho := filepath.Join(dirProjeto, "README.md")
		if existe, _ := arquivoExiste(caminho); existe {
			return fmt.Errorf("arquivo já existe e não será sobrescrito: %s", caminho)
		}
		conteudo := "# " + opcoes.NomeProjeto + "\n\nProjeto criado com o ForgeCode.\n"
		if err := os.WriteFile(caminho, []byte(conteudo), 0o644); err != nil {
			return fmt.Errorf("não foi possível criar o README: %w", err)
		}
	}

	// Cria arquivo de CI se solicitado.
	if opcoes.IncluirCI {
		caminho := filepath.Join(dirProjeto, ".github", "workflows", "ci.yml")
		if existe, _ := arquivoExiste(caminho); existe {
			return fmt.Errorf("arquivo já existe e não será sobrescrito: %s", caminho)
		}
		if err := os.MkdirAll(filepath.Dir(caminho), 0o755); err != nil {
			return fmt.Errorf("não foi possível criar diretório de CI: %w", err)
		}
		conteudo := ciWorkflow(opcoes.TemplateID)
		if err := os.WriteFile(caminho, []byte(conteudo), 0o644); err != nil {
			return fmt.Errorf("não foi possível criar o arquivo de CI: %w", err)
		}
	}

	// Inicializa Git se solicitado (apenas cria o diretório .git se não existir).
	if opcoes.InicializarGit {
		caminhoGit := filepath.Join(dirProjeto, ".git")
		if existe, _ := arquivoExiste(caminhoGit); existe {
			return fmt.Errorf("repositório Git já existe em: %s", caminhoGit)
		}
		if err := os.MkdirAll(caminhoGit, 0o755); err != nil {
			return fmt.Errorf("não foi possível inicializar Git: %w", err)
		}
	}

	return nil
}

// arquivoExiste verifica se um arquivo ou diretório já existe.
func arquivoExiste(caminho string) (bool, error) {
	_, err := os.Stat(caminho)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

// arquivosPython retorna os arquivos padrão para um projeto Python.
func arquivosPython() map[string]string {
	return map[string]string{
		"main.py": `def main():
    print("Olá, ForgeCode!")

if __name__ == "__main__":
    main()
`,
		"requirements.txt": "",
		".gitignore":       "__pycache__/\n*.pyc\n.env\n",
	}
}

// arquivosGo retorna os arquivos padrão para um projeto Go.
func arquivosGo() map[string]string {
	return map[string]string{
		"go.mod": `module ` + "{{NOME_PROJETO}}" + `

go 1.24
`,
		"main.go": `package main

import "fmt"

func main() {
    fmt.Println("Olá, ForgeCode!")
}
`,
		".gitignore": "bin/\n*.exe\n.env\n",
	}
}

// arquivosNode retorna os arquivos padrão para um projeto Node.js.
func arquivosNode() map[string]string {
	return map[string]string{
		"package.json": `{
  "name": "{{NOME_PROJETO}}",
  "version": "1.0.0",
  "description": "Projeto criado com o ForgeCode",
  "main": "index.js",
  "scripts": {
    "start": "node index.js"
  }
}
`,
		"index.js": `console.log("Olá, ForgeCode!");
`,
		".gitignore": "node_modules/\n.env\n",
	}
}

// arquivosVazio retorna os arquivos para um projeto vazio.
func arquivosVazio() map[string]string {
	return map[string]string{
		".gitignore": ".env\n",
	}
}

// ciWorkflow retorna o conteúdo do arquivo de CI para o template informado.
func ciWorkflow(templateID string) string {
	return `# name: CI

on:
  push:
    branches: [ main ]
  pull_request:
    branches: [ main ]

jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - name: Verificar ambiente
        run: echo "Ambiente pronto para " + "` + templateID + `"
`
}

// ResumoExibicao retorna uma string legível resumindo as escolhas do usuário.
func ResumoExibicao(opcoes Opcoes) string {
	var b strings.Builder
	b.WriteString("Resumo das escolhas:\n")
	b.WriteString(fmt.Sprintf("  Nome do projeto: %s\n", opcoes.NomeProjeto))
	b.WriteString(fmt.Sprintf("  Linguagem: %s\n", BuscarTemplate(opcoes.TemplateID).Nome))
	b.WriteString(fmt.Sprintf("  Inicializar Git: %s\n", simNao(opcoes.InicializarGit)))
	b.WriteString(fmt.Sprintf("  Criar README: %s\n", simNao(opcoes.CriarREADME)))
	b.WriteString(fmt.Sprintf("  Incluir CI: %s\n", simNao(opcoes.IncluirCI)))
	return b.String()
}

func simNao(v bool) string {
	if v {
		return "sim"
	}
	return "não"
}
