package api

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/nicklangstone/watering/internal/config"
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
	manager    valveManager
	configPath string
}

// New creates a new API handler.
func New(manager valveManager) *Handler {
	return &Handler{
		manager:    manager,
		configPath: "",
	}
}

// SetConfigPath sets the path to the configuration file for schedule updates.
func (h *Handler) SetConfigPath(path string) {
	h.configPath = path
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

	// Schedule endpoints
	mux.HandleFunc("GET /api/valves/{id}/schedules", h.handleGetValveSchedules)
	mux.HandleFunc("PUT /api/valves/{id}/schedules", h.handleUpdateValveSchedules)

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

// ScheduleRequest represents a schedule from the frontend
type ScheduleRequest struct {
	Name     string `json:"name"`
	Hour     int    `json:"hour"`
	Minute   int    `json:"minute"`
	Days     []int  `json:"days"`     // 0=Sun, 1=Mon, ... 6=Sat
	Duration int    `json:"duration"` // minutes
	Enabled  bool   `json:"enabled"`
}

// ScheduleResponse represents a schedule for the frontend
type ScheduleResponse struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Hour     int    `json:"hour"`
	Minute   int    `json:"minute"`
	Days     []int  `json:"days"`
	Duration int    `json:"duration"` // minutes
	Enabled  bool   `json:"enabled"`
}

// handleGetValveSchedules returns all schedules for a valve
func (h *Handler) handleGetValveSchedules(w http.ResponseWriter, r *http.Request) {
	valveID, err := h.parseValveID(r)
	if err != nil {
		h.respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	if h.configPath == "" {
		h.respondError(w, http.StatusInternalServerError, "config path not set")
		return
	}

	cfg, err := config.Load(h.configPath)
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, fmt.Sprintf("failed to load config: %v", err))
		return
	}

	schedules := []ScheduleResponse{}
	for _, s := range cfg.Schedules {
		if s.ValveID == valveID {
			hour, minute, days := parseCron(s.Cron)
			schedules = append(schedules, ScheduleResponse{
				ID:       s.ID,
				Name:     s.Name,
				Hour:     hour,
				Minute:   minute,
				Days:     days,
				Duration: s.Duration / 60, // convert seconds to minutes
				Enabled:  s.Enabled,
			})
		}
	}

	h.respondJSON(w, http.StatusOK, schedules)
}

// handleUpdateValveSchedules updates schedules for a valve
func (h *Handler) handleUpdateValveSchedules(w http.ResponseWriter, r *http.Request) {
	valveID, err := h.parseValveID(r)
	if err != nil {
		h.respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	if h.configPath == "" {
		h.respondError(w, http.StatusInternalServerError, "config path not set")
		return
	}

	var schedules []ScheduleRequest
	if err := json.NewDecoder(r.Body).Decode(&schedules); err != nil {
		h.respondError(w, http.StatusBadRequest, fmt.Sprintf("invalid request body: %v", err))
		return
	}

	cfg, err := config.Load(h.configPath)
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, fmt.Sprintf("failed to load config: %v", err))
		return
	}

	// Remove old schedules for this valve
	newSchedules := []config.ScheduleConfig{}
	for _, s := range cfg.Schedules {
		if s.ValveID != valveID {
			newSchedules = append(newSchedules, s)
		}
	}

	// Add new schedules
	for i, s := range schedules {
		id := fmt.Sprintf("valve%d-schedule%d", valveID, i+1)
		newSchedules = append(newSchedules, config.ScheduleConfig{
			ID:       id,
			Name:     s.Name,
			ValveID:  valveID,
			Cron:     buildCron(s.Hour, s.Minute, s.Days),
			Duration: s.Duration * 60, // convert minutes to seconds
			Enabled:  s.Enabled,
		})
	}

	cfg.Schedules = newSchedules

	if err := config.Save(h.configPath, cfg); err != nil {
		h.respondError(w, http.StatusInternalServerError, fmt.Sprintf("failed to save config: %v", err))
		return
	}

	slog.Info("schedules updated",
		slog.Int("valve_id", valveID),
		slog.Int("count", len(schedules)))

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"message": "schedules updated",
		"count":   len(schedules),
	})
}

// parseCron extracts hour, minute, and days from a cron expression
// Format: "minute hour * * days" e.g. "5 6 * * 1,3,5"
func parseCron(cron string) (hour, minute int, days []int) {
	parts := strings.Fields(cron)
	if len(parts) < 5 {
		return 0, 0, []int{0, 1, 2, 3, 4, 5, 6}
	}

	minute, _ = strconv.Atoi(parts[0])
	hour, _ = strconv.Atoi(parts[1])

	dayStr := parts[4]
	if dayStr == "*" {
		days = []int{0, 1, 2, 3, 4, 5, 6}
	} else {
		for _, d := range strings.Split(dayStr, ",") {
			if day, err := strconv.Atoi(strings.TrimSpace(d)); err == nil {
				days = append(days, day)
			}
		}
	}

	return hour, minute, days
}

// buildCron creates a cron expression from hour, minute, and days
// Format: "minute hour * * days"
func buildCron(hour, minute int, days []int) string {
	dayStr := "*"
	if len(days) > 0 && len(days) < 7 {
		dayStrs := make([]string, len(days))
		for i, d := range days {
			dayStrs[i] = strconv.Itoa(d)
		}
		dayStr = strings.Join(dayStrs, ",")
	}
	return fmt.Sprintf("%d %d * * %s", minute, hour, dayStr)
}
