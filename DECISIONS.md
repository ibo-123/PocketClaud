
# Architecture Decision Records

## ADR-001: Start with a Modular Monolith

**Status:** Accepted

### Context

PocketCloud needs several components, including file storage,
authentication, metadata management, and file sharing.

Starting with microservices would introduce unnecessary
networking, deployment, and operational complexity.

### Decision











We will start with a modular monolith.

Each major responsibility will have its own package or module
inside one backend application.

### Consequences

Positive:
- Easier development and debugging.
- Simpler deployment.
- Easier local testing.
- Clear separation of responsibilities.

Negative:
- Modules share the same application process.
- Independent deployment is not possible initially.

We can consider distributed services later if real requirements
justify the additional complexity.
