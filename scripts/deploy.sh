#!/bin/bash
set -e

# Configuration
PI_HOST="${PI_HOST:-pi@192.168.1.206}"
REMOTE_DIR="/home/pi/watering"
ARCH="${1:-arm6}"  # Default to arm6 (works on all Pi models)

echo "=== Watering System Deployment ==="
echo "Target: ${PI_HOST}"
echo "Architecture: ${ARCH}"
echo ""

# Build web frontend first
echo "Building web frontend..."
cd web

# Ensure we're using the right Node version
if command -v nvm &> /dev/null; then
    export NVM_DIR="$HOME/.nvm"
    [ -s "$NVM_DIR/nvm.sh" ] && \. "$NVM_DIR/nvm.sh"
    nvm use 22 2>/dev/null || echo "Warning: Could not switch to Node 22"
fi

# Install dependencies if needed
if [ ! -d "node_modules" ]; then
    echo "Installing frontend dependencies..."
    npm install
fi

# Build for production
npm run build

cd ..

# Copy web assets to cmd/watering for embedding
echo "Preparing web assets for embedding..."
mkdir -p cmd/watering/web
rm -rf cmd/watering/web/dist
cp -r web/dist cmd/watering/web/

# Build backend
echo "Building backend for ${ARCH}..."
if [ "$ARCH" = "arm6" ]; then
    GOOS=linux GOARCH=arm GOARM=6 go build -o watering ./cmd/watering
elif [ "$ARCH" = "arm7" ]; then
    GOOS=linux GOARCH=arm GOARM=7 go build -o watering ./cmd/watering
else
    GOOS=linux GOARCH=arm64 go build -o watering ./cmd/watering
fi

# Create deployment package
echo "Creating deployment package..."
mkdir -p deploy
cp watering deploy/
cp configs/config.production.yaml deploy/config.yaml
cp scripts/watering.service deploy/

# need to stop the watering service before copying the files.
ssh ${PI_HOST} "sudo systemctl stop watering"

# Copy to Pi
echo "Copying files to Pi..."
ssh ${PI_HOST} "mkdir -p ${REMOTE_DIR}/logs"
scp deploy/watering ${PI_HOST}:${REMOTE_DIR}/
scp deploy/config.yaml ${PI_HOST}:${REMOTE_DIR}/
scp deploy/watering.service ${PI_HOST}:/tmp/

# Setup on Pi
echo "Setting up on Pi..."
ssh ${PI_HOST} << 'EOF'
    cd /home/pi/watering
    
    # Make binary executable
    chmod +x watering
    
    # Install/update systemd service
    sudo cp /tmp/watering.service /etc/systemd/system/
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

