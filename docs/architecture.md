# Architecture

RenWire runs in two places with the same container images. Locally, Docker Compose runs the brain, the dashboard and the sensor on one machine. In AWS, managed services take the role of the local proxy, and the brain runs on EC2 inside a private network.

## Cloud overview

```mermaid
flowchart LR
    user[Browser] --> cf[CloudFront]
    cf -->|static files| s3[(S3 dashboard bucket)]
    cf -->|/api| alb[Load balancer]
    subgraph vpc[VPC]
        subgraph public[Public subnets]
            alb
            nat[NAT instance]
        end
        subgraph private[Private subnets]
            brain[Brain on EC2]
        end
        s3ep[S3 gateway endpoint]
    end
    alb --> brain
    brain --> nat
    brain --> s3ep
    nat --> aws[ECR, Systems Manager, CloudWatch]
    gha[GitHub Actions] -->|OIDC| iam[IAM roles]
```

## Infrastructure layers

The Terraform code is split by lifecycle. The bootstrap stack creates the encrypted state bucket once. The persistent stack is always on and costs cents per month: account security baseline, audit trail, budgets, GitHub federation, DNS, certificates, image repositories, the dashboard bucket and the CloudFront distribution. The ephemeral stack holds everything that costs money by the hour, which is the network, the NAT instance, the load balancer and the brain instances. It is created when someone works on the project or presents the demo, and destroyed afterwards. A scheduled workflow destroys it every night in case it was left running.

## Request flow

A browser opens renwire.2fivefive.com and CloudFront serves the dashboard from a private S3 bucket. The dashboard calls /api, and CloudFront forwards those requests to origin.renwire.2fivefive.com, a name that only exists while the ephemeral layer is up. The load balancer accepts only CloudFront traffic carrying a secret header, checks the health of the brain through /api/health and forwards requests to it. When the ephemeral layer is down, the dashboard stays online and reports that the brain is not connected.

## Security controls

Only CloudFront is reachable from the internet. The load balancer accepts traffic only from CloudFront, the brain accepts traffic only from the load balancer, and the NAT instance accepts traffic only from the private subnets. Instances have no SSH access and are administered through Session Manager. IMDSv2 is required and all volumes are encrypted. GitHub Actions reaches AWS through OIDC federation, with separate roles for planning, applying and publishing images, and no long-lived credentials exist in the project. CloudTrail records every API call in an encrypted bucket with integrity validation.

## Local and cloud equivalence

The nginx container in the local stack plays the role that CloudFront and S3 play in AWS. Locally, nginx serves the dashboard files, forwards /api to the brain and adds the security headers. In AWS, S3 stores the same dashboard build, CloudFront routes /api to the load balancer, and a CloudFront response headers policy adds the same headers. The Docker network that isolates services locally becomes the VPC and its security groups in the cloud.

## Cost model

The persistent layer costs about two dollars per month. The ephemeral layer costs about seven cents per hour while it is up and nothing while it is down. A project budget of five dollars per month, filtered by the Project tag, sends alerts before the limit is reached.

## Decision records

The reasoning behind each choice is documented in docs/adr. The edge and API origin design is in ADR-0004, outbound access from private subnets in ADR-0005, and the compute platform and deployment model in ADR-0006.