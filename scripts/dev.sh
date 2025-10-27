#!/bin/bash

# Development script for Go-Vue Monolith
# This script runs both the Vue.js dev server and Go backend in development mode

echo "🔧 Starting development environment..."

# Function to kill background processes on script exit
cleanup() {
    echo "🛑 Stopping development servers..."
    kill $VUE_PID $GO_PID 2>/dev/null
    exit
}

# Trap signals to ensure cleanup
trap cleanup SIGINT SIGTERM

# Change to project root
cd "$(dirname "$0")/.."

# Start Vue.js development server
echo "🎨 Starting Vue.js development server on http://localhost:3000..."
cd frontend
npm install
npm run dev &
VUE_PID=$!

# Start Go backend
echo "🚀 Starting Go backend server on http://localhost:8080..."
cd ../backend
go mod tidy
go run main.go &
GO_PID=$!

echo "✅ Development environment started!"
echo "🌐 Frontend (Vue.js): http://localhost:3000"
echo "🔧 Backend (Go API): http://localhost:8080"
echo "📡 API endpoints: http://localhost:8080/api/"
echo ""
echo "Press Ctrl+C to stop all servers"

# Wait for both processes
wait