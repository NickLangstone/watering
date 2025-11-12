# Deployment Guide

## Overview

The watering system is now built as a single binary with **embedded web assets**. This means:
- ✅ No need to deploy web files separately
- ✅ Single binary contains both backend and frontend
- ✅ Easier deployment and updates
- ✅ Web interface served directly from the Go binary

## Building

### Quick Build
```bash
make build-arm6    # For all Raspberry Pi models (recommended)
```

This will:
1. Build the web frontend (Svelte)
2. Embed the web assets into the Go binary
3. Create `watering-arm6` binary

### Other Build Options
```bash
make build-arm7    # For Pi 3/4 (32-bit, optimized)
make build-arm64   # For Pi 4/5 (64-bit)
make build         # For local development
```

## Deployment

### Option 1: Automatic Deployment (if SSH works)
```bash
make deploy
```

### Option 2: Manual Deployment

1. **Build the binary:**
   ```bash
   make build-arm6
   ```

2. **Copy to Raspberry Pi:**
   ```bash
   scp watering-arm6 pi@YOUR_PI_IP:/home/pi/watering/watering
   ```

3. **Copy config (first time only):**
   ```bash
   scp configs/config.production.yaml pi@YOUR_PI_IP:/home/pi/watering/config.yaml
   ```

4. **On the Pi, set permissions:**
   ```bash
   ssh pi@YOUR_PI_IP
   chmod +x /home/pi/watering/watering
   ```

5. **Run the application:**
   
   **Option A: Using systemd (recommended):**
   ```bash
   sudo systemctl restart watering
   sudo systemctl status watering
   ```
   
   **Option B: Run manually:**
   ```bash
   cd /home/pi/watering
   ./watering -config=config.yaml
   ```

## Accessing the Web Interface

Once deployed and running:
```
http://YOUR_PI_IP:8080
```

The web interface is now served directly from the Go binary at the root path `/`.

## Architecture Changes

### Before (Old System)
- Separate web server (or manual file serving)
- Web assets deployed separately
- Multiple components to manage

### Now (New System)
- Single binary with embedded assets
- Web assets compiled into the binary at build time
- Simpler deployment and updates

## Key Files

- `watering-arm6` - Single binary with everything embedded
- `config.yaml` - Configuration file (not embedded, can be updated without rebuild)
- `watering.db` - SQLite database (created automatically)

## Troubleshooting

### "Illegal instruction" error
- **Cause:** Wrong ARM architecture
- **Fix:** Use `make build-arm6` (works on all Pi models)

### "unknown driver sqlite3" error
- **Cause:** Old CGO-based SQLite driver
- **Fix:** Already fixed - now using pure Go SQLite (`modernc.org/sqlite`)

### Web interface not loading
- **Cause:** Web assets not embedded
- **Fix:** Rebuild with `make build-arm6` (includes web build step)

### Can't connect to Pi
- **Cause:** Network/SSH issues
- **Fix:** Use manual deployment (Option 2 above)

## Development Workflow

### Local Development
```bash
make run           # Runs backend + frontend dev server
make stop          # Stops all processes
```

### Production Build & Deploy
```bash
make deploy        # Builds everything and deploys
```

### Manual Steps
```bash
make build-web     # Build just the web frontend
make build-arm6    # Build just the backend (includes web)
make deploy-manual # Show deployment instructions
```

## What Gets Embedded

The following files are embedded into the binary:
- `web/dist/index.html` - Main HTML file
- `web/dist/assets/*.js` - JavaScript bundles
- `web/dist/assets/*.css` - Stylesheets
- All other static assets

## Configuration

The configuration file (`config.yaml`) is **NOT** embedded, so you can:
- Update settings without rebuilding
- Use different configs for dev/prod
- Change GPIO pins, schedules, etc. on the fly

## Updates

To update the application:
1. Make your code changes
2. Rebuild: `make build-arm6`
3. Deploy: `scp watering-arm6 pi@YOUR_PI_IP:/home/pi/watering/watering`
4. Restart: `ssh pi@YOUR_PI_IP "sudo systemctl restart watering"`

That's it! The new binary includes all web assets automatically.

