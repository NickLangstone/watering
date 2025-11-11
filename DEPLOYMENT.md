# Deployment Guide - Raspberry Pi Watering System

## Overview

This guide covers deploying the Go-based watering system natively on a Raspberry Pi without containers, ensuring direct GPIO access.

---

## Why Native Deployment (No Containers)?

### ✅ Advantages
1. **Direct GPIO Access**: No device mapping complexity
2. **Lower Resource Usage**: No Docker daemon overhead
3. **Simpler Setup**: Just copy binary and run
4. **Faster Startup**: No container initialization
5. **Easier Debugging**: Direct access to logs and processes

### ❌ Container Challenges
- GPIO device mapping can be tricky
- Additional memory overhead (~100MB for Docker)
- More complex deployment process
- Potential permission issues
- Unnecessary for single-application Pi

---

## Prerequisites

### Raspberry Pi Setup

1. **Operating System**: Raspberry Pi OS Lite (64-bit recommended)
   ```bash
   # Check your architecture
   uname -m
   # armv7l = 32-bit (Pi 3/4)
   # aarch64 = 64-bit (Pi 4/5)
   ```

2. **Update System**:
   ```bash
   sudo apt update
   sudo apt upgrade -y
   ```

3. **Install Required Packages**:
   ```bash
   # SQLite (if not already installed)
   sudo apt install -y sqlite3
   
   # Optional: for log rotation
   sudo apt install -y logrotate
   ```

4. **GPIO Permissions**:
   ```bash
   # Add user to gpio group
   sudo usermod -a -G gpio pi
   
   # Verify
   groups pi
   # Should include: gpio
   
   # Reboot to apply
   sudo reboot
   ```

---

## Build Process

### Option 1: Cross-Compile on Development Machine (Recommended)

**On your Mac/PC**:

```bash
# For Raspberry Pi 3/4 (32-bit)
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=1 \
CC=arm-linux-gnueabihf-gcc \
go build -o watering-arm7 ./cmd/watering

# For Raspberry Pi 4/5 (64-bit)
GOOS=linux GOARCH=arm64 CGO_ENABLED=1 \
CC=aarch64-linux-gnu-gcc \
go build -o watering-arm64 ./cmd/watering
```

**Install cross-compiler** (if needed):
```bash
# macOS
brew install arm-linux-gnueabihf-binutils
brew install aarch64-linux-gnu-binutils

# Ubuntu/Debian
sudo apt install gcc-arm-linux-gnueabihf
sudo apt install gcc-aarch64-linux-gnu
```

**Or use pure Go (no CGO)**:
```bash
# Use pure Go SQLite alternative (modernc.org/sqlite)
# No cross-compiler needed!
GOOS=linux GOARCH=arm GOARM=7 go build -o watering-arm7 ./cmd/watering
```

### Option 2: Build on Raspberry Pi

```bash
# SSH to Pi
ssh pi@raspberrypi.local

# Install Go
wget https://go.dev/dl/go1.21.5.linux-armv6l.tar.gz
sudo tar -C /usr/local -xzf go1.21.5.linux-armv6l.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc

# Build
cd ~/watering
go build -o watering ./cmd/watering
```

### Build with Embedded Frontend

```bash
# Build frontend first
cd web
npm install
npm run build
cd ..

# Build Go binary with embedded assets
go build -tags embed -o watering ./cmd/watering
```

**Embed code in main.go**:
```go
//go:build embed
// +build embed

package main

import "embed"

//go:embed web/dist
var webAssets embed.FS

func setupStaticFiles(r *http.ServeMux) {
    r.Handle("/", http.FileServer(http.FS(webAssets)))
}
```

---

## Directory Structure on Pi

```bash
/home/pi/watering/
├── watering              # Binary
├── config.yaml           # Configuration
├── watering.db           # SQLite database
└── logs/                 # Log files
    ├── app.log
    └── error.log

/etc/systemd/system/
└── watering.service      # Systemd service file

/var/log/watering/        # Alternative log location
├── stdout.log
└── stderr.log
```

---

## Configuration File

**Create `/home/pi/watering/config.yaml`**:

