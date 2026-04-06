package handlers

import (
	"errors"
	"net/http"
	"time"

	"github.com/gorilla/mux"

	scheduledomain "example.com/taskservice/internal/domain/schedule"
	scheduleusecase "example.com/taskservice/internal/usecase/schedule"
)

type ScheduleHandler struct {
	usecase scheduleusecase.Usecase
}

func NewScheduleHandler(usecase scheduleusecase.Usecase) *ScheduleHandler {
	return &ScheduleHandler{usecase: usecase}
}

func (h *ScheduleHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req scheduleCreateDTO
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	input, err := toCreateInput(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	created, err := h.usecase.Create(r.Context(), input)
	if err != nil {
		writeScheduleUsecaseError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, newScheduleResponseDTO(created))
}

func (h *ScheduleHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	schedule, err := h.usecase.GetByID(r.Context(), id)
	if err != nil {
		writeScheduleUsecaseError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, newScheduleResponseDTO(schedule))
}

func (h *ScheduleHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	var req scheduleCreateDTO
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	input, err := toUpdateInput(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	updated, err := h.usecase.Update(r.Context(), id, input)
	if err != nil {
		writeScheduleUsecaseError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, newScheduleResponseDTO(updated))
}

func (h *ScheduleHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	if err := h.usecase.Delete(r.Context(), id); err != nil {
		writeScheduleUsecaseError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *ScheduleHandler) List(w http.ResponseWriter, r *http.Request) {
	schedules, err := h.usecase.List(r.Context())
	if err != nil {
		writeScheduleUsecaseError(w, err)
		return
	}

	response := make([]scheduleResponseDTO, 0, len(schedules))
	for i := range schedules {
		response = append(response, newScheduleResponseDTO(&schedules[i]))
	}

	writeJSON(w, http.StatusOK, response)
}

func writeScheduleUsecaseError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, scheduledomain.ErrNotFound):
		writeError(w, http.StatusNotFound, err)
	case errors.Is(err, scheduleusecase.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, err)
	default:
		writeError(w, http.StatusInternalServerError, err)
	}
}

func toCreateInput(req scheduleCreateDTO) (scheduleusecase.CreateInput, error) {
	startDate, err := parseDate(req.StartDate)
	if err != nil {
		return scheduleusecase.CreateInput{}, errors.New("invalid start_date format, use YYYY-MM-DD")
	}

	var endDate *time.Time
	if req.EndDate != nil {
		d, err := parseDate(*req.EndDate)
		if err != nil {
			return scheduleusecase.CreateInput{}, errors.New("invalid end_date format, use YYYY-MM-DD")
		}
		endDate = &d
	}

	dates, err := parseDates(req.Dates)
	if err != nil {
		return scheduleusecase.CreateInput{}, err
	}

	return scheduleusecase.CreateInput{
		Title:       req.Title,
		Description: req.Description,
		Type:        req.Type,
		Interval:    req.Interval,
		DayOfMonth:  req.DayOfMonth,
		Dates:       dates,
		Parity:      req.Parity,
		StartDate:   startDate,
		EndDate:     endDate,
	}, nil
}

func toUpdateInput(req scheduleCreateDTO) (scheduleusecase.UpdateInput, error) {
	startDate, err := parseDate(req.StartDate)
	if err != nil {
		return scheduleusecase.UpdateInput{}, errors.New("invalid start_date format, use YYYY-MM-DD")
	}

	var endDate *time.Time
	if req.EndDate != nil {
		d, err := parseDate(*req.EndDate)
		if err != nil {
			return scheduleusecase.UpdateInput{}, errors.New("invalid end_date format, use YYYY-MM-DD")
		}
		endDate = &d
	}

	dates, err := parseDates(req.Dates)
	if err != nil {
		return scheduleusecase.UpdateInput{}, err
	}

	return scheduleusecase.UpdateInput{
		Title:       req.Title,
		Description: req.Description,
		Type:        req.Type,
		Interval:    req.Interval,
		DayOfMonth:  req.DayOfMonth,
		Dates:       dates,
		Parity:      req.Parity,
		StartDate:   startDate,
		EndDate:     endDate,
	}, nil
}

func parseDate(s string) (time.Time, error) {
	return time.Parse("2006-01-02", s)
}

func parseDates(strs []string) ([]time.Time, error) {
	dates := make([]time.Time, 0, len(strs))
	for _, s := range strs {
		d, err := parseDate(s)
		if err != nil {
			return nil, errors.New("invalid date format in dates array, use YYYY-MM-DD")
		}
		dates = append(dates, d)
	}
	return dates, nil
}

// getIDFromRequest уже определён в task_handler.go, используем его повторно.
var _ = mux.Vars
