# Go-Vue Framework Quick Reference

## 🚀 Quick Commands

### **Project Generation**
```bash
# Build CLI generator
cd cmd/generator && go build -o go-vue-generator.exe simple_main.go

# Generate new project
./go-vue-generator.exe generate my-app --module "github.com/user/my-app" --output "./projects"

# Quick interactive mode
./go-vue-generator.exe generate my-app --interactive
```

### **Development**
```bash
# Install dependencies
go mod tidy && cd web && npm install

# Development mode (backend + frontend)
./scripts/dev.sh     # Linux/Mac
./scripts/dev.bat    # Windows

# Backend only
go run cmd/server/main.go

# Frontend only
cd web && npm run dev

# Run tests
go test ./... -v
go test ./internal/auth -v        # Specific package
go test ./... -cover              # With coverage
```

### **Build & Deploy**
```bash
# Production build
./scripts/build.sh   # Linux/Mac
./scripts/build.bat  # Windows

# Docker
docker-compose up --build

# Manual production
cd web && npm run build
go build -o app cmd/server/main.go
ENVIRONMENT=production ./app
```

## 📁 Project Structure Cheat Sheet

```
├── cmd/server/main.go           # 🚪 Main entry point
├── internal/
│   ├── auth/                    # 🔐 JWT authentication
│   ├── config/                  # ⚙️  Configuration management
│   ├── database/                # 🗄️  Database connection
│   ├── handlers/                # 🌐 HTTP request handlers
│   ├── middleware/              # 🛡️  HTTP middleware
│   ├── models/                  # 📊 Data models
│   ├── services/                # 🏗️  Business logic
│   └── testutils/               # 🧪 Testing utilities
├── pkg/                         # 📦 Public packages
├── web/                         # 🎨 Vue.js frontend
└── tests/                       # 🔬 Integration tests
```

## 🏗️ Adding New Features - Quick Template

### **1. Add Model**
```go
// internal/models/models.go
type YourModel struct {
    BaseModel
    Name        string `json:"name" gorm:"not null"`
    Description string `json:"description"`
    UserID      uint   `json:"user_id" gorm:"not null"`
    User        User   `json:"user,omitempty" gorm:"foreignKey:UserID"`
}

func (YourModel) TableName() string { return "your_models" }

// Add to GetAllModels()
func GetAllModels() []interface{} {
    return []interface{}{
        &User{}, &ExampleEntity{}, &RefreshToken{}, 
        &YourModel{}, // <- Add here
    }
}
```

### **2. Create Service**
```go
// internal/services/your_service.go
type YourService struct {
    db *gorm.DB
}

func NewYourService(db ...*gorm.DB) *YourService {
    var dbConn *gorm.DB
    if len(db) > 0 {
        dbConn = db[0]
    } else {
        dbConn = database.GetDB()
    }
    return &YourService{db: dbConn}
}

type CreateYourRequest struct {
    Name        string `json:"name" binding:"required,min=2"`
    Description string `json:"description"`
}

func (s *YourService) Create(userID uint, req *CreateYourRequest) (*models.YourModel, error) {
    model := &models.YourModel{
        Name:        req.Name,
        Description: req.Description,
        UserID:      userID,
    }

    if err := s.db.Create(model).Error; err != nil {
        return nil, err
    }

    return s.GetByID(model.ID)
}

func (s *YourService) GetByID(id uint) (*models.YourModel, error) {
    var model models.YourModel
    if err := s.db.Preload("User").First(&model, id).Error; err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, errors.New("not found")
        }
        return nil, err
    }
    return &model, nil
}
```

### **3. Create Handler**
```go
// internal/handlers/your_handler.go
type YourHandler struct {
    service *services.YourService
}

func NewYourHandler(service *services.YourService) *YourHandler {
    return &YourHandler{service: service}
}

func (h *YourHandler) Create(c *gin.Context) {
    userID, exists := middleware.GetCurrentUserID(c)
    if !exists {
        response.Unauthorized(c, "Authentication required")
        return
    }

    var req services.CreateYourRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        response.BadRequest(c, "Invalid request format")
        return
    }

    model, err := h.service.Create(userID, &req)
    if err != nil {
        response.InternalError(c, "Failed to create")
        return
    }

    response.Created(c, model, "Created successfully")
}

func (h *YourHandler) GetByID(c *gin.Context) {
    id, err := strconv.ParseUint(c.Param("id"), 10, 32)
    if err != nil {
        response.BadRequest(c, "Invalid ID")
        return
    }

    model, err := h.service.GetByID(uint(id))
    if err != nil {
        if err.Error() == "not found" {
            response.NotFound(c, "Not found")
            return
        }
        response.InternalError(c, "Failed to fetch")
        return
    }

    response.Success(c, model, "Retrieved successfully")
}
```

