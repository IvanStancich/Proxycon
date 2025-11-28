We're continuing our implementation of Proxycon MVP by implementing task group number 6:

## Implement this task and its sub-tasks:

## Task Group 6: Testing & Quality

### Task 6.1: Create Unit Test Suite

- **Description**: Ensure all core packages have comprehensive unit tests using mocks.
- **Files to Verify/Complete**:
  - `/Users/ivan/Desktop/apps/Proxycon/internal/config/config_test.go`
  - `/Users/ivan/Desktop/apps/Proxycon/internal/token/token_test.go`
  - `/Users/ivan/Desktop/apps/Proxycon/internal/oauth/oauth_test.go`
  - `/Users/ivan/Desktop/apps/Proxycon/internal/proxy/proxy_test.go`
- **Dependencies**: All implementation tasks
- **Acceptance Criteria**: Testing principles from project standards
- **Complexity**: Medium

**Sub-tasks**:
1. Review and complete config tests:
   - Test default value loading
   - Test YAML parsing
   - Test environment variable override
   - Test config precedence
2. Review and complete token tests:
   - Test token save/load roundtrip
   - Test file permissions (0600)
   - Test refresh threshold calculation
3. Review and complete oauth tests:
   - Test authorization URL building
   - Test state parameter validation
   - Mock code exchange
4. Review and complete proxy tests:
   - Test header transformation
   - Test streaming detection
   - Test retry logic with mock server
   - Test error response format
5. Ensure all tests:
   - Test behavior, not implementation
   - Mock external dependencies
   - Run fast (< 1 second each)

---

### Task 6.2: Create Integration Test Framework

- **Description**: Set up opt-in integration tests that run against real Anthropic API.
- **Files to Create**:
  - `/Users/ivan/Desktop/apps/Proxycon/test/integration/integration_test.go`
- **Dependencies**: All implementation tasks
- **Acceptance Criteria**: Integration test capability
- **Complexity**: Medium

**Sub-tasks**:
1. Create test file with build tag or env check:
   - Skip if `PROXYCON_INTEGRATION_TESTS != 1`
2. Implement test setup:
   - Load real tokens from `~/.proxycon/tokens/`
   - Start proxy server
3. Test scenarios:
   - Basic non-streaming request
   - Streaming request
   - Invalid request (verify error passthrough)
4. Test cleanup:
   - Stop proxy server
   - Don't modify token storage
5. Document how to run in README

---

## Understand the context

Read @droidz/specs/2025-11-28-proxycon-mvp/spec.md to understand the context for this spec and where the current task fits into it.

## Perform the implementation

After reading the spec, implement all tasks in this group. Mark each task and sub-task as complete in @droidz/specs/2025-11-28-proxycon-mvp/tasks.md when done.

## User Standards & Preferences Compliance

IMPORTANT: Ensure that your implementation work is ALIGNED and DOES NOT CONFLICT with the user's preferences and standards as detailed in the following files:

- @droidz/standards/global/coding-style.md
- @droidz/standards/global/conventions.md
- @droidz/standards/global/validation.md
- @droidz/standards/global/commenting.md
- @droidz/standards/global/tech-stack.md
- @droidz/standards/global/error-handling.md
- @droidz/standards/testing/test-writing.md
