package testutils

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"go-vue-monolith/internal/auth"
	"go-vue-monolith/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// TestHTTP provides utilities for testing HTTP handlers
type TestHTTP struct {
	Router    *gin.Engine
	TestDB    *TestDB
	AuthService *auth.Service
}

// SetupTestHTTP creates a new test HTTP environment
func SetupTestHTTP(t *testing.T) *TestHTTP {
	// Set Gin to test mode
	gin.SetMode(gin.TestMode)

	// Setup test database
	testDB := SetupTestDB(t)

	// Create auth service
	authService := auth.NewService(&testDB.Config.JWT)

	// Create router
	router := gin.New()

	return &TestHTTP{
		Router:      router,
		TestDB:      testDB,
		AuthService: authService,
	}
}

// TeardownTestHTTP cleans up the test HTTP environment
func (th *TestHTTP) TeardownTestHTTP(t *testing.T) {
	th.TestDB.TeardownTestDB(t)
}

// MakeRequest makes an HTTP request and returns the response
func (th *TestHTTP) MakeRequest(method, path string, body interface{}, token string) *httptest.ResponseRecorder {
	var reqBody io.Reader
	
	if body != nil {
		jsonBody, _ := json.Marshal(body)
		reqBody = bytes.NewBuffer(jsonBody)
	}

	req, _ := http.NewRequest(method, path, reqBody)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	w := httptest.NewRecorder()
	th.Router.ServeHTTP(w, req)
	
	return w
}

// AssertJSONResponse asserts that the response contains expected JSON
func AssertJSONResponse(t *testing.T, w *httptest.ResponseRecorder, expectedCode int, expectedBody interface{}) {
	assert.Equal(t, expectedCode, w.Code)
	assert.Equal(t, "application/json; charset=utf-8", w.Header().Get("Content-Type"))
	
	if expectedBody != nil {
		expectedJSON, _ := json.Marshal(expectedBody)
		assert.JSONEq(t, string(expectedJSON), w.Body.String())
	}
}

// AssertErrorResponse asserts that the response contains an error
func AssertErrorResponse(t *testing.T, w *httptest.ResponseRecorder, expectedCode int, expectedMessage string) {
	assert.Equal(t, expectedCode, w.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	
	assert.Contains(t, response, "error")
	if expectedMessage != "" {
		assert.Contains(t, response["error"], expectedMessage)
	}
}

// ParseJSONResponse parses the JSON response into the provided interface
func ParseJSONResponse(t *testing.T, w *httptest.ResponseRecorder, target interface{}) {
	err := json.Unmarshal(w.Body.Bytes(), target)
	assert.NoError(t, err)
}

// CreateAuthToken creates a JWT token for testing
func (th *TestHTTP) CreateAuthToken(t *testing.T, user *models.User) string {
	token, err := th.AuthService.GenerateToken(user)
	assert.NoError(t, err)
	return token
}