### **4. Add Routes**
```go
// cmd/server/main.go (in setupRoutes function)
func setupRoutes(r *gin.Engine, services *Services, authMiddleware *middleware.AuthMiddleware) {
    api := r.Group("/api")
    
    // Your new routes
    yourHandler := handlers.NewYourHandler(services.YourService)
    yours := api.Group("/yours")
    yours.Use(authMiddleware.RequireAuth())
    {
        yours.POST("", yourHandler.Create)
        yours.GET("/:id", yourHandler.GetByID)
        yours.GET("", yourHandler.GetAll)
        yours.PUT("/:id", yourHandler.Update)
        yours.DELETE("/:id", yourHandler.Delete)
    }
}
```

### **5. Add Service to DI Container**
```go
// cmd/server/main.go (update Services struct)
type Services struct {
    AuthService    *auth.Service
    UserService    *services.UserService
    ExampleService *services.ExampleService
    YourService    *services.YourService  // <- Add here
}

func initServices(cfg *config.Config, db *gorm.DB) *Services {
    return &Services{
        AuthService:    auth.NewService(&cfg.JWT),
        UserService:    services.NewUserService(db),
        ExampleService: services.NewExampleService(db),
        YourService:    services.NewYourService(db),  // <- Add here
    }
}
```

## 🧪 Testing Quick Template

### **Service Test**
```go
// internal/services/your_service_test.go
type YourServiceTestSuite struct {
    suite.Suite
    testDB  *testutils.TestDB
    service *YourService
    user    *models.User
}

func (suite *YourServiceTestSuite) SetupTest() {
    suite.testDB = testutils.SetupTestDB(suite.T())
    suite.service = NewYourService(suite.testDB.DB)
    suite.user = suite.testDB.CreateTestUser(suite.T(), "test@example.com", "password123")
}

func (suite *YourServiceTestSuite) TearDownTest() {
    suite.testDB.TeardownTestDB(suite.T())
}

func (suite *YourServiceTestSuite) TestCreate() {
    req := &CreateYourRequest{
        Name:        "Test Item",
        Description: "Test Description",
    }

    result, err := suite.service.Create(suite.user.ID, req)
    assert.NoError(suite.T(), err)
    assert.Equal(suite.T(), "Test Item", result.Name)
    assert.Equal(suite.T(), suite.user.ID, result.UserID)
}

func TestYourServiceTestSuite(t *testing.T) {
    suite.Run(t, new(YourServiceTestSuite))
}
```

### **Handler Test**
```go
// internal/handlers/your_handler_test.go
type YourHandlerTestSuite struct {
    suite.Suite
    testHTTP *testutils.TestHTTP
    handler  *YourHandler
    service  *services.YourService
    user     *models.User
    token    string
}

func (suite *YourHandlerTestSuite) SetupTest() {
    suite.testHTTP = testutils.SetupTestHTTP(suite.T())
    suite.service = services.NewYourService(suite.testHTTP.TestDB.DB)
    suite.handler = NewYourHandler(suite.service)
    
    suite.user = suite.testHTTP.TestDB.CreateTestUser(suite.T(), "test@example.com", "password123")
    suite.token = suite.testHTTP.CreateAuthToken(suite.T(), suite.user)
    
    suite.setupRoutes()
}

func (suite *YourHandlerTestSuite) setupRoutes() {
    authMiddleware := middleware.NewAuthMiddleware(suite.testHTTP.AuthService)
    
    api := suite.testHTTP.Router.Group("/api")
    yours := api.Group("/yours")
    yours.Use(authMiddleware.RequireAuth())
    {
        yours.POST("", suite.handler.Create)
        yours.GET("/:id", suite.handler.GetByID)
    }
}

func (suite *YourHandlerTestSuite) TestCreate() {
    requestBody := map[string]interface{}{
        "name":        "Test Item",
        "description": "Test Description",
    }

    w := suite.testHTTP.MakeRequest("POST", "/api/yours", requestBody, suite.token)

    assert.Equal(suite.T(), http.StatusCreated, w.Code)
    
    var response map[string]interface{}
    testutils.ParseJSONResponse(suite.T(), w, &response)
    
    data := response["data"].(map[string]interface{})
    assert.Equal(suite.T(), "Test Item", data["name"])
}

func TestYourHandlerTestSuite(t *testing.T) {
    suite.Run(t, new(YourHandlerTestSuite))
}
```

