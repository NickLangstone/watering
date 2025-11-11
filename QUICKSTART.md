# Quick Start Guide

## Prerequisites

- Go 1.21 or later
- Node.js 18 or later (for frontend development)
- Raspberry Pi with Raspberry Pi OS (for production deployment)

## Local Development

### 1. Clone and Setup

```bash
cd /path/to/watering
go mod download
```

### 2. Run Backend (Development Mode)

```bash
# Using make
make run

# Or directly
go run ./cmd/watering -config=configs/config.yaml
```

The API will be available at `http://localhost:8080`

### 3. Run Frontend (Development Mode)

In a separate terminal:

```bash
cd web
npm install
npm run dev
```

The UI will be available at `http://localhost:5173` (with API proxy to :8080)

## Production Build

### Build Backend

```bash
# For Raspberry Pi 3/4 (32-bit)
make build-arm7

# For Raspberry Pi 4/5 (64-bit)
make build-arm64

# Or build all
make build-all
```

### Build Frontend

```bash
cd web
npm run build
```

This creates optimized assets in `web/dist/`

## Deploy to Raspberry Pi

### Automated Deployment

```bash
# Set your Pi's hostname/IP
export PI_HOST=pi@raspberrypi.local

# Deploy
make deploy
```

### Manual Deployment

1. **Copy files to Pi**:
   ```bash
   scp watering-arm7 pi@raspberrypi.local:/home/pi/watering/watering
   scp configs/config.production.yaml pi@raspberrypi.local:/home/pi/watering/config.yaml
   ```

2. **Setup on Pi**:
   ```bash
   ssh pi@raspberrypi.local
   cd /home/pi/watering
   chmod +x watering
   
   # Install systemd service
   sudo cp scripts/watering.service /etc/systemd/system/
   sudo systemctl daemon-reload
   sudo systemctl enable watering
   sudo systemctl start watering
   ```

3. **Check status**:
   ```bash
   sudo systemctl status watering
   journalctl -u watering -f
   ```

## Configuration

Edit `configs/config.yaml` (development) or `configs/config.production.yaml` (production):

```yaml
server:
  port: 8080
  host: "0.0.0.0"

system:
  mode: "development"  # or "production"
  log_level: "info"
  db_path: "watering.db"

valves:
  - id: 1
    name: "Vegetable Garden"
    type: "solenoid"
    gpio_control: 25

schedules:
  - id: "morning-veg"
    name: "Morning Vegetables"
    valve_id: 1
    cron: "5 6 * * *"
    duration: 480
    enabled: true
```

## API Endpoints

- `GET /api/valves` - Get all valves status
- `POST /api/valves/:id/open` - Open valve
- `POST /api/valves/:id/close` - Close valve
- `POST /api/valves/:id/open-timed` - Open valve for duration (body: `{"duration": 300}`)
- `GET /api/valves/:id/history` - Get valve history
- `GET /api/health` - Health check

## Testing

```bash
# Run tests
make test

# Format code
make fmt

# Run linters
make lint
```

## Troubleshooting

### Backend won't start
- Check logs: `journalctl -u watering -n 50`
- Verify config file exists and is valid
- Check GPIO permissions: `groups pi` (should include `gpio`)

### Valves not responding
- Ensure running in production mode (not development)
- Check GPIO pin numbers in config
- Verify hardware connections

### Frontend can't connect to API
- Check backend is running: `curl http://localhost:8080/api/health`
- Verify port 8080 is not blocked by firewall

## Next Steps

- Customize valve names and GPIO pins in config
- Adjust watering schedules
- Monitor logs for any issues
- Set up backups (see DEPLOYMENT.md)

## Support

For detailed documentation, see:
- [SPECIFICATION.md](SPECIFICATION.md) - Complete system specification
- [ARCHITECTURE.md](ARCHITECTURE.md) - Architecture and design
- [DEPLOYMENT.md](DEPLOYMENT.md) - Detailed deployment guide
- [TECH_STACK.md](TECH_STACK.md) - Technology stack details

