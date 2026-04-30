package task

import (
	"encoding/json"
	"errors"
	"fmt"
)

const (
	RecurrenceDaily   = "daily"
	RecurrenceMonthly = "monthly"
	RecurrenceDates   = "dates"
	RecurrenceEvenOdd = "even_odd"
)
// ---------------- PARSE CONFIG ----------------

func ParseConfig(t Task) (any, error) {
	if len(t.RecurrenceConfig) == 0 {
		return nil, errors.New("empty recurrence_config")
	}

	switch t.RecurrenceType {

	case RecurrenceDaily:
		var cfg DailyConfig
		if err := json.Unmarshal(t.RecurrenceConfig, &cfg); err != nil {
			return nil, fmt.Errorf("parse daily config: %w", err)
		}
		return cfg, nil

	case RecurrenceMonthly:
		var cfg MonthlyConfig
		if err := json.Unmarshal(t.RecurrenceConfig, &cfg); err != nil {
			return nil, fmt.Errorf("parse monthly config: %w", err)
		}
		return cfg, nil

	case RecurrenceDates:
		var cfg DatesConfig
		if err := json.Unmarshal(t.RecurrenceConfig, &cfg); err != nil {
			return nil, fmt.Errorf("parse dates config: %w", err)
		}
		return cfg, nil

	case RecurrenceEvenOdd:
		var cfg EvenOddConfig
		if err := json.Unmarshal(t.RecurrenceConfig, &cfg); err != nil {
			return nil, fmt.Errorf("parse even_odd config: %w", err)
		}
		return cfg, nil
	}

	return nil, fmt.Errorf("%w: unknown recurrence_type", ErrInvalidInput)
}

// ---------------- VALIDATE CONFIG ----------------

func ValidateConfig(t Task) error {
	if t.RecurrenceType == "" {
		return nil 
	}

	cfg, err := ParseConfig(t)
	if err != nil {
		return err
	}

	switch c := cfg.(type) {

	case DailyConfig:
		if c.EveryNDays <= 0 {
			return errors.New("every_n_days must be > 0")
		}
		if c.StartDate.IsZero() {
			return errors.New("start_date is required")
		}

	case MonthlyConfig:
		if len(c.DaysOfMonth) == 0 {
			return errors.New("days_of_month cannot be empty")
		}
		for _, d := range c.DaysOfMonth {
			if d < 1 || d > 30 {
				return errors.New("day must be between 1 and 30")
			}
		}

	case DatesConfig:
		if len(c.Dates) == 0 {
			return errors.New("dates cannot be empty")
		}

	case EvenOddConfig:
		// ок
	}

	return nil
}