## 🎨 Frontend Quick Template

### **Vue Component**
```vue
<!-- web/src/components/YourComponent.vue -->
<template>
  <div class="your-component">
    <h2>Your Items</h2>
    
    <form @submit.prevent="createItem" class="create-form">
      <input v-model="form.name" placeholder="Name" required />
      <textarea v-model="form.description" placeholder="Description"></textarea>
      <button type="submit" :disabled="loading">Create</button>
    </form>

    <div class="items-list">
      <div v-for="item in items" :key="item.id" class="item-card">
        <h3>{{ item.name }}</h3>
        <p>{{ item.description }}</p>
        <small>By {{ item.user.first_name }} {{ item.user.last_name }}</small>
      </div>
    </div>
  </div>
</template>

<script>
import { ref, onMounted } from 'vue'
import { useYourStore } from '@/stores/your'

export default {
  name: 'YourComponent',
  setup() {
    const yourStore = useYourStore()
    
    const items = ref([])
    const loading = ref(false)
    const form = ref({
      name: '',
      description: ''
    })

    const fetchItems = async () => {
      loading.value = true
      try {
        const response = await yourStore.getItems()
        items.value = response.data
      } catch (error) {
        console.error('Failed to fetch items:', error)
      } finally {
        loading.value = false
      }
    }

    const createItem = async () => {
      loading.value = true
      try {
        await yourStore.createItem(form.value)
        await fetchItems()
        form.value = { name: '', description: '' }
      } catch (error) {
        console.error('Failed to create item:', error)
      } finally {
        loading.value = false
      }
    }

    onMounted(fetchItems)

    return {
      items,
      loading,
      form,
      createItem
    }
  }
}
</script>
```

### **Pinia Store**
```js
// web/src/stores/your.js
import { defineStore } from 'pinia'
import api from '@/lib/api'

export const useYourStore = defineStore('your', {
  state: () => ({
    items: [],
    currentItem: null,
    loading: false
  }),

  actions: {
    async getItems() {
      this.loading = true
      try {
        const response = await api.get('/yours')
        this.items = response.data.data
        return response.data
      } catch (error) {
        throw error
      } finally {
        this.loading = false
      }
    },

    async createItem(data) {
      this.loading = true
      try {
        const response = await api.post('/yours', data)
        this.items.unshift(response.data.data)
        return response.data
      } catch (error) {
        throw error
      } finally {
        this.loading = false
      }
    },

    async getItemById(id) {
      this.loading = true
      try {
        const response = await api.get(`/yours/${id}`)
        this.currentItem = response.data.data
        return response.data
      } catch (error) {
        throw error
      } finally {
        this.loading = false
      }
    }
  }
})
```

## 🔧 Configuration Quick Reference

### **Environment Variables**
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
HOST=localhost
ENVIRONMENT=development

# CORS
CORS_ALLOWED_ORIGINS=http://localhost:3000,http://127.0.0.1:3000
```

### **Config File (config.yaml)**
```yaml
server:
  port: "8080"
  environment: "development"

database:
  driver: "postgres"
  host: "localhost"
  port: "5432"
  username: "user"
  password: "password"
  database: "myapp"

jwt:
  secret: "your-secret-key"
  expiration_time: 3600

cors:
  allowed_origins: ["http://localhost:3000"]
```

## 📊 Database Migration

### **Add New Model to Migration**
```go
// internal/models/models.go
func GetAllModels() []interface{} {
    return []interface{}{
        &User{},
        &ExampleEntity{},
        &RefreshToken{},
        &YourNewModel{}, // Add here
    }
}
```

### **Run Migration**
```bash
# Automatic migration (in main.go)
go run cmd/server/main.go

# Or add manual migration command
go run cmd/server/main.go migrate
```

## 🐛 Common Issues & Solutions

### **Import Cycle**
```bash
Error: import cycle not allowed
Solution: Move shared types to pkg/ or create interface in separate package
```

### **Database Connection**
```bash
Error: failed to connect to database
Solution: Check DATABASE_URL or config.yaml database settings
```

### **JWT Token Invalid**
```bash
Error: invalid token
Solution: Check JWT_SECRET matches between token generation and validation
```

### **CORS Issues**
```bash
Error: CORS policy blocked
Solution: Add frontend URL to cors.allowed_origins in config
```

### **Frontend Build Fails**
```bash
Error: npm run build fails
Solution: cd web && npm install && npm run build
```

This quick reference provides everything developers need to rapidly extend and work with the Go-Vue framework!