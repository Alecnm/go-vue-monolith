# Go-Vue Monolith Framework Architecture

## 🏗️ Project Structure Overview

```
go-vue-monolith/
├── cmd/                          # Application entry points
│   ├── server/                   # Main server application
│   │   └── main.go              # Server startup and routing
│   └── generator/               # CLI project generator
│       ├── simple_main.go       # Working CLI generator
│       ├── templates.go         # Go templates
│       ├── frontend_templates.go # Vue.js templates
│       └── auth_templates.go    # Authentication templates
├── internal/                    # Private application code
│   ├── auth/                    # Authentication service
│   │   ├── auth.go             # JWT token management
│   │   └── auth_test.go        # Authentication tests
│   ├── config/                  # Configuration management
│   │   └── config.go           # Application configuration
│   ├── database/                # Database connection & migration
│   │   └── database.go         # Database manager
│   ├── handlers/                # HTTP request handlers
│   │   ├── auth_handler.go     # Authentication endpoints
│   │   ├── example_handler.go  # CRUD example endpoints
│   │   └── *_test.go           # Handler tests
│   ├── middleware/              # HTTP middleware
│   │   ├── auth.go             # JWT authentication middleware
│   │   └── cors.go             # CORS configuration
│   ├── models/                  # Data models
│   │   ├── models.go           # User, ExampleEntity, RefreshToken
│   │   └── models_test.go      # Model tests
│   ├── services/                # Business logic layer
│   │   ├── auth_service.go     # Authentication business logic
│   │   ├── example_service.go  # CRUD business logic
│   │   ├── user_service.go     # User management
│   │   └── *_test.go           # Service tests
│   └── testutils/               # Testing utilities
│       ├── testdb.go           # Database testing helpers
│       └── testhttp.go         # HTTP testing helpers
├── pkg/                         # Public library code
│   ├── response/                # Standardized API responses
│   │   └── response.go         # Response formatting
│   └── utils/                   # Common utilities
├── web/                         # Frontend Vue.js application
│   ├── src/                    # Vue.js source code
│   ├── dist/                   # Built frontend assets
│   ├── package.json            # Frontend dependencies
│   └── vite.config.js          # Frontend build configuration
├── tests/                       # Integration tests
│   └── integration/            # End-to-end testing
├── scripts/                     # Build and deployment scripts
│   ├── build.bat/.sh           # Production build
│   └── dev.bat/.sh             # Development startup
├── static/                      # Static assets (generated)
├── migrations/                  # Database migrations
├── config.yaml                  # Application configuration
├── docker-compose.yml           # Docker deployment
├── Dockerfile                   # Container definition
└── go.mod                       # Go module dependencies
```

## 🧩 Architecture Components

### 1. **Layered Architecture**

The framework follows a clean, layered architecture pattern:

```
┌─────────────────┐
│   HTTP Layer    │  ← Handlers (controllers)
├─────────────────┤
│  Business Layer │  ← Services (business logic)
├─────────────────┤
│   Data Layer    │  ← Models & Database
└─────────────────┘
```

### 2. **Core Components**

#### **Authentication System**
- **JWT-based authentication** with access and refresh tokens
- **Password hashing** using bcrypt
- **Middleware protection** for secured endpoints
- **Role-based access control** (admin/user)

#### **Database Layer**
- **GORM ORM** for database operations
- **Multi-database support** (PostgreSQL, MySQL, SQLite)
- **Automatic migrations** with model-driven schema
- **Connection pooling** and configuration management

#### **API Layer**
- **RESTful API design** with standardized responses
- **Input validation** using Gin binding
- **Error handling** with appropriate HTTP status codes
- **Pagination support** for list endpoints

#### **Frontend Integration**
- **Vue.js 3** with Composition API
- **Vite** for fast development and building
- **Pinia** for state management
- **Vue Router** for SPA navigation

### 3. **Testing Framework**

#### **Comprehensive Test Coverage**
- **Unit tests** for all business logic
- **Integration tests** for API endpoints
- **Test utilities** for database and HTTP testing
- **Mock services** for isolated testing

#### **Test Structure**
```
internal/
├── auth/auth_test.go           # Authentication logic tests
├── models/models_test.go       # Data model tests
├── services/*_test.go          # Business logic tests
├── handlers/*_test.go          # HTTP handler tests
└── testutils/                  # Shared testing utilities
```

