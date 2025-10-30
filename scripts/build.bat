@echo off
REM Build script for Go-Vue Framework (Windows)
REM This script builds the Vue.js frontend and Go backend

echo 🚀 Starting build process for Go-Vue Framework...

REM Change to project root
cd /d "%~dp0\.."

REM Step 1: Install frontend dependencies
echo 📦 Installing frontend dependencies...
cd web
call npm install

REM Step 2: Build Vue.js app for production
echo 🏗️ Building Vue.js application...
call npm run build

REM Step 3: Go back to project root
cd ..

REM Step 4: Create bin directory if it doesn't exist
if not exist "bin" mkdir bin

REM Step 5: Download Go dependencies
echo 📥 Setting up Go dependencies...
go mod tidy

REM Step 6: Build Go application
echo 🔨 Building Go application...
go build -o .\bin\go-vue-framework.exe .\cmd\server\main.go

echo ✅ Build completed successfully!
echo 📁 Executable created at: .\bin\go-vue-framework.exe
echo 🌐 Static files are in: .\web\dist\
echo 🚀 Run with: .\bin\go-vue-framework.exe