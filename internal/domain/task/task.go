package task

import (
	"encoding/json"
	"time"
)

type Status string

const (
	StatusNew        Status = "new"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

type Task struct {
	ID          int64           `json:"id"`
	Title       string          `json:"title"`
	Description string          `json:"description"`
	Status      Status          `json:"status"`

	RecurrenceType   string          `json:"recurrence_type"`
	RecurrenceConfig json.RawMessage `json:"recurrence_config"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (s Status) Valid() bool {
	switch s {
	case StatusNew, StatusInProgress, StatusDone:
		return true
	default:
		return false
	}
}



type DailyConfig struct {
	EveryNDays int       `json:"every_n_days"`
	StartDate  time.Time `json:"start_date"`
}

type MonthlyConfig struct {
	DaysOfMonth []int `json:"days_of_month"`
}

type DatesConfig struct {
	Dates []time.Time `json:"dates"`
}

type EvenOddConfig struct {
	Even bool `json:"even"`
}