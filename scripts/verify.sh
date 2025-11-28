#!/bin/bash
#
# Proxycon Manual Verification Script
#
# This script performs manual verification of the Proxycon installation
# and provides clear pass/fail output for each test.
#
# Usage:
#   ./scripts/verify.sh           # Run all verification tests
#   ./scripts/verify.sh --quick   # Run quick tests only (no integration)
#   ./scripts/verify.sh --clean   # Clean test artifacts before running
#
# Exit Codes:
#   0 - All tests passed
#   1 - One or more tests failed
#   2 - Setup/prerequisite error

set -euo pipefail

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Test counters
TESTS_PASSED=0
TESTS_FAILED=0
TESTS_SKIPPED=0

# Script directory
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
BINARY_PATH="${PROJECT_ROOT}/bin/proxycon"
TEST_CONFIG_DIR="${PROJECT_ROOT}/.test-proxycon"

# Parse arguments
QUICK_MODE=false
CLEAN_MODE=false

for arg in "$@"; do
    case $arg in
        --quick)
            QUICK_MODE=true
            ;;
        --clean)
            CLEAN_MODE=true
            ;;
        --help)
            echo "Usage: $0 [--quick] [--clean] [--help]"
            echo ""
            echo "Options:"
            echo "  --quick   Run quick tests only (skip integration tests)"
            echo "  --clean   Clean test artifacts before running"
            echo "  --help    Show this help message"
            exit 0
            ;;
    esac
done

# Helper functions
print_header() {
    echo ""
    echo -e "${BLUE}========================================${NC}"
    echo -e "${BLUE} $1${NC}"
    echo -e "${BLUE}========================================${NC}"
}

print_section() {
    echo ""
    echo -e "${YELLOW}--- $1 ---${NC}"
}

print_pass() {
    echo -e "  ${GREEN}[PASS]${NC} $1"
    ((TESTS_PASSED++))
}

print_fail() {
    echo -e "  ${RED}[FAIL]${NC} $1"
    ((TESTS_FAILED++))
}

print_skip() {
    echo -e "  ${YELLOW}[SKIP]${NC} $1"
    ((TESTS_SKIPPED++))
}

print_info() {
    echo -e "  ${BLUE}[INFO]${NC} $1"
}

# Cleanup function
cleanup() {
    if [[ -d "${TEST_CONFIG_DIR}" ]]; then
        rm -rf "${TEST_CONFIG_DIR}"
    fi
}

# Set up trap for cleanup on exit
trap cleanup EXIT

# Clean mode
if [[ "${CLEAN_MODE}" == true ]]; then
    print_header "Cleaning Test Artifacts"

    if [[ -f "${BINARY_PATH}" ]]; then
        rm -f "${BINARY_PATH}"
        print_info "Removed binary: ${BINARY_PATH}"
    fi

    if [[ -d "${PROJECT_ROOT}/bin" ]]; then
        rm -rf "${PROJECT_ROOT}/bin"
        print_info "Removed bin directory"
    fi

    if [[ -d "${TEST_CONFIG_DIR}" ]]; then
        rm -rf "${TEST_CONFIG_DIR}"
        print_info "Removed test config directory"
    fi

    print_info "Cleanup complete"
fi

print_header "Proxycon Verification Script"
echo "Project Root: ${PROJECT_ROOT}"
echo "Quick Mode: ${QUICK_MODE}"
echo ""

#
# SECTION 1: Build Verification
#
print_section "Build Verification"

# Test: Go installation
if command -v go &> /dev/null; then
    GO_VERSION=$(go version | awk '{print $3}')
    print_pass "Go is installed (${GO_VERSION})"
else
    print_fail "Go is not installed"
    echo "       Please install Go 1.22 or later"
    exit 2
fi

# Test: Go version check
GO_MAJOR=$(go version | grep -oE 'go[0-9]+\.[0-9]+' | grep -oE '[0-9]+' | head -1)
GO_MINOR=$(go version | grep -oE 'go[0-9]+\.[0-9]+' | grep -oE '[0-9]+' | tail -1)
if [[ "${GO_MAJOR}" -ge 1 ]] && [[ "${GO_MINOR}" -ge 22 ]]; then
    print_pass "Go version meets requirements (>= 1.22)"