## 🚀 Getting Started

### 1. **Using the Framework**

#### **Generate a New Project**
```bash
# Build the generator
cd cmd/generator
go build -o go-vue-generator.exe simple_main.go

# Generate a new project
./go-vue-generator.exe generate my-app --module "github.com/user/my-app" --output "./projects"
```

#### **Manual Setup**
```bash
# Clone the framework
git clone <repository>
cd go-vue-monolith

# Install dependencies
go mod tidy
cd web && npm install

# Configure database
cp config.yaml.example config.yaml
# Edit config.yaml with your database settings

# Run migrations
go run cmd/server/main.go migrate

# Start development
./scripts/dev.sh  # or dev.bat on Windows
```

### 2. **Development Workflow**

#### **Backend Development**
```bash
# Run backend with hot reload
air  # or go run cmd/server/main.go

# Run tests
go test ./internal/... -v

# Run specific test suite
go test ./internal/auth -v
go test ./internal/services -v
```

#### **Frontend Development**
```bash
cd web
npm run dev     # Development server with hot reload
npm run build   # Production build
npm run preview # Preview production build
```

### 3. **Project Configuration**

#### **Environment Variables**
```bash
# Database
DATABASE_URL=postgres://user:pass@localhost/db
DB_HOST=localhost
DB_PORT=5432
DB_USERNAME=user
DB_PASSWORD=pass
DB_DATABASE=myapp

# JWT
JWT_SECRET=your-super-secret-key
JWT_EXPIRATION_TIME=3600

# Server
PORT=8080
ENVIRONMENT=development

# CORS
CORS_ALLOWED_ORIGINS=http://localhost:3000,http://127.0.0.1:3000
```

#### **Configuration File (config.yaml)**
```yaml
server:
  port: "8080"
  host: "localhost"
  environment: "development"

database:
  driver: "postgres"  # postgres, mysql, sqlite
  host: "localhost"
  port: "5432"
  username: "user"
  password: "password"
  database: "myapp"
  ssl_mode: "disable"

jwt:
  secret: "your-secret-key"
  expiration_time: 3600
  refresh_time: 604800

cors:
  allowed_origins: ["http://localhost:3000"]
  allowed_methods: ["GET", "POST", "PUT", "DELETE", "OPTIONS"]
  allowed_headers: ["Origin", "Content-Type", "Accept", "Authorization"]
  allow_credentials: true
```

## 🔧 Customization Guide

### 1. **Adding New Models**

#### **Step 1: Define Model**
```go
// internal/models/models.go
type Article struct {
    BaseModel
    Title       string `json:"title" gorm:"not null"`
    Content     string `json:"content"`
    AuthorID    uint   `json:"author_id" gorm:"not null"`
    Author      User   `json:"author,omitempty" gorm:"foreignKey:AuthorID"`
    Published   bool   `json:"published" gorm:"default:false"`
}

func (Article) TableName() string {
    return "articles"
}
```

#### **Step 2: Add to Migration**
```go
// internal/models/models.go
func GetAllModels() []interface{} {
    return []interface{}{
        &User{},
        &ExampleEntity{},
        &RefreshToken{},
        &Article{},  // Add your new model
    }
}
```

### 2. **Creating Services**

#### **Service Implementation**
```go
// internal/services/article_service.go
type ArticleService struct {
    db *gorm.DB
}

func NewArticleService(db ...*gorm.DB) *ArticleService {
    var dbConn *gorm.DB
    if len(db) > 0 {
        dbConn = db[0]
    } else {
        dbConn = database.GetDB()
    }
    
    return &ArticleService{db: dbConn}
}

type CreateArticleRequest struct {
    Title   string `json:"title" binding:"required,min=2"`
    Content string `json:"content" binding:"required"`
}

func (s *ArticleService) Create(authorID uint, req *CreateArticleRequest) (*models.Article, error) {
    article := &models.Article{
        Title:    req.Title,
        Content:  req.Content,
        AuthorID: authorID,
    }

    if err := s.db.Create(article).Error; err != nil {
        return nil, err
    }

    return s.GetByID(article.ID)
}

func (s *ArticleService) GetByID(id uint) (*models.Article, error) {
    var article models.Article
    if err := s.db.Preload("Author").First(&article, id).Error; err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, errors.New("article not found")
        }
        return nil, err
    }
    return &article, nil
}
```

