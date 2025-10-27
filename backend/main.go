package main

import (
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/static"
	"github.com/gin-gonic/gin"
)

// User represents a simple user model
type User struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Created  string `json:"created"`
}

// Product represents a simple product model
type Product struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	InStock     bool    `json:"in_stock"`
}

// Sample data
var users = []User{
	{1, "John Doe", "john@example.com", "2023-01-15"},
	{2, "Jane Smith", "jane@example.com", "2023-02-20"},
	{3, "Bob Johnson", "bob@example.com", "2023-03-10"},
}

var products = []Product{
	{1, "Laptop", "High-performance laptop for developers", 999.99, true},
	{2, "Mouse", "Ergonomic wireless mouse", 49.99, true},
	{3, "Keyboard", "Mechanical keyboard with RGB lighting", 149.99, false},
	{4, "Monitor", "4K Ultra HD monitor", 399.99, true},
}

// getStaticPath determines the correct path to static files
func getStaticPath() string {
	// Check for static directory in current directory first (for production binary)
	if _, err := os.Stat("static"); err == nil {
		return "static"
	}
	
	// Check for static directory relative to backend (for development)
	if _, err := os.Stat("../static"); err == nil {
		return "../static"
	}
	
	// Default to static in current directory
	return "static"
}

func main() {
	// Set to release mode for production
	gin.SetMode(gin.DebugMode)
	
	r := gin.Default()

	// CORS middleware for development
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000", "http://127.0.0.1:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Determine static files path
	staticPath := getStaticPath()
	
	// Serve static files (this will serve the built Vue.js app)
	r.Use(static.Serve("/", static.LocalFile(staticPath, false)))

	// API Routes
	api := r.Group("/api")
	{
		// Health check endpoint
		api.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"status":    "OK",
				"timestamp": time.Now().Format(time.RFC3339),
				"service":   "go-vue-monolith",
			})
		})

		// Users endpoints
		api.GET("/users", getUsers)
		api.GET("/users/:id", getUserByID)
		api.POST("/users", createUser)

		// Products endpoints
		api.GET("/products", getProducts)
		api.GET("/products/:id", getProductByID)
		api.POST("/products", createProduct)
	}

	// Fallback to serve index.html for SPA routing
	r.NoRoute(func(c *gin.Context) {
		indexPath := filepath.Join(staticPath, "index.html")
		c.File(indexPath)
	})

	// Start server
	r.Run(":8080")
}

// User handlers
func getUsers(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"data":    users,
		"count":   len(users),
		"message": "Users retrieved successfully",
	})
}

func getUserByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	for _, user := range users {
		if user.ID == id {
			c.JSON(http.StatusOK, gin.H{
				"data":    user,
				"message": "User found",
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
}

func createUser(c *gin.Context) {
	var newUser User
	if err := c.ShouldBindJSON(&newUser); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Generate new ID
	newUser.ID = len(users) + 1
	newUser.Created = time.Now().Format("2006-01-02")
	
	users = append(users, newUser)

	c.JSON(http.StatusCreated, gin.H{
		"data":    newUser,
		"message": "User created successfully",
	})
}

// Product handlers
func getProducts(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"data":    products,
		"count":   len(products),
		"message": "Products retrieved successfully",
	})
}

func getProductByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product ID"})
		return
	}

	for _, product := range products {
		if product.ID == id {
			c.JSON(http.StatusOK, gin.H{
				"data":    product,
				"message": "Product found",
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
}

func createProduct(c *gin.Context) {
	var newProduct Product
	if err := c.ShouldBindJSON(&newProduct); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Generate new ID
	newProduct.ID = len(products) + 1
	
	products = append(products, newProduct)

	c.JSON(http.StatusCreated, gin.H{
		"data":    newProduct,
		"message": "Product created successfully",
	})
}