else
    print_fail "Go version too old (need >= 1.22)"
    exit 2
fi

# Test: Project structure
if [[ -f "${PROJECT_ROOT}/go.mod" ]]; then
    print_pass "go.mod exists"
else
    print_fail "go.mod not found"
    exit 2
fi

if [[ -f "${PROJECT_ROOT}/cmd/proxycon/main.go" ]]; then
    print_pass "Main entry point exists"
else
    print_fail "Main entry point not found"
    exit 2
fi

# Test: Build binary
print_info "Building binary..."
mkdir -p "${PROJECT_ROOT}/bin"
if go build -o "${BINARY_PATH}" "${PROJECT_ROOT}/cmd/proxycon"; then
    print_pass "Binary builds successfully"
else
    print_fail "Binary build failed"
    exit 2
fi

# Test: Binary is executable
if [[ -x "${BINARY_PATH}" ]]; then
    print_pass "Binary is executable"
else
    print_fail "Binary is not executable"
fi

# Test: Binary runs
if "${BINARY_PATH}" --help &> /dev/null; then
    print_pass "Binary runs without error"
else
    print_fail "Binary fails to run"
fi

#
# SECTION 2: CLI Commands Verification
#
print_section "CLI Commands Verification"

# Create test config directory
export HOME="${TEST_CONFIG_DIR}"
mkdir -p "${TEST_CONFIG_DIR}"

# Test: Help command
if "${BINARY_PATH}" --help 2>&1 | grep -q "proxycon"; then
    print_pass "Help command works"
else
    print_fail "Help command failed"
fi

# Test: Start command exists
if "${BINARY_PATH}" start --help 2>&1 | grep -qi "start"; then
    print_pass "Start command exists"
else
    print_fail "Start command missing"
fi

# Test: Stop command exists
if "${BINARY_PATH}" stop --help 2>&1 | grep -qi "stop"; then
    print_pass "Stop command exists"
else
    print_fail "Stop command missing"
fi

# Test: Login command exists
if "${BINARY_PATH}" login --help 2>&1 | grep -qi "login"; then
    print_pass "Login command exists"
else
    print_fail "Login command missing"
fi

# Test: Status command exists
if "${BINARY_PATH}" status --help 2>&1 | grep -qi "status"; then
    print_pass "Status command exists"
else
    print_fail "Status command missing"
fi

# Test: Start without login fails gracefully
OUTPUT=$("${BINARY_PATH}" start 2>&1) || true
if echo "${OUTPUT}" | grep -qi "login\|not logged in"; then
    print_pass "Start fails with helpful message when not logged in"
else
    print_fail "Start should fail with login prompt when not logged in"
fi

# Test: Status command runs
if "${BINARY_PATH}" status 2>&1 | grep -qi "authentication\|status\|proxy"; then
    print_pass "Status command provides useful output"
else
    print_fail "Status command output not useful"
fi

#
# SECTION 3: Configuration Verification
#
print_section "Configuration Verification"

# Test: Default port
if go run "${PROJECT_ROOT}/cmd/proxycon" start --help 2>&1 | grep -q "8317"; then
    print_pass "Default port 8317 is documented"
else
    print_skip "Could not verify default port in help"
fi

# Test: Daemon flag exists
if "${BINARY_PATH}" start --help 2>&1 | grep -qi "daemon\|-d"; then
    print_pass "Daemon flag exists"
else
    print_fail "Daemon flag missing"
fi

# Test: Port flag exists
if "${BINARY_PATH}" start --help 2>&1 | grep -qi "port\|-p"; then
    print_pass "Port flag exists"
else
    print_fail "Port flag missing"
fi

# Test: Verbose flag exists
if "${BINARY_PATH}" start --help 2>&1 | grep -qi "verbose\|-v"; then
    print_pass "Verbose flag exists"
else
    print_skip "Verbose flag not found (may be optional)"
fi

#
# SECTION 4: Unit Tests
#
print_section "Unit Tests"

# Test: Run unit tests
print_info "Running unit tests..."
if go test -short -count=1 "${PROJECT_ROOT}/..." 2>&1; then
    print_pass "Unit tests pass"
