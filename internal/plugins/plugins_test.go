package plugins

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewManager(t *testing.T) {
	m := NewManager("/tmp/forgecode-plugins-test")
	if m == nil {
		t.Fatal("NewManager() não deve retornar nil")
	}
}

func TestListEmptyDir(t *testing.T) {
	dir := t.TempDir()
	m := NewManager(dir)
	plugins, err := m.List()
	if err != nil {
		t.Fatalf("List() em diretório vazio não deve retornar erro: %v", err)
	}
	if len(plugins) != 0 {
		t.Errorf("esperava 0 plugins, obteve %d", len(plugins))
	}
}

func TestListWithPlugin(t *testing.T) {
	dir := t.TempDir()

	// Cria um plugin com manifesto válido
	pluginDir := filepath.Join(dir, "meu-plugin")
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatal(err)
	}
	manifest := `name: meu-plugin
version: 1.0.0
description: Plugin de teste
forgecode_version: "0.1.0"
entry: bin/meu-plugin
enabled: true
`
	if err := os.WriteFile(filepath.Join(pluginDir, "manifest.yaml"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}

	m := NewManager(dir)
	plugins, err := m.List()
	if err != nil {
		t.Fatalf("List() não deve retornar erro: %v", err)
	}
	if len(plugins) != 1 {
		t.Errorf("esperava 1 plugin, obteve %d", len(plugins))
	}
	p := plugins[0]
	if !p.Loaded {
		t.Error("plugin deve estar carregado")
	}
	if p.Error != nil {
		t.Errorf("não esperava erro ao carregar plugin: %v", p.Error)
	}
	if p.Manifest.Name != "meu-plugin" {
		t.Errorf("nome esperado 'meu-plugin', obteve %q", p.Manifest.Name)
	}
	if p.Manifest.Version != "1.0.0" {
		t.Errorf("versão esperada '1.0.0', obteve %q", p.Manifest.Version)
	}
	if !p.Manifest.Enabled {
		t.Error("plugin deve estar habilitado por padrão")
	}
}

func TestListSkipsNonDirectories(t *testing.T) {
	dir := t.TempDir()
	// Cria um arquivo (não diretório) dentro do diretório de plugins
	if err := os.WriteFile(filepath.Join(dir, "arquivo.txt"), []byte("olá"), 0o644); err != nil {
		t.Fatal(err)
	}
	m := NewManager(dir)
	plugins, err := m.List()
	if err != nil {
		t.Fatalf("List() não deve retornar erro: %v", err)
	}
	if len(plugins) != 0 {
		t.Errorf("arquivos não-diretório devem ser ignorados, obteve %d plugins", len(plugins))
	}
}

func TestListPluginWithoutManifest(t *testing.T) {
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "sem-manifesto")
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatal(err)
	}
	m := NewManager(dir)
	plugins, err := m.List()
	if err != nil {
		t.Fatalf("List() não deve retornar erro: %v", err)
	}
	if len(plugins) != 1 {
		t.Errorf("esperava 1 plugin (mesmo sem manifesto), obteve %d", len(plugins))
	}
	if plugins[0].Loaded {
		t.Error("plugin sem manifesto não deve estar carregado")
	}
	if plugins[0].Error == nil {
		t.Error("plugin sem manifesto deve reportar erro")
	}
}
