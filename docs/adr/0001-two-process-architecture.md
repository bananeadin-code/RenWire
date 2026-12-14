# ADR-0001: Two-process architecture with an event contract

- **Status:** Accepted
- **Date:** 2026-12-13

## Context

RenWire must parse untrusted, potentially malformed network traffic at high throughput, and also correlate state, evaluate rules and serve a web API. These workloads have different requirements for safety, performance and development speed.

## Options considered

1. Single Go binary for everything.
2. Single Rust binary for everything.
3. Rust sensor + Go brain as separate processes connected by an event contract.
4. Rust library embedded into Go via FFI/cgo.

## Decision

Option 3. The Rust sensor handles capture and parsing (memory safety against hostile input, no GC pauses). The Go brain handles correlation, rules and the API (fast development, strong concurrency and HTTP ecosystem). They communicate through NDJSON events, with a planned migration to Protobuf if performance requires it.

## Consequences

- Each component can be deployed, scaled and secured independently. The sensor needs network capabilities; the brain does not.
- A crash in parsing cannot take down the API.
- The event contract must be versioned and kept backwards compatible.
- Serialization adds overhead compared to FFI; accepted in exchange for isolation and simplicity.