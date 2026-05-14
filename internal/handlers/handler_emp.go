package handlers

import (
	"encoding/json"
	"log/slog" // Добавляем slog
	"net/http"
	"strconv"
	"time"

	"orgstruct/internal/service"
)

type EmplHandler struct {
	svc    service.EmplService
	logger *slog.Logger
}

func NewEmplHandler(svc service.EmplService, logger *slog.Logger) *EmplHandler {
	return &EmplHandler{
		svc:    svc,
		logger: logger,
	}
}

func (h *EmplHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /departments/{id}/employees/", h.Create)
}

func (h *EmplHandler) Create(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	deptID, err := strconv.Atoi(idStr)
	if err != nil {
		h.logger.Warn("(handler) некорректный id подразделения в пути", "val", idStr)
		writeError(w, "некорректный id подразделения", http.StatusBadRequest)
		return
	}

	h.logger.Info("(handler) POST - создание сотрудника", "dept_id", deptID)

	var body struct {
		FullName string  `json:"full_name"`
		Position string  `json:"position"`
		HiredAt  *string `json:"hired_at"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		h.logger.Warn("(handler) ошибка декодирования JSON сотрудника", "err", err)
		writeError(w, "некорректный JSON", http.StatusBadRequest)
		return
	}

	input := service.CreateEmplInput{
		DepartmentID: deptID,
		FullName:     body.FullName,
		Position:     body.Position,
	}

	if body.HiredAt != nil {
		t, err := time.Parse("2006-01-02", *body.HiredAt)
		if err != nil {
			h.logger.Warn("(handler) ошибка формата даты", "val", *body.HiredAt)
			writeError(w, "hired_at должен быть в формате YYYY-MM-DD", http.StatusBadRequest)
			return
		}
		input.HiredAt = &t
	}

	emp, err := h.svc.Create(r.Context(), input)
	if err != nil {
		writeServiceError(h.logger, w, err)
		return
	}

	h.logger.Info("(handler) сотрудник успешно создан", "id", emp.ID, "dept_id", deptID)
	writeJSON(h.logger, w, emp, http.StatusCreated)
}
