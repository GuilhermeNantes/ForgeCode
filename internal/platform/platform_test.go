package platform

import "testing"

func TestNewInfo(t *testing.T) {
	info := NewInfo()
	if info.OS == "" {
		t.Error("OS não deve estar vazio")
	}
	if info.Arch == "" {
		t.Error("Arch não deve estar vazio")
	}
	if info.GoVersion == "" {
		t.Error("GoVersion não deve estar vazio")
	}
}

func TestPlatformMethods(t *testing.T) {
	info := NewInfo()

	// Exatamente um dos métodos deve retornar true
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
		t.Errorf("exatamente um método de plataforma deve ser true, obteve %d", count)
	}
}
