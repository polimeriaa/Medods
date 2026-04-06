package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	scheduledomain "example.com/taskservice/internal/domain/schedule"
)

type ScheduleRepository struct {
	pool *pgxpool.Pool
}

func NewScheduleRepository(pool *pgxpool.Pool) *ScheduleRepository {
	return &ScheduleRepository{pool: pool}
}

func (r *ScheduleRepository) Create(ctx context.Context, s *scheduledomain.Schedule) (*scheduledomain.Schedule, error) {
	const query = `
		INSERT INTO task_schedules (title, description, type, interval, day_of_month, dates, parity, start_date, end_date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id, title, description, type, interval, day_of_month, dates, parity, start_date, end_date, created_at, updated_at
	`

	row := r.pool.QueryRow(ctx, query,
		s.Title,
		s.Description,
		s.Type,
		s.Interval,
		s.DayOfMonth,
		s.Dates,
		s.Parity,
		s.StartDate,
		s.EndDate,
		s.CreatedAt,
		s.UpdatedAt,
	)

	return scanSchedule(row)
}

func (r *ScheduleRepository) GetByID(ctx context.Context, id int64) (*scheduledomain.Schedule, error) {
	const query = `
		SELECT id, title, description, type, interval, day_of_month, dates, parity, start_date, end_date, created_at, updated_at
		FROM task_schedules
		WHERE id = $1
	`

	row := r.pool.QueryRow(ctx, query, id)
	found, err := scanSchedule(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, scheduledomain.ErrNotFound
		}
		return nil, err
	}

	return found, nil
}

func (r *ScheduleRepository) Update(ctx context.Context, s *scheduledomain.Schedule) (*scheduledomain.Schedule, error) {
	const query = `
		UPDATE task_schedules
		SET title        = $1,
		    description  = $2,
		    type         = $3,
		    interval     = $4,
		    day_of_month = $5,
		    dates        = $6,
		    parity       = $7,
		    start_date   = $8,
		    end_date     = $9,
		    updated_at   = $10
		WHERE id = $11
		RETURNING id, title, description, type, interval, day_of_month, dates, parity, start_date, end_date, created_at, updated_at
	`

	row := r.pool.QueryRow(ctx, query,
		s.Title,
		s.Description,
		s.Type,
		s.Interval,
		s.DayOfMonth,
		s.Dates,
		s.Parity,
		s.StartDate,
		s.EndDate,
		s.UpdatedAt,
		s.ID,
	)

	updated, err := scanSchedule(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, scheduledomain.ErrNotFound
		}
		return nil, err
	}

	return updated, nil
}

func (r *ScheduleRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM task_schedules WHERE id = $1`

	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return scheduledomain.ErrNotFound
	}

	return nil
}

func (r *ScheduleRepository) List(ctx context.Context) ([]scheduledomain.Schedule, error) {
	const query = `
		SELECT id, title, description, type, interval, day_of_month, dates, parity, start_date, end_date, created_at, updated_at
		FROM task_schedules
		ORDER BY id DESC
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	schedules := make([]scheduledomain.Schedule, 0)
	for rows.Next() {
		s, err := scanSchedule(rows)
		if err != nil {
			return nil, err
		}
		schedules = append(schedules, *s)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return schedules, nil
}

// ListActive возвращает все расписания, которые активны на указанную дату.
func (r *ScheduleRepository) ListActive(ctx context.Context, date time.Time) ([]scheduledomain.Schedule, error) {
	const query = `
		SELECT id, title, description, type, interval, day_of_month, dates, parity, start_date, end_date, created_at, updated_at
		FROM task_schedules
		WHERE start_date <= $1
		  AND (end_date IS NULL OR end_date >= $1)
		ORDER BY id
	`

	rows, err := r.pool.Query(ctx, query, date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	schedules := make([]scheduledomain.Schedule, 0)
	for rows.Next() {
		s, err := scanSchedule(rows)
		if err != nil {
			return nil, err
		}
		schedules = append(schedules, *s)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return schedules, nil
}

// HasTaskForDate проверяет, создана ли уже задача по расписанию на указанную дату.
func (r *ScheduleRepository) HasTaskForDate(ctx context.Context, scheduleID int64, date time.Time) (bool, error) {
	const query = `
		SELECT EXISTS (
			SELECT 1 FROM tasks
			WHERE schedule_id = $1 AND scheduled_date = $2
		)
	`

	var exists bool
	err := r.pool.QueryRow(ctx, query, scheduleID, date).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}

type scheduleScanner interface {
	Scan(dest ...any) error
}

func scanSchedule(scanner scheduleScanner) (*scheduledomain.Schedule, error) {
	var (
		s           scheduledomain.Schedule
		schedType   string
		parity      *string
		interval    *int
		dayOfMonth  *int
		dates       []time.Time
		endDate     *time.Time
	)

	if err := scanner.Scan(
		&s.ID,
		&s.Title,
		&s.Description,
		&schedType,
		&interval,
		&dayOfMonth,
		&dates,
		&parity,
		&s.StartDate,
		&endDate,
		&s.CreatedAt,
		&s.UpdatedAt,
	); err != nil {
		return nil, err
	}

	s.Type = scheduledomain.Type(schedType)
	s.Interval = interval
	s.DayOfMonth = dayOfMonth
	s.Dates = dates
	s.EndDate = endDate

	if parity != nil {
		p := scheduledomain.Parity(*parity)
		s.Parity = &p
	}

	return &s, nil
}
