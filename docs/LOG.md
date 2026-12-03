# Development Log

## 2026-12-03 — Initial backend setup

### Completed

- Initialized Git repository.
- Created main branch.
- Initialized Go module.
- Created backend directory structure.
- Created initial Go executable.
- Created HTTP health handler.
- Separated application entry point from HTTP handler package.
- Registered the health endpoint.
- Verified successful GET response.
- Verified unsupported POST response.

### Verified behaviour

GET /health

- HTTP status: 200 OK
- Content-Type: text/plain; charset=utf-8
- Response body: ok

POST /health

- HTTP status: 405 Method Not Allowed
- Allow header: GET

### Concepts learned

- Go module structure.
- Go package boundaries.
- Go internal package restriction.
- HTTP handlers.
- ResponseWriter and Request.
- HTTP response status codes.
- HTTP headers and response bodies.
- ServeMux and route registration.

### Remaining

- Standardize health and readiness routes.
- Add automated HTTP tests.
- Add server timeouts and graceful shutdown.
- Add PostgreSQL and Docker Compose.
- Add CI and secret scanning.
- Add structured logging and metrics.
