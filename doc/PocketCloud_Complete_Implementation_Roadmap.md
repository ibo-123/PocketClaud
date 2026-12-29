# PocketCloud — Complete Implementation Roadmap

**Track:** Deep Engineering  
**Backend:** Go  
**Frontend:** React + TypeScript  
**Database:** PostgreSQL  
**Initial storage:** Local filesystem  
**Architecture:** Modular monolith, evolving toward distributed storage only when justified

## Project Objective

Build a cloud storage platform while deeply understanding the computer science and engineering behind it: operating systems, filesystems, networking, storage, databases, concurrency, security, distributed systems, and production infrastructure.

The goal is not merely to make the application work. Every component should be understandable, testable, secure, observable, and maintainable.

## Development Strategy

Every milestone follows this lifecycle:

1. **Research** — Understand the problem and relevant concepts.
2. **Experiment** — Build small, isolated programs to test those concepts.
3. **Design** — Define behavior, interfaces, data models, and failure handling.
4. **Implement** — Build incrementally and keep the application working.
5. **Test** — Verify normal behavior, edge cases, and failures.
6. **Review** — Inspect correctness, security, maintainability, and performance.
7. **Document** — Record discoveries, trade-offs, and architectural decisions.

A milestone is complete only when its acceptance criteria are met—not merely when the application runs.

---

# Phase 0 — Project Preparation

**Objective:** Establish a clean and reproducible engineering environment.

### Explore

- Go toolchain and modules
- Git and GitHub workflows
- Linux development environment
- Project structure and documentation
- Formatting, linting, and automated tests

### Implement

- Verify Go, Git, Node.js, and required development tools.
- Create the GitHub repository.
- Establish branch and commit conventions.
- Create the initial backend and frontend directories.
- Add a minimal Go program and automated test.
- Document how to set up and run the project.

### Initial repository structure

```text
PocketCloud/
├── README.md
├── ROADMAP.md
├── ENGINEERING_NOTES.md
├── DECISIONS.md
├── TESTING.md
├── BENCHMARKS.md
├── backend/
├── frontend/
├── docs/
└── scripts/
```

### Deliverables

- A working Git repository
- Documented development environment
- A Go program that builds
- A passing automated test
- Initial project documentation

### Completion criteria

- A fresh checkout can be built by following the README.
- Formatting and tests can be run with documented commands.
- No machine-specific paths or secrets are committed.

---

# Phase 1 — Operating Systems and Go Fundamentals

**Objective:** Understand how applications interact with the operating system.

### Explore

- Processes and threads
- Virtual memory and memory allocation
- File descriptors
- System calls and kernel responsibilities
- Linux filesystem hierarchy
- Inodes, directories, and file permissions
- Go packages, modules, interfaces, and error handling
- Goroutines, channels, and synchronization
- Resource cleanup and context cancellation

### Implement

Build `pocketcloud-cli`, a command-line file manager that can:

- Create, read, update, and delete files
- List directory contents
- Inspect file metadata
- Calculate file hashes
- Handle missing files and permission errors
- Work with paths safely

### Deliverable

A tested CLI file manager written in Go.

### Engineering verification

- Missing files are handled without crashing.
- Permission errors are reported clearly.
- Large files are handled without unnecessary memory use.
- Resources are closed reliably.
- Path handling does not permit unintended access outside the selected directory.

---

# Phase 2 — Storage Engine

**Objective:** Understand how file content and metadata are stored and managed.

### Explore

- Filesystem metadata and inodes
- File descriptors and file offsets
- Buffered versus unbuffered I/O
- Streaming and bounded memory use
- Temporary files and atomic writes
- SHA-256 and content integrity
- Disk-full and partial-write failures
- File synchronization and durability trade-offs

### Implement

Design a reusable storage engine with operations such as:

```go
type Storage interface {
    Save(ctx context.Context, key string, src io.Reader) error
    Open(ctx context.Context, key string) (io.ReadCloser, error)
    Delete(ctx context.Context, key string) error
    Exists(ctx context.Context, key string) (bool, error)
}
```

The exact interface may evolve as experiments reveal better boundaries.

Implement:

