# Technology Stack - Watering System Rewrite

## Overview

This document details the complete technology stack for the modern watering system rewrite.

---

## Backend Stack

### Language: Go 1.21+

**Why Go?**
- Native ARM support for Raspberry Pi
- Single binary deployment (no runtime dependencies)
- Excellent concurrency with goroutines
- Low memory footprint (~5-15 MB)
- Fast startup time
- Strong typing and compile-time safety

### Web Framework: Standard Library or Gin

**Option 1: net/http (Standard Library)** - Recommended for simplicity
```go
import "net/http"

http.HandleFunc("/api/valves/{id}/open", openValveHandler)
http.ListenAndServe(":8080", nil)
```

**Option 2: Gin** - If you want more features
```go
import "github.com/gin-gonic/gin"

r := gin.Default()
r.POST("/api/valves/:id/open", openValveHandler)
r.Run(":8080")
```

**Decision**: Start with standard library, migrate to Gin if needed.

### GPIO Control: periph.io

```go
import (
    "periph.io/x/conn/v3/gpio"
    "periph.io/x/conn/v3/gpio/gpioreg"
    "periph.io/x/host/v3"
)
```

**Why periph.io?**
- Pure Go (no CGO, no C dependencies)
- Modern, well-maintained
- Supports all Raspberry Pi models
- Clean API
- No root required (with proper permissions)

### Database: SQLite

```go
import (
    "database/sql"
    _ "github.com/mattn/go-sqlite3"
)

db, err := sql.Open("sqlite3", "./watering.db")
```

**Why SQLite?**
- Perfect for embedded systems
- Single file database
- No server process needed
- ACID compliant
- Fast for this use case
- Built-in with Go driver

**Schema**:
```sql
-- Valve operation history
CREATE TABLE history (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    valve_id INTEGER NOT NULL,
    action TEXT NOT NULL,
    timestamp DATETIME DEFAULT CURRENT_TIMESTAMP,
    duration INTEGER,  -- seconds, if applicable
    triggered_by TEXT  -- 'manual', 'scheduled', 'api'
);

-- Valve state (for persistence across restarts)
CREATE TABLE valve_state (
    valve_id INTEGER PRIMARY KEY,
    state TEXT NOT NULL,  -- 'OPEN', 'CLOSED', 'UNKNOWN'
    last_changed DATETIME
);

-- Scheduled tasks (if storing in DB instead of config)
CREATE TABLE schedules (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    valve_id INTEGER NOT NULL,
    cron TEXT NOT NULL,
    duration INTEGER NOT NULL,
    enabled BOOLEAN DEFAULT 1,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

### Logging: slog (Standard Library)

```go
import "log/slog"

// Setup
logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
    Level: slog.LevelInfo,
    AddSource: true,
}))

// Usage
logger.Info("valve operation",
    slog.Int("valve_id", 1),
    slog.String("action", "open"),
    slog.Duration("duration", 5*time.Minute),
)
```

**Why slog?**
- Built into Go 1.21+ (no external dependency)
- Structured logging
- High performance
- JSON or text output
- Context support

**Log Rotation**: Use lumberjack
```go
import "gopkg.in/natefinch/lumberjack.v2"

logger := slog.New(slog.NewJSONHandler(&lumberjack.Logger{
    Filename:   "/var/log/watering/app.log",
    MaxSize:    10, // MB
    MaxBackups: 5,
    MaxAge:     30, // days
    Compress:   true,
}, nil))
```

### Scheduling: robfig/cron

```go
import "github.com/robfig/cron/v3"

c := cron.New()
c.AddFunc("5 6 * * *", func() {
    valveManager.OpenValveForDuration(1, 8*time.Minute)
})
c.Start()
```

**Why robfig/cron?**
- Standard cron syntax
- Reliable, battle-tested
- Supports seconds precision
- Easy to use

### Configuration: YAML

```go
import "gopkg.in/yaml.v3"

type Config struct {
    Server    ServerConfig    `yaml:"server"`
    Valves    []ValveConfig   `yaml:"valves"`
    Schedules []ScheduleConfig `yaml:"schedules"`
}

