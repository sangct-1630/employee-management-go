package handlers

import (
	"database/sql"
	"employee-manager-go/internal/models"
	"employee-manager-go/internal/services"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

type EmployeeHandler struct {
	service *services.EmployeeService
}

func NewEmployeeHandler(s *services.EmployeeService) *EmployeeHandler {
	return &EmployeeHandler{service: s}
}

// POST /employees
func (h *EmployeeHandler) Create(w http.ResponseWriter, r *http.Request) {
	var emp models.Employee
	if err := json.NewDecoder(r.Body).Decode(&emp); err != nil {
		h.respondError(w, http.StatusBadRequest, "Invalid JSON body")
		return
	}

	if err := h.service.Create(r.Context(), &emp); err != nil {
		h.respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	h.respondJSON(w, http.StatusCreated, emp)
}

// GET /employees?limit=10&offset=0&departmentId=1
func (h *EmployeeHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit == 0 {
		limit = 10
	}
	offset, _ := strconv.Atoi(q.Get("offset"))
	deptID, _ := strconv.Atoi(q.Get("departmentId"))

	employees, total, err := h.service.GetAllEmployees(r.Context(), limit, offset, deptID)
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"totalCount": total,
		"employees":  employees,
	})
}

func (h *EmployeeHandler) Search(w http.ResponseWriter, r *http.Request) {
	keyword := r.URL.Query().Get("keyword")

	employees, err := h.service.SearchEmployees(r.Context(), keyword)
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, "DB lỗi (timeout, connection...)")
		return
	}

	h.respondJSON(w, http.StatusOK, employees)
}

func (h *EmployeeHandler) GetDetail(w http.ResponseWriter, r *http.Request) {
	id := h.extractID(r.URL.Path)
	if id <= 0 {
		h.respondError(w, http.StatusBadRequest, "Invalid ID")
		return
	}

	emp, err := h.service.GetDetail(r.Context(), id)
	if err != nil {
		h.respondError(w, http.StatusNotFound, "Employee not found")
		return
	}
	h.respondJSON(w, http.StatusOK, emp)
}

// PUT /employees/{id} - Partial Update
func (h *EmployeeHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := h.extractID(r.URL.Path)
	var updates map[string]interface{}

	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		h.respondError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	err := h.service.Update(r.Context(), id, updates)
	if err != nil {
		if err == sql.ErrNoRows {
			h.respondError(w, http.StatusNotFound, "Employee not found")
			return
		}
		h.respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]string{"message": "Employee updated successfully"})
}

// DELETE /employees/{id}
func (h *EmployeeHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := h.extractID(r.URL.Path)
	err := h.service.Delete(r.Context(), id)

	if err != nil {
		if err == sql.ErrNoRows {
			h.respondError(w, http.StatusNotFound, "Employee not found")
			return
		}
		h.respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.respondJSON(w, http.StatusOK, map[string]string{"message": "Employee deleted successfully"})
}

func (h *EmployeeHandler) extractID(path string) int {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) >= 2 {
		id, _ := strconv.Atoi(parts[1])
		return id
	}
	return 0
}

func (h *EmployeeHandler) Export(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Chạy logic export
	err := h.service.ExportData(r.Context())
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]string{
		"message": "Export processes started successfully in background",
	})
}

func (h *EmployeeHandler) respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (h *EmployeeHandler) respondError(w http.ResponseWriter, status int, message string) {
	resp := map[string]interface{}{
		"error": message,
		"code":  status,
	}
	h.respondJSON(w, status, resp)
}
