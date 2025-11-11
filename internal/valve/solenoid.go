package valve

import (
	"fmt"
	"log/slog"
	"sync"
	"time"

	"periph.io/x/conn/v3/gpio"
	"periph.io/x/conn/v3/gpio/gpioreg"
)

// SolenoidValve implements a simple on/off solenoid valve.
// GPIO HIGH = valve open, GPIO LOW = valve closed.
type SolenoidValve struct {
	id          int
	name        string
	description string
	controlPin  gpio.PinIO
	state       State
	lastChanged time.Time
	mu          sync.RWMutex
}

// NewSolenoidValve creates a new solenoid valve controller.
func NewSolenoidValve(id int, name, description string, controlPinNum int) (*SolenoidValve, error) {
	pin := gpioreg.ByName(fmt.Sprintf("GPIO%d", controlPinNum))
	if pin == nil {
		return nil, fmt.Errorf("failed to get GPIO%d: %v", controlPinNum, "pin not found")
	}

	return &SolenoidValve{
		id:          id,
		name:        name,
		description: description,
		controlPin:  pin,
		state:       StateUnknown,
	}, nil
}

// Initialize sets up the valve hardware and ensures it starts in closed state.
func (v *SolenoidValve) Initialize() error {
	// Set pin as output, start closed
	if err := v.controlPin.Out(gpio.Low); err != nil {
		return fmt.Errorf("failed to initialize GPIO pin: %v", err)
	}

	v.mu.Lock()
	v.state = StateClosed
	v.lastChanged = time.Now()
	v.mu.Unlock()

	slog.Info("solenoid valve initialized",
		slog.Int("valve_id", v.id),
		slog.String("valve_name", v.name),
		slog.String("state", string(StateClosed)))

	return nil
}

// Open opens the valve by setting GPIO pin HIGH.
func (v *SolenoidValve) Open() error {
	if err := v.controlPin.Out(gpio.High); err != nil {
		v.mu.Lock()
		v.state = StateError
		v.mu.Unlock()
		return fmt.Errorf("failed to open valve: %v", err)
	}

	v.mu.Lock()
	v.state = StateOpen
	v.lastChanged = time.Now()
	v.mu.Unlock()

	slog.Info("valve opened",
		slog.Int("valve_id", v.id),
		slog.String("valve_name", v.name))

	return nil
}

// Close closes the valve by setting GPIO pin LOW.
func (v *SolenoidValve) Close() error {
	if err := v.controlPin.Out(gpio.Low); err != nil {
		v.mu.Lock()
		v.state = StateError
		v.mu.Unlock()
		return fmt.Errorf("failed to close valve: %v", err)
	}

	v.mu.Lock()
	v.state = StateClosed
	v.lastChanged = time.Now()
	v.mu.Unlock()

	slog.Info("valve closed",
		slog.Int("valve_id", v.id),
		slog.String("valve_name", v.name))

	return nil
}

// GetState returns the current state of the valve.
func (v *SolenoidValve) GetState() State {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.state
}

// GetType returns the valve type.
func (v *SolenoidValve) GetType() Type {
	return TypeSolenoid
}

// GetID returns the valve ID.
func (v *SolenoidValve) GetID() int {
	return v.id
}

// GetName returns the valve name.
func (v *SolenoidValve) GetName() string {
	return v.name
}

// GetDescription returns the valve description.
func (v *SolenoidValve) GetDescription() string {
	return v.description
}

// Shutdown ensures the valve is closed on shutdown.
func (v *SolenoidValve) Shutdown() error {
	slog.Info("shutting down valve",
		slog.Int("valve_id", v.id),
		slog.String("valve_name", v.name))
	return v.Close()
}

