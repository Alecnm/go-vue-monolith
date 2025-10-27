@echo off
REM Build script for Go-Vue Monolith (Windows)
REM This script builds the Vue.js frontend and prepares it for embedding in the Go binary

echo 🚀 Starting build process for Go-Vue Monolith...

REM Change to project root
cd /d "%~dp0\.."

REM Step 1: Install frontend dependencies
echo 📦 Installing frontend dependencies...
cd frontend
call npm install

REM Step 2: Build Vue.js app for production
echo 🏗️ Building Vue.js application...
call npm run build

REM Step 3: Go back to project root
cd ..

REM Step 4: Create bin directory if it doesn't exist
if not exist "bin" mkdir bin

REM Step 5: Initialize Go module and download dependencies
echo 📥 Setting up Go dependencies...
cd backend
go mod tidy

REM Step 6: Build Go application
echo 🔨 Building Go application...
go build -o ..\bin\go-vue-monolith.exe main.go

echo ✅ Build completed successfully!
echo 📁 Executable created at: .\bin\go-vue-monolith.exe
echo 🌐 Static files are in: .\static\
echo 🚀 Run with: .\bin\go-vue-monolith.exe