#!/bin/bash
set -e

echo "=== Building Watering System ==="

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

# Build for different architectures
echo "Building for Raspberry Pi (all models, ARMv6)..."
GOOS=linux GOARCH=arm GOARM=6 go build -o watering-arm6 ./cmd/watering

echo "Building for Raspberry Pi 3/4 (32-bit ARM)..."
GOOS=linux GOARCH=arm GOARM=7 go build -o watering-arm7 ./cmd/watering

echo "Building for Raspberry Pi 4/5 (64-bit ARM)..."
GOOS=linux GOARCH=arm64 go build -o watering-arm64 ./cmd/watering

echo "Building for local development..."
go build -o watering-dev ./cmd/watering

echo ""
echo "=== Build Complete ==="
echo "Binaries:"
echo "  - watering-arm7 (32-bit ARM for Pi 3/4)"
echo "  - watering-arm64 (64-bit ARM for Pi 4/5)"
echo "  - watering-dev (local development)"

