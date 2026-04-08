package task

import "time"

type Status string

const (
	StatusNew        Status = "new"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

type RecurrencyType string

const (
	RecurrencyTypeDaily   RecurrencyType = "daily"
	RecurrencyTypeMonthly RecurrencyType = "monthly"
	RecurrencyTypeCustom  RecurrencyType = "custom"
	RecurrencyTypeEvenOdd RecurrencyType = "even_odd"
)

type Task struct {
	ID             int64           `json:"id"`
	Title          string          `json:"title"`
	Description    string          `json:"description"`
	Status         Status          `json:"status"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
	DueDate        *time.Time      `json:"due_date,omitempty"`
	RecurrencyType *RecurrencyType `json:"recurrency_type,omitempty"`
	EveryNDays     *int            `json:"every_n_days,omitempty"`
	DayOfMonth     *int            `json:"day_of_month,omitempty"`
	SpecificDates  []string        `json:"specific_dates,omitempty"` // YYYY-MM-DD
	IsEven         *bool           `json:"is_even,omitempty"`
}

func (s Status) Valid() bool {
	switch s {
	case StatusNew, StatusInProgress, StatusDone:
		return true
	default:
		return false
	}
}

func (r RecurrencyType) Valid() bool {
	switch r {
	case RecurrencyTypeDaily, RecurrencyTypeMonthly, RecurrencyTypeCustom, RecurrencyTypeEvenOdd:
		return true
	default:
		return false
	}
}
