package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// Setup function to initialize test environment
func setupRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	
	// Add routes for testing
	api := router.Group("/api/v1")
	{
		api.GET("/health", HealthCheck)
		api.GET("/products", GetProducts)
		api.GET("/products/:id", GetProduct)
		api.POST("/products", CreateProduct)
		api.PUT("/products/:id", UpdateProduct)
		api.DELETE("/products/:id", DeleteProduct)
	}
	
	return router
}

// Test the health check endpoint
func TestHealthCheck(t *testing.T) {
	router := setupRouter()
	
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/health", nil)
	router.ServeHTTP(w, req)
	
	assert.Equal(t, 200, w.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "healthy", response["status"])
}

// Test getting all products
func TestGetProducts(t *testing.T) {
	router := setupRouter()
	
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/products", nil)
	router.ServeHTTP(w, req)
	
	assert.Equal(t, 200, w.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.True(t, response["success"].(bool))
	assert.GreaterOrEqual(t, int(response["count"].(float64)), 0)
}

// Test getting a specific product
func TestGetProduct(t *testing.T) {
	router := setupRouter()
	
	// Test existing product
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/products/1", nil)
	router.ServeHTTP(w, req)
	
	assert.Equal(t, 200, w.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.True(t, response["success"].(bool))
	
	// Test non-existing product
	w2 := httptest.NewRecorder()
	req2, _ := http.NewRequest("GET", "/api/v1/products/999", nil)
	router.ServeHTTP(w2, req2)
	
	assert.Equal(t, 404, w2.Code)
}

// Test creating a product
func TestCreateProduct(t *testing.T) {
	router := setupRouter()
	
	newProduct := Product{
		Name:        "Test Product",
		Description: "A test product",
		Price:       19.99,
		Category:    "Test",
	}
	
	jsonValue, _ := json.Marshal(newProduct)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/products", bytes.NewBuffer(jsonValue))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	
	assert.Equal(t, 201, w.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.True(t, response["success"].(bool))
	
	// Verify the created product data
	data := response["data"].(map[string]interface{})
	assert.Equal(t, "Test Product", data["name"])
	assert.Equal(t, 19.99, data["price"])
}

// Test creating a product with invalid data
func TestCreateProductInvalid(t *testing.T) {
	router := setupRouter()
	
	// Test with missing name
	invalidProduct := Product{
		Description: "A test product",
		Price:       0, // Invalid price
		Category:    "Test",
	}
	
	jsonValue, _ := json.Marshal(invalidProduct)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/products", bytes.NewBuffer(jsonValue))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	
	assert.Equal(t, 400, w.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.False(t, response["success"].(bool))
}

// Table-driven test example (common pattern in Go)
func TestProductValidation(t *testing.T) {
	tests := []struct {
		name         string
		product      Product
		expectedCode int
		shouldPass   bool
	}{
		{
			name: "Valid product",
			product: Product{
				Name:        "Valid Product",
				Description: "A valid product",
				Price:       29.99,
				Category:    "Electronics",
			},
			expectedCode: 201,
			shouldPass:   true,
		},
		{
			name: "Invalid product - no name",
			product: Product{
				Description: "Missing name",
				Price:       29.99,
				Category:    "Electronics",
			},
			expectedCode: 400,
			shouldPass:   false,
		},
		{
			name: "Invalid product - zero price",
			product: Product{
				Name:        "Zero Price Product",
				Description: "Has zero price",
				Price:       0,
				Category:    "Electronics",
			},
			expectedCode: 400,
			shouldPass:   false,
		},
	}
	
	router := setupRouter()
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			jsonValue, _ := json.Marshal(tt.product)
			w := httptest.NewRecorder()
			req, _ := http.NewRequest("POST", "/api/v1/products", bytes.NewBuffer(jsonValue))
			req.Header.Set("Content-Type", "application/json")
			router.ServeHTTP(w, req)
			
			assert.Equal(t, tt.expectedCode, w.Code)
			
			var response map[string]interface{}
			err := json.Unmarshal(w.Body.Bytes(), &response)
			assert.NoError(t, err)
			assert.Equal(t, tt.shouldPass, response["success"].(bool))
		})
	}
}