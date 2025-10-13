# GopiRest API

[![Go Version](https://img.shields.io/badge/go-1.24.3-blue.svg)](https://golang.org)
[![License](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)
[![Docker](https://img.shields.io/badge/docker-ready-blue.svg)](Dockerfile)

A modern REST API built with Go and Gin that connects to MongoDB, following Go best practices and clean architecture principles.

## 📋 API Endpoints

### Posts
- `POST /api/v1/posts` - Create a new post
- `GET /api/v1/posts` - Get all posts (with pagination)
- `GET /api/v1/posts?published=true` - Get only published posts
- `GET /api/v1/posts/:id` - Get a specific post
- `PUT /api/v1/posts/:id` - Update a post
- `DELETE /api/v1/posts/:id` - Delete a post

### Authors
- `GET /api/v1/authors/:author/posts` - Get posts by author

### System
- `GET /health` - Health check endpoint

## 🏗️ Project Structure

```
gopirest/
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── internal/
│   ├── config/                  # Configuration management
│   │   ├── config.go           # Config struct and loading logic
│   │   ├── default.json        # Default embedded configuration
│   │   └── local.json          # Local development configuration
│   ├── database/               # Database connection management
│   │   ├── mongodb.go          # MongoDB connection and utilities
│   │   └── mongodb_test.go     # Database tests
│   ├── handler/                # HTTP handlers (controllers)
│   │   └── post.go             # Post-related HTTP handlers
│   ├── model/                  # Data models and DTOs
│   │   └── post.go             # Post model and request/response types
│   ├── repository/             # Data access layer
│   │   └── post.go             # Post repository interface and implementation
│   └── service/                # Business logic layer
│       └── post.go             # Post service implementation
├── examples/                   # Usage examples
│   └── config_example.go       # Configuration system example
├── scripts/                    # Utility scripts
│   └── test_mongodb.sh         # MongoDB integration test script
├── docker-compose.yml          # Local development setup
├── Dockerfile                  # Production container
├── Makefile                   # Development commands
└── README.md                  # This file
```

## 🛠️ Quick Start

### Prerequisites

- Go 1.24.3 or later
- Docker and Docker Compose
- Make (optional, for using Makefile commands)

### Local Development Setup

1. **Clone the repository:**
   ```bash
   git clone https://github.com/senonide/gopirest.git
   cd gopirest
   ```

2. **Start MongoDB and services:**
   ```bash
   make dev-start
   # Or manually: docker compose up -d
   ```

3. **Run the application:**
   ```bash
   make run
   # Or manually: go run cmd/server/main.go
   ```

The API will be available at `http://localhost:8080`

### Using Docker Compose (Full Stack)

```bash
# Start all services (API + MongoDB + Mongo Express)
docker compose up -d

# View logs
docker compose logs -f api

# Stop all services
docker compose down
```

## ⚙️ Configuration

The application uses an embedded configuration system that supports multiple environments:

### Embedded Configuration
- **Default**: Production-ready configuration embedded in the binary
- **Local**: Development configuration with debug mode enabled
- **External**: Override with external `config.json` file

### Environment Variables
- `GO_ENV`: Set to `local` or `development` for development configuration

### Configuration Structure
```json
{
    "server": {
        "port": 8080,
        "host": "localhost",
        "mode": "release"
    },
    "database": {
        "name": "gopirest",
        "user": "gopirest_user",
        "password": "gopirest_password",
        "host": "localhost:27017",
        "timeout": 10
    },
    "logging": {
        "level": "info",
        "format": "json"
    }
}
```

## 🐳 Database Access

When using Docker Compose:

- **MongoDB**: `mongodb://gopirest_user:gopirest_password@localhost:27017/gopirest`
- **Admin Access**: `mongodb://admin:password123@localhost:27017/`
- **Web UI (Mongo Express)**: http://localhost:8081

## 📦 Building and Deployment

### Development Build
```bash
make build
# Creates: build/gopirest
```

### Docker Build
```bash
make docker-build
# Creates: gopirest:latest
```

### Production Deployment
```bash
# Build optimized binary
go build -ldflags="-s -w" -o gopirest ./cmd/server/main.go

# Run with production config
./gopirest
```

## 🧪 Testing

### Run All Tests
```bash
make test
# Or: go test ./...
```

### Integration Tests
```bash
# Test MongoDB setup and API functionality
./scripts/test_mongodb.sh
```

### Manual API Testing
```bash
# Create a post
curl -X POST http://localhost:8080/api/v1/posts \
  -H "Content-Type: application/json" \
  -d '{"title":"Hello World","content":"My first post","author":"John Doe","published":true}'

# Get all posts
curl http://localhost:8080/api/v1/posts

# Get a specific post (replace ID)
curl http://localhost:8080/api/v1/posts/507f1f77bcf86cd799439011

# Health check
curl http://localhost:8080/health
```

## 🔍 Development Commands

The project includes a comprehensive Makefile:

```bash
make help          # Show all available commands
make dev-setup     # Setup development environment
make dev-start     # Start MongoDB with Docker Compose
make dev-stop      # Stop development services
make run           # Run the application
make build         # Build production binary
make test          # Run tests
make lint          # Run linter
make clean         # Clean build artifacts
```

## 📊 API Examples

### Create Post
```bash
curl -X POST http://localhost:8080/api/v1/posts \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Getting Started with GopiRest",
    "content": "This is a comprehensive guide to using the GopiRest API...",
    "author": "Jane Developer",
    "tags": ["go", "api", "mongodb"],
    "published": true
  }'
```

### Get Posts with Pagination
```bash
curl "http://localhost:8080/api/v1/posts?page=1&limit=10&published=true"
```

### Update Post
```bash
curl -X PUT http://localhost:8080/api/v1/posts/507f1f77bcf86cd799439011 \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Updated Title",
    "published": true
  }'
```

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

### Debug Mode
Set environment variable for debug logging:
```bash
GO_ENV=local go run cmd/server/main.go
```
