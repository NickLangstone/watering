#!/bin/bash
set -e

echo "=== Building Watering System ==="

# Build for different architectures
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

