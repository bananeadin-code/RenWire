# ADR-0005: Outbound access from private subnets

- **Status:** Accepted
- **Date:** 2026-12-19

## Context

The brain runs in a private subnet without a public address. It still needs outbound access to pull images from ECR, register with Systems Manager, send logs to CloudWatch and install packages. The project budget is five dollars per month, and the ephemeral layer is only up while someone is working or presenting.

## Options considered

1. A managed NAT Gateway.
2. A NAT instance on a t4g.nano, plus a free S3 gateway endpoint.
3. Interface VPC endpoints for every required service, without any NAT.

## Decision

Option 2. A single NAT instance in one availability zone provides outbound access, and an S3 gateway endpoint keeps ECR image layers and Amazon Linux package downloads, which are served from S3, off the NAT path.

## Consequences

- Outbound access costs about one and a half cents per hour, roughly ten times less than a NAT Gateway and six times less than the set of interface endpoints.
- The NAT instance is a single point of failure and must be patched by the project. This is accepted for a lab environment that is destroyed every night.
- Traffic to ECR, Systems Manager and CloudWatch APIs leaves the VPC through the NAT instance. Interface endpoints remain the preferred option for production, where traffic should not leave the AWS network.
- The NAT instance accepts traffic only from the private subnets and has no inbound access from the internet.
- A t4g.nano was the first choice, but its 512 MiB of memory is not enough for the package manager to process the Amazon Linux repository metadata at boot, and the kernel killed the installation. A t4g.micro with 1 GiB is used instead, for about half a cent more per hour.