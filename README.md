# User Management Microservice

A Go microservice providing user authentication, authorization, role management, and security policy enforcement. Built with PostgreSQL, Redis, Kafka, and OpenTelemetry.

---

## Table of Contents

- [Features](#features)
- [Architecture](#architecture)
- [Project Structure](#project-structure)
- [Prerequisites](#prerequisites)
- [Configuration](#configuration)
- [Getting Started](#getting-started)
- [API Reference](#api-reference)
- [Middleware](#middleware)
- [Kafka Events](#kafka-events)
- [OpenTelemetry](#opentelemetry)
- [Security Policy Enforcement](#security-policy-enforcement)
- [Build and Deploy](#build-and-deploy)

---

## Features

| Feature | Description |
|---------|-------------|
| **User CRUD** | Create, read, update, delete users with email/username uniqueness |
| **Role CRUD** | Create, read, update, delete roles; assign/remove roles to/from users |
| **Security Policy CRUD** | Manage security policies; link/unlink policies to users |
| **Authentication** | Username/password login with bcrypt password hashing |
| **JWT Tokens** | HS256 access tokens + one-time-use refresh tokens with rotation |
| **Authorization** | Role-based access control via middleware |
| **Idempotency** | `Idempotency-Key` header support on create/delete operations |
| **Pagination** | `page` and `page_size` query parameters on all list endpoints |
| **Caching** | Redis-backed read-through cache on user, role, and policy lookups |
| **Kafka Integration** | Domain event publishing for inter-service communication |
| **OpenTelemetry** | Distributed tracing across HTTP, DB, cache, and Kafka operations |
| **User Expiry** | Account expiry, password expiry, idle timeout, and inactivity lock |
| **Graceful Shutdown** | Clean teardown of HTTP server, DB pool, Redis, Kafka, and OTEL exporter |

---

## Architecture

```
┌──────────┐    ┌────────────────────────────────────────────────────┐
│  Client   │───▶│  HTTP Server (gorilla/mux)                        │
└──────────┘    │                                                    │
                │  Middleware Chain:                                  │
                │   CORS → Content-Type → Logger → Pagination → Auth │
                │   → Idempotency (on POST/DELETE)                   │
                │                                                    │
                │  ┌──────────┐  ┌─────────────┐  ┌──────────────┐  │
                │  │ Handlers │─▶│  Services    │─▶│ Repositories │  │
                │  └──────────┘  └──────┬──────┘  └──────┬───────┘  │
                │                       │                 │          │
                └───────────────────────┼─────────────────┼──────────┘
                                        │                 │
                          ┌─────────────┼─────────────────┼──────────┐
                          │             ▼                 ▼          │
                          │  ┌───────────────┐  ┌──────────────┐    │
                          │  │  Redis Cache   │  │  PostgreSQL  │    │
                          │  └───────────────┘  └──────────────┘    │
                          │             │                            │
                          │             ▼                            │
                          │  ┌───────────────┐  ┌──────────────┐    │
                          │  │    Kafka       │  │  OpenTelemetry│   │
                          │  │   Producer     │  │  OTLP Export  │   │
                          │  └───────────────┘  └──────────────┘    │
                          └─────────────────────────────────────────┘
```

---

## Project Structure

```
user-management/
├── cmd/
│   └── main.go                          # Application entry point
├── internal/
│   ├── auth/
│   │   ├── jwt.go                       # JWT access/refresh token generation and validation
│   │   └── password.go                  # Bcrypt password hashing and verification
│   ├── cache/
│   │   └── redis.go                     # Redis client with get/set/delete and tracing
│   ├── config/
│   │   └── config.go                    # Environment-based configuration loader
│   ├── database/
│   │   └── postgres.go                  # PostgreSQL connection pool and auto-migration
│   ├── handler/
│   │   ├── health_handler.go            # GET /health and GET /ready
│   │   ├── helpers.go                   # JSON response/request utilities
│   │   ├── role_handler.go              # Role CRUD + user-role assignment HTTP handlers
│   │   ├── security_policy_handler.go   # Security policy CRUD + user-policy link handlers
│   │   └── user_handler.go             # User CRUD, login, refresh, change-password handlers
│   ├── kafka/
│   │   └── kafka.go                     # Kafka producer and consumer with tracing
│   ├── middleware/
│   │   ├── auth.go                      # JWT bearer token validation middleware
│   │   ├── cors.go                      # CORS and content-type middleware
│   │   ├── idempotency.go              # Idempotency-Key header deduplication
│   │   ├── logging.go                   # Request/response logging with trace context
│   │   └── pagination.go               # Page/page_size query parameter extraction
│   ├── models/
│   │   ├── common.go                    # PaginationParams, PaginatedResponse, APIResponse
│   │   ├── role.go                      # Role, UserRole, request types
│   │   ├── security_policy.go           # SecurityPolicy, UserSecurityPolicy, request types
│   │   └── user.go                      # User, login/token request/response types
│   ├── repository/
│   │   ├── idempotency_repo.go          # Idempotency key lookup and storage
│   │   ├── role_repo.go                 # Role and user_roles table operations
│   │   ├── security_policy_repo.go      # Security policy and user_security_policies ops
│   │   ├── token_repo.go               # Refresh token storage, lookup, purge
│   │   └── user_repo.go                # User table CRUD with pagination
│   ├── router/
│   │   └── router.go                    # Route definitions and middleware wiring
│   ├── service/
│   │   ├── role_service.go              # Role business logic with cache
│   │   ├── security_policy_service.go   # Security policy business logic with cache
│   │   └── user_service.go             # User business logic, auth, expiry checks, events
│   └── telemetry/
│       └── tracer.go                    # OpenTelemetry OTLP gRPC tracer initialization
├── docker-compose.yml                   # Full stack: Postgres, Redis, Kafka, app
├── Dockerfile                           # Multi-stage Alpine build
├── Makefile                             # Build, test, lint, docker targets
├── go.mod
├── go.sum
└── README.md
```

---

## Prerequisites

- **Go** 1.21+
- **PostgreSQL** 16+
- **Redis** 7+
- **Kafka** 3.x (optional, for inter-service events)
- **Docker** and **Docker Compose** (optional, for containerized setup)

---

## Configuration

All configuration is via environment variables. Defaults are provided for local development.

### Server

| Variable | Default | Description |
|----------|---------|-------------|
| `SERVER_PORT` | `8080` | HTTP listen port |
| `SERVER_READ_TIMEOUT` | `15s` | HTTP read timeout (Go duration) |
| `SERVER_WRITE_TIMEOUT` | `15s` | HTTP write timeout (Go duration) |

### PostgreSQL

| Variable | Default | Description |
|----------|---------|-------------|
| `DB_HOST` | `localhost` | Database host |
| `DB_PORT` | `5432` | Database port |
| `DB_USER` | `usermgmt` | Database user |
| `DB_PASSWORD` | _(empty)_ | Database password |
| `DB_NAME` | `usermanagement` | Database name |
| `DB_SSL_MODE` | `disable` | SSL mode (`disable`, `require`, `verify-full`) |
| `DB_MAX_CONNS` | `20` | Maximum connection pool size |

### Redis

| Variable | Default | Description |
|----------|---------|-------------|
| `REDIS_ADDR` | `localhost:6379` | Redis address |
| `REDIS_PASSWORD` | _(empty)_ | Redis password |
| `REDIS_DB` | `0` | Redis database number |
| `REDIS_CACHE_TTL` | `10m` | Cache entry TTL (Go duration) |

### JWT

| Variable | Default | Description |
|----------|---------|-------------|
| `JWT_SECRET_KEY` | **required** | HMAC-SHA256 signing key |
| `JWT_ACCESS_EXPIRY` | `30m` | Access token lifetime |
| `JWT_REFRESH_EXPIRY` | `168h` | Refresh token lifetime (7 days) |
| `JWT_ISSUER` | `user-management-svc` | Token issuer claim |

### Kafka

| Variable | Default | Description |
|----------|---------|-------------|
| `KAFKA_BROKERS` | `localhost:9092` | Comma-separated broker list |
| `KAFKA_CONSUMER_GROUP` | `user-mgmt-group` | Consumer group ID |
| `KAFKA_TOPIC_PREFIX` | `usermgmt` | Prefix for all topic names |

### OpenTelemetry

| Variable | Default | Description |
|----------|---------|-------------|
| `OTEL_ENABLED` | `false` | Enable/disable tracing |
| `OTEL_EXPORTER_ADDR` | `localhost:4317` | OTLP gRPC collector address |
| `OTEL_SERVICE_NAME` | `user-management` | Service name in traces |

---

## Getting Started

### Option 1: Docker Compose (recommended)

```bash
cd user-management
docker-compose up --build
```

This starts PostgreSQL, Redis, Kafka, and the service. The API will be available at `http://localhost:8080`.

### Option 2: Local Development

1. Start PostgreSQL, Redis, and (optionally) Kafka locally.

2. Set required environment variables:
   ```bash
   export DB_PASSWORD=your_db_password
   export JWT_SECRET_KEY=your-secret-key-min-32-chars
   ```

3. Build and run:
   ```bash
   make build
   make run
   ```

### Verify

```bash
curl http://localhost:8080/health
# {"status":"healthy","service":"user-management"}

curl http://localhost:8080/ready
# {"status":"ready"}
```

---

## API Reference

Base URL: `http://localhost:8080`

### Authentication (public)

| Method | Endpoint | Description |
|--------|----------|-------------|
| `POST` | `/api/v1/auth/login` | Authenticate and receive tokens |
| `POST` | `/api/v1/auth/refresh` | Rotate refresh token and get new access token |

#### POST /api/v1/auth/login

```json
// Request
{
  "username": "johndoe",
  "password": "securepass123"
}

// Response 200
{
  "success": true,
  "data": {
    "access_token": "eyJhbGciOi...",
    "refresh_token": "a1b2c3d4...",
    "expires_in": 1800
  }
}
```

#### POST /api/v1/auth/refresh

```json
// Request
{
  "refresh_token": "a1b2c3d4..."
}

// Response 200
{
  "success": true,
  "data": {
    "access_token": "eyJhbGciOi...",
    "refresh_token": "e5f6g7h8...",
    "expires_in": 1800
  }
}
```

---

### Users (requires `Authorization: Bearer <token>`)

| Method | Endpoint | Description | Idempotent |
|--------|----------|-------------|------------|
| `POST` | `/api/v1/users` | Create a user | Yes |
| `GET` | `/api/v1/users` | List users (paginated) | - |
| `GET` | `/api/v1/users/{id}` | Get user by ID | - |
| `PUT` | `/api/v1/users/{id}` | Update user | - |
| `DELETE` | `/api/v1/users/{id}` | Delete user | Yes |
| `POST` | `/api/v1/users/{id}/change-password` | Change password | - |

#### POST /api/v1/users

```json
// Request
// Header: Idempotency-Key: <unique-key> (optional)
{
  "username": "janedoe",
  "email": "jane@example.com",
  "password": "MyStr0ngP@ss",
  "first_name": "Jane",
  "last_name": "Doe",
  "role_id": "optional-uuid"
}

// Response 201
{
  "success": true,
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "username": "janedoe",
    "email": "jane@example.com",
    "first_name": "Jane",
    "last_name": "Doe",
    "is_active": true,
    "password_set_at": "2026-04-24T10:00:00Z",
    "created_at": "2026-04-24T10:00:00Z",
    "updated_at": "2026-04-24T10:00:00Z"
  }
}
```

#### GET /api/v1/users?page=1&page_size=20

```json
// Response 200
{
  "data": [ ... ],
  "page": 1,
  "page_size": 20,
  "total_count": 42,
  "total_pages": 3
}
```

#### POST /api/v1/users/{id}/change-password

```json
// Request (only the authenticated user can change their own password)
{
  "old_password": "MyStr0ngP@ss",
  "new_password": "N3wStr0ngP@ss!"
}
```

---

### Roles (requires `Authorization: Bearer <token>`)

| Method | Endpoint | Description | Idempotent |
|--------|----------|-------------|------------|
| `POST` | `/api/v1/roles` | Create a role | Yes |
| `GET` | `/api/v1/roles` | List roles (paginated) | - |
| `GET` | `/api/v1/roles/{id}` | Get role by ID | - |
| `PUT` | `/api/v1/roles/{id}` | Update role | - |
| `DELETE` | `/api/v1/roles/{id}` | Delete role | Yes |

#### POST /api/v1/roles

```json
// Request
{
  "name": "admin",
  "description": "Full system administrator"
}
```

### User-Role Assignment

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/api/v1/users/{id}/roles` | Get roles for a user |
| `POST` | `/api/v1/users/{id}/roles` | Assign a role to a user |
| `DELETE` | `/api/v1/users/{id}/roles/{roleId}` | Remove a role from a user |

#### POST /api/v1/users/{id}/roles

```json
// Request
{
  "role_id": "role-uuid-here"
}
```

---

### Security Policies (requires `Authorization: Bearer <token>`)

| Method | Endpoint | Description | Idempotent |
|--------|----------|-------------|------------|
| `POST` | `/api/v1/security-policies` | Create a policy | Yes |
| `GET` | `/api/v1/security-policies` | List policies (paginated) | - |
| `GET` | `/api/v1/security-policies/{id}` | Get policy by ID | - |
| `PUT` | `/api/v1/security-policies/{id}` | Update policy | - |
| `DELETE` | `/api/v1/security-policies/{id}` | Delete policy | Yes |

#### POST /api/v1/security-policies

```json
// Request
{
  "name": "standard-policy",
  "description": "Default security policy",
  "account_expiry_days": 365,
  "password_expiry_days": 90,
  "idle_timeout_minutes": 30,
  "inactivity_lock_days": 30,
  "max_login_attempts": 5,
  "lockout_duration_minutes": 15
}
```

### User-Policy Linking

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/api/v1/users/{id}/security-policies` | Get policies for a user |
| `POST` | `/api/v1/users/{id}/security-policies` | Link a policy to a user |
| `DELETE` | `/api/v1/users/{id}/security-policies/{policyId}` | Unlink a policy from a user |

#### POST /api/v1/users/{id}/security-policies

```json
// Request
{
  "security_policy_id": "policy-uuid-here"
}
```

---

### Health

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/health` | Service health check |
| `GET` | `/ready` | Readiness probe |

---

## Middleware

The middleware chain is applied in this order:

| Order | Middleware | Description |
|-------|-----------|-------------|
| 1 | **CORS** | Sets `Access-Control-Allow-*` headers; handles preflight `OPTIONS` |
| 2 | **Content-Type** | Sets `Content-Type: application/json` on all responses |
| 3 | **Request Logger** | Logs method, path, status code, duration; creates OTEL span |
| 4 | **Pagination** | Extracts `page` (default 1) and `page_size` (default 20, max 100) |
| 5 | **Auth** | Validates `Authorization: Bearer <JWT>` on protected routes |
| 6 | **Idempotency** | Checks `Idempotency-Key` header on POST/DELETE for deduplication |

### Idempotency

Send an `Idempotency-Key` header with a unique value (e.g., UUID) on create and delete requests. If the same key is sent again, the original response is replayed without executing the operation a second time.

```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Authorization: Bearer <token>" \
  -H "Idempotency-Key: 550e8400-e29b-41d4-a716-446655440000" \
  -H "Content-Type: application/json" \
  -d '{"username":"test","email":"test@example.com","password":"Test1234!"}'
```

Replayed responses include the header `X-Idempotent-Replayed: true`.

---

## Kafka Events

The service publishes domain events to Kafka topics for inter-service communication.

| Topic | Event Type | Payload |
|-------|-----------|---------|
| `usermgmt.users` | `user.created` | `{ "user_id": "...", "username": "..." }` |
| `usermgmt.users` | `user.updated` | `{ "user_id": "..." }` |
| `usermgmt.users` | `user.deleted` | `{ "user_id": "..." }` |

Event envelope structure:

```json
{
  "type": "user.created",
  "payload": { "user_id": "...", "username": "..." },
  "timestamp": "2026-04-24T10:00:00Z"
}
```

A Kafka consumer is also available (`kafka.NewConsumer`) for subscribing to events from other services.

---

## OpenTelemetry

When `OTEL_ENABLED=true`, the service exports traces via OTLP gRPC to the configured collector.

Traced operations include:

- Every HTTP request (`middleware.RequestLogger`)
- JWT token validation (`middleware.Auth`)
- Database queries (`repository.*`)
- Redis cache get/set/delete (`cache.*`)
- Kafka publish and consume (`kafka.*`)
- Business logic (`service.*`)

Spans include attributes such as `http.method`, `http.path`, `http.status_code`, `db.host`, `cache.key`, `kafka.topic`, `user.id`, etc.

---

## Security Policy Enforcement

When a security policy is linked to a user, the following checks are enforced at login time:

| Policy Field | Behavior |
|-------------|----------|
| `account_expiry_days` | Sets `expires_at` on the user; login is rejected after expiry |
| `password_expiry_days` | Compares `password_set_at` + expiry days against current time; forces password change |
| `idle_timeout_minutes` | Configurable idle timeout for session-level enforcement |
| `inactivity_lock_days` | Compares `last_activity_at` + lock days; locks account if exceeded |
| `max_login_attempts` | Maximum failed login attempts before lockout |
| `lockout_duration_minutes` | Duration of lockout after max attempts exceeded |

The `last_activity_at` field is updated on authenticated API calls to track user activity.

---

## Database Schema

Auto-migrated on startup. Tables created:

| Table | Purpose |
|-------|---------|
| `users` | User accounts with credentials, timestamps, and expiry |
| `roles` | Named permission groupings |
| `user_roles` | Many-to-many link between users and roles |
| `security_policies` | Expiry, timeout, and lockout rules |
| `user_security_policies` | Many-to-many link between users and policies |
| `refresh_tokens` | Hashed refresh tokens with expiry |
| `idempotency_keys` | Processed request deduplication records |

---

## Build and Deploy

### Makefile Targets

```bash
make build          # Build binary to ./build/user-management
make run            # Build and run locally
make test           # Run all tests with race detector
make clean          # Remove build artifacts
make tidy           # Run go mod tidy
make docker-build   # Build Docker image
make docker-run     # Run Docker container with default env
make lint           # Run golangci-lint
```

### Docker

```bash
# Build image
docker build -t user-management:latest .

# Run with environment variables
docker run --rm -p 8080:8080 \
  -e JWT_SECRET_KEY=your-secret-key \
  -e DB_HOST=your-db-host \
  -e DB_PASSWORD=your-db-password \
  -e REDIS_ADDR=your-redis:6379 \
  user-management:latest
```

### Docker Compose

```bash
# Start full stack (Postgres + Redis + Kafka + App)
docker-compose up --build

# Stop and remove volumes
docker-compose down -v
```
