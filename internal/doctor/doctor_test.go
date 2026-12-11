package doctor

import (
	"testing"
)

func TestCheckAvailableTool(t *testing.T) {
	// "go" deve estar disponível no ambiente de desenvolvimento/CI
	tool := Check("go")
	if !tool.Available {
		t.Error("esperava que 'go' estivesse disponível")
	}
	if tool.Path == "" {
		t.Error("caminho do 'go' não deve estar vazio quando disponível")
	}
}

func TestCheckMissingTool(t *testing.T) {
	// Uma ferramenta quase certamente inexistente
	tool := Check("ferramenta-que-nao-existe-xyz-12345")
	if tool.Available {
		t.Error("não esperava que 'ferramenta-que-nao-existe-xyz-12345' estivesse disponível")
	}
	if tool.Path != "" {
		t.Error("caminho deve estar vazio quando a ferramenta não está disponível")
	}
}

func TestCheckAllReturnsMap(t *testing.T) {
	tools := CheckAll()
	if len(tools) == 0 {
		t.Error("CheckAll() deve retornar pelo menos uma ferramenta")
	}
	// Verifica que as ferramentas esperadas estão presentes
	for _, name := range []string{"git", "go", "docker"} {
		if _, ok := tools[name]; !ok {
			t.Errorf("CheckAll() deve conter a ferramenta %q", name)
		}
	}
}

func TestSummary(t *testing.T) {
	tools := map[string]Tool{
		"go":  {Name: "go", Available: true, Path: "/usr/bin/go", Version: "go1.24.0"},
		"git": {Name: "git", Available: false},
	}
	s := Summary(tools)
	if len(s) == 0 {
		t.Error("Summary() não deve retornar string vazia")
	}
}
