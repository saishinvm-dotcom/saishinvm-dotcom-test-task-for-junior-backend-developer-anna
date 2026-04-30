package handlers

import (
	"encoding/json"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type taskMutationDTO struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`

	RecurrenceType   string `json:"recurrence_type"`
	RecurrenceConfig any    `json:"recurrence_config"`
}

type taskDTO struct {
	ID          int64             `json:"id"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`

	RecurrenceType   string `json:"recurrence_type"`
	RecurrenceConfig any    `json:"recurrence_config"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func newTaskDTO(task *taskdomain.Task) taskDTO {
	var cfg any
	if len(task.RecurrenceConfig) > 0 {
		_ = json.Unmarshal(task.RecurrenceConfig, &cfg)
	}

	return taskDTO{
		ID:               task.ID,
		Title:            task.Title,
		Description:      task.Description,
		Status:           task.Status,
		RecurrenceType:   task.RecurrenceType,
		RecurrenceConfig: cfg,
		CreatedAt:        task.CreatedAt,
		UpdatedAt:        task.UpdatedAt,
	}
}