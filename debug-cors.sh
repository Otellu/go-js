#!/bin/bash

# Debug script for testing CORS configuration locally
# Simulates GitHub Codespaces environment

echo "========================================="
echo "CORS Debug Mode - Simulating Codespaces"
echo "========================================="

# Set environment variables to simulate Codespaces
export CODESPACES=true
export CODESPACE_NAME=test-local-codespace
export GO_ENV=development
export GITHUB_CODESPACES_PORT_FORWARDING_DOMAIN=app.github.dev

echo "Environment variables set:"
echo "  CODESPACES=$CODESPACES"
echo "  CODESPACE_NAME=$CODESPACE_NAME"
echo "  GO_ENV=$GO_ENV"
echo "  GITHUB_CODESPACES_PORT_FORWARDING_DOMAIN=$GITHUB_CODESPACES_PORT_FORWARDING_DOMAIN"
echo ""

# Option 1: Run with docker-compose
if [ "$1" = "docker" ]; then
    echo "Starting with docker-compose..."
    docker-compose down
    docker-compose build app
    docker-compose up
fi

# Option 2: Run directly (requires Go and Node installed)
if [ "$1" = "direct" ]; then
    echo "Starting services directly..."
    echo "Starting backend on port 8000..."
    (cd . && go run main.go) &
    BACKEND_PID=$!
    
    echo "Starting frontend on port 5173..."
    (cd . && npm run dev) &
    FRONTEND_PID=$!
    
    echo "Services started:"
    echo "  Backend PID: $BACKEND_PID"
    echo "  Frontend PID: $FRONTEND_PID"
    echo ""
    echo "Press Ctrl+C to stop both services"
    
    # Wait for interrupt
    trap "kill $BACKEND_PID $FRONTEND_PID; exit" INT
    wait
fi

# Option 3: Test CORS with curl
if [ "$1" = "test" ]; then
    echo "Testing CORS endpoints..."
    echo ""
    
    # Test health endpoint with Origin header
    echo "Testing /api/health with Codespaces origin:"
    curl -H "Origin: https://test-local-codespace-5173.app.github.dev" \
         -H "Access-Control-Request-Method: GET" \
         -H "Access-Control-Request-Headers: Content-Type" \
         -X OPTIONS \
         -v http://localhost:8000/api/health 2>&1 | grep -E "(< HTTP|< Access-Control)"
    
    echo ""
    echo "Testing /api/cors-debug:"
    curl http://localhost:8000/api/cors-debug | jq .
fi

if [ -z "$1" ]; then
    echo "Usage: ./debug-cors.sh [docker|direct|test]"
    echo "  docker - Run with docker-compose"
    echo "  direct - Run services directly (requires Go and Node)"
    echo "  test   - Test CORS with curl commands"
fi