#!/bin/bash

# Build script for Go-Vue Monolith
# This script builds the Vue.js frontend and prepares it for embedding in the Go binary

echo "🚀 Starting build process for Go-Vue Monolith..."

# Change to project root
cd "$(dirname "$0")/.."

# Step 1: Install frontend dependencies
echo "📦 Installing frontend dependencies..."
cd frontend
npm install

# Step 2: Build Vue.js app for production
echo "🏗️ Building Vue.js application..."
npm run build

# Step 3: Go back to project root
cd ..

# Step 4: Initialize Go module and download dependencies
echo "📥 Setting up Go dependencies..."
cd backend
go mod tidy

# Step 5: Build Go application
echo "🔨 Building Go application..."
go build -o ../bin/go-vue-monolith main.go

echo "✅ Build completed successfully!"
echo "📁 Executable created at: ./bin/go-vue-monolith"
echo "🌐 Static files are in: ./static/"
echo "🚀 Run with: ./bin/go-vue-monolith"