data, _ := os.ReadFile("config.yaml")
yaml.Unmarshal(data, &config)
```

---

## Frontend Stack

### Framework: Svelte 5

**Why Svelte?**
- Compiles to vanilla JavaScript (no runtime)
- Smallest bundle sizes (~10-20KB gzipped)
- Fastest performance (no virtual DOM)
- Simple, intuitive syntax
- Perfect for resource-constrained environments
- Great developer experience

**Project Setup**:
```bash
npm create vite@latest watering-ui -- --template svelte
cd watering-ui
npm install
```

### UI Components: shadcn-svelte

```bash
npx shadcn-svelte@latest init
npx shadcn-svelte@latest add button
npx shadcn-svelte@latest add card
npx shadcn-svelte@latest add switch
npx shadcn-svelte@latest add badge
```

**Why shadcn-svelte?**
- Beautiful, modern components
- Accessible (ARIA compliant)
- Customizable with Tailwind
- Copy-paste components (not a dependency)
- Consistent design system

**Components Needed**:
- Button (valve controls)
- Card (valve status cards)
- Switch (toggle valves)
- Badge (status indicators)
- Dialog (confirmation modals)
- Table (history display)
- Toast (notifications)

### Styling: Tailwind CSS

```bash
npm install -D tailwindcss postcss autoprefixer
npx tailwindcss init -p
```

**tailwind.config.js**:
```javascript
export default {
  content: ['./src/**/*.{html,js,svelte,ts}'],
  theme: {
    extend: {},
  },
  plugins: [],
}
```

**Why Tailwind?**
- Utility-first CSS
- Small production builds (purges unused styles)
- Consistent design
- Works great with shadcn
- Responsive by default

### Build Tool: Vite

**Why Vite?**
- Fast development server
- Hot module replacement
- Optimized production builds
- Built-in for Svelte projects

**Build for Production**:
```bash
npm run build
# Outputs to dist/
```

### Real-time Updates: WebSocket or SSE

**Option 1: WebSocket** (bidirectional)
```go
// Backend
import "github.com/gorilla/websocket"

var upgrader = websocket.Upgrader{
    CheckOrigin: func(r *http.Request) bool { return true },
}

func wsHandler(w http.ResponseWriter, r *http.Request) {
    conn, _ := upgrader.Upgrade(w, r, nil)
    // Send updates
    conn.WriteJSON(valveStatus)
}
```

```svelte
<!-- Frontend -->
<script>
  const ws = new WebSocket('ws://localhost:8080/ws');
  ws.onmessage = (event) => {
    const status = JSON.parse(event.data);
    // Update UI
  };
</script>
```

**Option 2: Server-Sent Events** (simpler, one-way)
```go
// Backend
func sseHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "text/event-stream")
    w.Header().Set("Cache-Control", "no-cache")
    
    for {
        fmt.Fprintf(w, "data: %s\n\n", statusJSON)
        w.(http.Flusher).Flush()
        time.Sleep(5 * time.Second)
    }
}
```

```svelte
<!-- Frontend -->
<script>
  const eventSource = new EventSource('/api/events');
  eventSource.onmessage = (event) => {
    const status = JSON.parse(event.data);
    // Update UI
  };
</script>
```

**Decision**: Start with polling (simple), add WebSocket if needed.

---

## Deployment

### Platform: Raspberry Pi (Native Binary)

**Why Native (No Containers)?**
- Direct GPIO access (no device mapping complexity)
- Lower resource usage
- Simpler deployment
- No Docker overhead
- Faster startup

### Build Process

**Cross-compile on Development Machine**:
```bash
# For Raspberry Pi 3/4 (32-bit)
GOOS=linux GOARCH=arm GOARM=7 go build -o watering-arm7 ./cmd/watering

# For Raspberry Pi 4/5 (64-bit)
GOOS=linux GOARCH=arm64 go build -o watering-arm64 ./cmd/watering

# With embedded web assets
go build -tags embed -o watering ./cmd/watering
```

**Embed Frontend Assets**:
```go
package main

import "embed"

//go:embed web/dist/*
var webAssets embed.FS

