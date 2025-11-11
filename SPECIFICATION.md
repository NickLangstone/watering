# Raspberry Pi Watering System - Technical Specification

## 1. System Overview

A home garden watering automation system that runs on a Raspberry Pi, controlling three motorized ball valves to water different zones of a garden. The system provides both scheduled automatic watering and manual control via a web interface.

### 1.1 System Purpose
- Automate garden watering on a schedule
- Provide manual override controls via web UI
- Monitor valve states and maintain operation history
- Run reliably 24/7 on embedded hardware (Raspberry Pi)

### 1.2 Garden Zones
1. **Valve 1**: Vegetable garden and fruit trees
2. **Valve 2**: Front garden and north side fence  
3. **Valve 3**: Study garden

---

## 2. Hardware Architecture

### 2.1 Hardware Components
- **Raspberry Pi** (any model with GPIO support)
- **Valves**: Support for two types:
  - **Solenoid Valves** (Recommended for new installations): Simple on/off, single GPIO pin per valve
  - **Motorized Ball Valves** (Legacy): Rotation-based with position feedback, requires 2 GPIO pins per valve

### 2.2 Valve Types

#### 2.2.1 Solenoid Valves (Simple, Recommended)
**Hardware Requirements per Valve**:
- 1x GPIO pin (output) - Valve control
- Optional: 1x GPIO pin (input) - Flow sensor or status LED

**Operation**:
- GPIO HIGH = Valve OPEN (water flows)
- GPIO LOW = Valve CLOSED (water stops)
- Instant state change (no feedback needed)
- No moving parts to monitor

**Advantages**:
- Simple, reliable
- No state machine needed
- Cheaper
- Lower power consumption
- Instant response

#### 2.2.2 Motorized Ball Valves (Legacy, Complex)
**Hardware Requirements per Valve**:
- 1x GPIO pin (output) - Motor control
- 1x GPIO pin (input) - Position sensor/microswitch

**Operation**:
- Motor rotates valve between positions
- Microswitch provides position feedback
  - Value 1 = OPEN position
  - Value 0 = CLOSED position
- Motor runs until target position reached
- 50ms debounce delay for microswitch stabilization

**State Machine**:
- **Current State**: null (unknown), "OPEN", or "CLOSED"
- **Desired State**: null, "OPEN", or "CLOSED"
- **Motor State**: ON (1) or OFF (0)

**Operation Logic**:
1. Command received (open/close)
2. Set desired state
3. If current state is unknown or different from desired, activate motor
4. Microswitch triggers when position reached
5. If current state matches desired state, stop motor

### 2.3 GPIO Pin Configuration (Configurable)

**Modern Design**: GPIO pins defined in configuration file, not hardcoded

**Example Configuration**:
```yaml
valves:
  - id: 1
    name: "Vegetable Garden"
    type: "solenoid"  # or "rotary"
    gpio_control: 25
    # gpio_sensor: 17  # Only for rotary valves
    
  - id: 2
    name: "Front Garden"
    type: "solenoid"
    gpio_control: 24
    
  - id: 3
    name: "Study Garden"
    type: "rotary"
    gpio_control: 23
    gpio_sensor: 22
```

---

## 3. Software Architecture

### 3.1 Technology Stack (Legacy Implementation)
- **Runtime**: Node.js
- **Web Framework**: Express.js
- **Scheduling**: node-cron
- **Logging**: log4js
- **GPIO Control**: onoff library
- **Date Formatting**: dateformat
- **Utilities**: sleep (for synchronization delays)

### 3.1.1 Technology Stack (Modern Rewrite)

#### Backend
- **Language**: Go 1.21+
- **Web Framework**: Standard library `net/http` or Gin (lightweight)
- **GPIO Control**: periph.io
- **Database**: SQLite (github.com/mattn/go-sqlite3)
- **Logging**: slog (Go standard library, 1.21+)
- **Scheduling**: github.com/robfig/cron/v3
- **Configuration**: YAML (gopkg.in/yaml.v3)

