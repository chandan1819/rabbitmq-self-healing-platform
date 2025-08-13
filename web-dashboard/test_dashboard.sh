#!/bin/bash

# Web Dashboard Test Script
# This script tests the React dashboard application

set -e

echo "Testing Web Dashboard..."

# Check if Node.js is available
if ! command -v node &> /dev/null; then
    echo "Node.js is not installed. Please install Node.js to run tests."
    exit 1
fi

# Check if npm is available
if ! command -v npm &> /dev/null; then
    echo "npm is not installed. Please install npm to run tests."
    exit 1
fi

# Install dependencies
echo "Installing dependencies..."
npm install

# Run linting (if available)
if npm run lint --silent 2>/dev/null; then
    echo "Running linting..."
    npm run lint
fi

# Run unit tests
echo "Running unit tests..."
npm test

# Run build to ensure it compiles
echo "Building application..."
npm run build

echo "Web Dashboard tests completed successfully!"

# Optional: Start development server for manual testing
if [ "$1" = "--start" ]; then
    echo "Starting development server..."
    npm start
fi