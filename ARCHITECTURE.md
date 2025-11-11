# Modern Watering System Architecture

## Design Principles

1. **Parameterized, Not Hardcoded**: No `openValve1()`, `openValve2()` functions - use `OpenValve(id)`
2. **Clean Separation**: Valve type complexity isolated in separate modules
3. **Configuration-Driven**: All settings in config file, not code
4. **Extensible**: Easy to add more valves without code changes
5. **Type-Safe**: Use interfaces and abstractions
6. **Testable**: Mock implementations for development

---

## Architecture Diagram

```
┌─────────────────────────────────────────────────────────────┐
│                         Web UI / API                         │
│                    (React/HTMX Frontend)                     │
└───────────────────────────┬─────────────────────────────────┘
                            │
┌───────────────────────────▼─────────────────────────────────┐
│                      HTTP Server                             │
│                   (Gin/Echo/net/http)                        │
│  Routes: /api/valves/:id/open, /api/valves/:id/close, etc. │
└───────────────────────────┬─────────────────────────────────┘
                            │
        ┌───────────────────┼───────────────────┐
        │                   │                   │
┌───────▼────────┐  ┌──────▼──────┐  ┌────────▼────────┐
│ Valve Manager  │  │  Scheduler  │  │ History Manager │
│                │  │             │  │                 │
│ - OpenValve()  │  │ - Cron Jobs │  │ - Store Events  │
│ - CloseValve() │  │ - Config    │  │ - Query History │
│ - GetStatus()  │  │             │  │                 │
└───────┬────────┘  └──────┬──────┘  └────────┬────────┘
        │                  │                   │
        │                  └───────┬───────────┘
        │                          │
┌───────▼──────────────────────────▼───────────────────┐
│              Valve Interface (Abstract)               │
│                                                       │
│  type Valve interface {                              │
│      Open() error                                    │
│      Close() error                                   │
│      GetState() State                                │
│      GetType() ValveType                             │
│  }                                                   │
└───────┬───────────────────────────┬──────────────────┘
        │                           │
┌───────▼─────────┐       ┌────────▼──────────┐
│ SolenoidValve   │       │   RotaryValve     │
│                 │       │                   │
│ Simple:         │       │ Complex:          │
│ - GPIO High/Low │       │ - State Machine   │
│ - Instant       │       │ - Motor Control   │
│                 │       │ - Sensor Monitor  │
└───────┬─────────┘       └────────┬──────────┘
        │                          │
        └──────────┬───────────────┘
                   │
        ┌──────────▼──────────┐
        │    GPIO Abstraction │
        │                     │
        │ - periph.io         │
        │ - go-rpio           │
        │ - Mock (testing)    │
        └─────────────────────┘
```

---

---

## Technology Stack

### Backend
- **Go 1.21+**: Language
- **net/http or Gin**: Web framework
- **periph.io**: GPIO control
- **SQLite**: Database (github.com/mattn/go-sqlite3)
- **slog**: Logging (standard library)
- **robfig/cron**: Scheduling

### Frontend
- **Svelte 5**: UI framework
- **shadcn-svelte**: Component library
- **Tailwind CSS**: Styling
- **Vite**: Build tool

### Deployment
- **Native binary** on Raspberry Pi (no containers)
- **systemd**: Process management
- **Embedded assets**: Frontend built into Go binary

---

## Module Breakdown

### 1. Configuration Module

**File**: `internal/config/config.go`

