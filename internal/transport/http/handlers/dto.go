package handlers

import (
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type taskMutationDTO struct {
	Title          string                     `json:"title"`
	Description    string                     `json:"description"`
	Status         taskdomain.Status          `json:"status"`
	DueDate        *time.Time                 `json:"due_date,omitempty"`
	RecurrencyType *taskdomain.RecurrencyType `json:"recurrency_type,omitempty"`
	EveryNDays     *int                       `json:"every_n_days,omitempty"`
	DayOfMonth     *int                       `json:"day_of_month,omitempty"`
	SpecificDates  []string                   `json:"specific_dates,omitempty"`
	IsEven         *bool                      `json:"is_even,omitempty"`
}

type taskDTO struct {
	ID             int64                      `json:"id"`
	Title          string                     `json:"title"`
	Description    string                     `json:"description"`
	Status         taskdomain.Status          `json:"status"`
	CreatedAt      time.Time                  `json:"created_at"`
	UpdatedAt      time.Time                  `json:"updated_at"`
	DueDate        *time.Time                 `json:"due_date,omitempty"`
	RecurrencyType *taskdomain.RecurrencyType `json:"recurrency_type,omitempty"`
	EveryNDays     *int                       `json:"every_n_days,omitempty"`
	DayOfMonth     *int                       `json:"day_of_month,omitempty"`
	SpecificDates  []string                   `json:"specific_dates,omitempty"`
	IsEven         *bool                      `json:"is_even,omitempty"`
}

func newTaskDTO(task *taskdomain.Task) taskDTO {
	return taskDTO{
		ID:             task.ID,
		Title:          task.Title,
		Description:    task.Description,
		Status:         task.Status,
		CreatedAt:      task.CreatedAt,
		UpdatedAt:      task.UpdatedAt,
		DueDate:        task.DueDate,
		RecurrencyType: task.RecurrencyType,
		EveryNDays:     task.EveryNDays,
		DayOfMonth:     task.DayOfMonth,
		SpecificDates:  task.SpecificDates,
		IsEven:         task.IsEven,
	}
}
