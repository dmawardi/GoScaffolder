# testProject

A modular Go API starter built with Gin, GORM, JWT auth, Casbin RBAC, and an internal queue for async jobs (email by default).

This README is a practical, code-aligned guide to help you understand the package structure and how to use and extend the project.

## Table of Contents

1. Overview
2. Project Structure
3. Request Lifecycle
4. Quick Start
5. Environment Variables
6. User Module API
7. Authentication and Authorization
8. Queue and Email Flow
9. Running the App and Worker Concurrently
10. Testing Strategy
11. How to Add a New Module
12. Common Pitfalls and Troubleshooting
13. Docker Deployment

## 1. Overview

This project follows a layered module pattern:

- Handler layer registers HTTP routes.
- Controller layer handles HTTP input/output and validation.
- Service layer contains business logic.
- Repository layer handles database operations.

Cross-cutting concerns are split into dedicated internal packages:

- Auth and RBAC: JWT parsing plus Casbin policy enforcement.
- Database bootstrapping and migrations.
- Shared helpers for query parsing, rendering, and path handling.
- In-memory cache wrapper with TTL support.
- Queue + worker abstractions for asynchronous processing.

Main entrypoint is [cmd/testProject/main.go](cmd/testProject/main.go).

## 2. Project Structure

High-level map:

- [cmd/testProject/main.go](cmd/testProject/main.go): application bootstrap, dependency wiring, server startup.
- [internal/config](internal/config): app-wide state container (`AppConfig`).
- [internal/db](internal/db): PostgreSQL connection and migrations.
- [internal/auth](internal/auth): Casbin setup, JWT parsing, auth middleware, RBAC model/policy files.
- [internal/user](internal/user): user domain (routes, DTOs, controller, service, repository).
- [internal/queue](internal/queue): queue model, queue manager, worker, email processor.
- [internal/email](internal/email): SMTP sender implementation.
- [internal/common](internal/common): reusable helpers (query parsing, templates, path helpers).
- [internal/cache](internal/cache): App state TTL cache wrapper over `sync.Map`.
- [internal/middleware](internal/middleware): middleware such as CORS.
- [internal/testutil](internal/testutil): test DB and assertion helpers.
- [templates/emails](templates/emails): email HTML templates.

### How Modules Are Wired

In startup, the app builds a `moduleStack` in [cmd/testProject/main.go](cmd/testProject/main.go):

- Build DB client.
- Build auth enforcer.
- Call `setAppState` for packages that need global app state.
- Build module dependencies in order:
	- `AuthPolicyRepository`
	- queue manager
	- user repository
	- user service
	- user controller
- Register routes for each module.

## 3. Request Lifecycle

Typical request path for protected user CRUD endpoints:

1. Gin route in [internal/user/handler.go](internal/user/handler.go) matches endpoint.
2. `auth.AuthenticateJWT()` middleware validates JWT and enforces RBAC.
3. Controller validates request payload/query/path parameters.
4. Service executes business logic.
5. Repository reads/writes DB using GORM.
6. Controller returns JSON response.

For `/api/me` endpoints, token parsing happens inside controller methods (`GetMyUserDetails` and `UpdateMyProfile`) rather than route middleware.

## 4. Quick Start

### Prerequisites

- Go `1.25.5` (from [go.mod](go.mod)).
- PostgreSQL instance.
- SMTP credentials if you want real email sending.

### Install dependencies

```bash
go mod tidy
```

### Create `.env`

At repository root, create `.env` with at least:

```env
SERVER_BASE_URL=localhost
SERVER_PORT=:8080

DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASS=postgres
DB_NAME=gotemplate

HMAC_SECRET=super-secret-key

SMTP_HOST=smtp.example.com
SMTP_PORT=587
SMTP_USERNAME=your-user@example.com
SMTP_PASSWORD=your-password
```

### Run app

```bash
go run ./cmd/testProject
```

Server starts at `http://localhost:8080` by default.

### Generate API documentation

This project uses Swagger/OpenAPI for API documentation. Generate the documentation files with:

```bash
swag init -g ./cmd/testProject/main.go --parseDependency --parseInternal
```

This command:
- Scans your Go code for Swagger annotations (starting with `// @`)
- Generates `docs/docs.go`, `docs/swagger.json`, and `docs/swagger.yaml`
- Makes documentation available at `http://localhost:8080/swagger/index.html` when the server runs

The `--parseDependency` and `--parseInternal` flags ensure all internal types and dependencies are properly documented.

**Note:** You'll need to install swag first if you haven't already:

```bash
go install github.com/swaggo/swag/cmd/swag@latest
```

## 5. Environment Variables

Used by runtime code:

- `SERVER_BASE_URL`: base host used in URL generation.
- `SERVER_PORT`: listen port (example `:8080`).
- `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASS`, `DB_NAME`: Postgres config.
- `HMAC_SECRET`: JWT signing key.
- `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`: SMTP mail transport.

