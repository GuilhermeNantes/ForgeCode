// Package init testa a lógica de negócio de criação de projetos.
package init

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTemplatesDisponiveisRetornaTodos(t *testing.T) {
	templates := TemplatesDisponíveis()
	if len(templates) == 0 {
		t.Fatal("deve haver pelo menos um template disponível")
	}

	ids := map[string]bool{}
	for _, t := range templates {
		ids[t.ID] = true
	}

	expected := []string{"python", "go", "node", "empty"}
	for _, id := range expected {
		if !ids[id] {
			t.Errorf("template '%s' não encontrado", id)
		}
	}
}

func TestBuscarTemplateExistente(t *testing.T) {
	tmpl := BuscarTemplate("go")
	if tmpl == nil {
		t.Fatal("template 'go' deve existir")
	}
	if tmpl.ID != "go" {
		t.Errorf("ID esperado 'go', obteve %q", tmpl.ID)
	}
	if tmpl.Nome == "" {
		t.Error("nome não deve estar vazio")
	}
}

func TestBuscarTemplateInexistente(t *testing.T) {
	if tmpl := BuscarTemplate("nao-existe"); tmpl != nil {
		t.Error("template inexistente deve retornar nil")
	}
}

func TestValidarNomeProjetoVazio(t *testing.T) {
	err := ValidarNomeProjeto("")
	if err == nil {
		t.Error("nome vazio deve retornar erro")
	}
}

func TestValidarNomeProjetoApenasEspacos(t *testing.T) {
	err := ValidarNomeProjeto("   ")
	if err == nil {
		t.Error("nome apenas com espaços deve retornar erro")
	}
}

func TestValidarNomeProjetoMuitoLongo(t *testing.T) {
	err := ValidarNomeProjeto(strings.Repeat("a", 101))
	if err == nil {
		t.Error("nome muito longo deve retornar erro")
	}
}

func TestValidarNomeProjetoCaracteresInvalidos(t *testing.T) {
	invalidos := []string{"meu projeto", "projeto!", "projeto@", "projeto#", "projeto$"}
	for _, nome := range invalidos {
		if err := ValidarNomeProjeto(nome); err == nil {
			t.Errorf("nome '%s' deve ser inválido", nome)
		}
	}
}

func TestValidarNomeProjetoValido(t *testing.T) {
	validos := []string{"meu-projeto", "meu_projeto", "meuprojeto", "Projeto123", "a-b_c"}
	for _, nome := range validos {
		if err := ValidarNomeProjeto(nome); err != nil {
			t.Errorf("nome '%s' deveria ser válido: %v", nome, err)
		}
	}
}

func TestCriarProjetoSucesso(t *testing.T) {
	dir := t.TempDir()
	origDir, _ := os.Getwd()
	t.Cleanup(func() { os.Chdir(origDir) })

	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}

	opcoes := Opcoes{
		NomeProjeto:    "meu-projeto",
		TemplateID:     "go",
		InicializarGit: true,
		CriarREADME:    true,
		IncluirCI:      true,
	}

	if err := CriarProjeto(opcoes); err != nil {
		t.Fatalf("não foi possível criar projeto: %v", err)
	}

	// Verifica arquivos criados.
	esperados := []string{
		"meu-projeto/main.go",
		"meu-projeto/go.mod",
		"meu-projeto/.gitignore",
		"meu-projeto/README.md",
		"meu-projeto/.github/workflows/ci.yml",
		"meu-projeto/.git",
	}
	for _, e := range esperados {
		if _, err := os.Stat(filepath.Join(dir, e)); err != nil {
			t.Errorf("arquivo/diretório esperado não encontrado: %s", e)
		}
	}

	// Verifica substituição do nome do projeto no go.mod.
	conteudo, err := os.ReadFile(filepath.Join(dir, "meu-projeto", "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(conteudo), "module meu-projeto") {
		t.Error("go.mod deve conter o nome do projeto substituído")
	}
}

func TestCriarProjetoNaoSobrescreve(t *testing.T) {
	dir := t.TempDir()
	origDir, _ := os.Getwd()
	t.Cleanup(func() { os.Chdir(origDir) })

	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}

	// Cria o diretório primeiro.
	if err := os.MkdirAll("meu-projeto", 0o755); err != nil {
		t.Fatal(err)
	}

	opcoes := Opcoes{
		NomeProjeto: "meu-projeto",
		TemplateID:  "go",
	}

	err := CriarProjeto(opcoes)
	if err == nil {
		t.Error("criar projeto em diretório existente deve retornar erro")
	}
	if !strings.Contains(err.Error(), "já existe") {
		t.Errorf("erro deve mencionar que já existe, obteve: %v", err)
	}
}

func TestCriarProjetoTemplateInvalido(t *testing.T) {
	dir := t.TempDir()
	origDir, _ := os.Getwd()
	t.Cleanup(func() { os.Chdir(origDir) })

	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}

	opcoes := Opcoes{
		NomeProjeto: "meu-projeto",
		TemplateID:  "linguagem-inexistente",
	}

	err := CriarProjeto(opcoes)
	if err == nil {
		t.Error("template inválido deve retornar erro")
	}
}

func TestResumoExibicao(t *testing.T) {
	opcoes := Opcoes{
		NomeProjeto:    "meu-projeto",
		TemplateID:     "go",
		InicializarGit: true,
		CriarREADME:    false,
		IncluirCI:      true,
	}
	resumo := ResumoExibicao(opcoes)
	if !strings.Contains(resumo, "meu-projeto") {
		t.Error("resumo deve conter o nome do projeto")
	}
	if !strings.Contains(resumo, "Go") {
		t.Error("resumo deve conter a linguagem")
	}
	if !strings.Contains(resumo, "sim") {
		t.Error("resumo deve conter 'sim' para Git")
	}
	if !strings.Contains(resumo, "não") {
		t.Error("resumo deve conter 'não' para README")
	}
}
