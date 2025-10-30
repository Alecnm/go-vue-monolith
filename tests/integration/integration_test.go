package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"go-vue-monolith/internal/auth"
	"go-vue-monolith/internal/handlers"
	"go-vue-monolith/internal/middleware"
	"go-vue-monolith/internal/models"
	"go-vue-monolith/internal/response"
	"go-vue-monolith/internal/services"
	"go-vue-monolith/internal/testutils"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type IntegrationTestSuite struct {
	suite.Suite
	router   *gin.Engine
	testDB   *testutils.TestDB
	jwtAuth  *auth.JWTAuth
	testUser *models.User
	token    string
}

func (suite *IntegrationTestSuite) SetupTest() {
	// Set Gin to test mode
	gin.SetMode(gin.TestMode)
	
	// Setup test database
	suite.testDB = testutils.SetupTestDB(suite.T())
	
	// Setup JWT auth
	suite.jwtAuth = auth.NewJWTAuth(suite.testDB.Config.JWT.Secret, suite.testDB.Config.JWT.Expiration)
	
	// Create test user
	suite.testUser = suite.testDB.CreateTestUser(suite.T(), "test@example.com", "password123")
	
	// Generate token
	var err error
	suite.token, err = suite.jwtAuth.GenerateToken(suite.testUser.ID, suite.testUser.Email)
	assert.NoError(suite.T(), err)
	
	// Setup router with all routes
	suite.setupFullRouter()
}

func (suite *IntegrationTestSuite) TearDownTest() {
	suite.testDB.TeardownTestDB(suite.T())
}

func (suite *IntegrationTestSuite) setupFullRouter() {
	suite.router = gin.New()
	
	// Add middleware
	suite.router.Use(gin.Recovery())
	suite.router.Use(middleware.CORSMiddleware())
	
	// Setup services
	exampleService := services.NewExampleService(suite.testDB.DB)
	
	// Setup handlers
	authHandler := handlers.NewAuthHandler(suite.testDB.DB, suite.jwtAuth)
	exampleHandler := handlers.NewExampleHandler(exampleService)
	
	// Setup middleware
	authMiddleware := middleware.NewAuthMiddleware(suite.jwtAuth)
	
	// Setup routes
	api := suite.router.Group("/api")
	{
		// Auth routes
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}
		
		// Protected example routes
		examples := api.Group("/examples")
		examples.Use(authMiddleware.RequireAuth())
		{
			examples.POST("", exampleHandler.Create)
			examples.GET("", exampleHandler.GetAll)
			examples.GET("/:id", exampleHandler.GetByID)
			examples.PUT("/:id", exampleHandler.Update)
			examples.DELETE("/:id", exampleHandler.Delete)
		}
	}
	
	// Health check
	suite.router.GET("/health", func(c *gin.Context) {
		response.Success(c, http.StatusOK, gin.H{
			"status":    "ok",
			"service":   "go-vue-framework",
			"timestamp": "2024-01-01T00:00:00Z",
		}, "Service is healthy")
	})
}

func (suite *IntegrationTestSuite) makeRequest(method, path string, body interface{}, token string) *httptest.ResponseRecorder {
	var reqBody *bytes.Buffer
	if body != nil {
		jsonBody, _ := json.Marshal(body)
		reqBody = bytes.NewBuffer(jsonBody)
	} else {
		reqBody = bytes.NewBuffer([]byte{})
	}
	
	req, _ := http.NewRequest(method, path, reqBody)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	
	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)
	
	return w
}

func (suite *IntegrationTestSuite) TestHealthCheck() {
	w := suite.makeRequest("GET", "/health", nil, "")
	
	assert.Equal(suite.T(), http.StatusOK, w.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	
	assert.Contains(suite.T(), response, "data")
	data := response["data"].(map[string]interface{})
	assert.Equal(suite.T(), "ok", data["status"])
	assert.Equal(suite.T(), "go-vue-framework", data["service"])
}

func (suite *IntegrationTestSuite) TestUserRegistrationAndLogin() {
	// Test user registration
	registerData := map[string]interface{}{
		"email":    "newuser@example.com",
		"password": "password123",
		"name":     "New User",
	}
	
	w := suite.makeRequest("POST", "/api/auth/register", registerData, "")
	assert.Equal(suite.T(), http.StatusCreated, w.Code)
	
	var registerResponse map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &registerResponse)
	assert.NoError(suite.T(), err)
	
	assert.Contains(suite.T(), registerResponse, "data")
	data := registerResponse["data"].(map[string]interface{})
	assert.Contains(suite.T(), data, "token")
	assert.Contains(suite.T(), data, "user")
	
	// Test user login
	loginData := map[string]interface{}{
		"email":    "newuser@example.com",
		"password": "password123",
	}
	
	w = suite.makeRequest("POST", "/api/auth/login", loginData, "")
	assert.Equal(suite.T(), http.StatusOK, w.Code)
	
	var loginResponse map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &loginResponse)
	assert.NoError(suite.T(), err)
	
	assert.Contains(suite.T(), loginResponse, "data")
	loginData2 := loginResponse["data"].(map[string]interface{})
	assert.Contains(suite.T(), loginData2, "token")
	assert.Contains(suite.T(), loginData2, "user")
}

