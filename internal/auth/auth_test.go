package auth

import (
	"testing"
	"time"

	"go-vue-monolith/internal/config"
	"go-vue-monolith/internal/models"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type AuthTestSuite struct {
	suite.Suite
	authService *Service
}

func (suite *AuthTestSuite) SetupTest() {
	cfg := &config.JWTConfig{
		Secret:         "test-secret-key",
		ExpirationTime: 3600, // 1 hour
		RefreshTime:    86400, // 24 hours
	}
	suite.authService = NewService(cfg)
}

func (suite *AuthTestSuite) TearDownTest() {
	// No cleanup needed for auth tests
}

func (suite *AuthTestSuite) TestHashPassword() {
	password := "testpassword123"

	hashedPassword, err := suite.authService.HashPassword(password)
	assert.NoError(suite.T(), err)
	assert.NotEmpty(suite.T(), hashedPassword)
	assert.NotEqual(suite.T(), password, hashedPassword)
}

func (suite *AuthTestSuite) TestCheckPassword() {
	password := "testpassword123"

	hashedPassword, err := suite.authService.HashPassword(password)
	assert.NoError(suite.T(), err)

	// Check correct password
	err = suite.authService.CheckPassword(hashedPassword, password)
	assert.NoError(suite.T(), err)

	// Check incorrect password
	err = suite.authService.CheckPassword(hashedPassword, "wrongpassword")
	assert.Error(suite.T(), err)
}

func (suite *AuthTestSuite) TestGenerateToken() {
	user := &models.User{
		BaseModel: models.BaseModel{ID: 123},
		Email:     "test@example.com",
		FirstName: "Test",
		LastName:  "User",
		Role:      "user",
	}

	token, err := suite.authService.GenerateToken(user)
	assert.NoError(suite.T(), err)
	assert.NotEmpty(suite.T(), token)
}

func (suite *AuthTestSuite) TestValidateToken() {
	user := &models.User{
		BaseModel: models.BaseModel{ID: 123},
		Email:     "test@example.com",
		FirstName: "Test",
		LastName:  "User",
		Role:      "user",
	}

	// Generate a token
	token, err := suite.authService.GenerateToken(user)
	assert.NoError(suite.T(), err)

	// Validate the token
	claims, err := suite.authService.ValidateToken(token)
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), claims)

	// Check claims
	assert.Equal(suite.T(), user.ID, claims.UserID)
	assert.Equal(suite.T(), user.Email, claims.Email)
	assert.Equal(suite.T(), user.Role, claims.Role)
	assert.True(suite.T(), time.Now().Before(claims.ExpiresAt.Time))
}

func (suite *AuthTestSuite) TestValidateInvalidToken() {
	invalidToken := "invalid.token.here"

	claims, err := suite.authService.ValidateToken(invalidToken)
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), claims)
}

func (suite *AuthTestSuite) TestGenerateRefreshToken() {
	user := &models.User{
		BaseModel: models.BaseModel{ID: 123},
		Email:     "test@example.com",
		FirstName: "Test",
		LastName:  "User",
		Role:      "user",
	}

	refreshToken, err := suite.authService.GenerateRefreshToken(user)
	assert.NoError(suite.T(), err)
	assert.NotEmpty(suite.T(), refreshToken)
}

func (suite *AuthTestSuite) TestIsTokenExpired() {
	// Create claims with past expiration
	pastTime := time.Now().Add(-1 * time.Hour)
	expiredClaims := &Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(pastTime),
		},
	}

	isExpired := suite.authService.IsTokenExpired(expiredClaims)
	assert.True(suite.T(), isExpired)

	// Create claims with future expiration
	futureTime := time.Now().Add(1 * time.Hour)
	validClaims := &Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(futureTime),
		},
	}

	isExpired = suite.authService.IsTokenExpired(validClaims)
	assert.False(suite.T(), isExpired)
}

func TestAuthTestSuite(t *testing.T) {
	suite.Run(t, new(AuthTestSuite))
}