package memory

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

// Handler provides HTTP handlers for the Memory service REST API.
type Handler struct {
	svc *MemoryService
}

// NewHandler creates an HTTP handler backed by the given service.
func NewHandler(svc *MemoryService) *Handler {
	return &Handler{svc: svc}
}

// RegisterRoutes registers all memory routes on the given mux.
// Go 1.22+ mux supports method and path-parameter patterns.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /memory", h.handleStore)
	mux.HandleFunc("GET /memory/{agentID}", h.handleListOrSearch)
	mux.HandleFunc("GET /memory/{agentID}/{namespace}", h.handleSearchNamespace)
	mux.HandleFunc("GET /memory/{agentID}/{namespace}/{key}", h.handleGet)
	mux.HandleFunc("DELETE /memory/{agentID}/{namespace}/{key}", h.handleDelete)
}

// --- handlers ---

func (h *Handler) handleStore(w http.ResponseWriter, r *http.Request) {
	var req StoreRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "malformed JSON body: "+err.Error())
		return
	}

	var ttl time.Duration
	if req.TTL > 0 {
		ttl = time.Duration(req.TTL) * time.Second
	}

	entry, err := h.svc.Store(req.AgentID, req.Namespace, req.Key, req.Value, req.Metadata, ttl)
	if err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, MemoryResponse{Entry: entry})
}

func (h *Handler) handleGet(w http.ResponseWriter, r *http.Request) {
	agentID := r.PathValue("agentID")
	namespace := r.PathValue("namespace")
	key := r.PathValue("key")

	entry, err := h.svc.Get(agentID, namespace, key)
	if err != nil {
		if isNotFound(err) {
			writeError(w, http.StatusNotFound, "not_found", err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	writeJSON(w, http.StatusOK, MemoryResponse{Entry: entry})
}

func (h *Handler) handleDelete(w http.ResponseWriter, r *http.Request) {
	agentID := r.PathValue("agentID")
	namespace := r.PathValue("namespace")
	key := r.PathValue("key")

	if err := h.svc.Delete(agentID, namespace, key); err != nil {
		if isNotFound(err) {
			writeError(w, http.StatusNotFound, "not_found", err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handleListOrSearch(w http.ResponseWriter, r *http.Request) {
	agentID := r.PathValue("agentID")

	entries, err := h.svc.ListByAgent(agentID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	if entries == nil {
		entries = []*MemoryEntry{}
	}

	writeJSON(w, http.StatusOK, MemoryListResponse{Entries: entries, Count: len(entries)})
}

func (h *Handler) handleSearchNamespace(w http.ResponseWriter, r *http.Request) {
	agentID := r.PathValue("agentID")
	namespace := r.PathValue("namespace")
	prefix := r.URL.Query().Get("prefix")

	entries, err := h.svc.Search(agentID, namespace, prefix)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	if entries == nil {
		entries = []*MemoryEntry{}
	}

	writeJSON(w, http.StatusOK, MemoryListResponse{Entries: entries, Count: len(entries)})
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

func isNotFound(err error) bool {
	return strings.Contains(err.Error(), "not found")
}
