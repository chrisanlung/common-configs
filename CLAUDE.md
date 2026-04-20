# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Repository Overview

This is a Go common library (`common-configs`) that provides shared functionality for microservices built with Go, Gin, and Gorm. It follows a modular architecture with comprehensive support for cloud services, observability, and multiple transport protocols.

## Common Commands

### Testing
```bash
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

### Development
```bash
# Download dependencies
go mod download

# Tidy dependencies
go mod tidy

# Build the module (verify compilation)
go build ./...

# Format code
go fmt ./...

# Run go vet
go vet ./...
```

### Using the Makefile
The project includes a Makefile for common tasks:
```bash
# Show all available commands
make help

# Download dependencies
make deps

# Format code
make fmt

# Run go vet
make vet

# Build the module
make build

# Run all checks (fmt, vet, lint, test)
make check

# Run CI pipeline
make ci

# Clean build artifacts
make clean
```

### Linting
The project uses golangci-lint with a comprehensive configuration. Use the Makefile for common linting tasks:
```bash
# Run linter
make lint

# Run linter with auto-fix
make lint-fix

# Run linter with verbose output
make lint-verbose

# Install golangci-lint if not present
make lint-install
```

Or use golangci-lint directly:
```bash
# Run with default configuration
golangci-lint run

# Run with auto-fix
golangci-lint run --fix

# Run on specific directories
golangci-lint run ./transport/...

# Run specific linters
golangci-lint run --enable-only gofmt,govet
```

## Architecture Overview

### Module Organization
The library is organized into functional modules:
- **app**: Application initialization and orchestration
- **config**: YAML-based configuration management with environment variable expansion
- **database**: GORM-based database connection management supporting multiple databases
- **log**: Structured logging with OpenTelemetry integration and GCP formatter support
- **transport**: Multi-protocol communication (REST/Gin, gRPC, SOAP, SSH, SFTP)
- **google**: Google Cloud Platform services integration (Storage, Pub/Sub, Firebase, etc.)
- **redis**: Redis client with distributed locking support
- **otel**: OpenTelemetry instrumentation for distributed tracing
- **response**: Standardized response codes across HTTP, gRPC, and OpenTelemetry

### Key Patterns

1. **Singleton Pattern**: Core services (Config, Database, Logger) use singleton instances accessed via `GetInstance()` methods.

2. **Interface-Based Design**: All major components define interfaces (e.g., `IManager`, `Config`, `Logger`) for testability.

3. **Context Propagation**: Consistent use of `context.Context` for trace/span propagation and request metadata.

4. **Initialization Chain**: The `app` package orchestrates initialization of all services in the correct order.

### Configuration Structure
Configuration uses YAML with dot notation access:
```yaml
database:
  db1:
    driver: postgres
    host: localhost
    username: user
    password: pass
```
Access: `config.GetString("database.db1.username")`

### Logging Integration
All logging is context-aware with automatic trace/span injection:
```go
log.GetInstance().InfoContext(ctx, "message", log.Any("key", value))
```

### Transport Middleware Stack
REST server includes middleware for:
- Trace parent extraction
- OpenTelemetry instrumentation
- Request/response logging
- CORS handling
- Authentication context

### Testing Approach
- Mock implementations in `mocks/` directory
- Suite-based testing with testify
- Interface-based mocking for all major components

## Important Considerations

1. **Always use context**: Pass `context.Context` through all function calls for proper trace propagation.

2. **Configuration keys**: Check existing configuration patterns before adding new keys.

3. **Error handling**: Use the standardized response codes from the `response` package.

4. **Mock generation**: Mocks are pre-generated. If you modify interfaces, regenerate mocks.

5. **Module path**: use `github.com/yourorg/common-configs` — update to your actual module path if you fork this library.

6. **Initialization order**: Services must be initialized in the correct order (config → google → log → database/redis → transport).

7. **Multi-database support**: The database manager supports multiple connections - use connection IDs when accessing databases.

8. **Observability**: All transport layers have built-in OpenTelemetry instrumentation - ensure trace context is propagated.
