// Command forgecode é o ponto de entrada da aplicação ForgeCode.
//
// Utiliza a biblioteca Cobra para definir a interface de linha de comando.
// Os comandos implementados nesta versão:
//   - version: exibe versão, SO e arquitetura
//   - help: exibe ajuda (fornecido automaticamente pelo Cobra)
//   - init: cria a estrutura inicial de um projeto
//   - doctor: verifica ferramentas instaladas no sistema
//   - plugin: lista plugins locais (subcomando: list)
package main

import (
	"forgecode/internal/cli"
)

func main() {
	cli.Execute()
}
