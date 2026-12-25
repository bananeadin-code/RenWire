# Contributing

## Workflow

All changes reach the main branch through pull requests. Create a branch from main, push it, open a pull request and merge it with squash once the checks pass. The main branch does not accept direct pushes or force pushes.

## Branch names

Branch names use the same type as the change followed by a short description, for example feat/tcp-reassembly or infra/vpc-module.

## Commit and pull request titles

Pull request titles follow Conventional Commits, because they become the commit message on main. The allowed types are feat for new functionality, fix for bug fixes, docs for documentation, test for tests, refactor for code changes that do not alter behavior, ci for pipelines, chore for maintenance, and infra for Terraform and cloud infrastructure. The infra type is a project specific extension of the convention.

Titles are written in English, in the imperative mood and in lowercase, for example feat: parse ipv4 headers.

## Contributing from a fork

External contributors work from a fork of this repository and open pull requests against main. Forks do not receive AWS credentials or repository secrets, so their pull requests run tests only and can never touch cloud infrastructure.

Every piece of work starts from an issue that is assigned to one person. Do not start work that has no assigned issue, and do not change files listed as out of scope in the issue.

## The event contract

The file docs/events.md is the contract between the sensor and the brain. Any change to it requires an architecture decision record in docs/adr and the agreement of both maintainers, recorded as an approving review on the pull request.

## Checks before opening a pull request

For changes in the sensor, run cargo fmt, cargo clippy with warnings treated as errors, and cargo test from the sensor folder, and make sure all three pass.

## Reviews

Pull requests that change the sensor are reviewed by the other Rust contributor before merging, even when the review cannot be enforced by repository rules.

## Infrastructure changes

Changes to infra/persistent are planned on pull requests and applied from main through the terraform workflow after manual approval. Nobody applies the persistent stack from a local terminal. The bootstrap stack manages the state bucket itself and is the only stack applied manually.

While the ephemeral layer is under construction, it may be applied from a local terminal to test it, and it must be destroyed in the same session. Once the demo-up and demo-down workflows exist, the ephemeral layer is managed only through them.

The ephemeral layer is managed only through workflows, each of which requires manual approval. The demo-up workflow creates it and checks that the brain answers through CloudFront, the demo-down workflow destroys it and checks that nothing is left, and the deploy-brain workflow replaces the brain instance so that it runs the latest published release. Nobody applies or destroys the ephemeral layer from a local terminal.