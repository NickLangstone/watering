package valve

import (
	"fmt"
	"log/slog"
	"sync"
	"time"

	"periph.io/x/conn/v3/gpio"
	"periph.io/x/conn/v3/gpio/gpioreg"
)

// RotaryValve implements a motorized ball valve with position feedback.
// This is the complex implementation isolated from the simple solenoid logic.
type RotaryValve struct {
	id            int
	name          string
	description   string
	motorPin      gpio.PinIO
	sensorPin     gpio.PinIO
	currentState  State
	desiredState  State
	lastChanged   time.Time
	timeout       time.Duration
	mu            sync.RWMutex
	stopChan      chan struct{}
	watcherActive bool
}

// NewRotaryValve creates a new rotary valve controller.
func NewRotaryValve(id int, name, description string, motorPinNum, sensorPinNum, timeoutSec int) (*RotaryValve, error) {
	motorPin := gpioreg.ByName(fmt.Sprintf("GPIO%d", motorPinNum))
	sensorPin := gpioreg.ByName(fmt.Sprintf("GPIO%d", sensorPinNum))

	if motorPin == nil || sensorPin == nil {
		return nil, fmt.Errorf("failed to get GPIO pins for valve %d: %v", id, "pins not found")
	}

	if timeoutSec == 0 {
		timeoutSec = 30 // Default 30 second timeout
	}

	return &RotaryValve{
		id:           id,
		name:         name,
		description:  description,
		motorPin:     motorPin,
		sensorPin:    sensorPin,
		currentState: StateUnknown,
		timeout:      time.Duration(timeoutSec) * time.Second,
		stopChan:     make(chan struct{}),
	}, nil
}

// Initialize sets up the valve hardware and establishes known state.
func (v *RotaryValve) Initialize() error {
	// Set motor pin as output
	if err := v.motorPin.Out(gpio.Low); err != nil {
		return fmt.Errorf("failed to initialize motor pin: %v", err)
	}

	// Set sensor pin as input with pull-up
	if err := v.sensorPin.In(gpio.PullUp, gpio.BothEdges); err != nil {
		return fmt.Errorf("failed to initialize sensor pin: %v", err)
	}

	// Start sensor monitoring goroutine
	go v.watchSensor()
	v.watcherActive = true

	// Cycle valve to establish known state - close it
	slog.Info("initializing rotary valve, cycling to closed state",
		slog.Int("valve_id", v.id),
		slog.String("valve_name", v.name))

	if err := v.Close(); err != nil {
		return fmt.Errorf("failed to initialize valve to closed state: %v", err)
	}

	return nil
}

// Open opens the valve by activating the motor until sensor indicates open position.
func (v *RotaryValve) Open() error {
	v.mu.Lock()
	v.desiredState = StateOpen
	currentState := v.currentState
	v.mu.Unlock()

	if currentState == StateOpen {
		slog.Debug("valve already open",
			slog.Int("valve_id", v.id),
			slog.String("valve_name", v.name))
		return nil // Already open
	}

	slog.Info("opening rotary valve",
		slog.Int("valve_id", v.id),
		slog.String("valve_name", v.name))

	return v.startMotorWithTimeout()
}

// Close closes the valve by activating the motor until sensor indicates closed position.
func (v *RotaryValve) Close() error {
	v.mu.Lock()
	v.desiredState = StateClosed
	currentState := v.currentState
	v.mu.Unlock()

	if currentState == StateClosed {
		slog.Debug("valve already closed",
			slog.Int("valve_id", v.id),
			slog.String("valve_name", v.name))
		return nil // Already closed
	}

	slog.Info("closing rotary valve",
		slog.Int("valve_id", v.id),
		slog.String("valve_name", v.name))

	return v.startMotorWithTimeout()
}

// startMotorWithTimeout starts the motor and waits for position to be reached or timeout.
func (v *RotaryValve) startMotorWithTimeout() error {
	// Start motor
	if err := v.motorPin.Out(gpio.High); err != nil {
		return fmt.Errorf("failed to start motor: %v", err)
	}

	// Wait for sensor to indicate position reached or timeout
	timer := time.NewTimer(v.timeout)
	defer timer.Stop()

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-timer.C:
			v.motorPin.Out(gpio.Low)
			v.mu.Lock()
			v.currentState = StateError
			v.mu.Unlock()
			return fmt.Errorf("motor timeout - valve may be stuck")

		case <-ticker.C:
			v.mu.RLock()
			current := v.currentState
			desired := v.desiredState
			v.mu.RUnlock()

			if current == desired {
				slog.Info("valve reached desired position",
					slog.Int("valve_id", v.id),
					slog.String("valve_name", v.name),
					slog.String("state", string(current)))
				return nil // Success!
			}
		}
	}
}

// watchSensor monitors the position sensor and stops motor when position is reached.
// This runs in a goroutine and handles the complex state machine logic.
func (v *RotaryValve) watchSensor() {
	for {
		select {
		case <-v.stopChan:
			return
		default:
			v.sensorPin.WaitForEdge(-1)

			// Debounce - wait for switch to stabilize
			time.Sleep(50 * time.Millisecond)

			level := v.sensorPin.Read()

			v.mu.Lock()
			if v.desiredState == StateOpen && level == gpio.High {
				v.currentState = StateOpen
				v.lastChanged = time.Now()
				v.motorPin.Out(gpio.Low) // Stop motor
				slog.Debug("sensor detected open position",
					slog.Int("valve_id", v.id),
					slog.String("valve_name", v.name))
			} else if v.desiredState == StateClosed && level == gpio.Low {
				v.currentState = StateClosed
				v.lastChanged = time.Now()
				v.motorPin.Out(gpio.Low) // Stop motor
				slog.Debug("sensor detected closed position",
					slog.Int("valve_id", v.id),
					slog.String("valve_name", v.name))
			}
			v.mu.Unlock()
		}
	}
}

// GetState returns the current state of the valve.
func (v *RotaryValve) GetState() State {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.currentState
}

// GetType returns the valve type.
func (v *RotaryValve) GetType() Type {
	return TypeRotary
}

// GetID returns the valve ID.
func (v *RotaryValve) GetID() int {
	return v.id
}

// GetName returns the valve name.
func (v *RotaryValve) GetName() string {
	return v.name
}

// GetDescription returns the valve description.
func (v *RotaryValve) GetDescription() string {
	return v.description
}

// Shutdown stops the sensor watcher and ensures valve is closed.
func (v *RotaryValve) Shutdown() error {
	slog.Info("shutting down rotary valve",
		slog.Int("valve_id", v.id),
		slog.String("valve_name", v.name))

	if v.watcherActive {
		close(v.stopChan)
		v.watcherActive = false
	}

	v.motorPin.Out(gpio.Low) // Ensure motor is off

	return v.Close()
}

