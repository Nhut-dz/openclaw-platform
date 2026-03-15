package agentmanager

import (
	"encoding/json"
	"net/http"
	"strings"
)

// Handler provides HTTP handlers for the Agent Manager REST API.
type Handler struct {
	svc *AgentManagerService
}

// NewHandler creates an HTTP handler backed by the given service.
func NewHandler(svc *AgentManagerService) *Handler {
	return &Handler{svc: svc}
}

// RegisterRoutes registers all agent manager routes on the given mux.
// Go 1.22+ mux supports method and path-parameter patterns.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /agents", h.handleCreateAgent)
	mux.HandleFunc("GET /agents", h.handleListAgents)
	mux.HandleFunc("GET /agents/{id}", h.handleGetAgent)
	mux.HandleFunc("PUT /agents/{id}", h.handleUpdateAgent)
	mux.HandleFunc("DELETE /agents/{id}", h.handleDeleteAgent)
	mux.HandleFunc("POST /agents/{id}/heartbeat", h.handleHeartbeat)
}

// --- handlers ---

func (h *Handler) handleCreateAgent(w http.ResponseWriter, r *http.Request) {
	var req CreateAgentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "malformed JSON body: "+err.Error())
		return
	}

	agent, err := h.svc.RegisterAgent(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, AgentResponse{Agent: agent})
}

func (h *Handler) handleListAgents(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	agentType := r.URL.Query().Get("type")

	agents, err := h.svc.ListAgents(status, agentType)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_filter", err.Error())
		return
	}

	writeJSON(w, http.StatusOK, AgentListResponse{Agents: agents, Count: len(agents)})
}

func (h *Handler) handleGetAgent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	agent, err := h.svc.GetAgent(id)
	if err != nil {
		if isNotFound(err) {
			writeError(w, http.StatusNotFound, "not_found", err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	writeJSON(w, http.StatusOK, AgentResponse{Agent: agent})
}

func (h *Handler) handleUpdateAgent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var req UpdateAgentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "malformed JSON body: "+err.Error())
		return
	}

	agent, err := h.svc.UpdateAgent(id, req)
	if err != nil {
		if isNotFound(err) {
			writeError(w, http.StatusNotFound, "not_found", err.Error())
			return
		}
		writeError(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}

	writeJSON(w, http.StatusOK, AgentResponse{Agent: agent})
}

func (h *Handler) handleDeleteAgent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if err := h.svc.DeleteAgent(id); err != nil {
		if isNotFound(err) {
			writeError(w, http.StatusNotFound, "not_found", err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handleHeartbeat(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if err := h.svc.Heartbeat(id); err != nil {
		if isNotFound(err) {
			writeError(w, http.StatusNotFound, "not_found", err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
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