```go
package config

type Config struct {
    Server    ServerConfig    `yaml:"server"`
    System    SystemConfig    `yaml:"system"`
    Valves    []ValveConfig   `yaml:"valves"`
    Schedules []ScheduleConfig `yaml:"schedules"`
}

type ServerConfig struct {
    Port int    `yaml:"port"`
    Host string `yaml:"host"`
}

type SystemConfig struct {
    Mode        string `yaml:"mode"` // "production" or "development"
    LogLevel    string `yaml:"log_level"`
    HistorySize int    `yaml:"history_size"`
}

type ValveConfig struct {
    ID          int    `yaml:"id"`
    Name        string `yaml:"name"`
    Description string `yaml:"description"`
    Type        string `yaml:"type"` // "solenoid" or "rotary"
    GPIOControl int    `yaml:"gpio_control"`
    GPIOSensor  int    `yaml:"gpio_sensor,omitempty"` // Only for rotary
    MotorTimeout int   `yaml:"motor_timeout,omitempty"` // Only for rotary
}

type ScheduleConfig struct {
    ID       string `yaml:"id"`
    Name     string `yaml:"name"`
    ValveID  int    `yaml:"valve_id"`
    Cron     string `yaml:"cron"`
    Duration int    `yaml:"duration"` // seconds
    Enabled  bool   `yaml:"enabled"`
}

func Load(path string) (*Config, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return nil, err
    }
    
    var cfg Config
    if err := yaml.Unmarshal(data, &cfg); err != nil {
        return nil, err
    }
    
    // Validate configuration
    if err := cfg.Validate(); err != nil {
        return nil, err
    }
    
    return &cfg, nil
}
```

---

### 2. Valve Interface (Core Abstraction)

**File**: `internal/valve/valve.go`

```go
package valve

import "time"

type State string

const (
    StateOpen    State = "OPEN"
    StateClosed  State = "CLOSED"
    StateUnknown State = "UNKNOWN"
    StateError   State = "ERROR"
)

type ValveType string

const (
    TypeSolenoid ValveType = "solenoid"
    TypeRotary   ValveType = "rotary"
)

// Valve is the core interface that all valve types implement
type Valve interface {
    // Control operations
    Open() error
    Close() error
    
    // Status
    GetState() State
    GetType() ValveType
    GetID() int
    GetName() string
    GetDescription() string
    
    // Lifecycle
    Initialize() error
    Shutdown() error
}

// Status represents the current status of a valve
type Status struct {
    ID          int       `json:"id"`
    Name        string    `json:"name"`
    Description string    `json:"description"`
    Type        ValveType `json:"type"`
    State       State     `json:"state"`
    LastChanged time.Time `json:"last_changed"`
}
```

---

### 3. Solenoid Valve Implementation (Simple)

**File**: `internal/valve/solenoid.go`

```go
package valve

import (
    "fmt"
    "sync"
    "time"
    "periph.io/x/conn/v3/gpio"
    "periph.io/x/conn/v3/gpio/gpioreg"
)

type SolenoidValve struct {
    id          int
    name        string
    description string
    controlPin  gpio.PinIO
    state       State
    lastChanged time.Time
    mu          sync.RWMutex
}

func NewSolenoidValve(id int, name, desc string, controlPinNum int) (*SolenoidValve, error) {
    pin := gpioreg.ByName(fmt.Sprintf("GPIO%d", controlPinNum))
    if pin == nil {
        return nil, fmt.Errorf("failed to get GPIO%d", controlPinNum)
    }
    
    return &SolenoidValve{
        id:          id,
        name:        name,
        description: desc,
        controlPin:  pin,
        state:       StateUnknown,
    }, nil
}

func (v *SolenoidValve) Initialize() error {
    // Set pin as output, start closed
    if err := v.controlPin.Out(gpio.Low); err != nil {
        return err
    }
    v.mu.Lock()
    v.state = StateClosed
    v.lastChanged = time.Now()
    v.mu.Unlock()
    return nil
}

func (v *SolenoidValve) Open() error {
    if err := v.controlPin.Out(gpio.High); err != nil {
        v.mu.Lock()
        v.state = StateError
        v.mu.Unlock()
        return err
    }
    
    v.mu.Lock()
    v.state = StateOpen
    v.lastChanged = time.Now()
    v.mu.Unlock()
    return nil
}

func (v *SolenoidValve) Close() error {
    if err := v.controlPin.Out(gpio.Low); err != nil {
        v.mu.Lock()
        v.state = StateError
        v.mu.Unlock()
        return err
    }
    
    v.mu.Lock()
    v.state = StateClosed
    v.lastChanged = time.Now()
    v.mu.Unlock()
    return nil
}

func (v *SolenoidValve) GetState() State {
    v.mu.RLock()
    defer v.mu.RUnlock()
    return v.state
}

func (v *SolenoidValve) GetType() ValveType { return TypeSolenoid }
func (v *SolenoidValve) GetID() int { return v.id }
func (v *SolenoidValve) GetName() string { return v.name }
func (v *SolenoidValve) GetDescription() string { return v.description }

func (v *SolenoidValve) Shutdown() error {
    // Ensure valve is closed on shutdown
    return v.Close()
}
```

