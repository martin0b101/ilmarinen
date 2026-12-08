package model

import "uuid"


type TaskModel struct {
	ID uuid.UUID `db:"id"`
	WorkflowID uuid.UUID `db:"workflow_id"`
	Name string `db:"name"`
	JobType string `db:"job_type"`
	Payload string `db:"payload"`
	Description string `db:"description"`
	Dependecies []string `db:"dependecies"`
	Configuration map[string]any `db:"configuration"`
}