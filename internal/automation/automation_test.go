package automation

import (
	"testing"
)

func TestNewTask(t *testing.T) {
	params := map[string]string{"cmd": "echo olá"}
	task := NewTask("imprimir", "shell", params)
	if task.Name != "imprimir" {
		t.Errorf("nome esperado 'imprimir', obteve %q", task.Name)
	}
	if task.Type != "shell" {
		t.Errorf("tipo esperado 'shell', obteve %q", task.Type)
	}
	if task.Params["cmd"] != "echo olá" {
		t.Errorf("parâmetro cmd esperado 'echo olá', obteve %q", task.Params["cmd"])
	}
}

func TestNewPipelineAndAddTask(t *testing.T) {
	p := NewPipeline("meu-pipeline")
	if p.Name != "meu-pipeline" {
		t.Errorf("nome esperado 'meu-pipeline', obteve %q", p.Name)
	}
	if len(p.Tasks) != 0 {
		t.Errorf("pipeline novo deve ter 0 tarefas, obteve %d", len(p.Tasks))
	}

	p.AddTask(NewTask("t1", "shell", nil))
	if len(p.Tasks) != 1 {
		t.Errorf("depois de AddTask, esperado 1 tarefa, obteve %d", len(p.Tasks))
	}
}
