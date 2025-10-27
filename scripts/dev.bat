@echo off
REM Development script for Go-Vue Monolith (Windows)
REM This script runs both the Vue.js dev server and Go backend in development mode

echo 🔧 Starting development environment...

REM Change to project root
cd /d "%~dp0\.."

REM Start Vue.js development server in a new window
echo 🎨 Starting Vue.js development server on http://localhost:3000...
cd frontend
start "Vue.js Dev Server" cmd /k "npm install && npm run dev"

REM Start Go backend in a new window
echo 🚀 Starting Go backend server on http://localhost:8080...
cd ..\backend
start "Go Backend Server" cmd /k "go mod tidy && go run main.go"

echo ✅ Development environment started!
echo 🌐 Frontend (Vue.js): http://localhost:3000
echo 🔧 Backend (Go API): http://localhost:8080
echo 📡 API endpoints: http://localhost:8080/api/
echo.
echo Both servers are running in separate windows.
echo Close the command windows to stop the servers.

pause