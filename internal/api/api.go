package api

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/nicklangstone/watering/internal/valve"
)

// valveManager is the interface for valve operations.
// Following coding standards: interfaces defined where they are used.
type valveManager interface {
	OpenValve(id int, triggeredBy string) error
	CloseValve(id int, triggeredBy string) error
	ToggleValve(id int, triggeredBy string) error
	OpenValveForDuration(id int, duration time.Duration, triggeredBy string) error
	GetValveStatus(id int) (*valve.Status, error)
	GetAllValvesStatus() []valve.Status
	GetValveHistory(id int, limit int) ([]valve.HistoryEntry, error)
	GetAllHistory(limit int) ([]valve.HistoryEntry, error)
}

// Handler handles HTTP requests for the watering system API.
// Following coding standards: using vertical slice approach.
type Handler struct {
	manager valveManager
}

// New creates a new API handler.
func New(manager valveManager) *Handler {
	return &Handler{
		manager: manager,
	}
}

// RegisterRoutes registers all API routes with the provided mux.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	// Valve control endpoints
	mux.HandleFunc("POST /api/valves/{id}/open", h.handleOpenValve)
	mux.HandleFunc("POST /api/valves/{id}/close", h.handleCloseValve)
	mux.HandleFunc("POST /api/valves/{id}/toggle", h.handleToggleValve)
	mux.HandleFunc("POST /api/valves/{id}/open-timed", h.handleOpenValveTimed)

	// Status endpoints
	mux.HandleFunc("GET /api/valves", h.handleGetAllValves)
	mux.HandleFunc("GET /api/valves/{id}", h.handleGetValve)
	mux.HandleFunc("GET /api/valves/{id}/history", h.handleGetValveHistory)
	mux.HandleFunc("GET /api/history", h.handleGetAllHistory)

	// Health check
	mux.HandleFunc("GET /api/health", h.handleHealth)
}

// handleOpenValve opens a valve.
func (h *Handler) handleOpenValve(w http.ResponseWriter, r *http.Request) {
	id, err := h.parseValveID(r)
	if err != nil {
		h.respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.manager.OpenValve(id, "api"); err != nil {
		slog.Error("failed to open valve",
			slog.Int("valve_id", id),
			slog.String("error", err.Error()))
		h.respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"message":  "valve opened",
		"valve_id": id,
	})
}

// handleCloseValve closes a valve.
func (h *Handler) handleCloseValve(w http.ResponseWriter, r *http.Request) {
	id, err := h.parseValveID(r)
	if err != nil {
		h.respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.manager.CloseValve(id, "api"); err != nil {
		slog.Error("failed to close valve",
			slog.Int("valve_id", id),
			slog.String("error", err.Error()))
		h.respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"message":  "valve closed",
		"valve_id": id,
	})
}

// handleToggleValve toggles a valve state.
func (h *Handler) handleToggleValve(w http.ResponseWriter, r *http.Request) {
	id, err := h.parseValveID(r)
	if err != nil {
		h.respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.manager.ToggleValve(id, "api"); err != nil {
		slog.Error("failed to toggle valve",
			slog.Int("valve_id", id),
			slog.String("error", err.Error()))
		h.respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"message":  "valve toggled",
		"valve_id": id,
	})
}

// handleOpenValveTimed opens a valve for a specified duration.
func (h *Handler) handleOpenValveTimed(w http.ResponseWriter, r *http.Request) {
	id, err := h.parseValveID(r)
	if err != nil {
		h.respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	var req struct {
		Duration int `json:"duration"` // Duration in seconds
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Duration < 1 {
		h.respondError(w, http.StatusBadRequest, "duration must be at least 1 second")
		return
	}

	duration := time.Duration(req.Duration) * time.Second

	if err := h.manager.OpenValveForDuration(id, duration, "api"); err != nil {
		slog.Error("failed to open valve with timer",
			slog.Int("valve_id", id),
			slog.Duration("duration", duration),
			slog.String("error", err.Error()))
		h.respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"message":  "valve opened with timer",
		"valve_id": id,
		"duration": req.Duration,
	})
}

// handleGetAllValves returns the status of all valves.
func (h *Handler) handleGetAllValves(w http.ResponseWriter, r *http.Request) {
	statuses := h.manager.GetAllValvesStatus()

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"valves": statuses,
		"time":   time.Now(),
	})
}

// handleGetValve returns the status of a specific valve.
func (h *Handler) handleGetValve(w http.ResponseWriter, r *http.Request) {
	id, err := h.parseValveID(r)
	if err != nil {
		h.respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	status, err := h.manager.GetValveStatus(id)
	if err != nil {
		h.respondError(w, http.StatusNotFound, err.Error())
		return
	}

	h.respondJSON(w, http.StatusOK, status)
}

// handleGetValveHistory returns the operation history for a specific valve.
func (h *Handler) handleGetValveHistory(w http.ResponseWriter, r *http.Request) {
	id, err := h.parseValveID(r)
	if err != nil {
		h.respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	limit := h.parseLimit(r, 100)

	history, err := h.manager.GetValveHistory(id, limit)
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"valve_id": id,
		"history":  history,
	})
}

// handleGetAllHistory returns the operation history for all valves.
func (h *Handler) handleGetAllHistory(w http.ResponseWriter, r *http.Request) {
	limit := h.parseLimit(r, 100)

	history, err := h.manager.GetAllHistory(limit)
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"history": history,
	})
}

// handleHealth returns the health status of the API.
func (h *Handler) handleHealth(w http.ResponseWriter, r *http.Request) {
	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"status": "healthy",
		"time":   time.Now(),
	})
}

// parseValveID extracts and validates the valve ID from the URL path.
func (h *Handler) parseValveID(r *http.Request) (int, error) {
	idStr := r.PathValue("id")
	if idStr == "" {
		return 0, fmt.Errorf("valve ID is required")
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		return 0, fmt.Errorf("invalid valve ID: %s", idStr)
	}

	if id < 1 {
		return 0, fmt.Errorf("valve ID must be positive")
	}

	return id, nil
}

// parseLimit extracts the limit query parameter with a default value.
func (h *Handler) parseLimit(r *http.Request, defaultLimit int) int {
	limitStr := r.URL.Query().Get("limit")
	if limitStr == "" {
		return defaultLimit
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 {
		return defaultLimit
	}

	// Cap at 1000
	if limit > 1000 {
		return 1000
	}

	return limit
}

// respondJSON sends a JSON response.
func (h *Handler) respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		slog.Error("failed to encode JSON response",
			slog.String("error", err.Error()))
	}
}

// respondError sends an error response.
func (h *Handler) respondError(w http.ResponseWriter, status int, message string) {
	h.respondJSON(w, status, map[string]interface{}{
		"error": message,
	})
}

// LoggingMiddleware logs HTTP requests.
// Following coding standards: Error logging at highest level (handlers).
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Create a response writer wrapper to capture status code
		wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		next.ServeHTTP(wrapped, r)

		duration := time.Since(start)

		slog.Info("http request",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Int("status", wrapped.statusCode),
			slog.Duration("duration", duration))
	})
}

// responseWriter wraps http.ResponseWriter to capture the status code.
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

