# ADR-0004: Edge delivery and API origin

- **Status:** Accepted
- **Date:** 2026-12-19

## Context

The dashboard and the brain API must be reachable at renwire.2fivefive.com under a single origin, so the browser needs no CORS. Locally, an nginx container serves the static files and proxies /api to the brain. In AWS, the infrastructure is split into a persistent layer that is always on and an ephemeral layer that is created and destroyed on demand to stay within a budget of five dollars per month. The landing page and dashboard files must stay online when the ephemeral layer is down.

## Options considered

1. Run the nginx container in AWS, as in the local stack.
2. Serve static files from S3 through CloudFront, and route /api to a public Application Load Balancer that only accepts traffic from CloudFront.
3. Serve static files from S3 through CloudFront, and route /api to an internal Application Load Balancer through CloudFront VPC Origins.
4. Route /api from CloudFront directly to the EC2 instance, without a load balancer.

## Decision

Option 2. CloudFront lives in the persistent layer and serves the dashboard from a private S3 bucket through Origin Access Control. Requests to /api are sent to the hostname origin.renwire.2fivefive.com, which the ephemeral layer points at its load balancer when it is created and removes when it is destroyed. The load balancer accepts connections only from the CloudFront origin-facing managed prefix list and only when they carry a secret header that CloudFront adds. Traffic between CloudFront and the load balancer uses HTTPS with the same wildcard certificate as the distribution.

## Consequences

- The persistent and ephemeral layers are decoupled through DNS. CloudFront never references a resource that can be destroyed.
- When the ephemeral layer is down, /api fails and the dashboard reports that the brain is not connected, while the landing page stays online.
- Managed services replace the self-maintained nginx container: certificate renewal, edge caching and basic DDoS protection come without patching.
- The load balancer has public addresses, mitigated by the prefix list, the secret header and the security group chain.
- In a production environment running all the time, option 3 would be preferred because the load balancer would never be exposed. It is rejected here only because it couples CloudFront to the lifecycle of the ephemeral layer.
- Security headers move from the nginx configuration to a CloudFront response headers policy.