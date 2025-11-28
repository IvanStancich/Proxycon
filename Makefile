# Proxycon Makefile
# Build automation for the Proxycon proxy server
#
# Usage:
#   make              - Build for current platform
#   make build-all    - Cross-compile for all platforms
#   make test         - Run unit tests
#   make help         - Show all available targets
#
# Version is automatically derived from git tags. Override with:
#   make VERSION=1.0.0 build

# =============================================================================
# Configuration
# =============================================================================

# Binary name
BINARY_NAME := proxycon

# Build directory
BUILD_DIR := build

# Go parameters
GOCMD := go
GOBUILD := $(GOCMD) build
GOTEST := $(GOCMD) test
GOGET := $(GOCMD) get
GOMOD := $(GOCMD) mod
GOFMT := $(GOCMD) fmt
GOVET := $(GOCMD) vet

# Version information (can be overridden: make VERSION=1.0.0)
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
DATE := $(shell date -u '+%Y-%m-%dT%H:%M:%SZ')

# Linker flags for version injection and binary optimization
# -s: Omit symbol table and debug info
# -w: Omit DWARF symbol table
LDFLAGS := -ldflags "-s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.date=$(DATE)"

# Main entry point
MAIN := ./cmd/proxycon

# Platforms for cross-compilation
# Format: GOOS/GOARCH
PLATFORMS := \
	darwin/amd64 \
	darwin/arm64 \
	linux/amd64 \
	linux/arm64 \
	windows/amd64

# Test flags
TEST_FLAGS := -v -race
COVERAGE_FLAGS := -coverprofile=$(BUILD_DIR)/coverage.out -covermode=atomic

# =============================================================================
# Phony Targets
# =============================================================================

.PHONY: all build build-all build-darwin-arm64 build-darwin-amd64 \
        build-linux-amd64 build-linux-arm64 build-windows-amd64 \
        test test-unit test-integration test-coverage test-short \
        clean clean-all install install-local uninstall \
        lint lint-fix fmt vet check \
        deps deps-update verify \
        version info help

# Default target
all: build

# =============================================================================
# Build Targets
# =============================================================================

## build: Build for the current platform
build:
	@echo "Building $(BINARY_NAME) $(VERSION) for current platform..."
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN)
	@echo "Built: $(BUILD_DIR)/$(BINARY_NAME)"

## build-all: Cross-compile for all supported platforms
build-all: clean
	@echo "Building $(BINARY_NAME) $(VERSION) for all platforms..."
	@mkdir -p $(BUILD_DIR)
	@for platform in $(PLATFORMS); do \
		GOOS=$$(echo $$platform | cut -d'/' -f1); \
		GOARCH=$$(echo $$platform | cut -d'/' -f2); \
		output=$(BUILD_DIR)/$(BINARY_NAME)-$$GOOS-$$GOARCH; \
		if [ "$$GOOS" = "windows" ]; then \
			output=$$output.exe; \
		fi; \
		echo "Building $$output..."; \
		CGO_ENABLED=0 GOOS=$$GOOS GOARCH=$$GOARCH $(GOBUILD) $(LDFLAGS) -o $$output $(MAIN); \
	done
	@echo "All builds complete!"
	@ls -lh $(BUILD_DIR)/

## build-darwin-arm64: Build for macOS Apple Silicon
build-darwin-arm64:
	@echo "Building $(BINARY_NAME) for darwin/arm64..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 $(MAIN)

## build-darwin-amd64: Build for macOS Intel
build-darwin-amd64:
	@echo "Building $(BINARY_NAME) for darwin/amd64..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 $(MAIN)

## build-linux-amd64: Build for Linux x86_64
build-linux-amd64:
	@echo "Building $(BINARY_NAME) for linux/amd64..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 $(MAIN)

## build-linux-arm64: Build for Linux ARM64
build-linux-arm64:
	@echo "Building $(BINARY_NAME) for linux/arm64..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-arm64 $(MAIN)

## build-windows-amd64: Build for Windows x86_64
build-windows-amd64:
	@echo "Building $(BINARY_NAME) for windows/amd64..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe $(MAIN)

# =============================================================================
# Test Targets
# =============================================================================

## test: Run all unit tests with race detection
test: test-unit

## test-unit: Run unit tests
test-unit:
	@echo "Running unit tests..."
	$(GOTEST) $(TEST_FLAGS) -cover ./...

## test-short: Run tests in short mode (skip slow tests)
test-short:
	@echo "Running short tests..."
	$(GOTEST) $(TEST_FLAGS) -short ./...

## test-integration: Run integration tests (requires PROXYCON_INTEGRATION_TESTS=1)
test-integration:
	@echo "Running integration tests..."
	PROXYCON_INTEGRATION_TESTS=1 $(GOTEST) $(TEST_FLAGS) ./test/integration/...

## test-coverage: Run tests with coverage report
test-coverage:
	@echo "Running tests with coverage..."
	@mkdir -p $(BUILD_DIR)
	$(GOTEST) $(TEST_FLAGS) $(COVERAGE_FLAGS) ./...
	$(GOCMD) tool cover -html=$(BUILD_DIR)/coverage.out -o $(BUILD_DIR)/coverage.html
	@echo "Coverage report: $(BUILD_DIR)/coverage.html"
	@$(GOCMD) tool cover -func=$(BUILD_DIR)/coverage.out | tail -1

# =============================================================================
# Clean Targets
# =============================================================================

## clean: Remove build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf $(BUILD_DIR)
	@rm -f $(BINARY_NAME)
	@echo "Clean complete!"

## clean-all: Remove build artifacts and cached test results
clean-all: clean
	@echo "Cleaning test cache..."
	$(GOCMD) clean -testcache
	@echo "Clean all complete!"

