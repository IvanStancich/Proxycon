# Proxycon - Product Mission

## Vision

Proxycon is a lightweight local proxy server that enables Factory Droid CLI users to leverage their Anthropic Max subscription instead of paying for separate API access. It bridges the gap between subscription-based Claude access and CLI tools that require API endpoints.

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
Factory Droid CLI → [API Key Request] → Proxycon → [OAuth Request] → Anthropic API
```

## Target Users

### Primary Persona: Power Developer
- Has Anthropic Max subscription ($100-$200/month)
- Uses Factory Droid CLI for AI-assisted coding
- Wants to maximize value from existing subscription
- Comfortable with local CLI tools and basic configuration
- Values efficiency and cost optimization

## Value Proposition

| Without Proxycon | With Proxycon |
|------------------|---------------|
| Max subscription: $100-200/mo | Max subscription: $100-200/mo |
| API costs: $50-500+/mo | API costs: $0 |
| Two separate billing systems | Single subscription |
| Token limits on API | Max subscription limits |

## Core Principles

1. **Simple**: Minimal configuration, just works
2. **Efficient**: Low overhead, fast response times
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
- Request caching/history (optional future feature)
- Web UI dashboard (optional future feature)
- Support for non-Anthropic providers
