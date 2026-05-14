package handlers

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"orgstruct/internal/service"
)

type DeptHandler struct {
	svc    service.DeptService
	logger *slog.Logger
}

func NewDeptHandler(svc service.DeptService, logger *slog.Logger) *DeptHandler {
	return &DeptHandler{
		svc:    svc,
		logger: logger,
	}
}

func (h *DeptHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /departments/", h.Create)
	mux.HandleFunc("GET /departments/{id}", h.Get)
	mux.HandleFunc("PATCH /departments/{id}", h.Update)
	mux.HandleFunc("DELETE /departments/{id}", h.Delete)
}

func (h *DeptHandler) Create(w http.ResponseWriter, r *http.Request) {
	h.logger.Info("(handler) POST /departments/ - запрос на создание")

	var input service.CreateDeptInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		h.logger.Warn("(handler) ошибка декодирования JSON", "err", err)
		writeError(w, "некорректный JSON", http.StatusBadRequest)
		return
	}

	dept, err := h.svc.Create(r.Context(), input)
	if err != nil {
		writeServiceError(h.logger, w, err)
		return
	}

	h.logger.Info("(handler) департамент создан", "id", dept.ID)
	writeJSON(h.logger, w, dept, http.StatusCreated)
}

func (h *DeptHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := h.parseID(w, r)
	if !ok {
		return
	}

	h.logger.Info("(handler) GET /departments/{id}", "id", id)

	depth := 1
	if d := r.URL.Query().Get("depth"); d != "" {
		if v, err := strconv.Atoi(d); err == nil {
			depth = v
		}
	}

	includeEmployees := true
	if ie := r.URL.Query().Get("include_employees"); ie == "false" {
		includeEmployees = false
	}

	dept, err := h.svc.Get(r.Context(), service.GetDeptInput{
		ID:               id,
		Depth:            depth,
		IncludeEmployees: includeEmployees,
	})
	if err != nil {
		writeServiceError(h.logger, w, err)
		return
	}

	writeJSON(h.logger, w, dept, http.StatusOK)
}

func (h *DeptHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := h.parseID(w, r)
	if !ok {
		return
	}

	h.logger.Info("(handler) PATCH /departments/{id}", "id", id)

	var body map[string]json.RawMessage
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		h.logger.Warn("(handler) ошибка декодирования JSON", "id", id, "err", err)
		writeError(w, "некорректный JSON", http.StatusBadRequest)
		return
	}

	input := service.UpdateDeptInput{ID: id}

	if raw, ok := body["name"]; ok {
		var name string
		if err := json.Unmarshal(raw, &name); err != nil {
			writeError(w, "некорректный name", http.StatusBadRequest)
			return
		}
		input.Name = &name
	}

	if raw, ok := body["parent_id"]; ok {
		var parentID *int
		if string(raw) != "null" {
			var pid int
			if err := json.Unmarshal(raw, &pid); err != nil {
				writeError(w, "некорректный parent_id", http.StatusBadRequest)
				return
			}
			parentID = &pid
		}
		input.ParentID = &parentID
	}

	dept, err := h.svc.Update(r.Context(), input)
	if err != nil {
		writeServiceError(h.logger, w, err)
		return
	}

	h.logger.Info("(handler) департамент обновлен", "id", id)
	writeJSON(h.logger, w, dept, http.StatusOK)
}

func (h *DeptHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := h.parseID(w, r)
	if !ok {
		return
	}

	mode := r.URL.Query().Get("mode")
	h.logger.Info("(handler) DELETE /departments/{id}", "id", id, "mode", mode)

	var reassignTo *int
	if rt := r.URL.Query().Get("reassign_to_department_id"); rt != "" {
		v, err := strconv.Atoi(rt)
		if err != nil {
			h.logger.Warn("(handler) некорректный reassign_id", "val", rt)
			writeError(w, "некорректный reassign_to_department_id", http.StatusBadRequest)
			return
		}
		reassignTo = &v
	}

	err := h.svc.Delete(r.Context(), service.DeleteDeptInput{
		ID:                     id,
		Mode:                   mode,
		ReassignToDepartmentID: reassignTo,
	})
	if err != nil {
		writeServiceError(h.logger, w, err)
		return
	}

	h.logger.Info("(handler) департамент удален", "id", id)
	w.WriteHeader(http.StatusNoContent)
}

// вспомогательные функции

func (h *DeptHandler) parseID(w http.ResponseWriter, r *http.Request) (int, bool) {
	idStr := r.PathValue("id")
	v, err := strconv.Atoi(idStr)
	if err != nil {
		h.logger.Warn("(handler) некорректный id в пути", "val", idStr)
		writeError(w, "некорректный id", http.StatusBadRequest)
		return 0, false
	}
	return v, true
}

func writeJSON(logger *slog.Logger, w http.ResponseWriter, data any, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		logger.Error("ошибка сериализации ответа", "err", err)
	}
}

func writeError(w http.ResponseWriter, message string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func writeServiceError(logger *slog.Logger, w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrNotFound):
		logger.Warn("ресурс не найден", "err", err)
		writeError(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, service.ErrConflict):
		logger.Warn("бизнес-конфликт", "err", err)
		writeError(w, err.Error(), http.StatusConflict)
	case errors.Is(err, service.ErrBadRequest):
		logger.Warn("некорректный запрос", "err", err)
		writeError(w, err.Error(), http.StatusBadRequest)
	default:
		logger.Error("внутренняя ошибка", "err", err)
		writeError(w, "внутренняя ошибка сервера", http.StatusInternalServerError)
	}
}
