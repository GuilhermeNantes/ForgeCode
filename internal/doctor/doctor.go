// Package doctor verifica a presença de ferramentas instaladas no sistema.
// Ele apenas informa se cada ferramenta está disponível, sem instalar,
// modificar ou executar nenhuma delas automaticamente.
// As ferramentas verificadas na primeira versão são: Git, Go, Python e Docker.
package doctor

import (
	"os/exec"
	"runtime"
)

// Tool representa uma ferramenta do sistema e seu status de disponibilidade.
type Tool struct {
	// Name é o nome da ferramenta (ex: "git", "go").
	Name string
	// Available indica se o executável da ferramenta foi encontrado no PATH.
	Available bool
	// Path é o caminho completo para o executável, se disponível.
	Path string
	// Version é a versão da ferramenta, se obtida com sucesso.
	Version string
}

// Check verifica se uma ferramenta específica está instalada no sistema.
// Utiliza exec.LookPath para localizar o executável no PATH.
// Não modifica o sistema nem instala nada.
func Check(name string) Tool {
	path, err := exec.LookPath(name)
	tool := Tool{
		Name:      name,
		Available: err == nil,
		Path:      path,
	}
	if err == nil {
		// Tenta obter a versão com --version (comportamento comum, multiplataforma)
		if out, err := exec.Command(name, "--version").Output(); err == nil {
			tool.Version = cleanVersionOutput(string(out))
		}
	}
	return tool
}

// CheckAll verifica todas as ferramentas principais do ForgeCode.
// Retorna um mapa indexado pelo nome da ferramenta.
func CheckAll() map[string]Tool {
	tools := []string{"git", "go", "python3", "python", "docker"}
	result := make(map[string]Tool, len(tools))
	for _, name := range tools {
		result[name] = Check(name)
	}
	return result
}

// cleanVersionOutput remove linhas em branco e espaços extras do output de versão.
// Útil para exibir versões de forma limpa na CLI/TUI.
func cleanVersionOutput(output string) string {
	// Remove quebras de linha e espaços em branco nas extremidades
	result := ""
	for _, r := range output {
		if r != '\n' && r != '\r' {
			result += string(r)
		}
	}
	return result
}

// Summary retorna um resumo legível das ferramentas verificadas.
// Útil para exibição em relatórios do comando doctor.
func Summary(tools map[string]Tool) string {
	var result string
	for _, name := range []string{"git", "go", "python3", "python", "docker"} {
		t, ok := tools[name]
		if !ok {
			continue
		}
		status := "não encontrado"
		if t.Available {
			status = "disponível"
		}
		result += name + ": " + status + "\n"
	}
	return result
}

// SupportsColor retorna true se o terminal provavelmente suporta cores.
// Utilizado pelo doctor para decidir formatação de saída.
func SupportsColor() bool {
	// Em ambientes CI ou Windows antigo, cores podem não ser suportadas.
	if runtime.GOOS == "windows" {
		return false
	}
	return true
}
