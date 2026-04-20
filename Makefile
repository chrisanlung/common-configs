.PHONY: help
help: ## Display this help message
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

.PHONY: deps
deps: ## Download dependencies
	go mod download
	go mod tidy

.PHONY: fmt
fmt: ## Format code
	go fmt ./...
	gofmt -s -w .

.PHONY: vet
vet: ## Run go vet
	go vet ./...

.PHONY: test
test: ## Run tests
	go test ./...

.PHONY: test-verbose
test-verbose: ## Run tests with verbose output
	go test -v ./...

.PHONY: test-coverage
test-coverage: ## Run tests with coverage
	go test -cover ./...

.PHONY: test-coverage-html
test-coverage-html: ## Run tests with coverage and generate HTML report
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

.PHONY: lint-install
lint-install: ## Install golangci-lint
	@which golangci-lint > /dev/null 2>&1 || (echo "Installing golangci-lint..." && go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)

.PHONY: lint
lint: lint-install ## Run golangci-lint
	golangci-lint run

.PHONY: lint-fix
lint-fix: lint-install ## Run golangci-lint with auto-fix
	golangci-lint run --fix

.PHONY: lint-verbose
lint-verbose: lint-install ## Run golangci-lint with verbose output
	golangci-lint run -v

.PHONY: build
build: ## Build the module (verify compilation)
	go build ./...

.PHONY: check
check: fmt vet lint test ## Run all checks (fmt, vet, lint, test)

.PHONY: ci
ci: deps check ## Run CI pipeline (deps, checks)

.PHONY: clean
clean: ## Clean build artifacts
	rm -f coverage.out coverage.html
	go clean -cache -testcache

.PHONY: generate
generate: ## Run go generate
	go generate ./...

.PHONY: mock
mock: ## Generate mocks (if mockery is installed)
	@which mockery > /dev/null 2>&1 && mockery --all --dir . --output mocks || echo "Mockery not installed, skipping mock generation"