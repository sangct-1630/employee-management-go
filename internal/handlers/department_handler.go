package handlers

import (
	"employee-manager-go/internal/models"
	"employee-manager-go/internal/services"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

type DepartmentHandler struct {
	service *services.DepartmentService
}

func NewDepartmentHandler(s *services.DepartmentService) *DepartmentHandler {
	return &DepartmentHandler{service: s}
}

// POST /departments
func (h *DepartmentHandler) Create(w http.ResponseWriter, r *http.Request) {
	var dept models.Department
	if err := json.NewDecoder(r.Body).Decode(&dept); err != nil {
		h.respondError(w, http.StatusBadRequest, "Invalid JSON body")
		return
	}

	if err := h.service.Create(r.Context(), &dept); err != nil {
		h.respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	h.respondJSON(w, http.StatusCreated, dept)
}

// GET /departments
func (h *DepartmentHandler) List(w http.ResponseWriter, r *http.Request) {
	depts, err := h.service.GetAll(r.Context())
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.respondJSON(w, http.StatusOK, depts)
}

// GET /departments/:id/employees
func (h *DepartmentHandler) ListEmployees(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 2 {
		h.respondError(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	id, _ := strconv.Atoi(parts[1])

	employees, err := h.service.GetEmployees(r.Context(), id)
	if err != nil {
		h.respondError(w, http.StatusNotFound, "Không tìm thấy resource")
		return
	}
	h.respondJSON(w, http.StatusOK, employees)
}

func (h *DepartmentHandler) respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (h *DepartmentHandler) respondError(w http.ResponseWriter, status int, message string) {
	resp := map[string]interface{}{"error": message, "code": status}
	h.respondJSON(w, status, resp)
}
