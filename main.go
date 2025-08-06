package main

import (
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// Product represents a product in our API
// This is similar to a C# class but implemented as a struct
type Product struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Category    string  `json:"category"`
}

// In-memory storage (in production, you'd use a database)
var products = []Product{
	{ID: "1", Name: "Laptop", Description: "High-performance laptop", Price: 999.99, Category: "Electronics"},
	{ID: "2", Name: "Book", Description: "Programming book", Price: 29.99, Category: "Books"},
}

// Custom middleware for logging (similar to middleware in ASP.NET Core)
func LoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		log.Printf("Request: %s %s", c.Request.Method, c.Request.URL.Path)
		c.Next() // Call the next middleware/handler
	}
}

// Custom middleware for CORS
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

// Handler functions (similar to controller actions in C#)

// GetProducts returns all products
func GetProducts(c *gin.Context) {
	// Query parameters for filtering (optional)
	category := c.Query("category")
	maxPrice := c.Query("maxPrice")

	filteredProducts := products

	// Filter by category if provided
	if category != "" {
		var filtered []Product
		for _, product := range products {
			if product.Category == category {
				filtered = append(filtered, product)
			}
		}
		filteredProducts = filtered
	}

	// Filter by max price if provided
	if maxPrice != "" {
		if price, err := strconv.ParseFloat(maxPrice, 64); err == nil {
			var filtered []Product
			for _, product := range filteredProducts {
				if product.Price <= price {
					filtered = append(filtered, product)
				}
			}
			filteredProducts = filtered
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    filteredProducts,
		"count":   len(filteredProducts),
	})
}

// GetProduct returns a specific product by ID
func GetProduct(c *gin.Context) {
	id := c.Param("id")

	for _, product := range products {
		if product.ID == id {
			c.JSON(http.StatusOK, gin.H{
				"success": true,
				"data":    product,
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{
		"success": false,
		"error":   "Product not found",
	})
}

// CreateProduct creates a new product
func CreateProduct(c *gin.Context) {
	var newProduct Product

	// Bind JSON request body to struct (similar to model binding in C#)
	if err := c.ShouldBindJSON(&newProduct); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	// Generate unique ID
	newProduct.ID = uuid.New().String()

	// Validate required fields
	if newProduct.Name == "" || newProduct.Price <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Name and valid price are required",
		})
		return
	}

	// Add to our "database"
	products = append(products, newProduct)

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"data":    newProduct,
		"message": "Product created successfully",
	})
}

// UpdateProduct updates an existing product
func UpdateProduct(c *gin.Context) {
	id := c.Param("id")
	var updatedProduct Product

	if err := c.ShouldBindJSON(&updatedProduct); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	for i, product := range products {
		if product.ID == id {
			updatedProduct.ID = id // Preserve the ID
			products[i] = updatedProduct
			c.JSON(http.StatusOK, gin.H{
				"success": true,
				"data":    updatedProduct,
				"message": "Product updated successfully",
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{
		"success": false,
		"error":   "Product not found",
	})
}

// DeleteProduct deletes a product
func DeleteProduct(c *gin.Context) {
	id := c.Param("id")

	for i, product := range products {
		if product.ID == id {
			// Remove product from slice
			products = append(products[:i], products[i+1:]...)
			c.JSON(http.StatusOK, gin.H{
				"success": true,
				"message": "Product deleted successfully",
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{
		"success": false,
		"error":   "Product not found",
	})
}

// HealthCheck endpoint
func HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"version": "1.0.0",
		"message": "Go Web API is running!",
	})
}

func main() {
	// Create Gin router (similar to setting up routing in ASP.NET Core)
	router := gin.Default()

	// Apply global middleware
	router.Use(LoggerMiddleware())
	router.Use(CORSMiddleware())

	// API versioning - group routes under /api/v1
	api := router.Group("/api/v1")
	{
		// Health check endpoint
		api.GET("/health", HealthCheck)

		// Product routes
		products := api.Group("/products")
		{
			products.GET("", GetProducts)           // GET /api/v1/products
			products.GET("/:id", GetProduct)        // GET /api/v1/products/123
			products.POST("", CreateProduct)        // POST /api/v1/products
			products.PUT("/:id", UpdateProduct)     // PUT /api/v1/products/123
			products.DELETE("/:id", DeleteProduct)  // DELETE /api/v1/products/123
		}

		// Example of additional route groups (you can extend this)
		api.GET("/info", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"api_name":    "Go Web API Example",
				"version":     "1.0.0",
				"description": "A simple REST API built with Go and Gin",
				"endpoints": map[string]interface{}{
					"health":   "/api/v1/health",
					"products": "/api/v1/products",
				},
			})
		})
	}

	// Start server on port 8080
	log.Println("Starting server on :8080...")
	log.Println("API Documentation available at: http://localhost:8080/api/v1/info")
	
	// This is equivalent to app.Run() in ASP.NET Core
	router.Run(":8080")
}