#### Frontend
- **Framework**: Svelte 4/5
- **UI Components**: shadcn-svelte
- **Styling**: Tailwind CSS
- **Build Tool**: Vite
- **Real-time Updates**: WebSocket or SSE (Server-Sent Events)

#### Deployment
- **Platform**: Raspberry Pi (native binary, no containers)
- **Process Manager**: systemd service
- **Binary**: Single statically-linked Go executable
- **Web Assets**: Embedded in binary or served from filesystem

### 3.2 Module Structure (Modern Design)

#### 3.2.1 Main Application
**Responsibilities**:
- Initialize web server (default port 8080, configurable)
- Load configuration from file
- Initialize valve manager with configured valves
- Set up API routes
- Start scheduler
- Perform startup initialization sequence

**Startup Sequence** (configurable):
```
For each valve:
  - Initialize GPIO pins
  - For solenoid: Set to closed state
  - For rotary: Cycle open → close to establish known state
```

#### 3.2.2 Valve Manager (Core Module)
**Responsibilities**:
- Manage collection of valves
- Provide unified API regardless of valve type
- Handle valve operations (open, close, timed operations)
- Maintain operation history
- Coordinate multiple valve operations

**API** (Clean, Parameterized):
```go
type ValveManager interface {
    OpenValve(id int) error
    CloseValve(id int) error
    ToggleValve(id int) error
    OpenValveForDuration(id int, duration time.Duration) error
    GetValveStatus(id int) (*ValveStatus, error)
    GetAllValvesStatus() ([]ValveStatus, error)
    GetValveHistory(id int) ([]HistoryEntry, error)
}
```

#### 3.2.3 Valve Interface (Abstraction Layer)
**Responsibilities**:
- Define common interface for all valve types
- Allow different implementations without changing core logic

```go
type Valve interface {
    Open() error
    Close() error
    GetState() State
    GetType() ValveType
}
```

#### 3.2.4 Solenoid Valve Implementation
**Responsibilities**:
- Simple GPIO on/off control
- Immediate state changes
- No position monitoring needed

**Module**: `valve/solenoid.go`

```go
type SolenoidValve struct {
    id          int
    name        string
    controlPin  gpio.PinIO
    state       State
}

func (v *SolenoidValve) Open() error {
    v.controlPin.Out(gpio.High)
    v.state = StateOpen
    return nil
}

func (v *SolenoidValve) Close() error {
    v.controlPin.Out(gpio.Low)
    v.state = StateClosed
    return nil
}
```

#### 3.2.5 Rotary Valve Implementation (Legacy Support)
**Responsibilities**:
- Complex state machine for motorized valves
- Position monitoring via microswitches
- Motor control with feedback loop
- Debouncing and safety timeouts

**Module**: `valve/rotary.go` (Isolated from main logic)

```go
type RotaryValve struct {
    id            int
    name          string
    motorPin      gpio.PinIO
    sensorPin     gpio.PinIO
    currentState  State
    desiredState  State
    timeout       time.Duration
}

func (v *RotaryValve) Open() error {
    v.desiredState = StateOpen
    if v.currentState != StateOpen {
        return v.startMotor()
    }
    return nil
}

// Complex state machine logic isolated here
func (v *RotaryValve) watchSensor() {
    // Monitor microswitch
    // Stop motor when position reached
    // Handle debouncing
}
```

#### 3.2.6 Mock Valve Implementation (Testing)
**Responsibilities**:
- Simulate valve behavior for development
- No GPIO dependencies
- Configurable delays to simulate real valves

**Module**: `valve/mock.go`

#### 3.2.7 Scheduler
**Responsibilities**:
- Execute automated watering schedules using cron expressions
- Load schedules from configuration
- Support multiple schedules per valve
- Allow enable/disable of individual schedules

**Configuration-Driven**:
```yaml
schedules:
  - name: "Morning Vegetables"
    valve_id: 1
    cron: "5 6 * * *"      # 6:05 AM daily
    duration: 480          # 8 minutes
    enabled: true
    
  - name: "Evening Vegetables"
    valve_id: 1
    cron: "5 21 * * *"     # 9:05 PM daily
    duration: 300          # 5 minutes
    enabled: true
    
  - name: "Morning Front Garden"
    valve_id: 2
    cron: "20 6 * * *"     # 6:20 AM daily
    duration: 300          # 5 minutes
    enabled: true
```

