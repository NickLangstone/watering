package valve

import (
	"time"
)

// State represents the current state of a valve.
type State string

const (
	StateOpen    State = "OPEN"
	StateClosed  State = "CLOSED"
	StateUnknown State = "UNKNOWN"
	StateError   State = "ERROR"
)

// Type represents the type of valve hardware.
type Type string

const (
	TypeSolenoid Type = "solenoid"
	TypeRotary   Type = "rotary"
	TypeMock     Type = "mock"
)

// Valve is the interface that all valve implementations must satisfy.
// Following coding standards: interfaces defined where they are used.
type Valve interface {
	// Control operations
	Open() error
	Close() error

	// Status
	GetState() State
	GetType() Type
	GetID() int
	GetName() string
	GetDescription() string

	// Lifecycle
	Initialize() error
	Shutdown() error
}

// Status represents the current status of a valve for API responses.
type Status struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Type        Type      `json:"type"`
	State       State     `json:"state"`
	LastChanged time.Time `json:"last_changed"`
}

// HistoryEntry represents a single operation in the valve history.
type HistoryEntry struct {
	ID          int       `json:"id,omitempty"`
	ValveID     int       `json:"valve_id"`
	ValveName   string    `json:"valve_name"`
	Action      string    `json:"action"`
	Timestamp   time.Time `json:"timestamp"`
	Duration    int       `json:"duration,omitempty"`    // Duration in seconds, if applicable
	TriggeredBy string    `json:"triggered_by,omitempty"` // "manual", "scheduled", "api"
}

