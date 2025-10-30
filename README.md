# Go-Vue Monolith Framework

A production-ready, full-stack web application framework combining **Go** (backend) and **Vue.js** (frontend) with comprehensive authentication, testing, and project generation capabilities.

## 🌟 Features

- **🏗️ Clean Architecture** - Layered design with clear separation of concerns
- **🔐 JWT Authentication** - Complete auth system with refresh tokens
- **🗄️ Multi-Database Support** - PostgreSQL, MySQL, SQLite with GORM
- **🧪 Comprehensive Testing** - Unit, integration, and HTTP tests
- **🚀 Project Generator** - CLI tool to create new projects
- **🎨 Modern Frontend** - Vue.js 3 with Pinia and Vue Router
- **📦 Docker Ready** - Production deployment with Docker Compose
- **📚 Rich Documentation** - Complete guides and examples

## 📖 Documentation

| Document | Description |
|----------|-------------|
| **[Architecture Guide](ARCHITECTURE.md)** | 🏗️ Detailed framework architecture and components |
| **[Usage Guide](USAGE_GUIDE.md)** | 📋 Real-world examples (Blog, E-commerce, Task Management) |
| **[Quick Reference](QUICK_REFERENCE.md)** | ⚡ Commands, templates, and troubleshooting |
| **[Quick Start](QUICKSTART.md)** | 🚀 Get up and running in 5 minutes |

## 🚀 Quick Start

### **Generate a New Project**
```bash
# Build the CLI generator
cd cmd/generator
go build -o go-vue-generator.exe simple_main.go

# Create new project
./go-vue-generator.exe generate my-app --module "github.com/user/my-app" --output "./projects"
cd projects/my-app

# Install dependencies
go mod tidy && cd web && npm install

# Start development
./scripts/dev.sh  # Linux/Mac
./scripts/dev.bat # Windows
```

### **Use This Repository Directly**
```bash
# Clone and setup
git clone <repository>
cd go-vue-monolith

# Install dependencies
go mod tidy
cd web && npm install && cd ..

# Configure database
cp config.yaml.example config.yaml
# Edit config.yaml with your settings

# Start development
./scripts/dev.sh  # Linux/Mac
./scripts/dev.bat # Windows
```

## 🏗️ Project Structure

```
go-vue-monolith/
├── cmd/
│   ├── server/main.go           # 🚪 Main application entry point
│   └── generator/               # 🛠️ CLI project generator
├── internal/
│   ├── auth/                    # 🔐 JWT authentication system
│   ├── config/                  # ⚙️ Configuration management
│   ├── database/                # 🗄️ Database connection & migrations
│   ├── handlers/                # 🌐 HTTP request handlers (controllers)
│   ├── middleware/              # 🛡️ HTTP middleware (auth, CORS, etc.)
│   ├── models/                  # 📊 Data models and database schema
│   ├── services/                # 🏗️ Business logic layer
│   └── testutils/               # 🧪 Testing utilities and helpers
├── pkg/
│   ├── response/                # 📤 Standardized API responses
│   └── utils/                   # 🔧 Common utilities
├── web/                         # 🎨 Vue.js frontend application
├── tests/                       # 🔬 Integration tests
├── scripts/                     # 📜 Build and development scripts
└── docs/                        # 📚 Additional documentation
```

## 🧪 Testing

The framework includes comprehensive testing with **100% passing tests**:

```bash
# Run all tests
go test ./... -v

# Test specific components
go test ./internal/auth -v        # Authentication tests
go test ./internal/services -v    # Business logic tests  
go test ./internal/handlers -v    # HTTP handler tests

# Test coverage
go test ./... -cover
```

**Test Results:**
- ✅ Authentication: 7/7 tests passing
- ✅ Models: 5/5 tests passing
- ✅ Services: 10/10 tests passing  
- ✅ Handlers: 12/12 tests passing

## 🔧 Configuration

### **Environment Variables**
```bash
DATABASE_URL=postgres://user:pass@localhost/db
JWT_SECRET=your-super-secret-key
PORT=8080
ENVIRONMENT=development
```

### **Configuration File (config.yaml)**
```yaml
server:
  port: "8080"
  environment: "development"

database:
  driver: "postgres"  # postgres, mysql, sqlite
  host: "localhost"
  port: "5432"
  username: "user"
  password: "password"
  database: "myapp"

jwt:
  secret: "your-secret-key"
  expiration_time: 3600
```

## 📋 Example Applications

The framework can be used to build various types of applications:

### **Blog Application**
- Models: User, Article, Comment, Category, Tag
- Features: Content management, commenting, SEO optimization
- [See detailed example →](USAGE_GUIDE.md#example-1-building-a-blog-application)

### **E-commerce Platform**  
- Models: Product, Order, Cart, Payment, Review
- Features: Product catalog, shopping cart, order management
- [See detailed example →](USAGE_GUIDE.md#example-2-e-commerce-application)

### **Task Management System**
- Models: Project, Task, Team, TimeEntry, Comment
- Features: Project planning, task tracking, time logging
- [See detailed example →](USAGE_GUIDE.md#example-3-task-management-system)

## 🚢 Deployment

### **Docker (Recommended)**
```bash
# Development
docker-compose up --build

# Production
docker-compose -f docker-compose.prod.yml up -d
```

### **Manual Deployment**
```bash
# Build frontend
cd web && npm run build

# Build backend
go build -o app cmd/server/main.go

# Run
ENVIRONMENT=production ./app
```

## 🤝 Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/AmazingFeature`)
3. Run tests (`go test ./... -v`)
4. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
5. Push to the branch (`git push origin feature/AmazingFeature`)
6. Open a Pull Request

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🎯 Framework Highlights

- **🏗️ Production Ready** - Used in real applications with proper error handling
- **🧪 Test Driven** - Comprehensive test suite with utilities for easy testing
- **📚 Well Documented** - Complete guides for architecture, usage, and quick reference
- **🔧 Extensible** - Easy to add new features following established patterns
- **🚀 Fast Development** - CLI generator and templates for rapid prototyping
- **🔒 Secure** - JWT authentication, input validation, and security best practices

---

**Ready to build something awesome?** Check out the [Usage Guide](USAGE_GUIDE.md) for detailed examples and the [Quick Reference](QUICK_REFERENCE.md) for development commands and templates.