**API**:
```go
type Scheduler interface {
    Start() error
    Stop() error
    AddSchedule(schedule Schedule) error
    RemoveSchedule(id string) error
    EnableSchedule(id string) error
    DisableSchedule(id string) error
    GetSchedules() []Schedule
}
```

#### 3.2.8 Configuration Manager
**Responsibilities**:
- Load configuration from YAML/JSON file
- Validate configuration
- Provide configuration to all modules
- Support hot-reload (optional)

**Configuration File Structure**:
```yaml
server:
  port: 8080
  host: "0.0.0.0"
  
system:
  mode: "production"  # or "development" for mock valves
  log_level: "info"
  history_size: 100
  
valves:
  - id: 1
    name: "Vegetable Garden"
    description: "Vegetable garden and fruit trees"
    type: "solenoid"
    gpio_control: 25
    
  - id: 2
    name: "Front Garden"
    description: "Front garden and north side fence"
    type: "solenoid"
    gpio_control: 24
    
  - id: 3
    name: "Study Garden"
    description: "Study garden area"
    type: "rotary"
    gpio_control: 23
    gpio_sensor: 22
    motor_timeout: 30  # seconds
    
schedules:
  - id: "morning-veg"
    name: "Morning Vegetables"
    valve_id: 1
    cron: "5 6 * * *"
    duration: 480
    enabled: true
```

#### 3.2.9 Logger (slog)
**Responsibilities**:
- Structured logging with levels (debug, info, warn, error)
- Log to file and/or stdout
- Include context (valve ID, operation, timestamp)
- JSON or text format
- Rotation via external tool (logrotate) or lumberjack

**Implementation**:
```go
import "log/slog"

logger := slog.New(slog.NewJSONHandler(logFile, &slog.HandlerOptions{
    Level: slog.LevelInfo,
}))

logger.Info("valve opened",
    slog.Int("valve_id", 1),
    slog.String("valve_name", "Vegetable Garden"),
    slog.Duration("duration", 5*time.Minute),
)
```

#### 3.2.10 History Manager
**Responsibilities**:
- Store operation history (in-memory and/or database)
- Bounded queue with configurable size
- Query interface for retrieving history
- Export capabilities

**API**:
```go
type HistoryManager interface {
    AddEntry(valveID int, action string) error
    GetHistory(valveID int, limit int) ([]HistoryEntry, error)
    GetAllHistory(limit int) ([]HistoryEntry, error)
    Clear(valveID int) error
}
```

---

## 4. API Endpoints

### 4.1 Web Pages (HTML)
- `GET /` - Main control page
- `GET /about` - About page
- `GET /contact` - Contact page (referenced but not implemented)
- `GET *` (catch-all) - 404 page

### 4.2 Valve Control Endpoints (Modern Design)

#### RESTful API Design
- `POST /api/valves/:id/open` - Open valve by ID
- `POST /api/valves/:id/close` - Close valve by ID
- `POST /api/valves/:id/toggle` - Toggle valve state
- `POST /api/valves/:id/open-timed` - Open valve for duration
  - Body: `{ "duration": 300 }` (seconds)
- `GET /api/valves` - Get all valves status
- `GET /api/valves/:id` - Get specific valve status
- `GET /api/valves/:id/history` - Get valve operation history

#### Backward Compatibility (Optional)
For compatibility with old system, these legacy endpoints can be supported:
- `GET /valve/:id/time/:time` - Open valve for specified time

### 4.3 Status Endpoint
- `GET /getvalvestatus`
  - Returns JSON:
    ```javascript
    {
      status: [
        { name: "Valve1", status: "OPEN|CLOSED|null" },
        { name: "Valve2", status: "OPEN|CLOSED|null" },
        { name: "Valve3", status: "OPEN|CLOSED|null" }
      ],
      history: [
        { time: "timestamp", action: "description" },
        ...
      ],
      time: "current timestamp"
    }
    ```

