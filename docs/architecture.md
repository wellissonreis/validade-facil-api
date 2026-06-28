# Architecture

This backend uses hexagonal architecture, also known as ports and adapters.

- `internal/core/domain`: business entities without framework, HTTP or database dependencies.
- `internal/core/ports`: interfaces required by the application core.
- `internal/core/services`: application services and business orchestration.
- `internal/adapters/inbound/http`: REST entry points.
- `internal/adapters/outbound/persistence/postgres`: PostgreSQL implementations of core ports.
- `cmd/api`: dependency wiring and HTTP server startup.

Future ERP integrations should be added as outbound adapters that implement core ports defined in `internal/core/ports`.
