package task

import (
	"context"
	"fmt"
	"strings"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
		now:  func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error) {
	normalized, err := s.validateCreateInput(input)
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		Title:          normalized.Title,
		Description:    normalized.Description,
		Status:         normalized.Status,
		DueDate:        normalized.DueDate,
		RecurrencyType: normalized.RecurrencyType,
		EveryNDays:     normalized.EveryNDays,
		DayOfMonth:     normalized.DayOfMonth,
		SpecificDates:  normalized.SpecificDates,
		IsEven:         normalized.IsEven,
	}
	now := s.now()
	model.CreatedAt = now
	model.UpdatedAt = now

	if model.DueDate == nil && model.RecurrencyType != nil {
		nextDue, err := calculateNextDueDate(now, *model.RecurrencyType, model.EveryNDays, model.DayOfMonth, model.SpecificDates, model.IsEven)
		if err != nil {
			return nil, err
		}
		model.DueDate = &nextDue
	}

	created, err := s.repo.Create(ctx, model)
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	normalized, err := s.validateUpdateInput(input)
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		ID:             id,
		Title:          normalized.Title,
		Description:    normalized.Description,
		Status:         normalized.Status,
		DueDate:        normalized.DueDate,
		RecurrencyType: normalized.RecurrencyType,
		EveryNDays:     normalized.EveryNDays,
		DayOfMonth:     normalized.DayOfMonth,
		SpecificDates:  normalized.SpecificDates,
		IsEven:         normalized.IsEven,
		UpdatedAt:      s.now(),
	}

	if model.DueDate == nil && model.RecurrencyType != nil {
		nextDue, err := calculateNextDueDate(s.now(), *model.RecurrencyType, model.EveryNDays, model.DayOfMonth, model.SpecificDates, model.IsEven)
		if err != nil {
			return nil, err
		}
		model.DueDate = &nextDue
	}

	updated, err := s.repo.Update(ctx, model)
	if err != nil {
		return nil, err
	}

	return updated, nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]taskdomain.Task, error) {
	return s.repo.List(ctx)
}

func (s *Service) validateRecurrencyParams(recType taskdomain.RecurrencyType, everyNDays *int, dayOfMonth *int, specificDates []string, isEven *bool) error {
	switch recType {
	case taskdomain.RecurrencyTypeDaily:
		if everyNDays == nil || *everyNDays <= 0 {
			return fmt.Errorf("%w: every_n_days must be positive for daily recurrency", ErrInvalidInput)
		}
	case taskdomain.RecurrencyTypeMonthly:
		if dayOfMonth == nil || *dayOfMonth < 1 || *dayOfMonth > 30 {
			return fmt.Errorf("%w: day_of_month must be between 1 and 30 for monthly recurrency", ErrInvalidInput)
		}
	case taskdomain.RecurrencyTypeEvenOdd:
		if isEven == nil {
			return fmt.Errorf("%w: is_even must be set for even_odd recurrency", ErrInvalidInput)
		}
	case taskdomain.RecurrencyTypeCustom:
		if len(specificDates) == 0 {
			return fmt.Errorf("%w: specific_dates must be provided for custom recurrency", ErrInvalidInput)
		}
		// Validate that at least one date is in the future
		now := s.now()
		var hasFutureDate bool
		for _, dateStr := range specificDates {
			d, err := time.Parse("2006-01-02", dateStr)
			if err != nil {
				continue
			}
			d = time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, now.Location())
			if d.After(now) {
				hasFutureDate = true
				break
			}
		}
		if !hasFutureDate {
			return fmt.Errorf("%w: no valid future dates in specific_dates", ErrInvalidInput)
		}
	}
	return nil
}

func (s *Service) validateCreateInput(input CreateInput) (CreateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return CreateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if input.Status == "" {
		input.Status = taskdomain.StatusNew
	}

	if !input.Status.Valid() {
		return CreateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	if input.RecurrencyType != nil && !input.RecurrencyType.Valid() {
		return CreateInput{}, fmt.Errorf("%w: invalid recurrency type", ErrInvalidInput)
	}

	if input.RecurrencyType != nil {
		if err := s.validateRecurrencyParams(*input.RecurrencyType, input.EveryNDays, input.DayOfMonth, input.SpecificDates, input.IsEven); err != nil {
			return CreateInput{}, err
		}
	}

	return input, nil
}

func (s *Service) validateUpdateInput(input UpdateInput) (UpdateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return UpdateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if !input.Status.Valid() {
		return UpdateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	if input.RecurrencyType != nil && !input.RecurrencyType.Valid() {
		return UpdateInput{}, fmt.Errorf("%w: invalid recurrency type", ErrInvalidInput)
	}

	if input.RecurrencyType != nil {
		if err := s.validateRecurrencyParams(*input.RecurrencyType, input.EveryNDays, input.DayOfMonth, input.SpecificDates, input.IsEven); err != nil {
			return UpdateInput{}, err
		}
	}

	return input, nil
}

func calculateNextDueDate(now time.Time, recType taskdomain.RecurrencyType, everyNDays *int, dayOfMonth *int, specificDates []string, isEven *bool) (time.Time, error) {
	switch recType {
	case taskdomain.RecurrencyTypeDaily:
		if everyNDays == nil || *everyNDays <= 0 {
			return time.Time{}, fmt.Errorf("every_n_days must be positive for daily recurrency")
		}
		return now.AddDate(0, 0, *everyNDays), nil
	case taskdomain.RecurrencyTypeMonthly:
		if dayOfMonth == nil || *dayOfMonth < 1 || *dayOfMonth > 30 {
			return time.Time{}, fmt.Errorf("day_of_month must be between 1 and 30 for monthly recurrency")
		}
		next := time.Date(now.Year(), now.Month(), *dayOfMonth, 0, 0, 0, 0, now.Location())
		if next.Before(now) {
			next = next.AddDate(0, 1, 0)
		}
		return next, nil
	case taskdomain.RecurrencyTypeEvenOdd:
		if isEven == nil {
			return time.Time{}, fmt.Errorf("is_even must be set for even_odd recurrency")
		}
		day := now.Day()
		targetParity := 0
		if *isEven {
			targetParity = 0
		} else {
			targetParity = 1
		}
		if day%2 == targetParity {
			return now, nil
		} else {
			// Next day with correct parity
			daysToAdd := 1
			return now.AddDate(0, 0, daysToAdd), nil
		}
	case taskdomain.RecurrencyTypeCustom:
		if len(specificDates) == 0 {
			return time.Time{}, fmt.Errorf("specific_dates must be provided for custom recurrency")
		}
		// Find next date from specific dates
		var next time.Time
		for _, dateStr := range specificDates {
			d, err := time.Parse("2006-01-02", dateStr)
			if err != nil {
				continue
			}
			d = time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, now.Location())
			if d.After(now) && (next.IsZero() || d.Before(next)) {
				next = d
			}
		}
		if next.IsZero() {
			return time.Time{}, fmt.Errorf("no valid future dates in specific_dates")
		}
		return next, nil
	default:
		return time.Time{}, fmt.Errorf("unknown recurrency type")
	}
}
