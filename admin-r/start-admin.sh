#!/bin/bash

# VYTA Admin - Startup Script

echo "=================================="
echo "  VYTA Admin - Product Manager"
echo "=================================="
echo ""

# Check if Node.js is installed
if ! command -v node &> /dev/null; then
    echo "Error: Node.js is not installed"
    echo "Please install Node.js 18+ from https://nodejs.org"
    exit 1
fi

# Check Node.js version
NODE_VERSION=$(node -v | cut -d'v' -f2 | cut -d'.' -f1)
if [ "$NODE_VERSION" -lt 18 ]; then
    echo "Error: Node.js 18+ is required"
    echo "Current version: $(node -v)"
    exit 1
fi

echo "Node.js version: $(node -v)"
echo ""

# Navigate to admin app directory
cd "$(dirname "$0")/admin-app" || exit 1

# Check if dependencies are installed
if [ ! -d "node_modules" ]; then
    echo "Installing dependencies..."
    npm install
    echo ""
fi

# Check if Directus is running
echo "Checking Directus connection..."
if curl -s http://localhost:8055/server/health > /dev/null 2>&1; then
    echo "Directus is running on port 8055"
else
    echo "Warning: Directus not detected on port 8055"
    echo "Please start Directus: docker-compose up directus"
    echo ""
fi

echo ""
echo "Starting VYTA Admin on port 3001..."
echo "Open http://localhost:3001 in your browser"
echo ""
echo "Press Ctrl+C to stop"
echo ""

npm run dev