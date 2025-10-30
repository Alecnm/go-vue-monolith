package main

// Template for go.mod file
const goModTemplate = `module {{.ModuleName}}

go 1.21

require (
	github.com/gin-contrib/cors v1.7.6
	github.com/gin-contrib/static v1.1.5
	github.com/gin-gonic/gin v1.10.1
	github.com/golang-jwt/jwt/v5 v5.0.0
	github.com/spf13/viper v1.17.0
	golang.org/x/crypto v0.39.0
	gorm.io/driver/mysql v1.5.2
	gorm.io/driver/postgres v1.5.4
	gorm.io/driver/sqlite v1.5.4
	gorm.io/gorm v1.25.5
)
`

// Template for .env.example file
const envExampleTemplate = `# Environment Configuration
GO_ENV=development

# Server Configuration
SERVER_HOST=localhost
SERVER_PORT=8080

# Database Configuration{{if eq .DatabaseType "postgres"}}
DB_TYPE=postgres
DB_HOST=localhost
DB_PORT=5432
DB_NAME={{.ProjectName}}
DB_USER=your_username
DB_PASSWORD=your_password
DB_SSL_MODE=disable{{else if eq .DatabaseType "mysql"}}
DB_TYPE=mysql
DB_HOST=localhost
DB_PORT=3306
DB_NAME={{.ProjectName}}
DB_USER=your_username
DB_PASSWORD=your_password{{else}}
DB_TYPE=sqlite
DB_PATH=./{{.ProjectName}}.db{{end}}

# JWT Configuration
JWT_SECRET=your-super-secret-jwt-key-change-this-in-production
JWT_EXPIRATION_TIME=3600
JWT_REFRESH_TIME=86400

# CORS Configuration
CORS_ALLOWED_ORIGINS=http://localhost:3000,http://localhost:5173
CORS_ALLOWED_METHODS=GET,POST,PUT,DELETE,OPTIONS
CORS_ALLOWED_HEADERS=Content-Type,Authorization

# Frontend Configuration
FRONTEND_URL=http://localhost:5173
`

// Template for README.md
const readmeTemplate = `# {{.ProjectName}}

{{if .Description}}{{.Description}}{{else}}A full-stack application built with Go and Vue.js using the Go-Vue framework.{{end}}

{{if .Author}}**Author:** {{.Author}}{{end}}

## Features

- 🚀 **Go Backend** with Gin web framework
- 🎨 **Vue.js 3 Frontend** with Vite
- 🔐 **JWT Authentication** with refresh tokens{{if .IncludeAuth}}
- 👤 **User Management** with registration and login{{end}}
- 🗄️ **Database Support** for SQLite, PostgreSQL, and MySQL
- 🧪 **Comprehensive Testing** with test utilities
- 🐳 **Docker Support** with docker-compose
- 📝 **API Documentation** ready structure

## Quick Start

### Prerequisites

- Go 1.21 or higher
- Node.js 18 or higher
- {{if eq .DatabaseType "postgres"}}PostgreSQL{{else if eq .DatabaseType "mysql"}}MySQL{{else}}SQLite (included){{end}}

### Installation

1. **Clone and setup:**
   ` + "```bash" + `
   git clone <your-repo>
   cd {{.ProjectName}}
   ` + "```" + `

2. **Backend setup:**
   ` + "```bash" + `
   # Install Go dependencies
   go mod tidy
   
   # Copy environment file
   cp .env.example .env
   # Edit .env with your configuration
   ` + "```" + `

3. **Frontend setup:**
   ` + "```bash" + `
   cd web
   npm install
   ` + "```" + `

### Running the Application

#### Development Mode

**Backend:**
` + "```bash" + `
go run ./cmd/server/main.go
` + "```" + `

**Frontend:**
` + "```bash" + `
cd web
npm run dev
` + "```" + `

#### Using Docker

` + "```bash" + `
docker-compose up --build
` + "```" + `

The application will be available at:
- Frontend: http://localhost:5173
- Backend API: http://localhost:8080
- Health Check: http://localhost:8080/health

## API Endpoints

### Public Endpoints
- ` + "`GET /health`" + ` - Health check{{if .IncludeAuth}}
- ` + "`POST /api/auth/register`" + ` - User registration
- ` + "`POST /api/auth/login`" + ` - User login{{end}}

{{if .IncludeAuth}}### Protected Endpoints
All protected endpoints require a Bearer token in the Authorization header.
{{end}}

{{if .IncludeExamples}}### Example Endpoints
- ` + "`GET /api/examples`" + ` - List examples
- ` + "`POST /api/examples`" + ` - Create example
- ` + "`GET /api/examples/:id`" + ` - Get example
- ` + "`PUT /api/examples/:id`" + ` - Update example
- ` + "`DELETE /api/examples/:id`" + ` - Delete example
{{end}}

## Project Structure

` + "```" + `
{{.ProjectName}}/
├── cmd/
│   └── server/          # Application entry point
├── internal/
│   ├── auth/           # Authentication logic{{if .IncludeAuth}} ✓{{end}}
│   ├── config/         # Configuration management
│   ├── database/       # Database connection and migrations
│   ├── handlers/       # HTTP request handlers
│   ├── middleware/     # HTTP middleware
│   ├── models/         # Database models
│   ├── response/       # Response utilities
│   └── services/       # Business logic{{if .IncludeExamples}} ✓{{end}}
├── web/                # Vue.js frontend
│   ├── src/
│   │   ├── components/ # Vue components
│   │   ├── stores/     # Pinia stores
│   │   └── types/      # TypeScript types
│   └── static/         # Static assets
├── tests/              # Test files
├── scripts/            # Build and deployment scripts
└── docker-compose.yml  # Docker configuration
` + "```" + `

## Testing

Run tests with:

` + "```bash" + `
# All tests
go test ./...

# With coverage
go test -cover ./...

# Specific package
go test ./internal/auth
` + "```" + `

## Contributing

1. Fork the repository
2. Create your feature branch (` + "`git checkout -b feature/amazing-feature`" + `)
3. Commit your changes (` + "`git commit -m 'Add some amazing feature'`" + `)
4. Push to the branch (` + "`git push origin feature/amazing-feature`" + `)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the LICENSE file for details.
`

