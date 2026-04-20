# common-configs

A reusable common library for Go microservices built with **Gin** and **GORM**. Provides shared configuration, logging, database/Redis management, observability, multi-transport communication, and cloud integrations.

## Features

- **Modular Architecture**: Clean separation of concerns with interface-based design
- **Multi-Transport Support**: HTTP REST (Gin), gRPC, SOAP, SSH, and SFTP protocols
- **Cloud Integration**: Google Cloud Platform services (Storage, Pub/Sub, Firebase, etc.)
- **Observability**: Built-in OpenTelemetry tracing and structured logging
- **Database Support**: GORM-based multi-database connection management
- **Configuration Management**: YAML-based configuration with environment variable expansion
- **Redis Integration**: Distributed locking and caching support
- **Standardized Responses**: Consistent response codes across HTTP, gRPC, and OpenTelemetry

## Architecture

```
├── app/                # Application initialization and orchestration
├── config/             # YAML-based configuration management
├── database/           # GORM database connection management
├── log/                # Structured logging with OpenTelemetry integration
├── transport/          # Multi-protocol communication layer
│   ├── grpcclient/    # gRPC client implementation
│   ├── grpcserver/    # gRPC server implementation
│   ├── restserver/    # REST server with Gin
│   ├── soap/          # SOAP client implementation
│   └── ssh/           # SSH and SFTP implementations
├── google/             # Google Cloud Platform integrations
├── redis/              # Redis client with distributed locking
├── otel/               # OpenTelemetry instrumentation
└── response/           # Standardized response codes
```

### Prerequisites

- Go 1.24.5 or higher
- Access to required cloud services (optional)
- Redis instance (optional)
- Database instances (optional)

### Dependencies

```shell
go get github.com/yourorg/common-configs
```

## Usage

### Basic Import

```go
import "github.com/yourorg/common-configs"
```

### Configuration

Create a YAML configuration file:

```yaml
# config.yaml
database:
  primary:
    driver: postgres
    host: ${DB_HOST:localhost}
    port: ${DB_PORT:5432}
    username: ${DB_USER:admin}
    password: ${DB_PASS:password}
    database: ${DB_NAME:myapp}

redis:
  primary:
    host: ${REDIS_HOST:localhost}
    port: ${REDIS_PORT:6379}
    password: ${REDIS_PASS:}

google:
  projectId: ${GCP_PROJECT_ID}
  storage:
    bucketName: ${GCS_BUCKET}
```

### Application Initialization

```go
package main

import (
    "context"
    "github.com/yourorg/common-configs/app"
    "github.com/yourorg/common-configs/config"
    "github.com/yourorg/common-configs/log"
)

func main() {
    ctx := context.Background()

    // Initialize configuration
    config.Init("config.yaml")

    // Initialize application services
    app.Init(ctx)

    // Start your application
    log.GetInstance().InfoContext(ctx, "Application started successfully")
}
```

## Development

### Using the Makefile

The project includes a comprehensive Makefile for development tasks:

```shell
# Show all available commands
make help

# Install dependencies
make deps

# Format code
make fmt

# Run go vet
make vet

# Build the module
make build

# Run linter
make lint

# Run linter with auto-fix
make lint-fix

# Run tests
make test

# Run all checks (fmt, vet, lint, test)
make check

# Run CI pipeline
make ci

# Clean build artifacts
make clean
```

### Testing

```shell
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run tests for a specific package
go test ./config/...

# Run a specific test
go test -run TestConfigInit ./config

# Run tests with verbose output
go test -v ./...
```

### Code Quality

This project maintains high code quality standards with golangci-lint:

```shell
# Run linter (should show 0 issues)
make lint

# Fix linting issues automatically where possible
make lint-fix

# Run linter with verbose output
make lint-verbose

# Install golangci-lint if not present
make lint-install
```

### Pre-commit Checklist

Before committing code, ensure:

1. `make fmt` - Code is properly formatted
2. `make vet` - No vet warnings
3. `make lint` - Zero linting issues
4. `make test` - All tests pass
5. `make build` - Code compiles successfully

## Key Components

### Configuration Management

```go
import "github.com/yourorg/common-configs/config"

// Initialize configuration
config.Init("config.yaml")

// Access configuration values
dbHost := config.GetString("database.primary.host")
dbPort := config.GetInt("database.primary.port")
```

### Logging

```go
import "github.com/yourorg/common-configs/log"

// Get logger instance
logger := log.GetInstance()

// Context-aware logging with trace propagation
logger.InfoContext(ctx, "Operation completed", log.Any("result", data))
logger.ErrorContext(ctx, "Operation failed", log.Any("error", err))
```

### Database

```go
import "github.com/yourorg/common-configs/database"

// Get database manager
dbManager := database.GetInstance()

// Get specific database connection
db := dbManager.GetDatabase("primary")

// Use with GORM
var users []User
db.Find(&users)
```

### REST Server

```go
import "github.com/yourorg/common-configs/transport/restserver"

// Create REST server with built-in middleware
server := restserver.NewServer()

// Add routes
server.GET("/health", healthHandler)
server.POST("/api/v1/users", createUserHandler)

// Start server
server.Start(":8080")
```

### gRPC Server

```go
import "github.com/yourorg/common-configs/transport/grpcserver"

// Create gRPC server with interceptors
server := grpcserver.NewServer()

// Register services
pb.RegisterUserServiceServer(server.GetServer(), &userService{})

// Start server
server.Start(":9090")
```

## Best Practices

1. **Always use context**: Pass `context.Context` through all function calls for proper trace propagation
2. **Configuration keys**: Use dot notation for nested configuration access
3. **Error handling**: Use standardized response codes from the `response` package
4. **Interface-based design**: Define interfaces for testability and modularity
5. **Singleton pattern**: Access core services via `GetInstance()` methods
6. **Initialization order**: Initialize services in the correct order (config → google → log → database/redis → transport)

## Contributing

1. Follow existing code style and patterns
2. Ensure all tests pass and linting shows 0 issues
3. Add appropriate tests for new functionality
4. Update documentation as needed
5. Use meaningful commit messages
6. Maintain interface compatibility

## Monitoring and Observability

The library includes comprehensive observability features:

- **OpenTelemetry Tracing**: Automatic trace propagation across all components
- **Structured Logging**: JSON-formatted logs with contextual information
- **Request/Response Logging**: Built-in middleware for transport layers
- **Health Checks**: Standard health check endpoints
- **Metrics**: Integration points for custom metrics
