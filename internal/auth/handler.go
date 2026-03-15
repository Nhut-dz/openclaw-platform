package auth

import (
	"encoding/json"
	"net/http"
	"strings"
)

// Handler provides HTTP handlers for the auth service endpoints.
type Handler struct {
	service *AuthService
}

// NewHandler creates a new Handler backed by the given AuthService.
func NewHandler(service *AuthService) *Handler {
	return &Handler{service: service}
}

// HandleRegister handles POST /auth/register.
func (h *Handler) HandleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	resp, err := h.service.Register(req)
	if err != nil {
		switch {
		case err == ErrMissingFields:
			writeError(w, http.StatusBadRequest, err.Error())
		case strings.Contains(err.Error(), ErrUserAlreadyExists.Error()):
			writeError(w, http.StatusConflict, "user already exists")
		default:
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	writeJSON(w, http.StatusCreated, resp)
}

// HandleLogin handles POST /auth/login.
func (h *Handler) HandleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	resp, err := h.service.Login(req.Username, req.Password)
	if err != nil {
		switch err {
		case ErrMissingFields:
			writeError(w, http.StatusBadRequest, err.Error())
		case ErrInvalidCredentials:
			writeError(w, http.StatusUnauthorized, "invalid username or password")
		default:
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

// HandleValidate handles POST /auth/validate.
// It expects a JSON body with a "token" field.
func (h *Handler) HandleValidate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Token == "" {
		writeError(w, http.StatusBadRequest, "token is required")
		return
	}

	claims, err := h.service.ValidateTokenClaims(req.Token)
	if err != nil {
		switch err {
		case ErrExpiredToken:
			writeError(w, http.StatusUnauthorized, "token has expired")
		default:
			writeError(w, http.StatusUnauthorized, "invalid token")
		}
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"valid":    true,
		"user_id":  claims.Subject,
		"username": claims.Username,
		"role":     claims.Role,
	})
}

// AuthMiddleware validates the JWT token in the Authorization header and
// injects the claims into the request context. Protected handlers can
// retrieve claims via ClaimsFromContext.
func (h *Handler) AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			writeError(w, http.StatusUnauthorized, "missing authorization header")
			return
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")
		if token == authHeader {
			writeError(w, http.StatusUnauthorized, "invalid authorization header format")
			return
		}

		claims, err := h.service.ValidateTokenClaims(token)
		if err != nil {
			switch err {
			case ErrExpiredToken:
				writeError(w, http.StatusUnauthorized, "token has expired")
			default:
				writeError(w, http.StatusUnauthorized, "invalid token")
			}
			return
		}

		ctx := ContextWithClaims(r.Context(), claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// errorResponse is the standard error payload.
type errorResponse struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errorResponse{Error: msg})
}