func main() {
    http.Handle("/", http.FileServer(http.FS(webAssets)))
}
```

### Process Management: systemd

**Service File**: `/etc/systemd/system/watering.service`
```ini
[Unit]
Description=Watering System
After=network.target

[Service]
Type=simple
User=pi
Group=gpio
WorkingDirectory=/home/pi/watering
ExecStart=/home/pi/watering/watering
Restart=always
RestartSec=10
StandardOutput=append:/var/log/watering/stdout.log
StandardError=append:/var/log/watering/stderr.log

# Environment
Environment=WATERING_CONFIG=/home/pi/watering/config.yaml
Environment=WATERING_DB=/home/pi/watering/watering.db

[Install]
WantedBy=multi-user.target
```

**Commands**:
```bash
# Install
sudo cp watering.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable watering
sudo systemctl start watering

# Manage
sudo systemctl status watering
sudo systemctl restart watering
sudo systemctl stop watering

# Logs
journalctl -u watering -f
```

### GPIO Permissions

**Add user to gpio group**:
```bash
sudo usermod -a -G gpio pi
```

**Or use udev rules**: `/etc/udev/rules.d/99-gpio.rules`
```
SUBSYSTEM=="gpio", GROUP="gpio", MODE="0660"
SUBSYSTEM=="gpiomem", GROUP="gpio", MODE="0660"
```

### Deployment Script

**deploy.sh**:
```bash
#!/bin/bash
set -e

PI_HOST="pi@raspberrypi.local"
REMOTE_DIR="/home/pi/watering"

echo "Building for Raspberry Pi..."
GOOS=linux GOARCH=arm GOARM=7 go build -tags embed -o watering ./cmd/watering

echo "Copying binary to Pi..."
scp watering ${PI_HOST}:${REMOTE_DIR}/

echo "Copying config..."
scp config.yaml ${PI_HOST}:${REMOTE_DIR}/

echo "Restarting service..."
ssh ${PI_HOST} "sudo systemctl restart watering"

echo "Deployment complete!"
echo "Check status: ssh ${PI_HOST} 'sudo systemctl status watering'"
```

---

## Project Structure

```
watering/
├── cmd/
│   └── watering/
│       └── main.go                 # Entry point
├── internal/
│   ├── config/
│   │   └── config.go               # Configuration loading
│   ├── valve/
│   │   ├── valve.go                # Interface
│   │   ├── manager.go              # Valve manager
│   │   ├── solenoid.go             # Solenoid implementation
│   │   ├── rotary.go               # Rotary implementation
│   │   └── mock.go                 # Mock for testing
│   ├── scheduler/
│   │   └── scheduler.go            # Cron scheduling
│   ├── storage/
│   │   ├── sqlite.go               # SQLite operations
│   │   └── models.go               # Data models
│   ├── api/
│   │   ├── handlers.go             # HTTP handlers
│   │   ├── middleware.go           # Logging, CORS, etc.
│   │   └── websocket.go            # WebSocket handler
│   └── logger/
│       └── logger.go               # slog setup
├── web/
│   ├── src/
│   │   ├── lib/
│   │   │   ├── components/
│   │   │   │   ├── ValveCard.svelte
│   │   │   │   ├── HistoryTable.svelte
│   │   │   │   └── ScheduleList.svelte
│   │   │   ├── api.js              # API client
│   │   │   └── stores.js           # Svelte stores
│   │   ├── routes/
│   │   │   ├── +page.svelte        # Main page
│   │   │   └── +layout.svelte      # Layout
│   │   └── app.css                 # Tailwind imports
│   ├── static/
│   │   └── favicon.png
│   ├── package.json
│   ├── vite.config.js
│   ├── tailwind.config.js
│   └── svelte.config.js
├── configs/
│   └── config.yaml                 # Configuration
├── scripts/
│   ├── build.sh                    # Build script
│   ├── deploy.sh                   # Deployment script
│   └── init-db.sql                 # Database schema
├── systemd/
│   └── watering.service            # Systemd service file
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

---

## Dependencies

### Go Dependencies (go.mod)