// Template for Makefile
const makefileTemplate = `# Makefile for {{.ProjectName}}

.PHONY: test test-unit test-integration test-coverage test-verbose clean build dev help

# Default target
all: test build

# Run all tests
test:
	@echo "Running all tests..."
	go test ./...

# Run unit tests only
test-unit:
	@echo "Running unit tests..."
	go test ./internal/...

# Run integration tests only
test-integration:
	@echo "Running integration tests..."
	go test ./tests/integration/...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run tests with verbose output
test-verbose:
	@echo "Running tests with verbose output..."
	go test -v ./...

# Clean test artifacts
clean:
	@echo "Cleaning test artifacts..."
	rm -f coverage.out coverage.html

# Build the application
build:
	@echo "Building application..."
	go build -o ./bin/{{.ProjectName}} ./cmd/server/main.go

# Run in development mode
dev:
	@echo "Running in development mode..."
	go run ./cmd/server/main.go

# Build frontend
build-frontend:
	@echo "Building frontend..."
	cd web && npm run build

# Install dependencies
deps:
	@echo "Installing Go dependencies..."
	go mod tidy
	@echo "Installing frontend dependencies..."
	cd web && npm install

# Run with Docker
docker-dev:
	@echo "Starting with Docker..."
	docker-compose up --build

# Docker cleanup
docker-clean:
	@echo "Cleaning Docker containers and images..."
	docker-compose down
	docker system prune -f

# Help target
help:
	@echo "Available targets:"
	@echo "  test           - Run all tests"
	@echo "  test-unit      - Run unit tests only"
	@echo "  test-integration - Run integration tests only"
	@echo "  test-coverage  - Run tests with coverage report"
	@echo "  test-verbose   - Run tests with verbose output"
	@echo "  clean          - Clean test artifacts"
	@echo "  build          - Build the application"
	@echo "  build-frontend - Build frontend assets"
	@echo "  dev            - Run in development mode"
	@echo "  deps           - Install all dependencies"
	@echo "  docker-dev     - Start with Docker"
	@echo "  docker-clean   - Clean Docker containers"
	@echo "  help           - Show this help message"
`