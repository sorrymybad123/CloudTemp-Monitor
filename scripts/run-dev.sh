#!/bin/bash

# Development startup script

set -e

echo "Starting CloudTemp Monitor in development mode..."

# Check if backend is running
if ! curl -s http://localhost:8080/health > /dev/null; then
    echo "Starting backend..."
    cd backend
    go mod download
    go run main.go &
    BACKEND_PID=$!
    cd ..
    echo "Backend started (PID: $BACKEND_PID)"
else
    echo "Backend already running"
    BACKEND_PID=""
fi

# Wait for backend to be ready
echo "Waiting for backend to be ready..."
sleep 3

# Check if frontend is running
if ! curl -s http://localhost:5173 > /dev/null; then
    echo "Starting frontend..."
    cd frontend
    npm install
    npm run dev &
    FRONTEND_PID=$!
    cd ..
    echo "Frontend started (PID: $FRONTEND_PID)"
else
    echo "Frontend already running"
    FRONTEND_PID=""
fi

echo ""
echo "===================================="
echo "CloudTemp Monitor is running!"
echo "===================================="
echo "Backend: http://localhost:8080"
echo "Frontend: http://localhost:5173"
echo ""
echo "Press Ctrl+C to stop"
echo ""

# Handle cleanup
cleanup() {
    echo ""
    echo "Stopping services..."
    if [ -n "$BACKEND_PID" ]; then
        kill $BACKEND_PID 2>/dev/null
        echo "Backend stopped"
    fi
    if [ -n "$FRONTEND_PID" ]; then
        kill $FRONTEND_PID 2>/dev/null
        echo "Frontend stopped"
    fi
    exit 0
}

trap cleanup SIGINT SIGTERM

# Keep script running
wait
