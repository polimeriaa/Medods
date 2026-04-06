package handlers

import (
	"time"

	scheduledomain "example.com/taskservice/internal/domain/schedule"
)

// scheduleCreateDTO — тело запроса при создании расписания.
type scheduleCreateDTO struct {
	Title       string                 `json:"title"`
	Description string                 `json:"description"`
	Type        scheduledomain.Type    `json:"type"`
	Interval    *int                   `json:"interval,omitempty"`
	DayOfMonth  *int                   `json:"day_of_month,omitempty"`
	Dates       []string               `json:"dates,omitempty"`
	Parity      *scheduledomain.Parity `json:"parity,omitempty"`
	StartDate   string                 `json:"start_date"`
	EndDate     *string                `json:"end_date,omitempty"`
}

// scheduleResponseDTO — тело ответа.
type scheduleResponseDTO struct {
	ID          int64                  `json:"id"`
	Title       string                 `json:"title"`
	Description string                 `json:"description"`
	Type        scheduledomain.Type    `json:"type"`
	Interval    *int                   `json:"interval,omitempty"`
	DayOfMonth  *int                   `json:"day_of_month,omitempty"`
	Dates       []string               `json:"dates,omitempty"`
	Parity      *scheduledomain.Parity `json:"parity,omitempty"`
	StartDate   string                 `json:"start_date"`
	EndDate     *string                `json:"end_date,omitempty"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

func newScheduleResponseDTO(s *scheduledomain.Schedule) scheduleResponseDTO {
	dto := scheduleResponseDTO{
		ID:          s.ID,
		Title:       s.Title,
		Description: s.Description,
		Type:        s.Type,
		Interval:    s.Interval,
		DayOfMonth:  s.DayOfMonth,
		Parity:      s.Parity,
		StartDate:   s.StartDate.Format("2006-01-02"),
		CreatedAt:   s.CreatedAt,
		UpdatedAt:   s.UpdatedAt,
	}

	if s.EndDate != nil {
		str := s.EndDate.Format("2006-01-02")
		dto.EndDate = &str
	}

	for _, d := range s.Dates {
		dto.Dates = append(dto.Dates, d.Format("2006-01-02"))
	}

	return dto
}
