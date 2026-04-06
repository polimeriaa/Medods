package schedule

import (
	"context"
	"fmt"
	"strings"
	"time"

	scheduledomain "example.com/taskservice/internal/domain/schedule"
	taskdomain "example.com/taskservice/internal/domain/task"
)

const generateHorizonDays = 30

type Service struct {
	repo     Repository
	taskRepo TaskRepository
	now      func() time.Time
}

func NewService(repo Repository, taskRepo TaskRepository) *Service {
	return &Service{
		repo:     repo,
		taskRepo: taskRepo,
		now:      func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*scheduledomain.Schedule, error) {
	normalized, err := validateInput(input.Title, input.Description, input.Type, input.Interval, input.DayOfMonth, input.Dates, input.Parity, input.StartDate, input.EndDate)
	if err != nil {
		return nil, err
	}

	now := s.now()
	schedule := &scheduledomain.Schedule{
		Title:       normalized.title,
		Description: normalized.description,
		Type:        normalized.schedType,
		Interval:    normalized.interval,
		DayOfMonth:  normalized.dayOfMonth,
		Dates:       normalized.dates,
		Parity:      normalized.parity,
		StartDate:   normalized.startDate,
		EndDate:     normalized.endDate,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	created, err := s.repo.Create(ctx, schedule)
	if err != nil {
		return nil, err
	}

	// генерируем задачи на ближайшие 30 дней
	today := s.now().Truncate(24 * time.Hour)
	for i := 0; i < generateHorizonDays; i++ {
		date := today.AddDate(0, 0, i)
		if err := s.generateTaskIfNeeded(ctx, created, date); err != nil {
			return nil, err
		}
	}

	return created, nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (*scheduledomain.Schedule, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*scheduledomain.Schedule, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	normalized, err := validateInput(input.Title, input.Description, input.Type, input.Interval, input.DayOfMonth, input.Dates, input.Parity, input.StartDate, input.EndDate)
	if err != nil {
		return nil, err
	}

	schedule := &scheduledomain.Schedule{
		ID:          id,
		Title:       normalized.title,
		Description: normalized.description,
		Type:        normalized.schedType,
		Interval:    normalized.interval,
		DayOfMonth:  normalized.dayOfMonth,
		Dates:       normalized.dates,
		Parity:      normalized.parity,
		StartDate:   normalized.startDate,
		EndDate:     normalized.endDate,
		UpdatedAt:   s.now(),
	}

	return s.repo.Update(ctx, schedule)
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]scheduledomain.Schedule, error) {
	return s.repo.List(ctx)
}

// GenerateTasksForDate создаёт задачи по всем активным расписаниям на указанную дату.
// Вызывается фоновым воркером каждую ночь.
func (s *Service) GenerateTasksForDate(ctx context.Context, date time.Time) error {
	date = date.UTC().Truncate(24 * time.Hour)

	schedules, err := s.repo.ListActive(ctx, date)
	if err != nil {
		return err
	}

	for i := range schedules {
		if err := s.generateTaskIfNeeded(ctx, &schedules[i], date); err != nil {
			return err
		}
	}

	return nil
}

// generateTaskIfNeeded создаёт задачу по расписанию на дату, если она ещё не создана.
func (s *Service) generateTaskIfNeeded(ctx context.Context, schedule *scheduledomain.Schedule, date time.Time) error {
	if !schedule.MatchesDate(date) {
		return nil
	}

	exists, err := s.repo.HasTaskForDate(ctx, schedule.ID, date)
	if err != nil {
		return err
	}

	if exists {
		return nil
	}

	now := s.now()
	scheduleID := schedule.ID
	task := &taskdomain.Task{
		Title:       schedule.Title,
		Description: schedule.Description,
		Status:      taskdomain.StatusNew,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	// используем отдельный метод репозитория с schedule_id и scheduled_date
	return s.createScheduledTask(ctx, task, scheduleID, date)
}

func (s *Service) createScheduledTask(ctx context.Context, task *taskdomain.Task, scheduleID int64, date time.Time) error {
	now := s.now()
	task.CreatedAt = now
	task.UpdatedAt = now

	_, err := s.taskRepo.CreateScheduled(ctx, task, scheduleID, date)
	return err
}

// validatedInput — внутренняя структура с нормализованными данными.
type validatedInput struct {
	title       string
	description string
	schedType   scheduledomain.Type
	interval    *int
	dayOfMonth  *int
	dates       []time.Time
	parity      *scheduledomain.Parity
	startDate   time.Time
	endDate     *time.Time
}

func validateInput(
	title, description string,
	schedType scheduledomain.Type,
	interval *int,
	dayOfMonth *int,
	dates []time.Time,
	parity *scheduledomain.Parity,
	startDate time.Time,
	endDate *time.Time,
) (validatedInput, error) {
	title = strings.TrimSpace(title)
	description = strings.TrimSpace(description)

	if title == "" {
		return validatedInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if !schedType.Valid() {
		return validatedInput{}, fmt.Errorf("%w: invalid schedule type", ErrInvalidInput)
	}

	if startDate.IsZero() {
		return validatedInput{}, fmt.Errorf("%w: start_date is required", ErrInvalidInput)
	}

	if endDate != nil && !endDate.After(startDate) {
		return validatedInput{}, fmt.Errorf("%w: end_date must be after start_date", ErrInvalidInput)
	}

	switch schedType {
	case scheduledomain.TypeDaily:
		if interval == nil || *interval <= 0 {
			return validatedInput{}, fmt.Errorf("%w: interval must be positive for daily schedule", ErrInvalidInput)
		}

	case scheduledomain.TypeMonthly:
		if dayOfMonth == nil || *dayOfMonth < 1 || *dayOfMonth > 30 {
			return validatedInput{}, fmt.Errorf("%w: day_of_month must be between 1 and 30 for monthly schedule", ErrInvalidInput)
		}

	case scheduledomain.TypeSpecificDates:
		if len(dates) == 0 {
			return validatedInput{}, fmt.Errorf("%w: dates are required for specific_dates schedule", ErrInvalidInput)
		}

	case scheduledomain.TypeEvenOdd:
		if parity == nil || !parity.Valid() {
			return validatedInput{}, fmt.Errorf("%w: parity must be 'even' or 'odd' for even_odd schedule", ErrInvalidInput)
		}
	}

	return validatedInput{
		title:       title,
		description: description,
		schedType:   schedType,
		interval:    interval,
		dayOfMonth:  dayOfMonth,
		dates:       dates,
		parity:      parity,
		startDate:   startDate,
		endDate:     endDate,
	}, nil
}
