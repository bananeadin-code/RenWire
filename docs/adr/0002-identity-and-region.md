# ADR-0002: Human identity, account structure and region

- **Status:** Accepted
- **Date:** 2026-12-13

## Context

RenWire runs on a single AWS account used for study and portfolio purposes. Humans and automation need access to it, and the account must follow security best practices without the overhead of a multi-account landing zone.

## Options considered

1. IAM users with long-lived access keys.
2. IAM Identity Center with temporary credentials, on a single-account AWS Organization.
3. A full multi-account landing zone with Control Tower.

## Decision

Option 2. The root user is protected with MFA, has no access keys and is only used for root-only tasks. Human access goes through IAM Identity Center with mandatory MFA, a group-based assignment and a four-hour session. Automation will use GitHub OIDC federation. No long-lived access keys exist anywhere in the project.

The primary region is us-east-1, because it has the lowest prices and the broadest service availability, and because ACM certificates used by CloudFront must live there anyway.

## Consequences

- Leaked credentials expire within hours instead of remaining valid indefinitely.
- The Organization makes a future split into separate accounts possible without redesign.
- The human administrator holds AdministratorAccess, accepted for a single-operator study account. Least privilege is enforced strictly on workload and pipeline roles.
- Latency from outside the United States is not a concern for this workload.