# Proxycon MVP - Raw Idea

## Product Context

**Product**: Proxycon - A lightweight local proxy server that enables Factory Droid CLI users to leverage their Anthropic Max subscription instead of paying for separate API access.

**Mission**: Bridge the gap between subscription-based Claude access and CLI tools that require API endpoints.

## Problem Statement

Factory Droid CLI is a powerful AI coding assistant, but it requires Anthropic API keys with pay-per-token pricing. Users who already pay for Anthropic Max subscription ($100-$200/month) are forced to pay twice:
1. Their Max subscription for Claude web/desktop/Claude Code access
2. Separate API costs for using Factory Droid CLI

This creates unnecessary expense and friction for developers who want to use the best AI coding tools.

## Solution

Proxycon acts as a transparent authentication proxy that:
- Intercepts API key-based requests from Factory Droid CLI
- Converts them to OAuth-authenticated requests using your Max subscription
- Forwards requests to Anthropic's API seamlessly
- Returns responses in the native Anthropic format

**Request Flow:**
```
Factory Droid CLI -> [API Key Request] -> Proxycon -> [OAuth Request] -> Anthropic API
```

## MVP Features (Phase 1)

### 1. OAuth Authentication Flow
- Browser-based login to Anthropic
- OAuth token storage in secure local directory (`~/.proxycon/tokens/`)
- Automatic token refresh before expiration

### 2. Proxy Server
- HTTP server on configurable port (default: 8317)
- Accept requests in Anthropic API format
- Strip API key headers, inject OAuth Bearer token
- Forward to Anthropic API endpoints
- Stream responses back to client

### 3. Factory Droid CLI Integration
- Configuration guide for `~/.factory/config.json`
- Support for Claude Opus 4.5, Sonnet 4, and other Max-available models
- Native Anthropic format pass-through (no translation)

### 4. Basic CLI
- `proxycon start` - Start the proxy server
- `proxycon login` - Initiate OAuth flow
- `proxycon status` - Check proxy and auth status
- `proxycon stop` - Stop the proxy server

## Tech Stack

- **Language**: Go 1.22+
- **HTTP Server**: net/http (standard library)
- **CLI Framework**: spf13/cobra
- **OAuth**: golang.org/x/oauth2
- **Configuration**: gopkg.in/yaml.v3
- **Logging**: log/slog (standard library)

## Target Users

**Primary Persona: Power Developer**
- Has Anthropic Max subscription ($100-$200/month)
- Uses Factory Droid CLI for AI-assisted coding
- Wants to maximize value from existing subscription
- Comfortable with local CLI tools and basic configuration
- Values efficiency and cost optimization

## Core Principles

1. **Simple**: Minimal configuration, just works
2. **Efficient**: Low overhead, fast response times (sub-10ms proxy overhead)
3. **Local-first**: All data stays on your machine
4. **Transparent**: Native Anthropic format pass-through, no translation

## Success Metrics

- Zero additional API costs when using Factory Droid CLI
- Sub-10ms proxy overhead on requests
- Automatic OAuth token refresh (no manual re-authentication)
- Works with all Claude models available on Max subscription

## Out of Scope (MVP)

- Multi-user support
- Cloud deployment
- Request caching/history
- Web UI dashboard
- Support for non-Anthropic providers
- Auto-start on system boot (Phase 2)
- Request logging (Phase 2)
- Health monitoring endpoints (Phase 2)
- Multiple account support (Phase 2)

## MVP Deliverables

- Single binary executable (cross-platform: macOS, Linux, Windows)
- README with setup instructions
- Example Factory CLI configuration
