package schedule

import "time"

type Type string

const (
	TypeDaily         Type = "daily"
	TypeMonthly       Type = "monthly"
	TypeSpecificDates Type = "specific_dates"
	TypeEvenOdd       Type = "even_odd"
)

type Parity string

const (
	ParityEven Parity = "even"
	ParityOdd  Parity = "odd"
)

type Schedule struct {
	ID          int64
	Title       string
	Description string

	Type Type

	// для TypeDaily: каждые N дней
	Interval *int

	// для TypeMonthly: число месяца (1–30)
	DayOfMonth *int

	// для TypeSpecificDates: конкретные даты
	Dates []time.Time

	// для TypeEvenOdd: чётные или нечётные дни
	Parity *Parity

	StartDate time.Time
	EndDate   *time.Time

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (t Type) Valid() bool {
	switch t {
	case TypeDaily, TypeMonthly, TypeSpecificDates, TypeEvenOdd:
		return true
	default:
		return false
	}
}

func (p Parity) Valid() bool {
	switch p {
	case ParityEven, ParityOdd:
		return true
	default:
		return false
	}
}

// MatchesDate возвращает true, если расписание подходит под указанную дату.
func (s *Schedule) MatchesDate(date time.Time) bool {
	date = date.UTC().Truncate(24 * time.Hour)
	start := s.StartDate.UTC().Truncate(24 * time.Hour)

	if date.Before(start) {
		return false
	}

	if s.EndDate != nil {
		end := s.EndDate.UTC().Truncate(24 * time.Hour)
		if date.After(end) {
			return false
		}
	}

	switch s.Type {
	case TypeDaily:
		if s.Interval == nil || *s.Interval <= 0 {
			return false
		}
		days := int(date.Sub(start).Hours() / 24)
		return days%*s.Interval == 0

	case TypeMonthly:
		if s.DayOfMonth == nil {
			return false
		}
		return date.Day() == *s.DayOfMonth

	case TypeSpecificDates:
		for _, d := range s.Dates {
			if date.Equal(d.UTC().Truncate(24 * time.Hour)) {
				return true
			}
		}
		return false

	case TypeEvenOdd:
		if s.Parity == nil {
			return false
		}
		day := date.Day()
		if *s.Parity == ParityEven {
			return day%2 == 0
		}
		return day%2 != 0
	}

	return false
}
