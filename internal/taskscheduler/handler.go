package taskscheduler

import (
	"encoding/json"
	"net/http"
	"strings"
)

// Handler provides HTTP handlers for the Task Scheduler REST API.
type Handler struct {
	svc *TaskSchedulerService
}

// NewHandler creates an HTTP handler backed by the given service.
func NewHandler(svc *TaskSchedulerService) *Handler {
	return &Handler{svc: svc}
}

// RegisterRoutes registers all task scheduler routes on the given mux.
// Go 1.22+ mux supports method and path-parameter patterns.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /tasks", h.handleCreateTask)
	mux.HandleFunc("GET /tasks", h.handleListTasks)
	mux.HandleFunc("GET /tasks/{id}", h.handleGetTask)
	mux.HandleFunc("PUT /tasks/{id}", h.handleUpdateTask)
	mux.HandleFunc("DELETE /tasks/{id}", h.handleDeleteTask)
	mux.HandleFunc("POST /tasks/{id}/assign", h.handleAssignTask)
	mux.HandleFunc("POST /tasks/{id}/complete", h.handleCompleteTask)
	mux.HandleFunc("POST /tasks/{id}/fail", h.handleFailTask)
	mux.HandleFunc("POST /tasks/{id}/cancel", h.handleCancelTask)
}

// --- handlers ---

func (h *Handler) handleCreateTask(w http.ResponseWriter, r *http.Request) {
	var req CreateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "malformed JSON body: "+err.Error())
		return
	}

	task, err := h.svc.CreateTask(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, TaskResponse{Task: task})
}

func (h *Handler) handleListTasks(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	agentID := r.URL.Query().Get("agent_id")

	tasks, err := h.svc.ListTasks(status, agentID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_filter", err.Error())
		return
	}

	writeJSON(w, http.StatusOK, TaskListResponse{Tasks: tasks, Count: len(tasks)})
}

func (h *Handler) handleGetTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	task, err := h.svc.GetTask(id)
	if err != nil {
		if isNotFound(err) {
			writeError(w, http.StatusNotFound, "not_found", err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	writeJSON(w, http.StatusOK, TaskResponse{Task: task})
}

func (h *Handler) handleUpdateTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var req UpdateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "malformed JSON body: "+err.Error())
		return
	}

	task, err := h.svc.UpdateTask(id, req)
	if err != nil {
		if isNotFound(err) {
			writeError(w, http.StatusNotFound, "not_found", err.Error())
			return
		}
		writeError(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}

	writeJSON(w, http.StatusOK, TaskResponse{Task: task})
}

func (h *Handler) handleDeleteTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if err := h.svc.DeleteTask(id); err != nil {
		if isNotFound(err) {
			writeError(w, http.StatusNotFound, "not_found", err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handleAssignTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var req AssignTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "malformed JSON body: "+err.Error())
		return
	}

	task, err := h.svc.AssignTask(id, req.AgentID)
	if err != nil {
		if isNotFound(err) {
			writeError(w, http.StatusNotFound, "not_found", err.Error())
			return
		}
		writeError(w, http.StatusConflict, "state_error", err.Error())
		return
	}

	writeJSON(w, http.StatusOK, TaskResponse{Task: task})
}

func (h *Handler) handleCompleteTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var body struct {
		Result string `json:"result"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "malformed JSON body: "+err.Error())
		return
	}

	task, err := h.svc.CompleteTask(id, body.Result)
	if err != nil {
		if isNotFound(err) {
			writeError(w, http.StatusNotFound, "not_found", err.Error())
			return
		}
		writeError(w, http.StatusConflict, "state_error", err.Error())
		return
	}

	writeJSON(w, http.StatusOK, TaskResponse{Task: task})
}

func (h *Handler) handleFailTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var body struct {
		Error string `json:"error"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "malformed JSON body: "+err.Error())
		return
	}

	task, err := h.svc.FailTask(id, body.Error)
	if err != nil {
		if isNotFound(err) {
			writeError(w, http.StatusNotFound, "not_found", err.Error())
			return
		}
		writeError(w, http.StatusConflict, "state_error", err.Error())
		return
	}

	writeJSON(w, http.StatusOK, TaskResponse{Task: task})
}

func (h *Handler) handleCancelTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	task, err := h.svc.CancelTask(id)
	if err != nil {
		if isNotFound(err) {
			writeError(w, http.StatusNotFound, "not_found", err.Error())
			return
		}
		writeError(w, http.StatusConflict, "state_error", err.Error())
		return
	}

	writeJSON(w, http.StatusOK, TaskResponse{Task: task})
}

// --- helpers ---

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, errCode, message string) {
	writeJSON(w, status, ErrorResponse{Error: errCode, Message: message})
}

// isNotFound checks whether the error message indicates a missing record.
func isNotFound(err error) bool {
	return strings.Contains(err.Error(), "not found")
}
