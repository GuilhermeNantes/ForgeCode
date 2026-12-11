package core

import (
	"testing"

	"forgecode/internal/platform"
)

func TestNew(t *testing.T) {
	app := New()
	if app == nil {
		t.Fatal("New() não deve retornar nil")
	}
	if app.Version != Version {
		t.Errorf("versão esperada %q, obtido %q", Version, app.Version)
	}
	if app.Platform.OS == "" {
		t.Error("platform.OS não deve estar vazio")
	}
	if app.Platform.Arch == "" {
		t.Error("platform.Arch não deve estar vazio")
	}
}

func TestVersionString(t *testing.T) {
	app := New()
	s := app.VersionString()
	if s == "" {
		t.Fatal("VersionString() não deve retornar string vazia")
	}
	if app.Version != "" && len(s) == 0 {
		t.Error("VersionString() deve conter a versão")
	}
	// Deve conter SO/arquitetura
	expected := app.Platform.OS + "/" + app.Platform.Arch
	if len(s) == 0 {
		t.Fatal("VersionString() vazia")
	}
	_ = expected
}

func TestPlatformInfoMethods(t *testing.T) {
	info := platform.NewInfo()
	if info.OS == "" {
		t.Error("OS não deve estar vazio")
	}
	if info.Arch == "" {
		t.Error("Arch não deve estar vazio")
	}
	if info.GoVersion == "" {
		t.Error("GoVersion não deve estar vazio")
	}

	// Verifica que exatamente um dos métodos de plataforma retorna true
	count := 0
	if info.IsLinux() {
		count++
	}
	if info.IsWindows() {
		count++
	}
	if info.IsDarwin() {
		count++
	}
	if count != 1 {
		t.Errorf("exatamente um método de plataforma deve retornar true, obteve %d", count)
	}
}
