package workflow

import "uuid"

type Workflow struct {
	ID          string
	Name        string
	Description string
	Tasks       []Task
}

func NewWorkflow(name string, description string) *Workflow {
	return &Workflow{
		ID:          uuid.New().String(),
		Name:        name,
		Description: description,
	}
}

func (w *Workflow) AddTask(task Task) {
	w.Tasks = append(w.Tasks, task)
}

func (w *Workflow) RemoveTask(taskID string) {
	for i, task := range w.Tasks {
		if task.ID == taskID {
			w.Tasks = append(w.Tasks[:i], w.Tasks[i+1:]...)
			return
		}
	}
}

func (w *Workflow) GetTasks() []Task {
	return w.Tasks
}