- Save a file using streaming I/O
- Read a stored file
- Delete a stored file
- Check whether a file exists
- Retrieve storage metadata
- Calculate and verify file hashes
- Use temporary files and atomic publication where appropriate

### Deliverable

A reusable Go storage engine with automated tests.

### Engineering verification

- Interrupted writes do not appear as completed files.
- Partial files are cleaned up or safely recoverable.
- Hash verification detects content changes.
- Memory use remains bounded for large files.
- Concurrent operations have defined and tested behavior.

---

# Phase 3 — Networking and HTTP Server

**Objective:** Understand how clients and servers communicate.

### Explore

- OSI and TCP/IP models
- IP addresses, ports, and DNS
- TCP connections and sockets
- HTTP request/response lifecycle
- HTTP methods, status codes, and headers
- Request bodies and multipart encoding
- Streaming uploads and downloads
- Timeouts, cancellation, and connection management
- HTTP range requests

### Implement

Build a Go HTTP server with an initial API:

| Endpoint | Responsibility |
|---|---|
| `POST /upload` | Upload a file |
| `GET /files` | List files |
| `GET /files/{id}` | Retrieve file information |
| `GET /files/{id}/download` | Download a file |
| `DELETE /files/{id}` | Delete a file |

Start with the Go standard library. Introduce a router or framework only if a demonstrated need justifies it.

### Deliverable

A working Go HTTP server backed by the storage engine.

### Engineering verification

- Large uploads are streamed instead of fully loaded into memory.
- Request-size limits are enforced.
- Invalid multipart requests receive useful errors.
- Clients can cancel requests safely.
- Timeouts and unexpected disconnects are handled.
- HTTP status codes and response formats are consistent.

---

# Phase 4 — Database Engineering

**Objective:** Understand how persistent metadata is modeled and managed.

### Explore

- SQL and relational modeling
- Primary keys and foreign keys
- Constraints and indexes
- B-trees and query execution
- Transactions and ACID
- Isolation levels and locking
- Connection pooling
- Migrations and schema evolution
- Query plans and `EXPLAIN ANALYZE`

### Implement

Introduce PostgreSQL for metadata.

Initial conceptual entities:

```text
User
  |
  └── Files
        |
        ├── FileVersions
        └── FileShares
```

Store file metadata such as:

- File ID and owner ID
- Original filename and safe display name
- Storage key
- File size and content type
- Content hash
- Creation and modification timestamps
- Upload and integrity status

The database stores metadata; the filesystem stores binary content initially.

### Deliverable

A PostgreSQL-backed metadata system with migrations and repository tests.

### Engineering verification

- Constraints prevent invalid metadata.
- Transactions protect multi-step metadata changes.
- Indexes support measured query patterns.
- Database failures do not silently produce successful uploads.
- File and database consistency has a documented recovery strategy.

---

# Phase 5 — Backend Architecture

**Objective:** Organize the application into maintainable, testable modules.

### Explore

- Separation of concerns
- Dependency inversion and interfaces
- Dependency injection
- Service and repository responsibilities
- HTTP middleware
- Input validation
- Error handling and API versioning
- Configuration and secrets management
- Structured logging

### Proposed structure

```text
backend/
├── cmd/
│   └── server/
├── internal/
│   ├── config/
│   ├── api/
│   ├── auth/
│   ├── users/
│   ├── files/
│   ├── storage/
│   ├── database/
│   └── sharing/
├── migrations/
├── tests/
└── go.mod
```

Adjust module boundaries based on actual responsibilities rather than creating packages for appearance.

### Implement

- Organize HTTP handlers, application services, and persistence.
- Define storage interfaces and inject implementations.
- Standardize API responses and errors.
- Add configuration validation.
- Add structured logs.
- Add API versioning where needed.

### Deliverable

A modular Go backend with independently testable business logic.

### Engineering verification

- Business logic can be tested without an HTTP server.
- Storage and database dependencies can be replaced in tests.
- Handlers remain thin and do not contain business rules.
- Configuration errors are detected at startup.
- Package dependencies remain understandable.

---

# Phase 6 — Concurrency and Performance

