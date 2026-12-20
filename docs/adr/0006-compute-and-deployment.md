# ADR-0006: Compute platform and deployment model

- **Status:** Accepted
- **Date:** 2026-12-19

## Context

The brain must run on EC2 in a way that shows production practices: replaceable instances, no SSH, least privilege and reproducible deployments. Images are built for ARM to run on Graviton instances. New versions must reach the instances through the pipeline without manual steps.

## Options considered

For the deployment model:

1. Systems Manager Run Command that pulls the new image and restarts the container on the running instance.
2. Immutable instances: the image tag lives in a Systems Manager parameter, and the pipeline updates the parameter and starts an Auto Scaling instance refresh.

For the operating system:

1. Amazon Linux 2023 on ARM.
2. Bottlerocket.
3. Ubuntu.

## Decision

Immutable instances on Amazon Linux 2023 for ARM. The brain runs as a Docker container on a t4g.small instance managed by an Auto Scaling group of size one, created from a launch template. At boot, the user data reads the image tag from Systems Manager Parameter Store, pulls that image from ECR and starts it. A deployment updates the parameter and starts an instance refresh, which replaces the instance with a new one. Instances have no SSH key and no open port 22, and administrators connect through Systems Manager Session Manager. IMDSv2 is required, EBS volumes are encrypted, and the instance profile only allows pulling from the project repositories, reading the project parameters, writing logs and using Session Manager.

## Consequences

- Every instance is created from code and is never modified in place, so there is no configuration drift.
- Deployments do not require terraform apply, so infrastructure changes and application releases follow separate pipelines.
- A deployment takes a few minutes and, with a single instance, causes a short interruption. This is accepted for a demo environment.
- Every administrative session is authenticated through IAM and recorded in CloudTrail, and there are no SSH keys to manage or leak.
- Bottlerocket, a minimal and immutable operating system for containers, is a planned improvement for the operations phase.