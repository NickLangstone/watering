#!/bin/bash
set -e

# Configuration
PI_HOST="${PI_HOST:-pi@192.168.1.206}"
REMOTE_DIR="/home/pi/watering"

echo "=== Watering System Web Frontend Deployment ==="
echo "Target: ${PI_HOST}"
echo ""

# Build frontend
echo "Building frontend..."
cd web

# Ensure we're using the right Node version
if command -v nvm &> /dev/null; then
    echo "Loading nvm..."
    export NVM_DIR="$HOME/.nvm"
    [ -s "$NVM_DIR/nvm.sh" ] && \. "$NVM_DIR/nvm.sh"
    nvm use 22 || echo "Warning: Could not switch to Node 22, using current version"
fi

# Install dependencies if needed
if [ ! -d "node_modules" ]; then
    echo "Installing dependencies..."
    npm install
fi

# Build for production
echo "Building production bundle..."
npm run build

cd ..

# Create deployment package
echo "Creating web deployment package..."
mkdir -p deploy-web
cp -r web/dist/* deploy-web/

# Deploy to Pi
echo "Deploying to ${PI_HOST}..."
ssh ${PI_HOST} "mkdir -p ${REMOTE_DIR}/web"
rsync -av --delete deploy-web/ ${PI_HOST}:${REMOTE_DIR}/web/

# Clean up
echo "Cleaning up..."
rm -rf deploy-web

echo ""
echo "=== Web Deployment Complete ==="
echo "The web assets are now at: ${REMOTE_DIR}/web/ on the Pi"
echo ""
echo "Note: The Go backend embeds web assets at build time."
echo "To use the new web assets, you need to rebuild and redeploy the backend:"
echo "  make deploy"
echo ""