**Objective:** Understand how the system behaves under simultaneous workloads.

### Explore

- Goroutines and scheduling
- Channels and synchronization
- Mutexes and RWMutexes
- Race conditions and deadlocks
- Worker pools
- Backpressure and bounded queues
- Context cancellation
- CPU and memory profiling
- Benchmarking and load testing

### Implement

- Concurrent upload handling
- Bounded upload workers
- Upload and request limits
- Background file hashing
- Graceful shutdown
- Resource and queue monitoring
- Benchmarks for storage and API operations

### Deliverable

A concurrent file-processing system with measured performance.

### Engineering verification

- Race detector reports no known data races in tested paths.
- Goroutine and queue growth are bounded.
- Cancellation stops unnecessary work.
- Graceful shutdown handles in-flight operations.
- Benchmarks record throughput, latency, and memory usage.
- Optimization decisions are based on measurements.

---

# Phase 7 — Security Engineering

**Objective:** Protect accounts, files, and infrastructure.

### Explore

- Authentication versus authorization
- Password hashing
- Session and token security
- JWT design and limitations
- Role- and ownership-based access control
- Path traversal and unsafe filenames
- MIME-type and content validation
- Rate limiting
- Encryption at rest and in transit
- Threat modeling and audit logging

### Implement

- User registration and login
- Secure password storage
- Private file ownership
- Authorization checks on every protected operation
- Expiring and revocable sharing links
- Download permissions
- Rate limits
- Audit events
- Secure configuration and secret handling

### Deliverable

A secure multi-user storage backend.

### Engineering verification

- A user cannot access another user's private files.
- Authorization is enforced on downloads, previews, deletion, and sharing.
- Untrusted filenames and paths cannot escape the storage area.
- Passwords and secrets are never logged.
- Sharing links have explicit expiration and revocation behavior.
- Security tests cover unauthorized and malformed requests.

---

# Phase 8 — Frontend Engineering

**Objective:** Build a polished and accessible user interface.

### Explore

- React components and composition
- TypeScript and type modeling
- State management
- Routing
- API integration
- Upload progress and cancellation
- Responsive design
- Accessibility
- Error, loading, and empty states

### Implement

- Registration and login
- Dashboard
- File explorer
- Folder navigation
- Drag-and-drop uploads
- Upload progress and cancellation
- File previews
- Search and filtering
- Sharing interface
- Storage usage visualization

### Deliverable

A responsive React + TypeScript web client.

### Engineering verification

- UI behavior is tested for success and failure states.
- Large uploads show meaningful progress.
- Users receive clear feedback for failed operations.
- Protected pages respect authentication state.
- Layouts work on desktop and mobile screen sizes.
- Accessibility basics are verified.

---

# Phase 9 — Distributed Systems

**Objective:** Understand storage systems that operate across multiple machines.

### Explore

- Object storage concepts
- Chunking and multipart uploads
- Replication and consistency
- Message queues
- At-least-once delivery and idempotency
- Retry strategies and backoff
- Node failures and recovery
- Distributed coordination
- Data integrity and reconciliation

### Implement

- Resumable uploads
- Background processing
- Multiple storage nodes
- File replication experiments
- Failure detection and recovery
- Metadata reconciliation
- A storage abstraction that can support additional backends

Introduce Redis or another queue only when a real background-processing or coordination requirement exists.

### Deliverable

A distributed storage prototype.

### Engineering verification

- Interrupted uploads can resume safely.
- Retried operations do not create unintended duplicates.
- Node failure has a defined recovery process.
- Replicated content can be verified.
- Consistency guarantees and limitations are documented.

---

# Phase 10 — Production Engineering and DevOps

**Objective:** Deploy, operate, observe, and recover PocketCloud.

### Explore

- Linux server administration
- Docker and Docker Compose
- Container networking
- Nginx reverse proxy
- TLS and certificate management
- CI/CD
- Structured logging
- Metrics and monitoring
- Load testing
- Backups and recovery
- Deployment and rollback strategies

### Implement

- Containerize application components.
- Configure Nginx as a reverse proxy.
- Set up HTTPS.
- Automate tests and builds in CI.
- Deploy to a Linux server.
- Add health checks and monitoring.
- Configure database and file backups.
- Test restoration and rollback procedures.

