# Connection Pool Demo - Go with YugabyteDB

A Go application demonstrating database connection pooling with YugabyteDB using the PostgreSQL driver. The application includes RESTful endpoints that query the database, call external APIs, and update records based on results.

## Features

- **Go 1.21** - Modern Go development
- **Gin Web Framework** - Fast HTTP web framework
- **GORM** - The fantastic ORM library for Go
- **PostgreSQL/YugabyteDB Driver** - Compatible with YugabyteDB
- **Connection Pooling** - Built-in database/sql connection pool management
- **RESTful API** - Complete CRUD operations
- **External API Integration** - Calls dummy API and updates database
- **Real-time Monitoring** - Connection pool metrics and health checks

## Prerequisites

- Go 1.21 or higher
- YugabyteDB instance running (local or remote)

## YugabyteDB Setup

### Option 1: Local YugabyteDB Installation

1. Download and install YugabyteDB from [https://download.yugabyte.com/](https://download.yugabyte.com/)

2. Start a local cluster:
```bash
./bin/yugabyted start
```

3. Verify the cluster is running:
```bash
./bin/yugabyted status
```

### Option 2: Docker

Run YugabyteDB in Docker:
```bash
docker run -d --name yugabyte \
  -p 7000:7000 -p 9000:9000 -p 5433:5433 -p 9042:9042 \
  yugabytedb/yugabyte:latest \
  bin/yugabyted start \
  --daemon=false
```

### Option 3: YugabyteDB Cloud

Sign up for a free tier at [https://cloud.yugabyte.com/](https://cloud.yugabyte.com/)

## Configuration

Update `application.properties` with your YugabyteDB connection details:

```properties
# Server Configuration
SERVER_PORT=8080

# Database Configuration
DB_HOST=localhost
DB_PORT=5433
DB_NAME=demo_db
DB_USER=yugabyte
DB_PASSWORD=yugabyte
DB_SSLMODE=disable

# Connection Pool Configuration
DB_MAX_OPEN_CONNS=10
DB_MAX_IDLE_CONNS=5
DB_CONN_MAX_LIFETIME=30m
DB_CONN_MAX_IDLE_TIME=10m

# External API Configuration
EXTERNAL_API_URL=https://jsonplaceholder.typicode.com/posts/1
EXTERNAL_DELAY_API_BASE_URL=https://postman-echo.com/delay
EXTERNAL_DELAY_API_DELAY_SECONDS=1
```

Alternatively, you can set these values as environment variables (they take precedence over the properties file).

## Building the Application

1. Clone the repository and navigate to the project directory:
```bash
cd dbconnectionpool_demo-go
```

2. Download dependencies:
```bash
go mod download
```

3. Build the application:
```bash
go build -o connection-pool-demo
```

## Running the Application

### Option 1: Using `go run`
```bash
go run main.go
```

### Option 2: Using the compiled binary
```bash
./connection-pool-demo
```

The application will start on `http://localhost:8080`

## API Endpoints

### Monitoring Endpoints 📊

#### Connection Pool Metrics

Monitor database connection pool programmatically:

```bash
# Quick status check
GET http://localhost:8080/api/monitoring/hikari/status

# Detailed metrics
GET http://localhost:8080/api/monitoring/hikari/details

# Basic metrics
GET http://localhost:8080/api/monitoring/hikari

# Real-time stream (SSE)
GET http://localhost:8080/api/monitoring/hikari/stream
```

**Example Response (Quick Status):**
```json
{
  "active": 3,
  "idle": 7,
  "total": 10,
  "waiting": 0,
  "max": 10,
  "healthy": true
}
```

### Health Check
```bash
GET http://localhost:8080/api/products/health
```

### Create Product
```bash
POST http://localhost:8080/api/products
Content-Type: application/json

{
  "name": "Laptop",
  "description": "High-end laptop",
  "price": 1200.00,
  "stockQuantity": 50
}
```

### Get All Products
```bash
GET http://localhost:8080/api/products
```

### Get Product by ID
```bash
GET http://localhost:8080/api/products/1
```
⚠️ Holds DB connection during entire request (~2 seconds) due to mock API call

### **Main Endpoint: Process Product** ⭐
This endpoint demonstrates the core functionality:
1. Queries the database for the product
2. Calls an external dummy API (JSONPlaceholder)
3. Updates the product based on the API response

```bash
POST http://localhost:8080/api/products/1/process
```

**Business Logic:**
- If the API response title is > 50 characters: Increases stock by 10
- Otherwise: Decreases stock by 5 (minimum 0)
- Stores the API response title in the product record

### Delete Product
```bash
DELETE http://localhost:8080/api/products/1
```

## Testing with cURL

### Create a product:
```bash
curl -X POST http://localhost:8080/api/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Gaming Mouse",
    "description": "RGB gaming mouse with 12 buttons",
    "price": 79.99,
    "stockQuantity": 100
  }'
```

### Process a product (main feature):
```bash
curl -X POST http://localhost:8080/api/products/1/process
```

### Get all products:
```bash
curl http://localhost:8080/api/products
```

### Check connection pool status:
```bash
curl http://localhost:8080/api/monitoring/hikari/status
```

## Connection Pool Configuration

The application uses Go's built-in `database/sql` connection pool with the following settings:

- **Maximum Pool Size:** 10 connections (DB_MAX_OPEN_CONNS)
- **Minimum Idle:** 5 connections (DB_MAX_IDLE_CONNS)
- **Connection Max Lifetime:** 30 minutes (DB_CONN_MAX_LIFETIME)
- **Connection Max Idle Time:** 10 minutes (DB_CONN_MAX_IDLE_TIME)

These settings can be adjusted in `application.properties` or via environment variables.

## Project Structure

```
dbconnectionpool_demo-go/
├── main.go                         # Application entry point
├── go.mod                          # Go module dependencies
├── application.properties          # Configuration file
├── config/
│   └── config.go                   # Configuration management
├── models/
│   └── product.go                  # Product entity
├── dto/
│   └── dto.go                      # Data Transfer Objects
├── database/
│   └── database.go                 # Database connection & pooling
├── repository/
│   └── product_repository.go      # Data access layer
├── service/
│   ├── product_service.go         # Business logic
│   └── mock_api_service.go        # External API integration
├── controller/
│   ├── product_controller.go      # REST endpoints
│   └── monitoring_controller.go   # Monitoring endpoints
└── sql/
    ├── schema.sql                  # Database schema
    └── data.sql                    # Sample data
```

## Database Schema

```sql
CREATE TABLE products (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    price DECIMAL(10, 2) NOT NULL,
    stock_quantity INTEGER NOT NULL,
    external_api_response TEXT,
    last_updated TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);
```

## Logging

The application provides detailed logging for:
- Database operations
- Connection pool statistics
- External API calls
- Business logic execution

Check the console output to monitor the application behavior.

## Connection Pool Monitoring

The application exposes several endpoints to monitor connection pool health:

1. **Quick Status** (`/api/monitoring/hikari/status`) - Simple metrics for quick checks
2. **Detailed Metrics** (`/api/monitoring/hikari/details`) - Comprehensive pool statistics
3. **Real-time Stream** (`/api/monitoring/hikari/stream`) - Server-Sent Events for live monitoring

### Connection Pool Metrics Explained

- **Active Connections**: Currently in use by queries
- **Idle Connections**: Available in the pool but not in use
- **Total Connections**: Sum of active and idle connections
- **Waiting**: Number of requests waiting for a connection
- **Max**: Maximum number of connections allowed
- **Wait Count**: Total number of times a connection was waited for
- **Wait Duration**: Total time spent waiting for connections

## External API Integration

The application integrates with **Postman Echo Delay API** for realistic network delay testing:
- URL: `https://postman-echo.com/delay/{seconds}`
- Configurable delay for testing connection pool behavior
- Real HTTP calls (not simulated with time.Sleep)

### Configuration

```properties
# Postman Echo API with configurable delay
EXTERNAL_DELAY_API_BASE_URL=https://postman-echo.com/delay
EXTERNAL_DELAY_API_DELAY_SECONDS=1
```

### Change Delay

```properties
# 1 second delay
EXTERNAL_DELAY_API_DELAY_SECONDS=1

# 5 second delay
EXTERNAL_DELAY_API_DELAY_SECONDS=5
```

## Troubleshooting

### Connection Issues

If you encounter connection errors:

1. Verify YugabyteDB is running:
```bash
./bin/yugabyted status
```

2. Check if port 5433 is accessible:
```bash
telnet localhost 5433
```

3. Verify credentials in `application.properties`

### Module Issues

If you get module-related errors:

```bash
go mod tidy
go mod download
```

## Development

### Running Tests
```bash
go test ./...
```

### Format Code
```bash
go fmt ./...
```

### Lint Code
```bash
golangci-lint run
```

## Differences from Java Version

While maintaining feature parity with the Java Spring Boot version, this Go implementation includes:

1. **Native Connection Pooling**: Uses Go's built-in `database/sql` connection pool
2. **Lightweight Framework**: Gin framework is faster and more lightweight than Spring Boot
3. **Simple Configuration**: Environment variables and property files (no complex XML)
4. **Single Binary**: Compiles to a single executable with no runtime dependencies
5. **Lower Memory Footprint**: Go applications typically use less memory than JVM-based apps

## Performance Notes

Go's native connection pooling provides excellent performance characteristics:
- Fast connection acquisition
- Efficient resource management
- Low overhead
- Excellent concurrency handling

The `database/sql` package automatically handles:
- Connection reuse
- Idle connection cleanup
- Connection lifetime management
- Thread-safe operations

## License

This project is provided as-is for demonstration purposes.

## Additional Resources

- [YugabyteDB Documentation](https://docs.yugabyte.com/)
- [Gin Web Framework](https://gin-gonic.com/)
- [GORM Documentation](https://gorm.io/)
- [Go database/sql Tutorial](https://go.dev/doc/database/overview)

---

**Note**: This is a Go port of the original Java Spring Boot Connection Pool Demo. It maintains feature parity while leveraging Go's strengths in simplicity, performance, and resource efficiency.

