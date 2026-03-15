package communication

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

// Handler provides HTTP handlers for the Communication REST API.
type Handler struct {
	svc *CommunicationService
}

// NewHandler creates an HTTP handler backed by the given service.
func NewHandler(svc *CommunicationService) *Handler {
	return &Handler{svc: svc}
}

// RegisterRoutes registers all communication routes on the given mux.
// Go 1.22+ mux supports method and path-parameter patterns.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /messages", h.handleSendMessage)
	mux.HandleFunc("GET /messages", h.handleGetMessages)
	mux.HandleFunc("POST /channels", h.handleCreateChannel)
	mux.HandleFunc("GET /channels", h.handleListChannels)
	mux.HandleFunc("POST /channels/{id}/join", h.handleJoinChannel)
	mux.HandleFunc("POST /channels/{id}/leave", h.handleLeaveChannel)
}

// --- handlers ---

func (h *Handler) handleSendMessage(w http.ResponseWriter, r *http.Request) {
	var req SendMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "malformed JSON body: "+err.Error())
		return
	}

	msg, err := h.svc.SendMessage(req.FromAgentID, req.ToAgentID, req.Channel, req.Content, req.ContentType)
	if err != nil {
		if isNotFound(err) {
			writeError(w, http.StatusNotFound, "not_found", err.Error())
			return
		}
		writeError(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}

	// Apply priority if provided in the request.
	if req.Priority != "" {
		if !ValidPriority(req.Priority) {
			writeError(w, http.StatusBadRequest, "validation_error", "invalid priority: must be low, normal, or high")
			return
		}
		msg.Priority = Priority(req.Priority)
	}

	writeJSON(w, http.StatusCreated, MessageResponse{Message: msg})
}

func (h *Handler) handleGetMessages(w http.ResponseWriter, r *http.Request) {
	agentID := r.URL.Query().Get("agent")
	channel := r.URL.Query().Get("channel")
	limitStr := r.URL.Query().Get("limit")

	limit := 50
	if limitStr != "" {
		if n, err := strconv.Atoi(limitStr); err == nil && n > 0 {
			limit = n
		}
	}

	messages, err := h.svc.GetMessages(agentID, channel, limit)
	if err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}

	if messages == nil {
		messages = []*Message{}
	}

	writeJSON(w, http.StatusOK, MessageListResponse{Messages: messages, Count: len(messages)})
}

func (h *Handler) handleCreateChannel(w http.ResponseWriter, r *http.Request) {
	var req ChannelCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "malformed JSON body: "+err.Error())
		return
	}

	ch, err := h.svc.CreateChannel(req.Name, req.Members)
	if err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, ChannelResponse{Channel: ch})
}

func (h *Handler) handleListChannels(w http.ResponseWriter, r *http.Request) {
	channels, err := h.svc.ListChannels()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}

	if channels == nil {
		channels = []*Channel{}
	}

	writeJSON(w, http.StatusOK, ChannelListResponse{Channels: channels, Count: len(channels)})
}

func (h *Handler) handleJoinChannel(w http.ResponseWriter, r *http.Request) {
	channelID := r.PathValue("id")

	var body struct {
		AgentID string `json:"agent_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "malformed JSON body: "+err.Error())
		return
	}

	if err := h.svc.JoinChannel(channelID, body.AgentID); err != nil {
		if isNotFound(err) {
			writeError(w, http.StatusNotFound, "not_found", err.Error())
			return
		}
		writeError(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "joined"})
}

func (h *Handler) handleLeaveChannel(w http.ResponseWriter, r *http.Request) {
	channelID := r.PathValue("id")

	var body struct {
		AgentID string `json:"agent_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "malformed JSON body: "+err.Error())
		return
	}

	if err := h.svc.LeaveChannel(channelID, body.AgentID); err != nil {
		if isNotFound(err) {
			writeError(w, http.StatusNotFound, "not_found", err.Error())
			return
		}
		writeError(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "left"})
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
