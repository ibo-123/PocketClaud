
# PocketCloud

PocketCloud is a cloud storage platform built as an engineering
learning project.

The goal is to understand how cloud storage systems work internally,
including operating systems, networking, file storage, databases,
concurrency, security, and distributed systems.

## Technology Stack

- Backend: Go
- Frontend: React and TypeScript
- Database: PostgreSQL
- Initial file storage: Local filesystem
- Deployment: Docker and Linux

## Architecture

PocketCloud starts as a modular monolith.

The backend will initially use Go's standard library instead of
depending on a web framework.

PostgreSQL will store file metadata, while the filesystem will
store the actual file contents.

## Project Principles

- Understand before implementing.
- Prefer simple solutions before complex ones.
- Test normal and failure scenarios.
- Consider security from the beginning.
- Measure performance instead of guessing.
- Document important engineering decisions.
# PocketClaud