---

### 4. Rotary Valve Implementation (Complex, Isolated)

**File**: `internal/valve/rotary.go`

```go
package valve

import (
    "fmt"
    "sync"
    "time"
    "periph.io/x/conn/v3/gpio"
    "periph.io/x/conn/v3/gpio/gpioreg"
)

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
}

func NewRotaryValve(id int, name, desc string, motorPinNum, sensorPinNum, timeoutSec int) (*RotaryValve, error) {
    motorPin := gpioreg.ByName(fmt.Sprintf("GPIO%d", motorPinNum))
    sensorPin := gpioreg.ByName(fmt.Sprintf("GPIO%d", sensorPinNum))
    
    if motorPin == nil || sensorPin == nil {
        return nil, fmt.Errorf("failed to get GPIO pins")
    }
    
    return &RotaryValve{
        id:           id,
        name:         name,
        description:  desc,
        motorPin:     motorPin,
        sensorPin:    sensorPin,
        currentState: StateUnknown,
        timeout:      time.Duration(timeoutSec) * time.Second,
        stopChan:     make(chan struct{}),
    }, nil
}

func (v *RotaryValve) Initialize() error {
    // Set motor pin as output
    if err := v.motorPin.Out(gpio.Low); err != nil {
        return err
    }
    
    // Set sensor pin as input with pull-up
    if err := v.sensorPin.In(gpio.PullUp, gpio.BothEdges); err != nil {
        return err
    }
    
    // Start sensor monitoring goroutine
    go v.watchSensor()
    
    // Cycle valve to establish known state
    if err := v.Close(); err != nil {
        return err
    }
    
    return nil
}

func (v *RotaryValve) Open() error {
    v.mu.Lock()
    v.desiredState = StateOpen
    currentState := v.currentState
    v.mu.Unlock()
    
    if currentState == StateOpen {
        return nil // Already open
    }
    
    return v.startMotorWithTimeout()
}

func (v *RotaryValve) Close() error {
    v.mu.Lock()
    v.desiredState = StateClosed
    currentState := v.currentState
    v.mu.Unlock()
    
    if currentState == StateClosed {
        return nil // Already closed
    }
    
    return v.startMotorWithTimeout()
}

func (v *RotaryValve) startMotorWithTimeout() error {
    // Start motor
    if err := v.motorPin.Out(gpio.High); err != nil {
        return err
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
                return nil // Success!
            }
        }
    }
}

func (v *RotaryValve) watchSensor() {
    for {
        select {
        case <-v.stopChan:
            return
        default:
            v.sensorPin.WaitForEdge(-1)
            
            // Debounce
            time.Sleep(50 * time.Millisecond)
            
            level := v.sensorPin.Read()
            
            v.mu.Lock()
            if v.desiredState == StateOpen && level == gpio.High {
                v.currentState = StateOpen
                v.lastChanged = time.Now()
                v.motorPin.Out(gpio.Low) // Stop motor
            } else if v.desiredState == StateClosed && level == gpio.Low {
                v.currentState = StateClosed
                v.lastChanged = time.Now()
                v.motorPin.Out(gpio.Low) // Stop motor
            }
            v.mu.Unlock()
        }
    }
}

func (v *RotaryValve) GetState() State {
    v.mu.RLock()
    defer v.mu.RUnlock()
    return v.currentState
}

func (v *RotaryValve) GetType() ValveType { return TypeRotary }
func (v *RotaryValve) GetID() int { return v.id }
func (v *RotaryValve) GetName() string { return v.name }
func (v *RotaryValve) GetDescription() string { return v.description }

func (v *RotaryValve) Shutdown() error {
    close(v.stopChan)
    v.motorPin.Out(gpio.Low)
    return v.Close()
}
```

