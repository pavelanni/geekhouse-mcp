# Makefile for Geekhouse IoT MCP Server

# Binary name
BINARY_NAME=geekhouse-mcp

# Build directory
BUILD_DIR=build

# Version information
VERSION?=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT?=$(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_DATE?=$(shell date -u '+%Y-%m-%d_%H:%M:%S_UTC')

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

# Linker flags to inject version information
LDFLAGS=-ldflags "\
	-X 'main.Version=$(VERSION)' \
	-X 'main.Commit=$(COMMIT)' \
	-X 'main.BuildDate=$(BUILD_DATE)'"

.PHONY: all build clean test deps help version

# Default target
all: clean deps build

# Build the binary
build:
	@echo "Building $(BINARY_NAME) version $(VERSION)..."
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/server
	@echo "Build complete: $(BUILD_DIR)/$(BINARY_NAME)"

# Build without version info (for development)
build-dev:
	@echo "Building $(BINARY_NAME) (development mode)..."
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/server
	@echo "Build complete: $(BUILD_DIR)/$(BINARY_NAME)"

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)
	$(GOCLEAN)
	@echo "Clean complete"

# Run tests
test:
	@echo "Running tests..."
	$(GOTEST) -v ./...

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	$(GOMOD) download
	$(GOMOD) tidy

# Install the binary to $GOPATH/bin
install: build
	@echo "Installing $(BINARY_NAME)..."
	@cp $(BUILD_DIR)/$(BINARY_NAME) $(GOPATH)/bin/$(BINARY_NAME)
	@echo "Installed to $(GOPATH)/bin/$(BINARY_NAME)"

# Show version information that will be embedded
version:
	@echo "Version:    $(VERSION)"
	@echo "Commit:     $(COMMIT)"
	@echo "Build Date: $(BUILD_DATE)"

# Run the server (development mode)
run:
	@echo "Running $(BINARY_NAME)..."
	$(GOCMD) run ./cmd/server --config config.yaml

# Help target
help:
	@echo "Geekhouse IoT MCP Server - Makefile targets:"
	@echo ""
	@echo "  make build      - Build the binary with version info"
	@echo "  make build-dev  - Build the binary without version info"
	@echo "  make clean      - Remove build artifacts"
	@echo "  make test       - Run tests"
	@echo "  make deps       - Download and tidy dependencies"
	@echo "  make install    - Install binary to GOPATH/bin"
	@echo "  make version    - Show version information"
	@echo "  make run        - Run the server in development mode"
	@echo "  make all        - Clean, download deps, and build"
	@echo "  make help       - Show this help message"
