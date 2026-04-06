package schedule

import (
	"context"
	"time"

	scheduledomain "example.com/taskservice/internal/domain/schedule"
	taskdomain "example.com/taskservice/internal/domain/task"
)

type Repository interface {
	Create(ctx context.Context, s *scheduledomain.Schedule) (*scheduledomain.Schedule, error)
	GetByID(ctx context.Context, id int64) (*scheduledomain.Schedule, error)
	Update(ctx context.Context, s *scheduledomain.Schedule) (*scheduledomain.Schedule, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]scheduledomain.Schedule, error)
	ListActive(ctx context.Context, date time.Time) ([]scheduledomain.Schedule, error)
	HasTaskForDate(ctx context.Context, scheduleID int64, date time.Time) (bool, error)
}

type TaskRepository interface {
	CreateScheduled(ctx context.Context, task *taskdomain.Task, scheduleID int64, scheduledDate time.Time) (*taskdomain.Task, error)
}

type Usecase interface {
	Create(ctx context.Context, input CreateInput) (*scheduledomain.Schedule, error)
	GetByID(ctx context.Context, id int64) (*scheduledomain.Schedule, error)
	Update(ctx context.Context, id int64, input UpdateInput) (*scheduledomain.Schedule, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]scheduledomain.Schedule, error)
	GenerateTasksForDate(ctx context.Context, date time.Time) error
}

type CreateInput struct {
	Title       string
	Description string

	Type scheduledomain.Type

	Interval    *int
	DayOfMonth  *int
	Dates       []time.Time
	Parity      *scheduledomain.Parity

	StartDate time.Time
	EndDate   *time.Time
}

type UpdateInput struct {
	Title       string
	Description string

	Type scheduledomain.Type

	Interval    *int
	DayOfMonth  *int
	Dates       []time.Time
	Parity      *scheduledomain.Parity

	StartDate time.Time
	EndDate   *time.Time
}
