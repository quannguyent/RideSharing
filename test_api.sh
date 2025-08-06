#!/bin/bash

echo "🚀 Starting Go Web API..."
go run main.go &
SERVER_PID=$!

# Wait for server to start
sleep 3

echo ""
echo "📋 Testing API Endpoints:"
echo "========================="

# Test health check
echo ""
echo "1. Health Check:"
curl -s http://localhost:8080/api/v1/health | python3 -c "import sys, json; print(json.dumps(json.load(sys.stdin), indent=2))" 2>/dev/null || curl -s http://localhost:8080/api/v1/health

# Test get all products
echo ""
echo "2. Get All Products:"
curl -s http://localhost:8080/api/v1/products | python3 -c "import sys, json; print(json.dumps(json.load(sys.stdin), indent=2))" 2>/dev/null || curl -s http://localhost:8080/api/v1/products

# Test get specific product
echo ""
echo "3. Get Product by ID (ID: 1):"
curl -s http://localhost:8080/api/v1/products/1 | python3 -c "import sys, json; print(json.dumps(json.load(sys.stdin), indent=2))" 2>/dev/null || curl -s http://localhost:8080/api/v1/products/1

# Test create product
echo ""
echo "4. Create New Product:"
curl -s -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test Product",
    "description": "A test product created via API",
    "price": 49.99,
    "category": "Test"
  }' | python3 -c "import sys, json; print(json.dumps(json.load(sys.stdin), indent=2))" 2>/dev/null || curl -s -X POST http://localhost:8080/api/v1/products -H "Content-Type: application/json" -d '{"name": "Test Product", "description": "A test product created via API", "price": 49.99, "category": "Test"}'

# Test filtering
echo ""
echo "5. Filter Products by Category (Electronics):"
curl -s "http://localhost:8080/api/v1/products?category=Electronics" | python3 -c "import sys, json; print(json.dumps(json.load(sys.stdin), indent=2))" 2>/dev/null || curl -s "http://localhost:8080/api/v1/products?category=Electronics"

# Test API info
echo ""
echo "6. API Info:"
curl -s http://localhost:8080/api/v1/info | python3 -c "import sys, json; print(json.dumps(json.load(sys.stdin), indent=2))" 2>/dev/null || curl -s http://localhost:8080/api/v1/info

echo ""
echo ""
echo "✅ API testing complete!"
echo "🔧 Server is running on http://localhost:8080"
echo "📚 Check the endpoints at: http://localhost:8080/api/v1/info"
echo ""
echo "To stop the server, run: kill $SERVER_PID"