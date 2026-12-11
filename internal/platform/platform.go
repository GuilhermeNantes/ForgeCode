// Package platform abstrai informações do sistema operacional e arquitetura.
// Fornece dados multiplataforma (Linux, Windows, macOS) utilizados pelos
// demais pacotes do ForgeCode, como version e doctor.
package platform

import "runtime"

// Info contém informações sobre a plataforma onde o ForgeCode está rodando.
type Info struct {
	// OS é o sistema operacional (ex: linux, windows, darwin).
	OS string
	// Arch é a arquitetura do processador (ex: amd64, arm64).
	Arch string
	// GoVersion é a versão do compilador Go utilizada.
	GoVersion string
}

// NewInfo constrói uma instância de Info preenchida com os dados do ambiente atual.
// Utiliza os pacotes padrões runtime, que são seguros e multiplataforma.
func NewInfo() Info {
	return Info{
		OS:        runtime.GOOS,
		Arch:      runtime.GOARCH,
		GoVersion: runtime.Version(),
	}
}

// IsLinux retorna true se o sistema atual for Linux.
func (i Info) IsLinux() bool {
	return i.OS == "linux"
}

// IsWindows retorna true se o sistema atual for Windows.
func (i Info) IsWindows() bool {
	return i.OS == "windows"
}

// IsDarwin retorna true se o sistema atual for macOS.
func (i Info) IsDarwin() bool {
	return i.OS == "darwin"
}