### Deliverable

A deployed PocketCloud instance with documented operations and recovery procedures.

### Engineering verification

- Deployment is reproducible.
- Secrets are not embedded in images or source code.
- Health checks detect unavailable dependencies.
- Backups can be restored and verified.
- Logs and metrics support troubleshooting.
- Rollback and recovery procedures are tested.

---

# Technology Adoption Strategy

Do not introduce a technology simply because it is popular. Introduce it when the project has a clear requirement for it.

| Technology | Introduction point | Purpose |
|---|---|---|
| Go standard library | Phase 1 | Learn fundamentals |
| PostgreSQL | Phase 4 | Persistent metadata |
| React + TypeScript | Phase 8 | Web interface |
| Redis | When justified | Queues, caching, or coordination |
| Docker | Phase 10 | Reproducible deployment |
| Nginx | Phase 10 | Reverse proxy |
| Prometheus | Phase 10 | Metrics and monitoring |

# Testing and Quality Strategy

Use several levels of verification:

| Test type | What it verifies |
|---|---|
| Unit tests | Individual functions and business rules |
| Integration tests | Components working together |
| API tests | HTTP behavior and contracts |
| Security tests | Authorization and vulnerability cases |
| Load tests | Behavior under concurrent traffic |
| Failure tests | Recovery from interruptions and dependency failures |
| Benchmarks | CPU, memory, throughput, and latency |

Useful tools to introduce as needed:

- `go test`
- `go test -race`
- `go vet`
- Go benchmarks
- Go pprof
- `curl`
- PostgreSQL `EXPLAIN ANALYZE`
- API testing tools
- Load-testing tools

# Definition of Done

A feature cannot be marked complete unless:

- [ ] It meets its documented requirements.
- [ ] Expected error cases are handled.
- [ ] Automated tests pass.
- [ ] No known critical security issue remains.
- [ ] Performance is measured where relevant.
- [ ] Code is formatted and reviewed.
- [ ] Documentation is updated.
- [ ] Changes are committed to Git.

# Git and Documentation Strategy

Use GitHub to preserve the engineering history.

Suggested branches:

```text
main
├── feat/storage-engine
├── feat/http-server
├── feat/database
├── feat/concurrent-upload
├── feat/authentication
└── feat/distributed-storage
```

Maintain these project documents:

| Document | Purpose |
|---|---|
| `README.md` | Project overview and setup |
| `ROADMAP.md` | Milestones and progress |
| `ENGINEERING_NOTES.md` | Concepts and experiments |
| `DECISIONS.md` | Architecture decisions and trade-offs |
| `TESTING.md` | Test strategy and results |
| `BENCHMARKS.md` | Performance measurements |

Commit real, reviewable progress. Do not create artificial commits.

# Immediate Execution Plan — Milestone 01

**Objective:** Establish the engineering foundation and begin learning how programs interact with the Linux filesystem.

Tasks:

- [ ] Verify Go installation and Linux environment.
- [ ] Create the PocketCloud GitHub repository.
- [ ] Create project documentation.
- [ ] Study Linux filesystems, inodes, and permissions.
- [ ] Explore Go file operations.
- [ ] Build the CLI file manager.
- [ ] Write tests and document the implementation.

## Working Principles

1. **Understand before implementing.** Explain the concepts and code in your own words.
2. **Avoid premature optimization.** Establish correctness, measure performance, then optimize.
3. **Learn the computer science behind each feature.** For file uploads, understand HTTP transport, multipart encoding, streaming, buffers, filesystem operations, and failure handling.
4. **Keep the application working.** Integrate continuously rather than postponing integration until the end.
5. **Use AI as a mentor, not a substitute.** Investigate, implement, test, and explain the code yourself.

## Final Destination

Build a cloud storage platform that demonstrates practical understanding of operating systems, networking, storage engines, databases, backend architecture, concurrency, security, distributed systems, and production operations.

**The measure of success is not only whether PocketCloud works, but whether you can explain why it works, where it can fail, and how to improve it.**
