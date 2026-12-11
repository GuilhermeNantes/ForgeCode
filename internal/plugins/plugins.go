// Package plugins implementa a base arquitetural do sistema de plugins do ForgeCode.
//
// Filosofia de segurança:
//   - Plugins são processos externos (não código nativo carregado no processo do ForgeCode).
//   - A comunicação utiliza um protocolo versionado (via stdin/stdout ou gRPC futuro).
//   - Nenhum plugin de terceiros é instalado ou executado sem consentimento explícito do usuário.
//   - Nesta primeira versão, apenas a listagem de plugins locais é suportada.
//
// Requisitos futuros (não implementados nesta versão):
//   - Instalação, atualização e remoção de plugins.
//   - Execução arbitrária de plugins de terceiros.
//   - Registro central de plugins da comunidade.
package plugins

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Manifest representa o manifesto YAML de um plugin.
// Cada plugin local deve conter um arquivo manifesto com metadados.
type Manifest struct {
	// Name é o identificador único do plugin (ex: "formatador-go").
	Name string `yaml:"name"`
	// Version é a versão do plugin (semver recomendado).
	Version string `yaml:"version"`
	// Description é uma descrição curta do que o plugin faz.
	Description string `yaml:"description"`
	// ForgeCodeVersion indica a versão do ForgeCode com a qual o plugin é compatível.
	ForgeCodeVersion string `yaml:"forgecode_version"`
	// Entry é o caminho ou comando para executar o plugin (processo externo).
	Entry string `yaml:"entry"`
	// Enabled indica se o plugin está habilitado.
	Enabled bool `yaml:"enabled"`
}

// Plugin representa um plugin descoberto no sistema local.
type Plugin struct {
	// Manifest contém os metadados do plugin.
	Manifest Manifest
	// Path é o caminho do diretório do plugin no disco.
	Path string
	// Loaded indica se o manifesto foi carregado com sucesso.
	Loaded bool
	// Error contém um erro caso o carregamento tenha falhado.
	Error error
}

// Manager gerencia a descoberta e listagem de plugins locais.
type Manager struct {
	// pluginDir é o diretório onde os plugins locais são procurados.
	pluginDir string
}

// NewManager cria um novo gerenciador de plugins.
// pluginDir é o diretório raiz onde os plugins locais estão instalados.
func NewManager(pluginDir string) *Manager {
	return &Manager{
		pluginDir: pluginDir,
	}
}

// List localiza e carrega todos os plugins disponíveis no diretório local.
// Retorna uma lista de Plugin, incluindo aqueles que falharam ao carregar (com Error preenchido).
// Não executa nenhum plugin; apenas lê os manisfestos.
func (m *Manager) List() ([]Plugin, error) {
	entries, err := os.ReadDir(m.pluginDir)
	if err != nil {
		// Se o diretório não existe, não há plugins instalados (não é erro fatal).
		if os.IsNotExist(err) {
			return []Plugin{}, nil
		}
		return nil, fmt.Errorf("ler diretório de plugins: %w", err)
	}

	var plugins []Plugin
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		pluginPath := filepath.Join(m.pluginDir, entry.Name())
		p := m.loadPlugin(pluginPath, entry.Name())
		plugins = append(plugins, p)
	}

	return plugins, nil
}

// loadPlugin lê o manifesto de um único plugin.
// Procura por arquivo "manifest.yaml" ou "manifest.yml" dentro do diretório.
func (m *Manager) loadPlugin(dir, name string) Plugin {
	p := Plugin{
		Path: dir,
	}

	manifestPath := m.findManifest(dir)
	if manifestPath == "" {
		p.Error = fmt.Errorf("manifesto não encontrado em %s", dir)
		return p
	}

	data, err := os.ReadFile(manifestPath)
	if err != nil {
		p.Error = fmt.Errorf("ler manifesto: %w", err)
		return p
	}

	var manifest Manifest
	if err := yamlUnmarshal(data, &manifest); err != nil {
		p.Error = fmt.Errorf("parse manifesto: %w", err)
		return p
	}

	// Preenche valores padrão
	if manifest.Name == "" {
		manifest.Name = name
	}
	if manifest.Enabled == false {
		manifest.Enabled = true
	}

	p.Manifest = manifest
	p.Loaded = true
	return p
}

// findManifest procura por um arquivo de manifesto dentro do diretório do plugin.
func (m *Manager) findManifest(dir string) string {
	for _, name := range []string{"manifest.yaml", "manifest.yml"} {
		path := filepath.Join(dir, name)
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return ""
}

// yamlUnmarshal decodifica YAML em uma estrutura.
// Implementado como função separada para permitir troca de biblioteca YAML
// sem alterar o restante do pacote plugins.
func yamlUnmarshal(data []byte, v interface{}) error {
	return yaml.Unmarshal(data, v)
}
