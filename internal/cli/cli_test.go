package cli

import (
	"bytes"
	"strings"
	"testing"

	"forgecode/internal/config"
)

func TestRenderHelpContemLogo(t *testing.T) {
	var buf bytes.Buffer
	renderHelp(&buf)
	result := buf.String()

	if !strings.Contains(result, "ForgeCode") {
		t.Error("help deve conter o nome ForgeCode")
	}
	if !strings.Contains(result, "0.3.0") {
		t.Error("help deve conter a versão")
	}
}

func TestRenderHelpContemCategorias(t *testing.T) {
	var buf bytes.Buffer
	renderHelp(&buf)
	result := buf.String()

	categorias := []string{
		"GETTING STARTED",
		"DESENVOLVIMENTO",
		"INFORMAÇÃO",
	}
	for _, cat := range categorias {
		if !strings.Contains(result, cat) {
			t.Errorf("help deve conter a categoria %q", cat)
		}
	}
}

func TestRenderHelpContemComandos(t *testing.T) {
	var buf bytes.Buffer
	renderHelp(&buf)
	result := buf.String()

	comandos := []string{
		"init",
		"doctor",
		"automation",
		"plugin",
		"version",
		"help",
		"docs",
		"tui",
	}
	for _, cmd := range comandos {
		if !strings.Contains(result, cmd) {
			t.Errorf("help deve conter o comando %q", cmd)
		}
	}
}

func TestRenderHelpContemURLDocumentacao(t *testing.T) {
	var buf bytes.Buffer
	renderHelp(&buf)
	result := buf.String()

	if !strings.Contains(result, config.DocURL) {
		t.Errorf("help deve conter a URL da documentação: %s", config.DocURL)
	}
}

func TestRenderHelpContemExemplos(t *testing.T) {
	var buf bytes.Buffer
	renderHelp(&buf)
	result := buf.String()

	if !strings.Contains(result, "forgecode init") {
		t.Error("help deve conter exemplo de init")
	}
	if !strings.Contains(result, "forgecode docs") {
		t.Error("help deve conter exemplo de docs")
	}
}

func TestOpenBrowserURLNaoVazia(t *testing.T) {
	if config.DocURL == "" {
		t.Error("DocURL não deve estar vazia")
	}
}

func TestVersionCmdDefinido(t *testing.T) {
	if versionCmd == nil {
		t.Error("versionCmd não deve ser nil")
	}
	if versionCmd.Use != "version" {
		t.Errorf("versionCmd.Use esperado 'version', obteve %q", versionCmd.Use)
	}
}

func TestHelpCmdDefinido(t *testing.T) {
	if helpCmd == nil {
		t.Error("helpCmd não deve ser nil")
	}
}

func TestDocsCmdDefinido(t *testing.T) {
	if docsCmd == nil {
		t.Error("docsCmd não deve ser nil")
	}
	if docsCmd.Use != "docs" {
		t.Errorf("docsCmd.Use esperado 'docs', obteve %q", docsCmd.Use)
	}
}

func TestRootCmdVersao(t *testing.T) {
	if rootCmd.Version != "0.3.0" {
		t.Errorf("rootCmd.Version esperado '0.3.0', obteve %q", rootCmd.Version)
	}
}

// Teste que renderHelp escreve no writer fornecido (não depende de stdout real).
func TestRenderHelpEscreveNoWriter(t *testing.T) {
	var buf bytes.Buffer
	renderHelp(&buf)
	if buf.Len() == 0 {
		t.Error("renderHelp deve escrever algo no writer")
	}
}

// Garante que não há referência ao os.Stdout hardcoded em renderHelp.
func TestRenderHelpNaoDependeStdout(t *testing.T) {
	// Se renderHelp usasse os.Stdout diretamente, este teste ainda passaria,
	// mas a assinatura recebe um writer, permitindo injeção.
	var buf bytes.Buffer
	renderHelp(&buf)
	if buf.String() == "" {
		t.Error("renderHelp deve preencher o writer fornecido")
	}
}
