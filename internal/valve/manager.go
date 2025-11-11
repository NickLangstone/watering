package valve

import (
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/nicklangstone/watering/internal/config"
)

// repository is the interface for storing valve history.
// Following coding standards: interfaces defined where they are used.
type repository interface {
	AddHistoryEntry(entry HistoryEntry) error
	GetHistory(valveID int, limit int) ([]HistoryEntry, error)
	GetAllHistory(limit int) ([]HistoryEntry, error)
	SaveValveState(valveID int, state State) error
	LoadValveState(valveID int) (State, error)
}

// Manager orchestrates multiple valves and provides a unified API.
type Manager struct {
	valves map[int]Valve
	repo   repository
	mu     sync.RWMutex
}

// NewManager creates a new valve manager.
func NewManager(repo repository) *Manager {
	return &Manager{
		valves: make(map[int]Valve),
		repo:   repo,
	}
}

// InitializeValves creates and initializes valves from configuration.
func (m *Manager) InitializeValves(cfg *config.Config) error {
	for _, valveCfg := range cfg.Valves {
		var valve Valve
		var err error

		// Create appropriate valve type based on configuration
		if cfg.System.Mode == "development" {
			// Use mock valves in development mode
			valve = NewMockValve(valveCfg.ID, valveCfg.Name, valveCfg.Description)
			slog.Info("creating mock valve for development",
				slog.Int("valve_id", valveCfg.ID),
				slog.String("valve_name", valveCfg.Name))
		} else {
			switch valveCfg.Type {
			case "solenoid":
				valve, err = NewSolenoidValve(
					valveCfg.ID,
					valveCfg.Name,
					valveCfg.Description,
					valveCfg.GPIOControl,
				)
			case "rotary":
				valve, err = NewRotaryValve(
					valveCfg.ID,
					valveCfg.Name,
					valveCfg.Description,
					valveCfg.GPIOControl,
					valveCfg.GPIOSensor,
					valveCfg.MotorTimeout,
				)
			default:
				return fmt.Errorf("unknown valve type: %s", valveCfg.Type)
			}
		}

		if err != nil {
			return fmt.Errorf("failed to create valve %d: %v", valveCfg.ID, err)
		}

		if err := m.AddValve(valve); err != nil {
			return fmt.Errorf("failed to add valve %d: %v", valveCfg.ID, err)
		}
	}

	return nil
}

// AddValve adds a valve to the manager and initializes it.
func (m *Manager) AddValve(v Valve) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.valves[v.GetID()]; exists {
		return fmt.Errorf("valve with ID %d already exists", v.GetID())
	}

	if err := v.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize valve %d: %v", v.GetID(), err)
	}

	m.valves[v.GetID()] = v

	slog.Info("valve added to manager",
		slog.Int("valve_id", v.GetID()),
		slog.String("valve_name", v.GetName()),
		slog.String("valve_type", string(v.GetType())))

	return nil
}

// OpenValve opens the specified valve.
func (m *Manager) OpenValve(id int, triggeredBy string) error {
	m.mu.RLock()
	valve, exists := m.valves[id]
	m.mu.RUnlock()

	if !exists {
		return fmt.Errorf("valve %d not found", id)
	}

	if err := valve.Open(); err != nil {
		return fmt.Errorf("failed to open valve %d: %v", id, err)
	}

	// Record in history
	m.repo.AddHistoryEntry(HistoryEntry{
		ValveID:     id,
		ValveName:   valve.GetName(),
		Action:      "opened",
		Timestamp:   time.Now(),
		TriggeredBy: triggeredBy,
	})

	// Save state
	m.repo.SaveValveState(id, StateOpen)

	return nil
}

// CloseValve closes the specified valve.
func (m *Manager) CloseValve(id int, triggeredBy string) error {
	m.mu.RLock()
	valve, exists := m.valves[id]
	m.mu.RUnlock()

	if !exists {
		return fmt.Errorf("valve %d not found", id)
	}

	if err := valve.Close(); err != nil {
		return fmt.Errorf("failed to close valve %d: %v", id, err)
	}

	// Record in history
	m.repo.AddHistoryEntry(HistoryEntry{
		ValveID:     id,
		ValveName:   valve.GetName(),
		Action:      "closed",
		Timestamp:   time.Now(),
		TriggeredBy: triggeredBy,
	})

	// Save state
	m.repo.SaveValveState(id, StateClosed)

	return nil
}

// ToggleValve toggles the valve state (open if closed, close if open).
func (m *Manager) ToggleValve(id int, triggeredBy string) error {
	m.mu.RLock()
	valve, exists := m.valves[id]
	m.mu.RUnlock()

	if !exists {
		return fmt.Errorf("valve %d not found", id)
	}

	if valve.GetState() == StateOpen {
		return m.CloseValve(id, triggeredBy)
	}
	return m.OpenValve(id, triggeredBy)
}

// OpenValveForDuration opens a valve and automatically closes it after the specified duration.
func (m *Manager) OpenValveForDuration(id int, duration time.Duration, triggeredBy string) error {
	if err := m.OpenValve(id, triggeredBy); err != nil {
		return err
	}

	// Record duration in history
	m.repo.AddHistoryEntry(HistoryEntry{
		ValveID:     id,
		ValveName:   m.valves[id].GetName(),
		Action:      fmt.Sprintf("opened for %v", duration),
		Timestamp:   time.Now(),
		Duration:    int(duration.Seconds()),
		TriggeredBy: triggeredBy,
	})

	// Schedule automatic close
	go func() {
		time.Sleep(duration)
		if err := m.CloseValve(id, "auto-close"); err != nil {
			slog.Error("failed to auto-close valve",
				slog.Int("valve_id", id),
				slog.String("error", err.Error()))
		}
	}()

	return nil
}

// GetValveStatus returns the status of a specific valve.
func (m *Manager) GetValveStatus(id int) (*Status, error) {
	m.mu.RLock()
	valve, exists := m.valves[id]
	m.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("valve %d not found", id)
	}

	return &Status{
		ID:          valve.GetID(),
		Name:        valve.GetName(),
		Description: valve.GetDescription(),
		Type:        valve.GetType(),
		State:       valve.GetState(),
	}, nil
}

// GetAllValvesStatus returns the status of all valves.
func (m *Manager) GetAllValvesStatus() []Status {
	m.mu.RLock()
	defer m.mu.RUnlock()

	statuses := make([]Status, 0, len(m.valves))
	for _, valve := range m.valves {
		statuses = append(statuses, Status{
			ID:          valve.GetID(),
			Name:        valve.GetName(),
			Description: valve.GetDescription(),
			Type:        valve.GetType(),
			State:       valve.GetState(),
		})
	}
	return statuses
}

// GetValveHistory returns the operation history for a specific valve.
func (m *Manager) GetValveHistory(id int, limit int) ([]HistoryEntry, error) {
	m.mu.RLock()
	_, exists := m.valves[id]
	m.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("valve %d not found", id)
	}

	return m.repo.GetHistory(id, limit)
}

// GetAllHistory returns the operation history for all valves.
func (m *Manager) GetAllHistory(limit int) ([]HistoryEntry, error) {
	return m.repo.GetAllHistory(limit)
}

// Shutdown gracefully shuts down all valves.
func (m *Manager) Shutdown() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	slog.Info("shutting down valve manager")

	for _, valve := range m.valves {
		if err := valve.Shutdown(); err != nil {
			// Log error but continue shutting down others
			slog.Error("error shutting down valve",
				slog.Int("valve_id", valve.GetID()),
				slog.String("error", err.Error()))
		}
	}

	return nil
}