```yaml
server:
  port: 8080
  host: "0.0.0.0"

system:
  mode: "production"
  log_level: "info"
  log_file: "/home/pi/watering/logs/app.log"
  db_path: "/home/pi/watering/watering.db"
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
    type: "solenoid"
    gpio_control: 23

schedules:
  - id: "morning-veg"
    name: "Morning Vegetables"
    valve_id: 1
    cron: "5 6 * * *"
    duration: 480
    enabled: true
    
  - id: "evening-veg"
    name: "Evening Vegetables"
    valve_id: 1
    cron: "5 21 * * *"
    duration: 300
    enabled: true
    
  - id: "morning-front"
    name: "Morning Front Garden"
    valve_id: 2
    cron: "20 6 * * *"
    duration: 300
    enabled: true
```

---

## Systemd Service Setup

### Create Service File

**`/etc/systemd/system/watering.service`**:

```ini
[Unit]
Description=Garden Watering System
Documentation=https://github.com/yourusername/watering
After=network.target
Wants=network-online.target

[Service]
Type=simple
User=pi
Group=gpio

# Working directory
WorkingDirectory=/home/pi/watering

# Binary location
ExecStart=/home/pi/watering/watering

# Restart policy
Restart=always
RestartSec=10

# Logging
StandardOutput=append:/var/log/watering/stdout.log
StandardError=append:/var/log/watering/stderr.log

# Environment variables
Environment="WATERING_CONFIG=/home/pi/watering/config.yaml"
Environment="WATERING_ENV=production"

# Security
NoNewPrivileges=true
PrivateTmp=true

# Resource limits
LimitNOFILE=1024
MemoryLimit=100M

[Install]
WantedBy=multi-user.target
```

### Install and Enable Service

```bash
# Create log directory
sudo mkdir -p /var/log/watering
sudo chown pi:pi /var/log/watering

# Copy service file
sudo cp watering.service /etc/systemd/system/

# Reload systemd
sudo systemctl daemon-reload

# Enable service (start on boot)
sudo systemctl enable watering

# Start service
sudo systemctl start watering

# Check status
sudo systemctl status watering
```

---

## Deployment Script

**`scripts/deploy.sh`**:

```bash
#!/bin/bash
set -e

# Configuration
PI_HOST="${PI_HOST:-pi@raspberrypi.local}"
REMOTE_DIR="/home/pi/watering"
ARCH="${ARCH:-arm7}"  # or arm64

echo "=== Watering System Deployment ==="
echo "Target: ${PI_HOST}"
echo "Architecture: ${ARCH}"
echo ""

# Build frontend
echo "Building frontend..."
cd web
npm run build
cd ..

# Build backend
echo "Building backend for ${ARCH}..."
if [ "$ARCH" = "arm7" ]; then
    GOOS=linux GOARCH=arm GOARM=7 go build -tags embed -o watering ./cmd/watering
else
    GOOS=linux GOARCH=arm64 go build -tags embed -o watering ./cmd/watering
fi

# Create deployment package
echo "Creating deployment package..."
mkdir -p deploy
cp watering deploy/
cp config.yaml deploy/
cp systemd/watering.service deploy/

# Copy to Pi
echo "Copying files to Pi..."
ssh ${PI_HOST} "mkdir -p ${REMOTE_DIR}"
scp deploy/watering ${PI_HOST}:${REMOTE_DIR}/
scp deploy/config.yaml ${PI_HOST}:${REMOTE_DIR}/

# Setup on Pi
echo "Setting up on Pi..."
ssh ${PI_HOST} << 'EOF'
    cd /home/pi/watering
    
    # Make binary executable
    chmod +x watering
    
    # Create directories
    mkdir -p logs
    
    # Initialize database if needed
    if [ ! -f watering.db ]; then
        echo "Initializing database..."
        sqlite3 watering.db < schema.sql
    fi
    
    # Install/update systemd service
    sudo cp watering.service /etc/systemd/system/
    sudo systemctl daemon-reload
    
    # Restart service
    if systemctl is-active --quiet watering; then
        echo "Restarting service..."
        sudo systemctl restart watering
    else
        echo "Starting service..."
        sudo systemctl enable watering
        sudo systemctl start watering
    fi
    
    # Check status
    sleep 2
    sudo systemctl status watering --no-pager
EOF

# Cleanup
rm -rf deploy

echo ""
echo "=== Deployment Complete ==="
echo "Access the UI at: http://${PI_HOST}:8080"
echo "Check logs: ssh ${PI_HOST} 'journalctl -u watering -f'"
```

