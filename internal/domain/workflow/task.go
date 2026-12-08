package workflow

import "uuid"

type Task struct {
	ID            string
	Name          string
	Description   string
	Payload       *string
	JobType       string
	Dependencies  []string
	Configuration map[string]any
}

func NewTask(name, description string, jobType string, dependencies []string, configuration map[string]any, payload *string) *Task {
	return &Task{
		ID:            uuid.New().String(),
		Name:          name,
		Description:   description,
		Payload:       payload,
		JobType:       jobType,
		Dependencies:  dependencies,
		Configuration: configuration,
	}
}

func (t *Task) UpdateConfiguration(configuration map[string]any) {
	t.Configuration = configuration
}

func (t *Task) AddDependency(taskID string) {
	t.Dependencies = append(t.Dependencies, taskID)
}

func (t *Task) RemoveDependency(taskID string) {
	for i, dep := range t.Dependencies {
		if dep == taskID {
			t.Dependencies = append(t.Dependencies[:i], t.Dependencies[i+1:]...)
			return
		}
	}
}
