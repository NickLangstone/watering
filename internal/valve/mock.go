package valve

import (
	"log/slog"
	"sync"
	"time"
)

// MockValve implements a mock valve for development and testing.
// It simulates valve behavior without requiring actual GPIO hardware.
type MockValve struct {
	id          int
	name        string
	description string
	state       State
	lastChanged time.Time
	mu          sync.RWMutex
}

// NewMockValve creates a new mock valve.
func NewMockValve(id int, name, description string) *MockValve {
	return &MockValve{
		id:          id,
		name:        name,
		description: description,
		state:       StateUnknown,
	}
}

// Initialize sets up the mock valve.
func (v *MockValve) Initialize() error {
	v.mu.Lock()
	v.state = StateClosed
	v.lastChanged = time.Now()
	v.mu.Unlock()

	slog.Info("mock valve initialized",
		slog.Int("valve_id", v.id),
		slog.String("valve_name", v.name),
		slog.String("state", string(StateClosed)))

	return nil
}

// Open simulates opening the valve.
func (v *MockValve) Open() error {
	// Simulate valve operation delay
	time.Sleep(100 * time.Millisecond)

	v.mu.Lock()
	v.state = StateOpen
	v.lastChanged = time.Now()
	v.mu.Unlock()

	slog.Info("mock valve opened",
		slog.Int("valve_id", v.id),
		slog.String("valve_name", v.name))

	return nil
}

// Close simulates closing the valve.
func (v *MockValve) Close() error {
	// Simulate valve operation delay
	time.Sleep(100 * time.Millisecond)

	v.mu.Lock()
	v.state = StateClosed
	v.lastChanged = time.Now()
	v.mu.Unlock()

	slog.Info("mock valve closed",
		slog.Int("valve_id", v.id),
		slog.String("valve_name", v.name))

	return nil
}

// GetState returns the current state of the valve.
func (v *MockValve) GetState() State {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.state
}

// GetType returns the valve type.
func (v *MockValve) GetType() Type {
	return TypeMock
}

// GetID returns the valve ID.
func (v *MockValve) GetID() int {
	return v.id
}

// GetName returns the valve name.
func (v *MockValve) GetName() string {
	return v.name
}

// GetDescription returns the valve description.
func (v *MockValve) GetDescription() string {
	return v.description
}

// Shutdown ensures the mock valve is closed.
func (v *MockValve) Shutdown() error {
	slog.Info("shutting down mock valve",
		slog.Int("valve_id", v.id),
		slog.String("valve_name", v.name))
	return v.Close()
}