# =============================================================================
# Install Targets
# =============================================================================

## install: Install to GOPATH/bin
install:
	@echo "Installing $(BINARY_NAME) to GOPATH/bin..."
	$(GOBUILD) $(LDFLAGS) -o $(GOPATH)/bin/$(BINARY_NAME) $(MAIN)
	@echo "Installed: $(GOPATH)/bin/$(BINARY_NAME)"

## install-local: Install to /usr/local/bin (requires sudo)
install-local: build
	@echo "Installing $(BINARY_NAME) to /usr/local/bin..."
	@sudo cp $(BUILD_DIR)/$(BINARY_NAME) /usr/local/bin/$(BINARY_NAME)
	@echo "Installed: /usr/local/bin/$(BINARY_NAME)"

## uninstall: Remove from GOPATH/bin
uninstall:
	@echo "Uninstalling $(BINARY_NAME)..."
	@rm -f $(GOPATH)/bin/$(BINARY_NAME)
	@echo "Uninstalled!"

# =============================================================================
# Code Quality Targets
# =============================================================================

## lint: Run golangci-lint
lint:
	@echo "Running linter..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run ./...; \
	else \
		echo "golangci-lint not installed."; \
		echo "Install with: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"; \
		exit 1; \
	fi

## lint-fix: Run golangci-lint with auto-fix
lint-fix:
	@echo "Running linter with auto-fix..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run --fix ./...; \
	else \
		echo "golangci-lint not installed."; \
		echo "Install with: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"; \
		exit 1; \
	fi

## fmt: Format Go code
fmt:
	@echo "Formatting code..."
	$(GOFMT) ./...
	@echo "Formatting complete!"

## vet: Run go vet
vet:
	@echo "Running go vet..."
	$(GOVET) ./...

## check: Run all code quality checks (fmt, vet, lint, test)
check: fmt vet lint test
	@echo "All checks passed!"

# =============================================================================
# Dependency Targets
# =============================================================================

## deps: Download and tidy dependencies
deps:
	@echo "Downloading dependencies..."
	$(GOMOD) download
	$(GOMOD) tidy
	@echo "Dependencies ready!"

## deps-update: Update all dependencies to latest versions
deps-update:
	@echo "Updating dependencies..."
	$(GOCMD) get -u ./...
	$(GOMOD) tidy
	@echo "Dependencies updated!"

## verify: Verify dependencies have not been modified
verify:
	@echo "Verifying dependencies..."
	$(GOMOD) verify
	@echo "Dependencies verified!"

# =============================================================================
# Release Targets
# =============================================================================

## release-dry-run: Test goreleaser configuration without publishing
release-dry-run:
	@echo "Running goreleaser in dry-run mode..."
	@if command -v goreleaser >/dev/null 2>&1; then \
		goreleaser release --snapshot --clean --skip=publish; \
	else \
		echo "goreleaser not installed."; \
		echo "Install with: go install github.com/goreleaser/goreleaser@latest"; \
		exit 1; \
	fi

## release: Create a release using goreleaser (requires GITHUB_TOKEN)
release:
	@echo "Creating release..."
	@if command -v goreleaser >/dev/null 2>&1; then \
		goreleaser release --clean; \
	else \
		echo "goreleaser not installed."; \
		echo "Install with: go install github.com/goreleaser/goreleaser@latest"; \
		exit 1; \
	fi

# =============================================================================
# Information Targets
# =============================================================================

## version: Show version information
version:
	@echo "Version: $(VERSION)"
	@echo "Commit:  $(COMMIT)"
	@echo "Date:    $(DATE)"

## info: Show build configuration
info:
	@echo "Proxycon Build Configuration"
	@echo "============================"
	@echo "Binary:     $(BINARY_NAME)"
	@echo "Version:    $(VERSION)"
	@echo "Commit:     $(COMMIT)"
	@echo "Build Date: $(DATE)"
	@echo "Go Version: $(shell $(GOCMD) version)"
	@echo "Platforms:  $(PLATFORMS)"
	@echo "Build Dir:  $(BUILD_DIR)"
	@echo "Main:       $(MAIN)"

## help: Show this help message
help:
	@echo "Proxycon Build System"
	@echo ""
	@echo "Usage: make [target]"
	@echo ""
	@echo "Build Targets:"
	@grep -E '^## build' $(MAKEFILE_LIST) | sed 's/## /  /' | column -t -s ':'
	@echo ""
	@echo "Test Targets:"
	@grep -E '^## test' $(MAKEFILE_LIST) | sed 's/## /  /' | column -t -s ':'
	@echo ""
	@echo "Clean Targets:"
	@grep -E '^## clean' $(MAKEFILE_LIST) | sed 's/## /  /' | column -t -s ':'
	@echo ""
	@echo "Install Targets:"
	@grep -E '^## (install|uninstall)' $(MAKEFILE_LIST) | sed 's/## /  /' | column -t -s ':'
	@echo ""
	@echo "Code Quality Targets:"
	@grep -E '^## (lint|fmt|vet|check)' $(MAKEFILE_LIST) | sed 's/## /  /' | column -t -s ':'
	@echo ""
	@echo "Dependency Targets:"
	@grep -E '^## (deps|verify)' $(MAKEFILE_LIST) | sed 's/## /  /' | column -t -s ':'
	@echo ""
	@echo "Release Targets:"
	@grep -E '^## release' $(MAKEFILE_LIST) | sed 's/## /  /' | column -t -s ':'
	@echo ""
	@echo "Information Targets:"
	@grep -E '^## (version|info|help)' $(MAKEFILE_LIST) | sed 's/## /  /' | column -t -s ':'
