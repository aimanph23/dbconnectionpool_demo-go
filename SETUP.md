# Setup Guide - Connection Pool Demo (Go)

Complete setup instructions for different environments.

## Table of Contents

1. [Local Development Setup](#local-development-setup)
2. [Docker Setup](#docker-setup)
3. [Production Setup](#production-setup)
4. [Database Setup](#database-setup)
5. [Configuration](#configuration)
6. [Verification](#verification)
7. [Troubleshooting](#troubleshooting)

---

## Local Development Setup

### Prerequisites

- Go 1.21 or higher
- YugabyteDB (local, Docker, or cloud)
- Git

### Step 1: Clone and Navigate

```bash
cd /path/to/dbconnectionpool_demo-go
```

### Step 2: Install Dependencies

```bash
go mod download
go mod tidy
```

### Step 3: Configure Database

**Option A: Using configuration file**

Edit `application.properties`:
```properties
DB_HOST=localhost
DB_PORT=5433
DB_NAME=demo_db
DB_USER=yugabyte
DB_PASSWORD=yugabyte
```

**Option B: Using environment variables**

```bash
export DB_HOST=localhost
export DB_PORT=5433
export DB_NAME=demo_db
export DB_USER=yugabyte
export DB_PASSWORD=yugabyte
```

### Step 4: Start YugabyteDB (if local)

```bash
# If using local YugabyteDB installation
./bin/yugabyted start

# Or using Docker
docker run -d --name yugabyte \
  -p 5433:5433 -p 7000:7000 -p 9000:9000 \
  yugabytedb/yugabyte:latest \
  bin/yugabyted start --daemon=false
```

### Step 5: Initialize Database (Optional)

If you want to manually create schema and load data:

```bash
# Connect to YugabyteDB
psql -h localhost -p 5433 -U yugabyte

# Run in psql:
\i sql/schema.sql
\i sql/data.sql
```

Note: The application will auto-create tables using GORM's auto-migration.

### Step 6: Run the Application

```bash
# Option 1: Using go run
go run main.go

# Option 2: Build and run
go build -o connection-pool-demo
./connection-pool-demo

# Option 3: Using Makefile
make run
```

### Step 7: Verify

```bash
# Check health
curl http://localhost:8080/api/products/health

# Expected: {"message":"Product API is running!"}
```

---

## Docker Setup

### Prerequisites

- Docker and Docker Compose installed

### Complete Stack with Docker Compose

This will start both YugabyteDB and the application:

```bash
# Build and start all services
docker-compose up -d

# View logs
docker-compose logs -f

# Stop services
docker-compose down

# Stop and remove volumes (clean slate)
docker-compose down -v
```

### Application Only (with external database)

If you have YugabyteDB running elsewhere:

```bash
# Build the Docker image
docker build -t connection-pool-demo:latest .

# Run the container
docker run -d \
  -p 8080:8080 \
  -e DB_HOST=your-db-host \
  -e DB_PORT=5433 \
  -e DB_NAME=demo_db \
  -e DB_USER=yugabyte \
  -e DB_PASSWORD=yugabyte \
  --name connection-pool-demo \
  connection-pool-demo:latest

# View logs
docker logs -f connection-pool-demo

# Stop container
docker stop connection-pool-demo
docker rm connection-pool-demo
```

### YugabyteDB Only (Docker)

If you just want to run YugabyteDB:

```bash
docker run -d \
  --name yugabytedb \
  -p 7000:7000 \
  -p 9000:9000 \
  -p 5433:5433 \
  -p 9042:9042 \
  yugabytedb/yugabyte:latest \
  bin/yugabyted start --daemon=false

# Check status
docker logs yugabytedb

# Access YugabyteDB Web UI
open http://localhost:7000
```

---

## Production Setup

### Prerequisites

- Production server with Go installed
- YugabyteDB cluster or cloud instance
- Reverse proxy (nginx, traefik, etc.) - optional

### Step 1: Build for Production

```bash
# Build with optimizations
CGO_ENABLED=0 GOOS=linux go build \
  -a -installsuffix cgo \
  -ldflags="-w -s" \
  -o connection-pool-demo \
  main.go

# The binary is now ready for deployment
```

### Step 2: Create Production Configuration

Create `/etc/connection-pool-demo/application.properties`:

```properties
SERVER_PORT=8080

# Production Database (YugabyteDB Cloud)
DB_HOST=your-cluster.us-west-2.aws.ybdb.io
DB_PORT=5433
DB_NAME=production_db
DB_USER=admin
DB_PASSWORD=your-secure-password
DB_SSLMODE=require

# Production Pool Settings (adjust based on load)
DB_MAX_OPEN_CONNS=50
DB_MAX_IDLE_CONNS=10
DB_CONN_MAX_LIFETIME=30m
DB_CONN_MAX_IDLE_TIME=5m

# External API
EXTERNAL_API_URL=https://jsonplaceholder.typicode.com/posts/1
EXTERNAL_DELAY_API_BASE_URL=https://postman-echo.com/delay
EXTERNAL_DELAY_API_DELAY_SECONDS=1

# Logging
LOG_LEVEL=info
```

### Step 3: Create Systemd Service (Linux)

Create `/etc/systemd/system/connection-pool-demo.service`:

```ini
[Unit]
Description=Connection Pool Demo API
After=network.target

[Service]
Type=simple
User=appuser
WorkingDirectory=/opt/connection-pool-demo
ExecStart=/opt/connection-pool-demo/connection-pool-demo
Restart=always
RestartSec=10

# Environment
Environment="SERVER_PORT=8080"
EnvironmentFile=/etc/connection-pool-demo/application.properties

# Logging
StandardOutput=journal
StandardError=journal
SyslogIdentifier=connection-pool-demo

[Install]
WantedBy=multi-user.target
```

### Step 4: Deploy and Start

```bash
# Copy files
sudo mkdir -p /opt/connection-pool-demo
sudo mkdir -p /etc/connection-pool-demo
sudo cp connection-pool-demo /opt/connection-pool-demo/
sudo cp application.properties /etc/connection-pool-demo/

# Set permissions
sudo useradd -r -s /bin/false appuser
sudo chown -R appuser:appuser /opt/connection-pool-demo

# Enable and start service
sudo systemctl daemon-reload
sudo systemctl enable connection-pool-demo
sudo systemctl start connection-pool-demo

# Check status
sudo systemctl status connection-pool-demo

# View logs
sudo journalctl -u connection-pool-demo -f
```

### Step 5: Setup Nginx Reverse Proxy (Optional)

Create `/etc/nginx/sites-available/connection-pool-demo`:

```nginx
server {
    listen 80;
    server_name api.yourdomain.com;

    location / {
        proxy_pass http://localhost:8080;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host $host;
        proxy_cache_bypass $http_upgrade;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

Enable and restart:

```bash
sudo ln -s /etc/nginx/sites-available/connection-pool-demo /etc/nginx/sites-enabled/
sudo nginx -t
sudo systemctl restart nginx
```

---

## Database Setup

### YugabyteDB Local

```bash
# Download
wget https://downloads.yugabyte.com/releases/2.19.2.0/yugabyte-2.19.2.0-b121-darwin-x86_64.tar.gz

# Extract
tar xvfz yugabyte-2.19.2.0-b121-darwin-x86_64.tar.gz

# Start
cd yugabyte-2.19.2.0/
./bin/yugabyted start

# Create database
./bin/ysqlsh -c "CREATE DATABASE demo_db;"

# Verify
./bin/ysqlsh -d demo_db -c "\dt"
```

### YugabyteDB Cloud

1. Sign up at [https://cloud.yugabyte.com](https://cloud.yugabyte.com)
2. Create a free cluster
3. Download SSL certificate (if using SSL)
4. Get connection string from dashboard
5. Update `application.properties` with connection details

### Connection String Format

```
# Without SSL
DB_HOST=hostname
DB_PORT=5433
DB_SSLMODE=disable

# With SSL
DB_HOST=hostname
DB_PORT=5433
DB_SSLMODE=require
# Also set SSL certificates if required
```

---

## Configuration

### Full Configuration Reference

```properties
# ===================================
# Server Configuration
# ===================================
SERVER_PORT=8080

# ===================================
# Database Configuration
# ===================================
DB_HOST=localhost
DB_PORT=5433
DB_NAME=demo_db
DB_USER=yugabyte
DB_PASSWORD=yugabyte
DB_SSLMODE=disable  # or require, verify-ca, verify-full

# ===================================
# Connection Pool Configuration
# ===================================
# Maximum number of open connections
DB_MAX_OPEN_CONNS=10

# Maximum number of idle connections
DB_MAX_IDLE_CONNS=5

# Maximum lifetime of a connection
# Recommended: 30m to 1h
DB_CONN_MAX_LIFETIME=30m

# Maximum idle time of a connection
# Recommended: 5m to 15m
DB_CONN_MAX_IDLE_TIME=10m

# ===================================
# External API Configuration
# ===================================
EXTERNAL_API_URL=https://jsonplaceholder.typicode.com/posts/1
EXTERNAL_DELAY_API_BASE_URL=https://postman-echo.com/delay
EXTERNAL_DELAY_API_DELAY_SECONDS=1

# ===================================
# Logging Configuration
# ===================================
LOG_LEVEL=info  # debug, info, warn, error
```

### Environment Variables

All configuration can be set via environment variables (they override file config):

```bash
export SERVER_PORT=8080
export DB_HOST=localhost
export DB_PORT=5433
export DB_NAME=demo_db
export DB_USER=yugabyte
export DB_PASSWORD=yugabyte
export DB_MAX_OPEN_CONNS=10
export DB_MAX_IDLE_CONNS=5
```

---

## Verification

### Basic Health Checks

```bash
# Application health
curl http://localhost:8080/api/products/health

# Monitoring health
curl http://localhost:8080/api/monitoring/health

# Root endpoint
curl http://localhost:8080/
```

### Connection Pool Check

```bash
# Quick status
curl http://localhost:8080/api/monitoring/hikari/status

# Should return something like:
# {"active":0,"idle":5,"total":5,"waiting":0,"max":10,"healthy":true}
```

### Create Test Product

```bash
curl -X POST http://localhost:8080/api/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test Product",
    "description": "Test Description",
    "price": 99.99,
    "stockQuantity": 10
  }'
```

### Full Test Suite

```bash
# Run all tests in api-requests.http
# Or manually:

# 1. Health checks
curl http://localhost:8080/api/products/health
curl http://localhost:8080/api/monitoring/health

# 2. Create product
curl -X POST http://localhost:8080/api/products \
  -H "Content-Type: application/json" \
  -d '{"name":"Test","description":"Test","price":99.99,"stockQuantity":10}'

# 3. Get all products
curl http://localhost:8080/api/products

# 4. Process product
curl -X POST http://localhost:8080/api/products/1/process

# 5. Check pool metrics
curl http://localhost:8080/api/monitoring/hikari/details
```

---

## Troubleshooting

### Connection Refused

**Problem**: `connection refused` error

**Solution**:
```bash
# Check if YugabyteDB is running
./bin/yugabyted status

# Check if port is accessible
telnet localhost 5433

# Check firewall
sudo ufw status

# Check if service is running (production)
sudo systemctl status connection-pool-demo
```

### Authentication Failed

**Problem**: `password authentication failed`

**Solution**:
- Verify credentials in configuration
- Check YugabyteDB user exists
- Reset password if needed:
```sql
ALTER USER yugabyte WITH PASSWORD 'newpassword';
```

### Port Already in Use

**Problem**: `bind: address already in use`

**Solution**:
```bash
# Find process using port 8080
lsof -i :8080
# or
netstat -tuln | grep 8080

# Kill the process
kill -9 <PID>

# Or change port
export SERVER_PORT=8081
```

### Module Errors

**Problem**: Go module errors

**Solution**:
```bash
go mod tidy
go mod download
go clean -modcache
```

### Database Migration Issues

**Problem**: Table creation errors

**Solution**:
```bash
# Connect to database
psql -h localhost -p 5433 -U yugabyte -d demo_db

# Drop tables (if needed)
DROP TABLE IF EXISTS products CASCADE;

# Let GORM recreate
# Restart the application
```

### High Memory Usage

**Problem**: Application using too much memory

**Solution**:
- Reduce `DB_MAX_OPEN_CONNS`
- Reduce `DB_MAX_IDLE_CONNS`
- Check for connection leaks
- Monitor with:
```bash
curl http://localhost:8080/api/monitoring/hikari/details
```

### Connection Pool Exhaustion

**Problem**: `waiting for connection` or high wait times

**Solution**:
- Increase `DB_MAX_OPEN_CONNS`
- Decrease `DB_CONN_MAX_IDLE_TIME`
- Check for slow queries
- Monitor:
```bash
curl http://localhost:8080/api/monitoring/hikari/status
```

---

## Next Steps

After successful setup:

1. **Read Documentation**: [README.md](README.md)
2. **Try API Requests**: [api-requests.http](api-requests.http)
3. **Quick Start**: [QUICKSTART.md](QUICKSTART.md)
4. **Compare with Java**: [COMPARISON.md](COMPARISON.md)

---

## Support

For issues or questions:
1. Check [README.md](README.md) and this guide
2. Review [PROJECT_SUMMARY.md](PROJECT_SUMMARY.md)
3. Check YugabyteDB logs: `./bin/yugabyted logs`
4. Check application logs: `journalctl -u connection-pool-demo -f`

---

## Quick Reference

```bash
# Development
make build          # Build application
make run            # Run application
make test           # Run tests
make clean          # Clean artifacts

# Docker
docker-compose up -d           # Start everything
docker-compose logs -f         # View logs
docker-compose down            # Stop everything

# Production
sudo systemctl start connection-pool-demo    # Start
sudo systemctl stop connection-pool-demo     # Stop
sudo systemctl restart connection-pool-demo  # Restart
sudo systemctl status connection-pool-demo   # Status
sudo journalctl -u connection-pool-demo -f   # Logs

# Database
./bin/yugabyted start      # Start YugabyteDB
./bin/yugabyted status     # Check status
./bin/yugabyted stop       # Stop YugabyteDB
./bin/ysqlsh              # Connect to DB
```

Happy coding! 🚀

