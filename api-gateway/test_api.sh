#!/bin/bash

# API Gateway Test Script
# This script tests the API gateway endpoints

set -e

echo "Testing API Gateway..."

# Check if Go is available
if ! command -v go &> /dev/null; then
    echo "Go is not installed. Please install Go to run tests."
    exit 1
fi

# Run unit tests
echo "Running unit tests..."
go test -v ./internal/handlers/
go test -v ./internal/auth/

# Run integration tests
echo "Running integration tests..."
go test -v ./test/

# Build the application
echo "Building API Gateway..."
go build -o bin/api-gateway .

echo "API Gateway tests completed successfully!"