---

### 5. Valve Manager (Orchestration)

**File**: `internal/valve/manager.go`

```go
package valve

import (
    "fmt"
    "sync"
    "time"
)

type Manager struct {
    valves   map[int]Valve
    history  HistoryManager
    mu       sync.RWMutex
}

func NewManager(history HistoryManager) *Manager {
    return &Manager{
        valves:  make(map[int]Valve),
        history: history,
    }
}

func (m *Manager) AddValve(v Valve) error {
    m.mu.Lock()
    defer m.mu.Unlock()
    
    if _, exists := m.valves[v.GetID()]; exists {
        return fmt.Errorf("valve with ID %d already exists", v.GetID())
    }
    
    if err := v.Initialize(); err != nil {
        return fmt.Errorf("failed to initialize valve %d: %w", v.GetID(), err)
    }
    
    m.valves[v.GetID()] = v
    return nil
}

func (m *Manager) OpenValve(id int) error {
    m.mu.RLock()
    valve, exists := m.valves[id]
    m.mu.RUnlock()
    
    if !exists {
        return fmt.Errorf("valve %d not found", id)
    }
    
    if err := valve.Open(); err != nil {
        return err
    }
    
    m.history.AddEntry(id, fmt.Sprintf("%s opened", valve.GetName()))
    return nil
}

func (m *Manager) CloseValve(id int) error {
    m.mu.RLock()
    valve, exists := m.valves[id]
    m.mu.RUnlock()
    
    if !exists {
        return fmt.Errorf("valve %d not found", id)
    }
    
    if err := valve.Close(); err != nil {
        return err
    }
    
    m.history.AddEntry(id, fmt.Sprintf("%s closed", valve.GetName()))
    return nil
}

func (m *Manager) ToggleValve(id int) error {
    m.mu.RLock()
    valve, exists := m.valves[id]
    m.mu.RUnlock()
    
    if !exists {
        return fmt.Errorf("valve %d not found", id)
    }
    
    if valve.GetState() == StateOpen {
        return m.CloseValve(id)
    }
    return m.OpenValve(id)
}

func (m *Manager) OpenValveForDuration(id int, duration time.Duration) error {
    if err := m.OpenValve(id); err != nil {
        return err
    }
    
    // Schedule automatic close
    go func() {
        time.Sleep(duration)
        m.CloseValve(id)
    }()
    
    return nil
}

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

func (m *Manager) Shutdown() error {
    m.mu.Lock()
    defer m.mu.Unlock()
    
    for _, valve := range m.valves {
        if err := valve.Shutdown(); err != nil {
            // Log error but continue shutting down others
            fmt.Printf("Error shutting down valve %d: %v\n", valve.GetID(), err)
        }
    }
    return nil
}
```

---

### 6. API Handlers (Clean, RESTful)

**File**: `internal/api/handlers.go`

