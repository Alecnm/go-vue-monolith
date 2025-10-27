# 🚀 Quick Start Guide

## TL;DR - Get Running in 5 Minutes

### Prerequisites
- Go 1.21+ installed
- Node.js 18+ installed

### 1. Setup Project
```bash
cd C:\xampp\htdocs\proof\go-vue-monolith

# Install frontend dependencies
cd frontend
npm install
cd ..

# Install backend dependencies  
cd backend
go mod tidy
cd ..
```

### 2. Development Mode
```bash
# Terminal 1: Start Go Backend
cd backend
go run main.go
# Running on http://localhost:8080

# Terminal 2: Start Vue Frontend
cd frontend  
npm run dev
# Running on http://localhost:3000
```

**Access your app**: http://localhost:3000

### 3. Production Build & Run
```bash
# Build everything
cd frontend
npm run build
cd ../backend
go build -o ../bin/go-vue-monolith.exe main.go
cd ..

# Run production binary
.\bin\go-vue-monolith.exe
```

**Access your app**: http://localhost:8080

### 4. Test API Endpoints
```bash
# Health check
curl http://localhost:8080/api/health

# Get users
curl http://localhost:8080/api/users

# Get products  
curl http://localhost:8080/api/products
```

## What You Get
- ✅ Go REST API with 6 endpoints
- ✅ Vue.js SPA with 3 pages  
- ✅ User management interface
- ✅ Product catalog interface
- ✅ Single binary deployment (~13MB)
- ✅ Complete documentation

## Architecture
```
Development:    Vue.js (3000) ←→ Go API (8080)
Production:     Single Go Binary (8080) serving Vue.js + API
```

That's it! You now have a modern web application that combines Go backend with Vue.js frontend in a single deployable binary.