## 6. User Module API

Routes are registered in [internal/user/handler.go](internal/user/handler.go).

### Public user auth/login routes

- `POST /api/users/login`
- `POST /api/users/forgot-password`
- `GET /api/users/verify-email/:token`
- `POST /api/users/send-verification-email`

### Protected user CRUD routes (RBAC enforced)

- `GET /api/users`
- `GET /api/users/:id`
- `POST /api/users`
- `PUT /api/users/:id`
- `DELETE /api/users/:id`

### Protected my profile routes

- `GET /api/me`
- `PUT /api/me`

### Query support for `GET /api/users`

Implemented by [internal/common/request.go](internal/common/request.go) and [internal/user/controller.go](internal/user/controller.go):

- Pagination: `page`, `limit`
- Ordering: `order` (`id`, `id_desc`, etc.)
- Global search: `search` across string fields
- Field conditions: `email`, `name`, `username`, `verified`, `role`

## 7. Authentication and Authorization

### JWT parsing

`ValidateAndParseToken` in [internal/auth/middleware.go](internal/auth/middleware.go) reads token from:

- `Authorization: Bearer <token>` header
- fallback cookie `jwt_token`

### RBAC enforcement

`AuthenticateJWT` in [internal/auth/middleware.go](internal/auth/middleware.go):

- maps HTTP method to action using `ActionFromMethod`
- derives object path using `ExtractBasePath`
- calls Casbin `Enforce(userID, object, action)`

Model and policy files:

- [internal/auth/rbac_model.conf](internal/auth/rbac_model.conf)
- [internal/auth/rbac_policy.csv](internal/auth/rbac_policy.csv)

### Status code semantics in this project

- `401`: missing/invalid/expired token in middleware-protected routes.
- `403`: token valid but role lacks policy permission.
- `409`: request conflicts with current resource state (for example, email already verified on resend).

## 8. Queue and Email Flow

User service methods enqueue email jobs:

- Reset password: `ResetPasswordAndSendEmail`
- Resend verification email: `ResendVerificationEmail`

Queue components:

- Job model in [internal/queue/model.go](internal/queue/model.go)
- Queue manager in [internal/queue/queue.go](internal/queue/queue.go)
- Worker in [internal/queue/worker.go](internal/queue/worker.go)
- Email processor in [internal/queue/email_processor.go](internal/queue/email_processor.go)
- SMTP sender in [internal/email/email.go](internal/email/email.go)

Important operational note:

- The queue stores jobs immediately via `AddJob`.
- A worker must be started to process pending jobs.
- Main bootstrap currently creates queue manager but does not automatically start a worker loop.

## 9. Running the App and Worker Concurrently

If you want password reset and verification email jobs to be processed automatically, the API and the worker need to run at the same time.

### Current repository state

This repository includes:

- **API entrypoint**: [cmd/testProject/main.go](cmd/testProject/main.go) - HTTP server with user management and queue job creation
- **Worker entrypoint**: [cmd/worker/main.go](cmd/worker/main.go) - Background processor for queued jobs
- **Queue implementation**: [internal/queue/queue.go](internal/queue/queue.go) - Database-backed job queue
- **Worker implementation**: [internal/queue/worker.go](internal/queue/worker.go) - Job processing engine

### Recommended process model

The cleanest production-style setup is:

1. Run the API in one process.
2. Run the worker in a second process.

This gives you:

- independent scaling of API and background jobs
- cleaner restart behavior
- simpler operational debugging
- the ability to keep the API responsive even if job processing slows down

### Practical workflow

#### Native Go Development

Use two terminal sessions from the repository root.

Terminal 1:

```bash
go run ./cmd/testProject
```

Terminal 2:

```bash
go run ./cmd/worker
```

#### Docker Development

Use Docker Compose to run both services (connecting to your local PostgreSQL):

```bash
docker-compose up --build
```

Or run individual services in separate terminals:

Terminal 1:
```bash
docker-compose up --build app
```

Terminal 2:
```bash
docker-compose up worker
```

Both approaches connect to your local PostgreSQL database automatically.

## 10. Testing Strategy

This codebase uses multiple test styles:

- Unit tests around helpers and focused logic in individual packages.
- Controller-level tests in [internal/user/controller_test.go](internal/user/controller_test.go) calling controller methods directly.
- HTTP integration-style tests in [cmd/testProject/user_test.go](cmd/testProject/user_test.go) using router `ServeHTTP`.

### Useful test commands

Run all tests:

```bash
go test ./...
```

Run route tests only:

```bash
go test ./cmd/testProject -run TestUserRoutes -v
```

Detect order-dependent test leaks:

```bash
go test ./cmd/testProject -shuffle=on -count=5 -run TestUserRoutes -v
```

### Test stability tips

- Prefer unique emails/usernames per test case.
- Clean up created rows with `t.Cleanup`.
- Avoid shared mutable assumptions between tests.
- If tests rely on cache-sensitive paths, account for cached data in assertions.

