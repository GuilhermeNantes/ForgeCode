// Package automation é a base do Engine de Automação do ForgeCode.
//
// Nesta primeira versão, o pacote apenas declara a estrutura e os tipos que
// permitirão, no futuro, a definição e execução de tarefas automatizadas.
// Nenhuma tarefa é executada automaticamente sem configuração explícita do usuário.
//
// Filosofia:
//   - Automações são definidas em arquivos YAML.
//   - Cada tarefa tem um nome, um tipo e parâmetros.
//   - A execução é controlada pelo usuário (não ocorre em segundo plano sem consentimento).
package automation

// Task representa uma tarefa de automação.
type Task struct {
	// Name é o identificador da tarefa.
	Name string `yaml:"name"`
	// Type indica o tipo de tarefa (ex: "shell", "git", "notify").
	Type string `yaml:"type"`
	// Params contém parâmetros específicos do tipo de tarefa.
	Params map[string]string `yaml:"params"`
}

// Pipeline é uma sequência ordenada de tarefas.
type Pipeline struct {
	// Name é o nome do pipeline.
	Name string `yaml:"name"`
	// Tasks é a lista de tarefas a serem executadas em ordem.
	Tasks []Task `yaml:"tasks"`
}

// NewTask cria uma nova tarefa com os parâmetros fornecidos.
func NewTask(name, taskType string, params map[string]string) Task {
	return Task{
		Name:   name,
		Type:   taskType,
		Params: params,
	}
}

// NewPipeline cria um novo pipeline vazio.
func NewPipeline(name string) Pipeline {
	return Pipeline{
		Name:  name,
		Tasks: []Task{},
	}
}

// AddTask adiciona uma tarefa ao pipeline.
func (p *Pipeline) AddTask(task Task) {
	p.Tasks = append(p.Tasks, task)
}