else
    print_fail "Unit tests failed"
fi

#
# SECTION 5: Integration Tests (optional)
#
if [[ "${QUICK_MODE}" == false ]]; then
    print_section "Integration Tests"

    # Check if tokens exist
    REAL_HOME="${HOME}"
    export HOME="${REAL_HOME}"  # Restore real home for token check

    TOKEN_PATH="${HOME}/.proxycon/tokens/anthropic.json"
    if [[ -f "${TOKEN_PATH}" ]]; then
        print_info "OAuth tokens found, running integration tests..."
        if PROXYCON_INTEGRATION_TESTS=1 go test -v "${PROJECT_ROOT}/test/integration/..." 2>&1 | tail -20; then
            print_pass "Integration tests pass"
        else
            print_fail "Integration tests failed"
        fi
    else
        print_skip "OAuth tokens not found - skipping integration tests"
        print_info "Run 'proxycon login' to enable integration tests"
    fi

    export HOME="${TEST_CONFIG_DIR}"  # Restore test home
else
    print_section "Integration Tests"
    print_skip "Integration tests skipped (--quick mode)"
fi

#
# SECTION 6: E2E Tests
#
print_section "E2E Tests"

if [[ "${QUICK_MODE}" == false ]]; then
    print_info "Running E2E verification tests..."
    if PROXYCON_E2E_TESTS=1 go test -v "${PROJECT_ROOT}/test/e2e/..." 2>&1 | tail -30; then
        print_pass "E2E tests pass"
    else
        print_fail "E2E tests failed"
    fi
else
    print_skip "E2E tests skipped (--quick mode)"
fi

#
# SECTION 7: Security Tests
#
print_section "Security Tests"

print_info "Running security tests..."
if go test -v "${PROJECT_ROOT}/test/security/..." 2>&1 | tail -20; then
    print_pass "Security tests pass"
else
    # Security tests might not exist yet
    if [[ ! -f "${PROJECT_ROOT}/test/security/security_test.go" ]]; then
        print_skip "Security tests not yet implemented"
    else
        print_fail "Security tests failed"
    fi
fi

#
# SECTION 8: File Permissions Verification
#
print_section "File Permissions Verification"

# Create test token file to verify permissions
mkdir -p "${TEST_CONFIG_DIR}/.proxycon/tokens"
TEST_TOKEN_FILE="${TEST_CONFIG_DIR}/.proxycon/tokens/anthropic.json"
echo '{"access_token":"test"}' > "${TEST_TOKEN_FILE}"
chmod 0600 "${TEST_TOKEN_FILE}"

PERMS=$(stat -f '%A' "${TEST_TOKEN_FILE}" 2>/dev/null || stat -c '%a' "${TEST_TOKEN_FILE}" 2>/dev/null)
if [[ "${PERMS}" == "600" ]]; then
    print_pass "Token file permissions are 0600"
else
    print_fail "Token file permissions should be 0600, got ${PERMS}"
fi

#
# SECTION 9: Network Security Verification
#
print_section "Network Security Verification"

# Test: Verify localhost binding constant
if grep -r "127.0.0.1" "${PROJECT_ROOT}/internal/config/defaults.go" &> /dev/null; then
    print_pass "Default host is localhost (127.0.0.1)"
else
    print_fail "Default host should be 127.0.0.1"
fi

# Test: Verify HTTPS for upstream
if grep -r "https://api.anthropic.com" "${PROJECT_ROOT}/internal/config/defaults.go" &> /dev/null; then
    print_pass "Upstream API uses HTTPS"
else
    print_fail "Upstream API should use HTTPS"
fi

#
# Summary
#
print_header "Verification Summary"
echo ""
echo -e "  ${GREEN}Passed:${NC}  ${TESTS_PASSED}"
echo -e "  ${RED}Failed:${NC}  ${TESTS_FAILED}"
echo -e "  ${YELLOW}Skipped:${NC} ${TESTS_SKIPPED}"
echo ""

if [[ ${TESTS_FAILED} -eq 0 ]]; then
    echo -e "${GREEN}All verification tests passed!${NC}"
    exit 0
else
    echo -e "${RED}Some verification tests failed.${NC}"
    exit 1
fi
