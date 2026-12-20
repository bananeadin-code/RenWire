# RenWire

Passive network traffic analyzer and cloud-native NDR. Detects plaintext credential leaks, vulnerable protocols and builds a live map of hosts and services.

Status: early development. Built in public as a learning and portfolio project.

## Architecture

RenWire is made of four components. The sensor, written in Rust, handles capture, protocol parsing, TCP reassembly, leak detection and file carving. The brain, written in Go, handles event correlation, the asset graph, the rules engine and the REST API. The web dashboard is built with React and TypeScript. The infrastructure is defined with Terraform and deployed on AWS.

The sensor and the brain run as separate processes connected by an event contract in NDJSON format.

The cloud architecture, its layers and its security controls are described in docs/architecture.md.

## Legal notice

RenWire is a passive analysis tool. Only use it on networks you own or have explicit written authorization to monitor.

## Roadmap

The project is built in ten phases: foundations, a local walking skeleton, the first AWS deployment, the network engine, detection intelligence, cloud NDR and lab, file carving, DevSecOps hardening, operations, and finally the v1.0 release.

Phase 0 is complete.

## License

Apache-2.0. See the LICENSE file for details.