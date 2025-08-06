# Go Web API Example

A comprehensive example of a REST API built with Go and Gin framework, designed for developers transitioning from C# to Go.

## Features

- ✅ RESTful API endpoints (GET, POST, PUT, DELETE)
- ✅ Route grouping and middleware
- ✅ JSON request/response handling
- ✅ Query parameter filtering
- ✅ Error handling
- ✅ CORS support
- ✅ Comprehensive unit tests
- ✅ Go concepts explained for C# developers

## Project Structure

```
.
├── main.go                           # Main application with API endpoints
├── main_test.go                      # Unit tests for the API
├── examples/basic_go_concepts.go     # Go concepts with C# comparisons
├── go.mod                           # Go module dependencies
├── GO_LEARNING_ROADMAP.md           # Complete learning roadmap
└── README.md                        # This file
```

## Prerequisites

- Go 1.21 or higher
- Basic understanding of REST APIs

## Getting Started

### 1. Install Go
Download and install Go from [https://golang.org/dl/](https://golang.org/dl/)

### 2. Clone or Download Project
If you have this project locally, navigate to the project directory.

### 3. Install Dependencies
```bash
go mod tidy
```

### 4. Run the Application
```bash
go run main.go
```

The server will start on `http://localhost:8080`

### 5. Test the API

#### Health Check
```bash
curl http://localhost:8080/api/v1/health
```

#### Get All Products
```bash
curl http://localhost:8080/api/v1/products
```

#### Get Product by ID
```bash
curl http://localhost:8080/api/v1/products/1
```

#### Create a New Product
```bash
curl -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "New Product",
    "description": "A great product",
    "price": 29.99,
    "category": "Electronics"
  }'
```

#### Update a Product
```bash
curl -X PUT http://localhost:8080/api/v1/products/1 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Updated Product",
    "description": "An updated description",
    "price": 39.99,
    "category": "Electronics"
  }'
```

#### Delete a Product
```bash
curl -X DELETE http://localhost:8080/api/v1/products/1
```

#### Filter Products
```bash
# Filter by category
curl "http://localhost:8080/api/v1/products?category=Electronics"

# Filter by max price
curl "http://localhost:8080/api/v1/products?maxPrice=50"

# Combine filters
curl "http://localhost:8080/api/v1/products?category=Electronics&maxPrice=1000"
```

## Running Tests

```bash
# Run all tests
go test

# Run tests with verbose output
go test -v

# Run tests with coverage
go test -cover

# Run a specific test
go test -run TestHealthCheck
```

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/health` | Health check |
| GET | `/api/v1/info` | API information |
| GET | `/api/v1/products` | Get all products |
| GET | `/api/v1/products/:id` | Get product by ID |
| POST | `/api/v1/products` | Create new product |
| PUT | `/api/v1/products/:id` | Update product |
| DELETE | `/api/v1/products/:id` | Delete product |

## Learning Resources

### For C# Developers
- Check out `examples/basic_go_concepts.go` for Go concepts explained with C# comparisons
- Review `GO_LEARNING_ROADMAP.md` for a structured learning path

### Key Differences from C#

| Aspect | C# | Go |
|--------|----|----|
| Memory Management | Garbage Collection | Garbage Collection |
| Inheritance | Classes with inheritance | Composition over inheritance |
| Error Handling | Exceptions | Explicit error values |
| Async Programming | async/await | Goroutines + Channels |
| Package Management | NuGet | Go modules |
| Interface Implementation | Explicit | Implicit (duck typing) |

## Next Steps

1. **Add Database Integration**: Replace in-memory storage with PostgreSQL/MySQL
2. **Add Authentication**: Implement JWT token authentication
3. **Add Validation**: Use validation libraries for request validation
4. **Add Logging**: Implement structured logging with logrus or zap
5. **Add Configuration**: Environment-based configuration management
6. **Add Docker**: Containerize the application
7. **Add Documentation**: Generate API documentation with Swagger

## Common Go Commands

```bash
# Initialize a new module
go mod init module-name

# Add missing dependencies
go mod tidy

# Run the application
go run main.go

# Build the application
go build -o app main.go

# Run tests
go test ./...

# Format code
go fmt ./...

# Check for potential issues
go vet ./...

# View module dependencies
go list -m all
```

## Development Tips

1. **Code Organization**: In larger projects, organize code into packages (folders)
2. **Error Handling**: Always handle errors explicitly - don't ignore them
3. **Testing**: Write tests alongside your code (table-driven tests are common)
4. **Formatting**: Use `go fmt` to automatically format your code
5. **Documentation**: Write clear comments, especially for exported functions

Happy coding! 🚀