---

## 5. User Interface

### 5.1 Technology
- **Framework**: Bootstrap 3.3.1
- **JavaScript**: jQuery + AngularJS 1.3.3
- **Update Frequency**: Status refreshes every 10 seconds

### 5.2 Main Page Features
- **Current Status Display**:
  - Current timestamp
  - State of all three valves
  
- **Control Buttons** (per valve):
  - Close button
  - Open button
  - "Open for 5 minutes" button (timed operation)
  
- **Operation History**:
  - Scrolling list of recent valve operations
  - Shows timestamp and action for each event

### 5.3 Navigation
- Home link
- About link

---

## 6. Data Management

### 6.1 State Persistence
- **Current Implementation**: In-memory only (state lost on restart)
- **History**: Last 100 operations kept in memory

### 6.2 Logging
- All operations logged to `web.log` file
- Debug level enabled
- Includes:
  - HTTP requests
  - Valve state changes
  - Cron job executions
  - Errors and warnings

---

## 7. System Deployment

### 7.1 Systemd Service
- **Service Name**: watering.service
- **User**: pi
- **Working Directory**: /home/pi/watering/
- **Auto-restart**: Enabled
- **Start on Boot**: Enabled via systemd

### 7.2 Service Commands
```bash
# Start service
systemctl start watering

# Enable on boot
systemctl enable watering

# View logs
journalctl -u watering
```

---

## 8. Safety Features

### 8.1 Startup Safety
- On application start, all valves are cycled (opened then closed)
- Ensures valves are in known state
- Prevents water waste from valves left open

### 8.2 GPIO Cleanup
- SIGINT handler registered
- Properly unexports GPIO pins on shutdown
- Prevents GPIO conflicts on restart

### 8.3 Debouncing
- 50ms delay after microswitch trigger
- Prevents false triggers from switch bounce
- Ensures valve completes rotation before stopping motor

---

## 9. Development Features

### 9.1 Fake Valve Mode
- Allows development/testing without hardware
- Simulates valve state changes
- Provides mock status responses
- Enabled via `config.fakevalves = true`

### 9.2 Testing
- `fixedQueueTest.js` - Unit tests for queue implementation
- `test_input.js` - Input testing utilities
- `testdates.js` - Date formatting tests

---

## 10. Known Limitations & Issues

### 10.1 Current Implementation Issues
1. **No State Persistence**: Valve states lost on restart
2. **No Authentication**: Web interface is completely open
3. **HTTP Only**: No HTTPS/TLS encryption
4. **No Conflict Prevention**: Multiple simultaneous commands not handled
5. **Fixed Schedule**: Schedule changes require code modification
6. **No Error Recovery**: If valve motor fails, no timeout or retry logic
7. **Hardcoded Values**: Valve count, GPIO pins, schedules all hardcoded
8. **Old Dependencies**: Using outdated library versions (7+ years old)
9. **No Mobile Optimization**: UI not responsive for modern mobile devices
10. **Synchronous Sleep**: Uses blocking sleep calls during startup

### 10.2 Bug in Code
- Line 52 in `valve.js`: logs `valve1State` instead of `valve2State`
- Line 67 in `valve.js`: logs `valve1State` instead of `valve3State`

---

## 11. Requirements for Modern Rewrite

### 11.1 Functional Requirements

#### Core Features (Must Have)
1. **Valve Control**
   - Support N valves (configurable, not hardcoded to 3)
   - Manual open/close via web UI
   - Timed operations (open for X duration)
   - Real-time status monitoring
   
2. **Scheduling**
   - Configurable watering schedules per valve
   - Support multiple schedules per valve
   - Easy schedule modification without code changes
   - Schedule enable/disable toggle
   
