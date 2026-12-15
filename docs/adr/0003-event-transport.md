# ADR-0003: Event transport between sensor and brain

- **Status:** Accepted
- **Date:** 2026-12-15

## Context

The sensor and the brain run as separate processes. Locally they run in separate containers, and in AWS they will run on separate EC2 instances. They need a transport for a continuous stream of events that is simple to debug now and can evolve later.

## Options considered

1. Unix pipe from sensor standard output to brain standard input.
2. NDJSON stream over a TCP connection.
3. HTTP POST requests with batches of events.
4. A message broker such as NATS or Redis.

## Decision

Option 2. The sensor opens a TCP connection to the brain and writes one JSON event per line. The sensor keeps a standard output mode for debugging with tools like jq. The format is defined in docs/events.md.

## Consequences

- Works across containers and hosts, unlike a pipe.
- No additional service to run or pay for, unlike a broker.
- Easy to inspect with netcat and jq.
- The sensor must handle reconnection, and events produced while the brain is down are lost. Sequence numbers make that loss visible.
- The ingest port carries unauthenticated traffic and must never be exposed publicly. Network isolation protects it now; mutual TLS is planned for later phases.
- Migration to Protobuf over gRPC remains possible without changing the producer and consumer model.