## 11. How to Add a New Module

Use the same module pattern as `user`:

1. Create package `internal/<module>`.
2. Add domain model and DTOs.
3. Implement repository interface + GORM implementation.
4. Implement service interface with business rules.
5. Implement controller for request/response mapping.
6. Add `RegisterRoutes` in module handler.
7. Add module to `moduleStack` in [cmd/testProject/main.go](cmd/testProject/main.go).
8. Instantiate repository/service/controller in `buildModule`.
9. Register module routes under `/api`.
10. Add tests at service/controller/route layers.

If the module needs app-level state, add a `SetState(*config.AppConfig)` function and include it in `stateFuncs` in [cmd/testProject/main.go](cmd/testProject/main.go).

## 12. Common Pitfalls and Troubleshooting

### `403` on routes you expect to allow

Check object/action matching in RBAC:

- Object is derived from request path via `ExtractBasePath`.
- Action is mapped from HTTP method.
- Policy must match route object and action for the user role.

### Template file not found in tests

Path helper `BuildPathFromWorkingDirectory` in [internal/common/request.go](internal/common/request.go) expects callsites to pass correctly rooted path fragments. Keep usage consistent across service methods.

### `go test ./...` fails, single test passes

Usually shared state leakage:

- reused emails/usernames causing unique constraint errors
- shared seeded users/tokens mutated across tests
- global app/cache/DB state affecting order

### JWT auth confusion (`401` vs `403`)

- `401` means not authenticated (bad or missing token).
- `403` means authenticated but forbidden by policy.

### Docker containers can't connect to local PostgreSQL

If Docker services fail to connect to your local PostgreSQL:

- **Mac/Windows**: Use `host.docker.internal` (already configured in docker-compose.yml)
- **Linux**: Change `DB_HOST` to `172.17.0.1` or use `--add-host=host.docker.internal:host-gateway` 
- **PostgreSQL config**: Ensure `postgresql.conf` has `listen_addresses = '*'` 
- **Authentication**: Check `pg_hba.conf` allows connections from Docker subnet (e.g., `172.17.0.0/16`)

## 13. Docker Deployment

### Local Development with Docker

To run the application within a Docker container, you will need to build the image and run the container.

When running Docker on a Mac with an ARM processor, you will need to use the buildx command to build the image for amd64. This is where the --platform option comes in handy.

"container-name" is typically the GitHub address of your project (e.g., `dmawardi/testProject`).

#### Build Docker container

```bash
docker build -t container-name .
```

#### For ARM processors

```bash
docker buildx build --platform linux/amd64 -t container-name .
```

#### Run container

```bash
docker run --publish 8080:8080 container-name
```

### Docker Compose Setup

Docker Compose builds and runs the main app and background worker containers, connecting to your local PostgreSQL database.

```bash
docker-compose up --build
```

This command starts:
- **Main app**: API server on port `8080` 
- **Worker**: Background job processor for emails

Both services connect to your local PostgreSQL instance via `host.docker.internal` (automatically configured in docker-compose.yml).

To run only specific services:

```bash
# Run only the main app
docker-compose up --build app

# Run only the worker
docker-compose up worker
```

**Prerequisites:**
- Local PostgreSQL running and accessible
- Database and user configured as specified in your `.env` file

**Database Connection Notes:**
- Docker containers connect to your local PostgreSQL via `host.docker.internal` (Mac/Windows) 
- On Linux, you may need to use `172.17.0.1` or `host.docker.internal` (Docker 20.10+)
- Ensure PostgreSQL accepts connections from Docker containers (check `pg_hba.conf` if needed)

**Environment Setup:** Ensure your `.env` file includes both database and SMTP settings:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASS=postgres
DB_NAME=gotemplate

SMTP_HOST=smtp.example.com
SMTP_PORT=587
SMTP_USERNAME=your-user@example.com
SMTP_PASSWORD=your-password
```

### Production Server Deployment

For production deployment, use the same `docker-compose.yml` file with environment-specific configuration.

#### Environment-Specific Setup

Create different environment files:

**Development (.env):**
```env
DB_HOST=localhost
DB_PORT=5432
SERVER_BASE_URL=localhost
SERVER_PORT=:8080
# ... other dev settings
```

**Production (.env.production):**
```env
DB_HOST=your-production-db-host.com
DB_PORT=5432
SERVER_BASE_URL=yourdomain.com
SERVER_PORT=:8080
# ... production settings with real credentials
```

#### Deployment Steps

1. **Build and push image:**
```bash
docker build -t your-registry/testProject:latest .
docker push your-registry/testProject:latest
```

2. **Update compose file for production:**
```bash
# Replace "build: ." with "image: your-registry/testProject:latest" in services
sed -i 's/build: ./image: your-registry\/testProject:latest/' docker-compose.yml
```

3. **Deploy with production environment:**
```bash
# Copy production environment
cp .env.production .env

# Deploy
docker-compose up -d
```