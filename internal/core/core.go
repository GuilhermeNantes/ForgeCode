// Package core concentra as regras de negócio e a orquestração do ForgeCode.
// É o "cérebro" da aplicação: não depende de interfaces de usuário (CLI/TUI)
// e não deve importar pacotes de interface. Apenas expõe serviços que podem
// ser consumidos por cli, tui ou outros consumidores.
package core

import (
	"forgecode/internal/platform"
)

// Version é a versão atual do ForgeCode.
// Deve ser atualizada a cada nova release.
const Version = "0.1.0"

// AppName é o nome da aplicação.
const AppName = "ForgeCode"

// ForgeCode é a estrutura central da aplicação.
// Agrupa serviços e configurações que podem ser compartilhados entre módulos.
type ForgeCode struct {
	// Version é a versão da aplicação.
	Version string
	// Platform contém informações sobre o sistema operacional e arquitetura.
	Platform platform.Info
}

// New cria uma nova instância de ForgeCode com valores padrão.
func New() *ForgeCode {
	return &ForgeCode{
		Version:  Version,
		Platform: platform.NewInfo(),
	}
}

// VersionString retorna uma string formatada com versão, SO e arquitetura.
// Exemplo: "ForgeCode v0.1.0 (linux/amd64, go1.24.0)"
func (f *ForgeCode) VersionString() string {
	return AppName + " v" + f.Version + " (" + f.Platform.OS + "/" + f.Platform.Arch + ", " + f.Platform.GoVersion + ")"
}
