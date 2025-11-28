We're continuing our implementation of Proxycon MVP by implementing task group number 7:

## Implement this task and its sub-tasks:

## Task Group 7: Build & Release

### Task 7.1: Complete Makefile

- **Description**: Finalize Makefile with all build, test, and release targets.
- **Files to Modify**:
  - `/Users/ivan/Desktop/apps/Proxycon/Makefile`
- **Dependencies**: Task 1.1
- **Acceptance Criteria**: DEL-01, DEL-02, DEL-03
- **Complexity**: Small

**Sub-tasks**:
1. Add targets:
   - `build`: Build for current platform
   - `build-all`: Cross-compile for all platforms
   - `test`: Run unit tests
   - `test-integration`: Run integration tests
   - `clean`: Remove build artifacts
   - `install`: Install to GOPATH/bin
   - `lint`: Run golangci-lint
2. Cross-compilation targets:
   - `darwin/arm64` (macOS Apple Silicon)
   - `darwin/amd64` (macOS Intel)
   - `linux/amd64`
   - `linux/arm64`
   - `windows/amd64`
3. Set version from git tag or default

---

### Task 7.2: Create Release Configuration

- **Description**: Set up GoReleaser for automated cross-platform builds and releases.
- **Files to Create**:
  - `/Users/ivan/Desktop/apps/Proxycon/.goreleaser.yml`
- **Dependencies**: Task 7.1
- **Acceptance Criteria**: DEL-01, DEL-02, DEL-03
- **Complexity**: Small

**Sub-tasks**:
1. Configure builds:
   - Binary name: proxycon
   - Entry point: ./cmd/proxycon
   - Target platforms: darwin/arm64, darwin/amd64, linux/amd64, linux/arm64, windows/amd64
2. Configure archives:
   - Format: tar.gz (unix), zip (windows)
   - Include README and LICENSE
3. Configure checksum generation
4. Optional: Configure homebrew tap formula

---

## Understand the context

Read @droidz/specs/2025-11-28-proxycon-mvp/spec.md to understand the context for this spec and where the current task fits into it.

## Perform the implementation

After reading the spec, implement all tasks in this group. Mark each task and sub-task as complete in @droidz/specs/2025-11-28-proxycon-mvp/tasks.md when done.

## User Standards & Preferences Compliance

IMPORTANT: Ensure that your implementation work is ALIGNED and DOES NOT CONFLICT with the user's preferences and standards as detailed in the following files:

- @droidz/standards/global/conventions.md