**Make executable and run**:
```bash
chmod +x scripts/deploy.sh
./scripts/deploy.sh
```

---

## Manual Deployment Steps

### 1. Copy Files to Pi

```bash
# Copy binary
scp watering pi@raspberrypi.local:/home/pi/watering/

# Copy config
scp config.yaml pi@raspberrypi.local:/home/pi/watering/

# Copy service file
scp systemd/watering.service pi@raspberrypi.local:/tmp/
```

### 2. Setup on Pi

```bash
# SSH to Pi
ssh pi@raspberrypi.local

# Setup directories
cd /home/pi/watering
mkdir -p logs
chmod +x watering

# Initialize database
sqlite3 watering.db < schema.sql

# Install service
sudo cp /tmp/watering.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable watering
sudo systemctl start watering

# Check status
sudo systemctl status watering
```

---

## Database Initialization

**`schema.sql`**:

```sql
-- Valve operation history
CREATE TABLE IF NOT EXISTS history (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    valve_id INTEGER NOT NULL,
    valve_name TEXT NOT NULL,
    action TEXT NOT NULL,
    timestamp DATETIME DEFAULT CURRENT_TIMESTAMP,
    duration INTEGER,
    triggered_by TEXT DEFAULT 'manual'
);

-- Valve state persistence
CREATE TABLE IF NOT EXISTS valve_state (
    valve_id INTEGER PRIMARY KEY,
    state TEXT NOT NULL,
    last_changed DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes
CREATE INDEX IF NOT EXISTS idx_history_valve_id ON history(valve_id);
CREATE INDEX IF NOT EXISTS idx_history_timestamp ON history(timestamp DESC);
```

**Initialize**:
```bash
sqlite3 /home/pi/watering/watering.db < schema.sql
```

---

## Service Management

### Common Commands

```bash
# Start service
sudo systemctl start watering

# Stop service
sudo systemctl stop watering

# Restart service
sudo systemctl restart watering

# Check status
sudo systemctl status watering

# Enable on boot
sudo systemctl enable watering

# Disable on boot
sudo systemctl disable watering

# View logs (live)
journalctl -u watering -f

# View logs (last 100 lines)
journalctl -u watering -n 100

# View logs (since today)
journalctl -u watering --since today

# View logs (with errors only)
journalctl -u watering -p err
```

---

## Log Management

### Using journalctl (systemd logs)

```bash
# View logs
journalctl -u watering -f

# Export logs
journalctl -u watering > watering.log
```

### Using Application Logs

**Setup log rotation** (`/etc/logrotate.d/watering`):

```
/home/pi/watering/logs/*.log {
    daily
    rotate 7
    compress
    delaycompress
    missingok
    notifempty
    create 0644 pi pi
    postrotate
        systemctl reload watering > /dev/null 2>&1 || true
    endscript
}
```

---

## Monitoring

### Health Check Script

**`scripts/healthcheck.sh`**:

```bash
#!/bin/bash

# Check if service is running
if ! systemctl is-active --quiet watering; then
    echo "ERROR: Service is not running"
    exit 1
fi

# Check if port is listening
if ! netstat -tuln | grep -q ":8080"; then
    echo "ERROR: Port 8080 not listening"
    exit 1
fi

# Check HTTP response
if ! curl -f http://localhost:8080/api/health > /dev/null 2>&1; then
    echo "ERROR: Health endpoint not responding"
    exit 1
fi

echo "OK: Service is healthy"
exit 0
```

### Cron Job for Monitoring

```bash
# Add to crontab
crontab -e

# Check every 5 minutes
*/5 * * * * /home/pi/watering/scripts/healthcheck.sh || sudo systemctl restart watering
```

---

## Firewall Configuration

