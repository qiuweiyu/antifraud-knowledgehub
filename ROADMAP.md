# Roadmap

Provider protocol planning for the current multi-provider AI slice was re-verified against official provider documentation on 2026-08-19.

AntiFraud-KnowledgeHub is an early-stage open-source project focused on building an explainable anti-fraud knowledge base and risk analysis toolkit for Chinese-speaking online scenarios.

## v0.1 MVP

Delivered:

- [x] Explainable rule engine
- [x] Structured scam categories
- [x] Anonymous case samples
- [x] Text risk analysis API
- [x] Vue3 dashboard
- [x] CLI tool
- [x] Docker Compose local setup

## v0.1.x Community Workflow Foundation

Delivered on current `main`:

- [x] Structured rule contribution format and human review checklist
- [x] Rule draft validation without persistence side effects
- [x] Default-off controlled pending submission transport
- [x] Replay-safe pending-submission idempotency
- [x] Human approve/reject terminal review with audit event
- [x] Default-off independent review authorization
- [x] Approved-only publication with provenance audit
- [x] Default-off independent publication authorization and HTTP transport
- [x] PostgreSQL-backed review/publication concurrency acceptance
- [x] Negative security tests for prohibited write paths

The controlled HTTP transports are maintainer-facing and do not represent anonymous public mutation access or a general contributor account/RBAC system.

## v0.2 Community Rules

Remaining broader community-rule work includes:

- [ ] Rule versioning/history
- [ ] Per-rule changelog/history presentation
- [ ] Broader contributor identity/permission model only if public mutation access is intentionally introduced
- [ ] Maintainer/community UX beyond the current controlled API transports
- [ ] Additional rule testing/review utilities as real workflow needs emerge

The delivered v0.1.x workflow foundation should not be described as completion of all v0.2 work.

## v0.3 Documentation and Examples

Partially delivered:

- [x] Real dashboard screenshots
- [x] API usage documentation
- [x] Developer quickstart
- [x] Example datasets
- [ ] Broader use-case documentation and tutorials

## v0.4 AI-assisted Adapter

Core delivered on current `main`:

- [x] Provider-neutral LLM `Provider` interface
- [x] Provider-neutral assistance service
- [x] Deterministic rule-result authority boundary
- [x] Timeout/cancellation/fallback semantics
- [x] Deep-copy isolation against provider mutation of rule results
- [x] Bounded supplemental output validation
- [x] Prompt-injection and no-tool safety boundary
- [x] Disabled-by-default configuration foundation
- [x] Provider Registry / Factory
- [x] Generic runtime `LLM_ASSISTANCE_MODEL` configuration
- [x] OpenAI adapter migrated to Registry and configurable model selection
- [x] Bounded OpenAI Responses adapter
- [x] Zero-real-provider-call fake-HTTP CI coverage for OpenAI
- [x] Bounded Gemini `generateContent` adapter
- [x] Provider-specific Gemini credential and model-path validation
- [x] Zero-real-provider-call fake-HTTP coverage for Gemini
- [x] Bounded DeepSeek `/chat/completions` adapter
- [x] Explicit DeepSeek JSON Output with thinking disabled
- [x] Provider-specific DeepSeek credential handling
- [x] Zero-real-provider-call fake-HTTP coverage for DeepSeek
- [x] Bounded Grok (xAI) Responses adapter with structured output, `store: false` and pinned low reasoning effort
- [x] Provider-specific Grok credential handling (`XAI_API_KEY`)
- [x] Zero-real-provider-call fake-HTTP coverage for Grok
- [x] Shared provider conformance tests across OpenAI / Gemini / DeepSeek / Grok
- [x] Explicit opt-in assisted-analysis HTTP transport design
- [x] Explicit assisted-analysis HTTP transport with independent authorization and Redis rate/cost controls
- [x] Deterministic-first assisted response with supplemental provider fallback and zero analysis-history persistence
- [x] Safe frontend trust-boundary and server-owned Assisted AI Profile selection design
- [x] Server-owned Assisted AI Profile Registry + bounded non-secret metadata
- [x] Authenticated browser bridge design: controlled access grant -> opaque HttpOnly Redis session, exact-Origin/CSRF, per-principal/global cost boundary
- [x] Authenticated browser session foundation: digest-only access-grant registry, principal-generation revocation, Redis opaque session, exact-Origin/CSRF and trusted-peer-aware exchange limiting
- [x] Authenticated browser assisted-analysis bridge: session-protected profile metadata, principal/global cost admission, server-owned profile resolution and deterministic-first execution
- [x] Vue explicit assisted-analysis opt-in with transient access grant/CSRF state and adjacent third-party transfer disclosure

The v0.4 core does not require a multi-profile selector. Current single-profile deployments fail closed if multiple approved profiles unexpectedly become available.

Optional future enhancement, only if product need justifies intentionally enabling multiple server-approved profiles:

- [ ] Vue profile selector restricted to server-approved `profile_id` values

The public SPA must never embed the controlled assisted-analysis Bearer token or provider API keys. CORS is not an authentication boundary, and clients must not gain arbitrary provider/model/base-URL routing control. The first browser bridge is controlled beta access, not anonymous public cost-bearing LLM access.

The LLM remains supplemental. It must not replace rule evidence, risk scoring, human review or official-channel verification.

## v0.5 Browser Extension Prototype

Delivered on current `main`:

- [x] Chromium Manifest V3 prototype
- [x] Explicit context-menu selected-text analysis
- [x] Browser popup UI
- [x] Fixed loopback local API integration
- [x] Explainable score/rule/evidence/recommendation display
- [x] Session-only extension storage
- [x] No content scripts / no `<all_urls>`
- [x] No-write `/api/v1/analysis/preview` backend path
- [x] Extension Node CI tests

Future browser work, if product need justifies it:

- [ ] Packaging/store-distribution design
- [ ] Cross-browser support
- [ ] Explicit opt-in LLM-assisted browser extension flow only if separately designed after the web bridge remains green

## Long-term Vision

The project aims to become a community-maintained anti-fraud knowledge hub that helps developers, educators, researchers, and public-interest teams build transparent fraud detection and education tools.