```go
module github.com/yourusername/watering

go 1.21

require (
    github.com/mattn/go-sqlite3 v1.14.18
    github.com/robfig/cron/v3 v3.0.1
    gopkg.in/yaml.v3 v3.0.1
    periph.io/x/conn/v3 v3.7.0
    periph.io/x/host/v3 v3.8.2
    
    // Optional
    github.com/gorilla/websocket v1.5.1  // If using WebSocket
    gopkg.in/natefinch/lumberjack.v2 v2.2.1  // Log rotation
)
```

### Frontend Dependencies (package.json)

```json
{
  "name": "watering-ui",
  "version": "1.0.0",
  "type": "module",
  "scripts": {
    "dev": "vite",
    "build": "vite build",
    "preview": "vite preview"
  },
  "devDependencies": {
    "@sveltejs/vite-plugin-svelte": "^3.0.0",
    "autoprefixer": "^10.4.16",
    "postcss": "^8.4.32",
    "svelte": "^4.2.8",
    "tailwindcss": "^3.4.0",
    "vite": "^5.0.8"
  },
  "dependencies": {
    "bits-ui": "^0.11.0",
    "clsx": "^2.0.0",
    "tailwind-merge": "^2.2.0",
    "tailwind-variants": "^0.1.18"
  }
}
```

---

## Development Workflow

### 1. Backend Development

```bash
# Run with mock valves on your Mac/PC
go run cmd/watering/main.go --mode=development

# Run tests
go test ./...

# Build for Pi
make build-arm7
```

### 2. Frontend Development

```bash
cd web
npm run dev
# Opens http://localhost:5173
# Proxy API calls to backend at localhost:8080
```

**vite.config.js** (with proxy):
```javascript
export default {
  server: {
    proxy: {
      '/api': 'http://localhost:8080'
    }
  }
}
```

### 3. Integration Testing

```bash
# Build frontend
cd web && npm run build

# Run backend with embedded assets
go run -tags embed cmd/watering/main.go

# Access at http://localhost:8080
```

### 4. Deploy to Pi

```bash
./scripts/deploy.sh
```

---

## Performance Characteristics

### Binary Size
- Go binary: ~8-12 MB (with SQLite)
- Frontend assets: ~200-500 KB (gzipped)
- Total: ~10-15 MB

### Memory Usage
- Idle: ~10-20 MB
- Active (3 valves): ~15-30 MB
- SQLite cache: ~5-10 MB

### CPU Usage (Raspberry Pi 3)
- Idle: <1%
- Web request: 1-2%
- Valve operation: 2-5%

### Startup Time
- Binary load: ~100ms
- GPIO init: ~200ms
- Database open: ~50ms
- Total: ~500ms

---

## Why This Stack?

### Go Backend
✅ Native ARM support
✅ Single binary deployment
✅ Low resource usage
✅ Excellent concurrency
✅ Strong typing
✅ Fast compilation

### Svelte Frontend
✅ Smallest bundle size
✅ Fastest runtime performance
✅ Great developer experience
✅ Perfect for embedded systems
✅ Modern, reactive

### SQLite Database
✅ No server process
✅ Single file
✅ ACID compliant
✅ Perfect for embedded
✅ Fast enough

### Native Deployment
✅ Direct GPIO access
✅ No container overhead
✅ Simple deployment
✅ Lower resource usage
✅ Faster startup

### slog Logging
✅ Standard library (no dependency)
✅ Structured logging
✅ High performance
✅ JSON output
✅ Context support

---

## Next Steps

1. **Setup Go Project**
   ```bash
   mkdir watering && cd watering
   go mod init github.com/yourusername/watering
   ```

2. **Setup Svelte Project**
   ```bash
   npm create vite@latest web -- --template svelte
   cd web && npm install
   npx shadcn-svelte@latest init
   ```

3. **Implement Core Modules**
   - Configuration loader
   - Valve interface and implementations
   - Valve manager
   - API handlers

4. **Build Frontend**
   - Valve control components
   - Status display
   - History view
   - Schedule management

5. **Test Locally**
   - Mock valves
   - API endpoints
   - Frontend integration

6. **Deploy to Pi**
   - Cross-compile
   - Setup systemd
   - Configure GPIO permissions
   - Test with real hardware

---

This stack provides the perfect balance of performance, simplicity, and developer experience for your Raspberry Pi watering system! 🚀

