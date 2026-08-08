#!/bin/bash
# VYTA Mobile App - Run Script
# Usage: ./run.sh

export JAVA_HOME=$HOME/android-sdk/jdk17
export ANDROID_HOME=$HOME/vyta-dev/android-sdk
export ANDROID_SDK_ROOT=$ANDROID_HOME
export PATH="$HOME/development/flutter/bin:$ANDROID_HOME/cmdline-tools/latest/bin:$ANDROID_HOME/platform-tools:$JAVA_HOME/bin:$PATH"
export PATH="$PATH:$HOME/.pub-cache/bin"

cd "$(dirname "$0")"

echo "=== VYTA Mobile App ==="
echo ""

# Check Flutter
if ! command -v flutter &> /dev/null; then
    echo "ERROR: Flutter not found. Run: source ~/.bashrc"
    exit 1
fi

# Check connected devices
echo "Checking connected devices..."
flutter devices
echo ""

# Get .env ready
if [ ! -f .env ]; then
    cp .env.example .env
    echo "Created .env from .env.example"
    echo "EDIT .env and set your API_BASE_URL before running!"
    exit 1
fi

# Get dependencies
echo "Getting dependencies..."
flutter pub get
echo ""

# Run the app
echo "Running VYTA on connected device..."
echo "(Make sure USB Debugging is enabled on your phone)"
echo ""
flutter run