### 3. **Adding Handlers**

#### **Handler Implementation**
```go
// internal/handlers/article_handler.go
type ArticleHandler struct {
    articleService *services.ArticleService
}

func NewArticleHandler(articleService *services.ArticleService) *ArticleHandler {
    return &ArticleHandler{articleService: articleService}
}

func (h *ArticleHandler) Create(c *gin.Context) {
    userID, exists := middleware.GetCurrentUserID(c)
    if !exists {
        response.Unauthorized(c, "Authentication required")
        return
    }

    var req services.CreateArticleRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        response.BadRequest(c, "Invalid request format")
        return
    }

    article, err := h.articleService.Create(userID, &req)
    if err != nil {
        response.InternalError(c, "Failed to create article")
        return
    }

    response.Created(c, article, "Article created successfully")
}
```

### 4. **Setting Up Routes**

#### **Route Registration**
```go
// cmd/server/main.go (in setupRoutes function)
func setupRoutes(r *gin.Engine, services *Services, authMiddleware *middleware.AuthMiddleware) {
    // ... existing routes ...

    // Article routes
    articleHandler := handlers.NewArticleHandler(services.ArticleService)
    articles := api.Group("/articles")
    articles.Use(authMiddleware.RequireAuth())
    {
        articles.POST("", articleHandler.Create)
        articles.GET("", articleHandler.GetAll)
        articles.GET("/:id", articleHandler.GetByID)
        articles.PUT("/:id", articleHandler.Update)
        articles.DELETE("/:id", articleHandler.Delete)
    }
}
```

## 📋 Example Use Cases

### 1. **Blog Application**
```bash
# Models: User, Article, Comment, Category
# Features: Content management, commenting, categorization
./go-vue-generator.exe generate blog-app --module "github.com/user/blog"
```

### 2. **E-commerce Platform**
```bash
# Models: User, Product, Order, CartItem, Payment
# Features: Product catalog, shopping cart, order management
./go-vue-generator.exe generate shop-app --module "github.com/user/shop"
```

### 3. **Task Management System**
```bash
# Models: User, Project, Task, Comment, Attachment
# Features: Project planning, task tracking, collaboration
./go-vue-generator.exe generate task-app --module "github.com/user/tasks"
```

### 4. **Learning Management System**
```bash
# Models: User, Course, Lesson, Enrollment, Quiz
# Features: Course creation, student enrollment, progress tracking
./go-vue-generator.exe generate lms-app --module "github.com/user/lms"
```

## 🧪 Testing Strategy

### **Running Tests**
```bash
# All tests
go test ./... -v

# Specific packages
go test ./internal/auth -v
go test ./internal/services -v
go test ./internal/handlers -v

# With coverage
go test ./... -cover

# Generate coverage report
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

### **Test Structure Example**
```go
// internal/services/article_service_test.go
type ArticleServiceTestSuite struct {
    suite.Suite
    testDB  *testutils.TestDB
    service *ArticleService
    user    *models.User
}

func (suite *ArticleServiceTestSuite) SetupTest() {
    suite.testDB = testutils.SetupTestDB(suite.T())
    suite.service = NewArticleService(suite.testDB.DB)
    suite.user = suite.testDB.CreateTestUser(suite.T(), "author@example.com", "password123")
}

func (suite *ArticleServiceTestSuite) TestCreateArticle() {
    req := &CreateArticleRequest{
        Title:   "Test Article",
        Content: "This is test content",
    }

    article, err := suite.service.Create(suite.user.ID, req)
    assert.NoError(suite.T(), err)
    assert.Equal(suite.T(), "Test Article", article.Title)
    assert.Equal(suite.T(), suite.user.ID, article.AuthorID)
}

func TestArticleServiceTestSuite(t *testing.T) {
    suite.Run(t, new(ArticleServiceTestSuite))
}
```

## 🚢 Deployment

### **Docker Deployment**
```bash
# Build and run with Docker Compose
docker-compose up --build

# Production deployment
docker-compose -f docker-compose.prod.yml up -d
```

### **Manual Deployment**
```bash
# Build frontend
cd web && npm run build

# Build backend
go build -o app cmd/server/main.go

# Run with production config
ENVIRONMENT=production ./app
```

This framework provides a solid foundation for building scalable web applications with Go and Vue.js, complete with authentication, database management, and comprehensive testing.