```go
package api

import (
    "net/http"
    "strconv"
    "time"
    
    "github.com/gin-gonic/gin"
    "yourproject/internal/valve"
)

type Handler struct {
    valveManager *valve.Manager
    history      valve.HistoryManager
}

func NewHandler(vm *valve.Manager, history valve.HistoryManager) *Handler {
    return &Handler{
        valveManager: vm,
        history:      history,
    }
}

// GET /api/valves
func (h *Handler) GetAllValves(c *gin.Context) {
    statuses := h.valveManager.GetAllValvesStatus()
    c.JSON(http.StatusOK, gin.H{
        "valves": statuses,
        "time":   time.Now(),
    })
}

// GET /api/valves/:id
func (h *Handler) GetValve(c *gin.Context) {
    id, err := strconv.Atoi(c.Param("id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid valve ID"})
        return
    }
    
    status, err := h.valveManager.GetValveStatus(id)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, status)
}

// POST /api/valves/:id/open
func (h *Handler) OpenValve(c *gin.Context) {
    id, err := strconv.Atoi(c.Param("id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid valve ID"})
        return
    }
    
    if err := h.valveManager.OpenValve(id); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{"message": "valve opened", "valve_id": id})
}

// POST /api/valves/:id/close
func (h *Handler) CloseValve(c *gin.Context) {
    id, err := strconv.Atoi(c.Param("id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid valve ID"})
        return
    }
    
    if err := h.valveManager.CloseValve(id); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{"message": "valve closed", "valve_id": id})
}

// POST /api/valves/:id/toggle
func (h *Handler) ToggleValve(c *gin.Context) {
    id, err := strconv.Atoi(c.Param("id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid valve ID"})
        return
    }
    
    if err := h.valveManager.ToggleValve(id); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{"message": "valve toggled", "valve_id": id})
}

// POST /api/valves/:id/open-timed
func (h *Handler) OpenValveTimed(c *gin.Context) {
    id, err := strconv.Atoi(c.Param("id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid valve ID"})
        return
    }
    
    var req struct {
        Duration int `json:"duration"` // seconds
    }
    
    if err := c.BindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
        return
    }
    
    duration := time.Duration(req.Duration) * time.Second
    if err := h.valveManager.OpenValveForDuration(id, duration); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{
        "message":  "valve opened with timer",
        "valve_id": id,
        "duration": req.Duration,
    })
}

// GET /api/valves/:id/history
func (h *Handler) GetValveHistory(c *gin.Context) {
    id, err := strconv.Atoi(c.Param("id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid valve ID"})
        return
    }
    
    history, err := h.history.GetHistory(id, 100)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{"history": history})
}

// Setup routes
func (h *Handler) SetupRoutes(r *gin.Engine) {
    api := r.Group("/api")
    {
        valves := api.Group("/valves")
        {
            valves.GET("", h.GetAllValves)
            valves.GET("/:id", h.GetValve)
            valves.POST("/:id/open", h.OpenValve)
            valves.POST("/:id/close", h.CloseValve)
            valves.POST("/:id/toggle", h.ToggleValve)
            valves.POST("/:id/open-timed", h.OpenValveTimed)
            valves.GET("/:id/history", h.GetValveHistory)
        }
    }
    
    // Serve static files
    r.Static("/static", "./web/static")
    r.StaticFile("/", "./web/static/index.html")
}
```

---

## Key Improvements Over Old Design

### 1. ✅ Parameterized API
**Old (Bad)**:
```javascript
router.get("/open1", openValve1);
router.get("/open2", openValve2);
router.get("/open3", openValve3);

function openValve1() { valve.openValve1(); }
function openValve2() { valve.openValve2(); }
function openValve3() { valve.openValve3(); }
```

**New (Good)**:
```go
router.POST("/api/valves/:id/open", handler.OpenValve)

func (h *Handler) OpenValve(id int) error {
    return h.valveManager.OpenValve(id)
}
```

### 2. ✅ Valve Type Isolation
**Old (Bad)**: Complex rotary valve logic mixed with simple control logic

**New (Good)**: 
- `solenoid.go` - Simple, clean implementation
- `rotary.go` - Complex state machine isolated
- Both implement same `Valve` interface

### 3. ✅ Configuration-Driven
**Old (Bad)**: Hardcoded GPIO pins, valve count, schedules

**New (Good)**: Everything in `config.yaml`, easy to change

### 4. ✅ Extensible
**Old**: Adding valve 4 requires code changes in multiple places

**New**: Just add to config file:
```yaml
valves:
  - id: 4
    name: "New Zone"
    type: "solenoid"
    gpio_control: 26
```

### 5. ✅ Type Safety
**Old**: JavaScript - no type checking

**New**: Go with interfaces - compile-time type safety

### 6. ✅ Testable
**Old**: Hard to test without hardware

**New**: Mock implementations, dependency injection

---

## Summary

This architecture provides:
- **Clean separation** between simple (solenoid) and complex (rotary) valves
- **Parameterized API** - no more `openValve1()`, `openValve2()` functions
- **Configuration-driven** - add valves without code changes
- **Type-safe** - interfaces and compile-time checking
- **Extensible** - easy to add new valve types
- **Testable** - mock implementations for development
- **Maintainable** - clear module boundaries

