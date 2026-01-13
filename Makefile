.PHONY: build build-all test clean rebuild fmt vet lint check run install uninstall help

# Project configuration
BINARY_NAME=smoencrypt
BUILD_DIR=bin
GOOS=$(shell go env GOOS)
GOARCH=$(shell go env GOARCH)
CURRENT_PLATFORM=$(GOOS)-$(GOARCH)

# Default target
all: build

# Build for current platform (creates binary at project root for convenience)
build: go.sum
	@echo "Building $(BINARY_NAME) for $(CURRENT_PLATFORM)..."
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(BINARY_NAME)-$(CURRENT_PLATFORM) ./cmd/$(BINARY_NAME)
	@ln -sf $(BUILD_DIR)/$(BINARY_NAME)-$(CURRENT_PLATFORM) ./$(BINARY_NAME)
	@echo "Built: ./$(BINARY_NAME)"

# Build for all platforms
build-all: go.sum
	@echo "Building $(BINARY_NAME) for all platforms..."
	@mkdir -p $(BUILD_DIR)
	@GOOS=linux GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 ./cmd/$(BINARY_NAME)
	@echo "Built: $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64"
	@GOOS=darwin GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 ./cmd/$(BINARY_NAME)
	@echo "Built: $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64"
	@GOOS=darwin GOARCH=arm64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 ./cmd/$(BINARY_NAME)
	@echo "Built: $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64"

# Download dependencies
go.sum: go.mod
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy
	@touch go.sum

# Rebuild from scratch
rebuild: clean build

# Run tests
test:
	@echo "Running tests..."
	@go test -v ./...

# Format code
fmt:
	@echo "Formatting code..."
	@go fmt ./...

# Run go vet
vet:
	@echo "Running go vet..."
	@go vet ./...

# Run linter
lint:
	@if command -v golangci-lint >/dev/null 2>&1; then \
		echo "Running golangci-lint..."; \
		golangci-lint run ./...; \
	else \
		echo "golangci-lint not found, running go vet..."; \
		$(MAKE) vet; \
	fi

# Run all checks
check: fmt vet lint test
	@echo "All checks passed!"

# Run the application
run: build
	@./$(BINARY_NAME) $(ARGS)

# Install to system
install: build
	@echo "Installing $(BINARY_NAME) to /usr/local/bin..."
	@sudo cp $(BUILD_DIR)/$(BINARY_NAME)-$(CURRENT_PLATFORM) /usr/local/bin/$(BINARY_NAME)
	@echo "Installed!"

# Uninstall from system
uninstall:
	@echo "Uninstalling $(BINARY_NAME)..."
	@sudo rm -f /usr/local/bin/$(BINARY_NAME)
	@echo "Uninstalled!"

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)
	@rm -f ./$(BINARY_NAME)
	@echo "Clean!"

# Help
help:
	@echo "Available targets:"
	@echo "  build      - Build binary for current platform"
	@echo "  build-all  - Build for all platforms (linux, darwin)"
	@echo "  test       - Run tests"
	@echo "  clean      - Remove build artifacts"
	@echo "  rebuild    - Clean and build"
	@echo "  fmt        - Format code"
	@echo "  vet        - Run go vet"
	@echo "  lint       - Run linter"
	@echo "  check      - Run all checks (fmt, vet, lint, test)"
	@echo "  run        - Build and run (use ARGS='...' for arguments)"
	@echo "  install    - Install to /usr/local/bin"
	@echo "  uninstall  - Remove from /usr/local/bin"
	@echo "  help       - Show this help"