3. **Safety**
   - Startup valve initialization
   - Valve state persistence across restarts
   - Timeout protection (auto-close if valve left open too long)
   - Conflict prevention (don't allow overlapping operations)
   
4. **Monitoring**
   - Current valve states
   - Operation history with timestamps
   - Error logging
   - System health status
   
5. **Configuration**
   - External configuration file (not hardcoded)
   - Valve definitions (name, GPIO pins, description)
   - Schedule definitions
   - System settings (port, log level, etc.)

#### Enhanced Features (Should Have)
1. **Authentication & Security**
   - User login system
   - HTTPS/TLS support
   - API key for programmatic access
   
2. **Advanced Scheduling**
   - Weather-based scheduling (skip if rain detected)
   - Seasonal schedules (different times for summer/winter)
   - Soil moisture sensor integration
   
3. **Notifications**
   - Email/SMS alerts for errors
   - Completion notifications
   - Low water pressure detection
   
4. **Data Persistence**
   - Database for history (SQLite or similar)
   - State persistence
   - Usage statistics and reporting
   
5. **Modern UI**
   - Responsive design (mobile-first)
   - Real-time updates (WebSocket)
   - Dark mode
   - Schedule editor UI
   - Usage graphs/charts

#### Nice to Have
1. **Multi-user Support**
   - Different permission levels
   - Audit trail of who did what
   
2. **API**
   - RESTful API
   - OpenAPI/Swagger documentation
   - Webhook support
   
3. **Integration**
   - Home Assistant integration
   - MQTT support
   - Voice assistant integration (Alexa, Google Home)
   
4. **Advanced Features**
   - Zone grouping (water multiple zones simultaneously)
   - Flow meter integration
   - Water usage tracking and billing
   - Fertilizer injection control

### 11.2 Non-Functional Requirements

1. **Reliability**
   - 99.9% uptime target
   - Automatic recovery from failures
   - Graceful degradation
   
2. **Performance**
   - Web UI response < 200ms
   - Status updates every 1-5 seconds
   - Support 10+ concurrent users
   
3. **Maintainability**
   - Modern, well-documented code
   - Unit tests (>80% coverage)
   - Integration tests
   - Easy deployment (Docker support)
   
4. **Compatibility**
   - Raspberry Pi 3/4/5 support
   - Support for different GPIO libraries
   - Cross-platform development (run fake mode on any OS)
   
5. **Security**
   - No default credentials
   - Rate limiting on API
   - Input validation
   - SQL injection prevention
   - XSS prevention

### 11.3 Technology Considerations

#### Language Options
1. **Python**
   - Pros: Excellent GPIO libraries, easy to learn, great for Raspberry Pi
   - Cons: Slower than compiled languages
   - Recommended: FastAPI or Flask for web, RPi.GPIO for hardware
   
2. **Go**
   - Pros: Fast, compiled, excellent concurrency, single binary deployment
   - Cons: Smaller ecosystem for Raspberry Pi GPIO
   - Recommended: Gin or Echo for web, periph.io for GPIO
   
3. **Rust**
   - Pros: Memory safe, very fast, excellent for embedded systems
   - Cons: Steeper learning curve
   - Recommended: Actix-web or Rocket for web, rppal for GPIO
   
4. **Node.js (Modern)**
   - Pros: Keep existing knowledge, huge ecosystem, easy async
   - Cons: Still JavaScript quirks
   - Recommended: Express/Fastify for web, onoff/pigpio for GPIO
   
5. **TypeScript**
   - Pros: Type safety, modern tooling, JavaScript ecosystem
   - Cons: Compilation step, still runs on Node.js
   - Recommended: NestJS for web, onoff for GPIO

#### Database
- **SQLite** (Selected): Perfect for embedded systems, no server needed
  - Single file database
  - ACID compliant
  - No network overhead
  - Sufficient for this use case

#### Frontend
- **Svelte** (Selected): Fastest, compiles to vanilla JS
  - No virtual DOM overhead
  - Smaller bundle sizes
  - Great developer experience
  - Perfect for embedded systems with limited resources
- **shadcn-svelte**: Beautiful, accessible components
- **Tailwind CSS**: Utility-first styling

---

## 12. Migration Strategy

### 12.1 Phase 1: Core Functionality
1. Set up new project structure
2. Implement valve control module
3. Implement basic web server and API
4. Create simple UI for manual control
5. Test with fake valves

### 12.2 Phase 2: Scheduling & Persistence
1. Implement configuration system
2. Add scheduling engine
3. Add database for history
4. Implement state persistence
5. Test on real hardware

### 12.3 Phase 3: Enhanced Features
1. Add authentication
2. Improve UI (responsive, real-time)
3. Add notifications
4. Implement advanced scheduling
5. Add monitoring and statistics

### 12.4 Phase 4: Polish & Deploy
1. Add comprehensive tests
2. Create deployment scripts
3. Write documentation
4. Set up monitoring
5. Deploy to production

---

## 13. Testing Strategy

### 13.1 Unit Tests
- Valve control logic
- Schedule parsing
- Configuration validation
- Queue/history management

### 13.2 Integration Tests
- API endpoints
- Database operations
- GPIO interactions (with mocks)
- Scheduled task execution

### 13.3 Hardware Tests
- Valve open/close cycles
- Position sensor reading
- Motor timeout scenarios
- Multiple valve operations

### 13.4 System Tests
- Full watering cycles
- 24-hour reliability test
- Power failure recovery
- Network failure handling

---

## 14. Documentation Requirements

### 14.1 User Documentation
- Installation guide
- Configuration guide
- User manual (web UI usage)
- Troubleshooting guide

### 14.2 Developer Documentation
- Architecture overview
- API documentation
- Hardware setup guide
- Contributing guide

### 14.3 Operations Documentation
- Deployment procedures
- Backup and restore
- Monitoring setup
- Maintenance procedures

---

## 15. Success Criteria

### 15.1 Minimum Viable Product (MVP)
- ✅ Control 3 valves via web UI
- ✅ Scheduled automatic watering
- ✅ View current status and history
- ✅ Run reliably on Raspberry Pi
- ✅ Configuration via file (not code)
- ✅ State persists across restarts

### 15.2 Version 1.0
- All MVP features
- Authentication and security
- Responsive mobile UI
- Database-backed history
- Comprehensive logging
- Automated tests
- Documentation

### 15.3 Version 2.0
- Weather integration
- Advanced scheduling
- Notifications
- Usage statistics
- Home automation integration
- Multi-user support

---

## Appendix A: Original Cron Schedule

```
# Valve 1 - Vegetable garden and fruit trees
5 21 * * *   # Open at 9:05 PM
10 21 * * *  # Close at 9:10 PM (5 min)
5 6 * * *    # Open at 6:05 AM
13 6 * * *   # Close at 6:13 AM (8 min)

# Valve 2 - Front garden and north side fence
20 6 * * *   # Open at 6:20 AM
25 6 * * *   # Close at 6:25 AM (5 min)

# Valve 3 - Study garden
# No scheduled tasks
```

---

## Appendix B: GPIO Pin Reference

| Component | GPIO Pin | Direction | Notes |
|-----------|----------|-----------|-------|
| Valve 1 Position Sensor | 17 | Input | Both edges, pull-up |
| Valve 2 Position Sensor | 27 | Input | Both edges, pull-up |
| Valve 3 Position Sensor | 22 | Input | Both edges, pull-up |
| Valve 1 Motor | 25 | Output | Active high |
| Valve 2 Motor | 24 | Output | Active high |
| Valve 3 Motor | 23 | Output | Active high |

---

## Appendix C: Dependencies (Original)

```json
{
  "dateformat": "^3.0.2",
  "express": "^4.14.0",
  "log4js": "^1.0.1",
  "node-cron": "^1.1.2",
  "path": "^0.12.7",
  "rpi-gpio": "^0.9.1",
  "sleep": "^5.1.1"
}
```

**Note**: All dependencies are 7+ years old and should be updated in rewrite.

---

## Document Version
- **Version**: 1.0
- **Date**: November 11, 2025
- **Author**: Generated from legacy codebase analysis
- **Source**: 7-year-old working Raspberry Pi watering system

