# Quick Start Guide

Get the Connection Pool Demo up and running in 5 minutes!

## Prerequisites

- Go 1.21 or higher installed
- YugabyteDB running (local, Docker, or Cloud)
- Terminal/Command prompt

## Step 1: Configure Database Connection

Edit `application.properties` with your database details:

```properties
DB_HOST=localhost
DB_PORT=5433
DB_NAME=demo_db
DB_USER=yugabyte
DB_PASSWORD=yugabyte
```

Or set environment variables:

```bash
export DB_HOST=localhost
export DB_PORT=5433
export DB_NAME=demo_db
export DB_USER=yugabyte
export DB_PASSWORD=yugabyte
```

## Step 2: Install Dependencies

```bash
go mod download
```

## Step 3: Run the Application

```bash
go run main.go
```

Or build and run:

```bash
make build
./connection-pool-demo
```

## Step 4: Test the API

The server will start at `http://localhost:8080`

### Test Health Check

```bash
curl http://localhost:8080/api/products/health
```

Expected response:
```json
{"message":"Product API is running!"}
```

### Create a Product

```bash
curl -X POST http://localhost:8080/api/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test Product",
    "description": "A test product",
    "price": 99.99,
    "stockQuantity": 50
  }'
```

### Get All Products

```bash
curl http://localhost:8080/api/products
```

### Process a Product (Main Feature)

```bash
curl -X POST http://localhost:8080/api/products/1/process
```

This will:
1. Query the product from database
2. Call an external API
3. Update the product based on API response

### Check Connection Pool Status

```bash
curl http://localhost:8080/api/monitoring/hikari/status
```

Expected response:
```json
{
  "active": 1,
  "idle": 5,
  "total": 6,
  "waiting": 0,
  "max": 10,
  "healthy": true
}
```

## Using Makefile Commands

The project includes a Makefile for common tasks:

```bash
# Build the application
make build

# Run the application
make run

# Run tests
make test

# Format code
make fmt

# Install dependencies
make install

# Clean build artifacts
make clean

# Show all available commands
make help
```

## Using the HTTP Client

Open `api-requests.http` in VS Code with the REST Client extension, or use it as a reference for your API calls.

## Troubleshooting

### "Connection refused" error

- Verify YugabyteDB is running: `./bin/yugabyted status`
- Check if port 5433 is accessible: `telnet localhost 5433`
- Verify connection settings in `application.properties`

### Module errors

```bash
go mod tidy
go mod download
```

### Port already in use

Change the port in `application.properties`:
```properties
SERVER_PORT=8081
```

Or set environment variable:
```bash
export SERVER_PORT=8081
```

## Next Steps

- Read the full [README.md](README.md) for detailed documentation
- Explore the monitoring endpoints for real-time connection pool metrics
- Test with concurrent requests to observe connection pooling behavior
- Adjust connection pool settings in `application.properties`

## API Endpoints Summary

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/` | Root health check |
| GET | `/api/products/health` | Product API health |
| POST | `/api/products` | Create product |
| GET | `/api/products` | Get all products |
| GET | `/api/products/:id` | Get product by ID |
| POST | `/api/products/:id/process` | **Main Feature**: Process product |
| DELETE | `/api/products/:id` | Delete product |
| GET | `/api/monitoring/hikari/status` | Quick pool status |
| GET | `/api/monitoring/hikari` | Pool metrics |
| GET | `/api/monitoring/hikari/details` | Detailed pool info |
| GET | `/api/monitoring/hikari/stream` | Real-time metrics (SSE) |

## Configuration Options

Key configuration settings in `application.properties`:

```properties
# Server
SERVER_PORT=8080

# Database
DB_MAX_OPEN_CONNS=10        # Max connections in pool
DB_MAX_IDLE_CONNS=5         # Max idle connections
DB_CONN_MAX_LIFETIME=30m    # Max connection lifetime
DB_CONN_MAX_IDLE_TIME=10m   # Max idle time

# External API
EXTERNAL_DELAY_API_DELAY_SECONDS=1  # Mock API delay (seconds)
```

## Happy Coding! 🚀

For more details, see the [full README](README.md).