func (suite *IntegrationTestSuite) TestFullExampleWorkflow() {
	// Create an example
	createData := map[string]interface{}{
		"name":        "Integration Test Example",
		"description": "This is a test example for integration testing",
	}
	
	w := suite.makeRequest("POST", "/api/examples", createData, suite.token)
	assert.Equal(suite.T(), http.StatusCreated, w.Code)
	
	var createResponse map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &createResponse)
	assert.NoError(suite.T(), err)
	
	data := createResponse["data"].(map[string]interface{})
	exampleID := data["id"].(float64)
	
	// Get the created example
	w = suite.makeRequest("GET", fmt.Sprintf("/api/examples/%.0f", exampleID), nil, suite.token)
	assert.Equal(suite.T(), http.StatusOK, w.Code)
	
	var getResponse map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &getResponse)
	assert.NoError(suite.T(), err)
	
	getData := getResponse["data"].(map[string]interface{})
	assert.Equal(suite.T(), "Integration Test Example", getData["name"])
	
	// Update the example
	updateData := map[string]interface{}{
		"name":        "Updated Integration Test Example",
		"description": "This example has been updated",
	}
	
	w = suite.makeRequest("PUT", fmt.Sprintf("/api/examples/%.0f", exampleID), updateData, suite.token)
	assert.Equal(suite.T(), http.StatusOK, w.Code)
	
	// Get all examples (should include our example)
	w = suite.makeRequest("GET", "/api/examples", nil, suite.token)
	assert.Equal(suite.T(), http.StatusOK, w.Code)
	
	var getAllResponse map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &getAllResponse)
	assert.NoError(suite.T(), err)
	
	allData := getAllResponse["data"].([]interface{})
	assert.GreaterOrEqual(suite.T(), len(allData), 1)
	
	// Delete the example
	w = suite.makeRequest("DELETE", fmt.Sprintf("/api/examples/%.0f", exampleID), nil, suite.token)
	assert.Equal(suite.T(), http.StatusOK, w.Code)
	
	// Verify deletion
	w = suite.makeRequest("GET", fmt.Sprintf("/api/examples/%.0f", exampleID), nil, suite.token)
	assert.Equal(suite.T(), http.StatusNotFound, w.Code)
}

func (suite *IntegrationTestSuite) TestAuthenticationFlow() {
	// Test accessing protected route without token
	w := suite.makeRequest("GET", "/api/examples", nil, "")
	assert.Equal(suite.T(), http.StatusUnauthorized, w.Code)
	
	// Test accessing protected route with invalid token
	w = suite.makeRequest("GET", "/api/examples", nil, "invalid-token")
	assert.Equal(suite.T(), http.StatusUnauthorized, w.Code)
	
	// Test accessing protected route with valid token
	w = suite.makeRequest("GET", "/api/examples", nil, suite.token)
	assert.Equal(suite.T(), http.StatusOK, w.Code)
}

func (suite *IntegrationTestSuite) TestErrorHandling() {
	// Test 404 for non-existent route
	w := suite.makeRequest("GET", "/api/nonexistent", nil, suite.token)
	assert.Equal(suite.T(), http.StatusNotFound, w.Code)
	
	// Test validation error
	invalidData := map[string]interface{}{
		"name": "", // Empty name should fail validation
	}
	
	w = suite.makeRequest("POST", "/api/examples", invalidData, suite.token)
	assert.Equal(suite.T(), http.StatusBadRequest, w.Code)
}

func TestIntegrationTestSuite(t *testing.T) {
	suite.Run(t, new(IntegrationTestSuite))
}