```bash
# Allow port 8080
sudo ufw allow 8080/tcp

# Or restrict to local network
sudo ufw allow from 192.168.1.0/24 to any port 8080

# Enable firewall
sudo ufw enable

# Check status
sudo ufw status
```

---

## Reverse Proxy (Optional)

### Using Caddy (Automatic HTTPS)

```bash
# Install Caddy
sudo apt install -y debian-keyring debian-archive-keyring apt-transport-https
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/gpg.key' | sudo gpg --dearmor -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt' | sudo tee /etc/apt/sources.list.d/caddy-stable.list
sudo apt update
sudo apt install caddy
```

**Caddyfile** (`/etc/caddy/Caddyfile`):

```
watering.yourdomain.com {
    reverse_proxy localhost:8080
}
```

```bash
sudo systemctl reload caddy
```

---

## Backup Strategy

### Backup Script

**`scripts/backup.sh`**:

```bash
#!/bin/bash

BACKUP_DIR="/home/pi/backups/watering"
DATE=$(date +%Y%m%d_%H%M%S)

mkdir -p ${BACKUP_DIR}

# Backup database
sqlite3 /home/pi/watering/watering.db ".backup ${BACKUP_DIR}/watering_${DATE}.db"

# Backup config
cp /home/pi/watering/config.yaml ${BACKUP_DIR}/config_${DATE}.yaml

# Keep only last 7 days
find ${BACKUP_DIR} -name "*.db" -mtime +7 -delete
find ${BACKUP_DIR} -name "*.yaml" -mtime +7 -delete

echo "Backup complete: ${BACKUP_DIR}/watering_${DATE}.db"
```

### Automated Backups

```bash
# Add to crontab
crontab -e

# Daily backup at 2 AM
0 2 * * * /home/pi/watering/scripts/backup.sh
```

---

## Troubleshooting

### Service Won't Start

```bash
# Check logs
journalctl -u watering -n 50

# Check permissions
ls -la /home/pi/watering/
groups pi

# Test binary manually
cd /home/pi/watering
./watering
```

### GPIO Permission Denied

```bash
# Check gpio group
groups pi

# Add to group if missing
sudo usermod -a -G gpio pi

# Reboot
sudo reboot
```

### Database Locked

```bash
# Check for other processes
lsof /home/pi/watering/watering.db

# Kill if needed
kill <PID>
```

### Port Already in Use

```bash
# Find process using port 8080
sudo netstat -tulpn | grep :8080

# Kill process
sudo kill <PID>
```

### High Memory Usage

```bash
# Check memory
free -h

# Check service memory
systemctl status watering

# Add memory limit to service file
MemoryLimit=100M
```

---

## Update Procedure

```bash
# 1. Build new version
./scripts/deploy.sh

# 2. Or manually:
# Stop service
sudo systemctl stop watering

# Backup current binary
cp /home/pi/watering/watering /home/pi/watering/watering.backup

# Copy new binary
scp watering pi@raspberrypi.local:/home/pi/watering/

# Start service
sudo systemctl start watering

# Check status
sudo systemctl status watering
```

---

## Performance Tuning

### Reduce Memory Usage

**In config.yaml**:
```yaml
system:
  history_size: 50  # Reduce from 100
```

### Optimize Database

```bash
# Vacuum database
sqlite3 /home/pi/watering/watering.db "VACUUM;"

# Analyze for query optimization
sqlite3 /home/pi/watering/watering.db "ANALYZE;"
```

### Reduce Logging

**In config.yaml**:
```yaml
system:
  log_level: "warn"  # Instead of "info" or "debug"
```

---

## Security Considerations

1. **Change Default Port**: Use non-standard port
2. **Enable Firewall**: Restrict access to local network
3. **Use HTTPS**: Setup reverse proxy with Caddy
4. **Authentication**: Add basic auth or API keys
5. **Regular Updates**: Keep OS and Go runtime updated

---

## Summary

This native deployment approach provides:
- ✅ Direct GPIO access
- ✅ Low resource usage
- ✅ Simple management with systemd
- ✅ Easy updates and rollbacks
- ✅ Reliable operation

No containers needed! 🚀

