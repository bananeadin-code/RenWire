# Contributing

## Workflow

All changes reach the main branch through pull requests. Create a branch from main, push it, open a pull request and merge it with squash once the checks pass. The main branch does not accept direct pushes or force pushes.

## Branch names

Branch names use the same type as the change followed by a short description, for example feat/tcp-reassembly or infra/vpc-module.

## Commit and pull request titles

Pull request titles follow Conventional Commits, because they become the commit message on main. The allowed types are feat for new functionality, fix for bug fixes, docs for documentation, test for tests, refactor for code changes that do not alter behavior, ci for pipelines, chore for maintenance, and infra for Terraform and cloud infrastructure. The infra type is a project specific extension of the convention.

Titles are written in English, in the imperative mood and in lowercase, for example feat: parse ipv4 headers.