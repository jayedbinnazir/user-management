# User Management Service

A production-ready Go/Gin user management service built for large-scale, microservice-first architecture. Handles authentication, session management, role-based access control, OAuth 2.0 social login, and profile picture versioning.

---

## Table of Contents

- [Architecture Overview](#architecture-overview)
- [Tech Stack](#tech-stack)
- [Project Structure](#project-structure)
- [Getting Started](#getting-started)
- [Configuration](#configuration)
- [Running with Docker](#running-with-docker)
- [Database Migrations](#database-migrations)
- [API Reference](#api-reference)
- [Session & Auth Design](#session--auth-design)
- [Storage](#storage)
- [Roles & Permissions](#roles--permissions)
- [Nginx](#nginx)

---

## Architecture Overview

Vertical slice per feature (`auth`, `user`, `role`). Each feature owns its domain model, DTOs, repository, service, handler, middleware, and routes. Dependencies (DB, Redis session store, storage) are injected manually at the route level — no DI container.

```
Request → Nginx → Gin Router
  → LoadSession middleware (every request)
  → Feature Handler
    → Service (business logic)
      → Repository (SQL)
      → Storage (local / S3)
```

Designed to be split into separate microservices later. Each feature slice is already self-contained.

---

## Tech Stack

| Concern | Choice |
|---|---|
| Language | Go 1.25 |
| HTTP Framework | Gin |
| Database | PostgreSQL (`lib/pq`, `database/sql`) |
| Sessions | Redis (`go-redis/v9`) |
| OAuth 2.0 | `golang.org/x/oauth2` |
| Password hashing | `bcrypt` |
| File storage | Local filesystem or AWS S3 (`aws-sdk-go-v2`) |
| Configuration | Viper (YAML + `.env` + OS env) |
| Reverse proxy | Nginx |
| Containerization | Docker + Docker Compose |

---

## Project Structure

```
.
├── cmd/api/main.go                  # Entry point — Server struct, graceful shutdown
├── configs/
│   ├── config.yaml                  # Base config (all environments)
│   ├── config.dev.yaml              # Dev overrides
│   ├── config.prod.yaml             # Prod overrides
│   └── config.test.yaml             # Test overrides
├── internal/
│   ├── auth/
│   │   ├── domain/                  # OAuthProvider, OAuthAccount, Token, Claims
│   │   ├── dto/                     # RegisterRequest, LoginRequest, SessionResponse
│   │   ├── handler/                 # auth_handler.go, oauth_handler.go
│   │   ├── middleware/              # LoadSession, RequireAuth, RequireRole, SessionFrom
│   │   ├── repository/              # auth_repository.go (full SQL)
│   │   ├── service/                 # auth_service.go, oauth_service.go
│   │   └── routes.go
│   ├── user/
│   │   ├── domain/                  # User, ProfilePicture
│   │   ├── dto/                     # CreateUserRequest, UpdateUserRequest, UserResponse
│   │   ├── handler/                 # user_handler.go (CRUD + avatar)
│   │   ├── middleware/              # SelfOrAdmin
│   │   ├── repository/              # user_repository.go (full SQL)
│   │   ├── service/                 # user_service.go
│   │   └── routes.go
│   ├── role/
│   │   ├── domain/                  # Role
│   │   ├── dto/                     # CreateRoleRequest, RoleResponse
│   │   ├── handler/                 # role_handler.go (CRUD)
│   │   ├── repository/              # role_repository.go (full SQL)
│   │   ├── service/                 # role_service.go (system role protection)
│   │   └── routes.go
│   ├── config/config.go             # Config structs + multi-env Viper loader
│   └── middleware/error_handler.go  # Centralized error classification middleware
├── migrations/
│   ├── 001_create_roles.{up,down}.sql
│   ├── 002_create_users.{up,down}.sql
│   ├── 003_create_user_role.{up,down}.sql
│   ├── 004_create_user_profile_pictures.{up,down}.sql
│   └── 005_create_oauth_accounts.{up,down}.sql
├── pkg/
│   ├── database/                    # ConnectDb
│   ├── errors/errors.go             # AppError constructors
│   ├── response/response.go         # Success / Error helpers
│   ├── session/session.go           # Session struct + Redis Store
│   ├── storage/                     # Storage interface, local.go, s3.go
│   └── store/redis.go               # ConnectRedis
├── nginx/nginx.conf
├── docker-compose.yml
├── docker-compose.dev.yml
├── docker-compose.prod.yml
└── docker-compose.test.yml
```

---

## Getting Started

### Prerequisites

- Go 1.25+
- Docker & Docker Compose
- PostgreSQL 15+
- Redis 7+

### Local (without Docker)

```bash
# 1. Clone
git clone https://github.com/jayedbinnazir/user-management.git
cd user-management

# 2. Install dependencies
go mod download

# 3. Copy and fill env file
cp .env.dev.example .env.dev
# Edit .env.dev with your secrets (see Configuration section)

# 4. Run migrations (psql or any migration tool)
psql -U postgres -d gin_users -f migrations/001_create_roles.up.sql
psql -U postgres -d gin_users -f migrations/002_create_users.up.sql
psql -U postgres -d gin_users -f migrations/003_create_user_role.up.sql
psql -U postgres -d gin_users -f migrations/004_create_user_profile_pictures.up.sql
psql -U postgres -d gin_users -f migrations/005_create_oauth_accounts.up.sql

# 5. Run
APP_ENV=dev go run ./cmd/api
```

---

## Configuration

Configuration is layered in priority order (highest wins):

```
OS environment variables
  > .env.{APP_ENV} file
    > configs/config.{APP_ENV}.yaml
      > configs/config.yaml (base)
```

Set `APP_ENV` to `dev`, `prod`, or `test`. Defaults to `dev`.

### `.env.dev` example

```env
DATABASE_PASSWORD=your_db_password
JWT_SECRET=change_me_in_production

OAUTH_GOOGLE_CLIENT_ID=your_google_client_id
OAUTH_GOOGLE_CLIENT_SECRET=your_google_client_secret

OAUTH_FACEBOOK_CLIENT_ID=your_facebook_app_id
OAUTH_FACEBOOK_CLIENT_SECRET=your_facebook_app_secret

OAUTH_INSTAGRAM_CLIENT_ID=your_instagram_app_id
OAUTH_INSTAGRAM_CLIENT_SECRET=your_instagram_app_secret

# For S3 (optional — leave blank to use local storage)
STORAGE_PROVIDER=local
STORAGE_S3_ACCESS_KEY=
STORAGE_S3_SECRET_KEY=
STORAGE_S3_BUCKET=
STORAGE_S3_REGION=us-east-1
```

### Key `config.yaml` fields

```yaml
server:
  port: 8080

database:
  host: localhost
  port: 5432
  user: postgres
  name: gin_users
  dbssl: false

session:
  cookie_name: sid
  max_age: 86400      # seconds (24h)
  secure: false       # set true in production (HTTPS only)
  http_only: true
  same_site: lax

storage:
  provider: local     # or "s3"
  local:
    base_path: ./uploads
    base_url: http://localhost:8080/uploads
```

---

## Running with Docker

### Development

```bash
APP_ENV=dev docker compose -f docker-compose.dev.yml up --build
```

### Production

```bash
APP_ENV=prod docker compose -f docker-compose.prod.yml up -d --build
```

### Test

```bash
APP_ENV=test docker compose -f docker-compose.test.yml up --build
```

Services started by Docker Compose:
- `users-app` — Go API on port 8080
- `postgres` — PostgreSQL 15
- `redis` — Redis 7
- `nginx` — Reverse proxy on port 80

---

## Database Migrations

Migrations are plain SQL files. Run them in order against your database.

| File | Creates |
|---|---|
| `001_create_roles` | `roles` table + seeds 4 system roles |
| `002_create_users` | `users` table (nullable email/password for OAuth-only users, `is_guest` flag) |
| `003_create_user_role` | `user_role` join table with cascade deletes |
| `004_create_user_profile_pictures` | `user_profile_pictures` history table |
| `005_create_oauth_accounts` | `oauth_accounts` table (unique per provider+user_id) |

Down files are provided for each migration for rollback.

---

## API Reference

Base path: `/api/v1`

### Health

| Method | Path | Auth | Description |
|---|---|---|---|
| GET | `/health` | None | Liveness check |

### Auth — `/api/v1/auth`

| Method | Path | Auth | Description |
|---|---|---|---|
| POST | `/auth/register` | None | Email + password registration |
| POST | `/auth/login` | None | Email + password login |
| POST | `/auth/logout` | None | Destroy session |
| POST | `/auth/guest` | None | Create anonymous guest session |
| GET | `/auth/me` | Required | Current session info |
| GET | `/auth/oauth/google` | None | Redirect to Google OAuth |
| GET | `/auth/oauth/google/callback` | None | Google OAuth callback |
| GET | `/auth/oauth/facebook` | None | Redirect to Facebook OAuth |
| GET | `/auth/oauth/facebook/callback` | None | Facebook OAuth callback |
| GET | `/auth/oauth/instagram` | None | Redirect to Instagram OAuth |
| GET | `/auth/oauth/instagram/callback` | None | Instagram OAuth callback |

**Register request:**
```json
{ "name": "Jane Doe", "email": "jane@example.com", "password": "secret123" }
```

**Login response** (same for OAuth callback):
```json
{
  "session_id": "uuid",
  "user_id": 1,
  "email": "jane@example.com",
  "roles": ["customer"]
}
```
The session ID is also set as an `HttpOnly` cookie (`sid`). Mobile clients use it in the `Authorization: Bearer <session_id>` header.

---

### Users — `/api/v1/users`

| Method | Path | Auth | Description |
|---|---|---|---|
| GET | `/users` | admin / super_admin | List users (paginated, searchable) |
| POST | `/users` | admin / super_admin | Create user with roles |
| GET | `/users/:id` | Public | Get user by ID |
| PATCH | `/users/:id` | Self or admin | Update name / email / is_active |
| DELETE | `/users/:id` | admin / super_admin | Hard delete user |
| PUT | `/users/:id/avatar` | Self or admin | Upload new profile picture (kept in history) |
| GET | `/users/:id/avatars` | Public | Full avatar upload history |

**List query params:** `?limit=20&offset=0&search=jane`

**Create user request:**
```json
{
  "name": "Jane Doe",
  "email": "jane@example.com",
  "password": "secret123",
  "roles": ["customer"]
}
```

**Update user request** (all fields optional):
```json
{ "name": "Jane Smith", "email": "new@example.com", "is_active": false }
```

**Avatar upload:** `multipart/form-data`, field name `avatar`. Max 5 MB. Allowed types: `jpg`, `png`, `webp`. Previous avatars are never deleted.

Storage key pattern: `{user_id}/profile_pictures/{timestamp}.{ext}`

---

### Roles — `/api/v1/roles`

| Method | Path | Auth | Description |
|---|---|---|---|
| GET | `/roles` | Public | List all roles |
| GET | `/roles/:id` | Public | Get role by ID |
| POST | `/roles` | super_admin | Create custom role |
| PATCH | `/roles/:id` | super_admin | Update role name/description |
| DELETE | `/roles/:id` | super_admin | Delete custom role |

System roles (`customer`, `seller`, `admin`, `super_admin`) cannot be renamed or deleted.

---

## Session & Auth Design

Sessions are opaque UUIDs stored in Redis (key `session:{uuid}`). The session struct holds:

```
ID, UserID (*int64), Email, Roles []string, IsGuest bool, CreatedAt, ExpiresAt
```

**Dual transport** — same session ID, same Redis lookup:
- Web: `HttpOnly` cookie (`sid`)
- Mobile: `Authorization: Bearer <session_id>` header

**Guest sessions** — `UserID = nil`, `IsGuest = true`. Issued automatically on `POST /auth/guest`. When a guest logs in, the guest session is deleted and replaced with an authenticated one. Guest session data (e.g. cart) can be merged at the application layer before deletion.

**OAuth flow:**
1. Client hits `GET /auth/oauth/{provider}` → redirected to provider with CSRF state token stored in Redis (10 min TTL, atomic delete-on-read).
2. Provider redirects back to callback → state validated, user info fetched, user found or created, session created.

---

## Storage

The `Storage` interface is:

```go
Upload(ctx, key, reader, size, contentType) (url string, err error)
Delete(ctx, key) error
URL(key) string
```

Switch providers by setting `STORAGE_PROVIDER`:

| Value | Behaviour |
|---|---|
| `local` | Files written to `./uploads/`. Served at `/uploads/` by Gin (dev) or Nginx (prod). |
| `s3` | Files uploaded to AWS S3. Requires `STORAGE_S3_*` env vars. Returns public S3 URL. |

No code changes needed to switch — only config.

---

## Roles & Permissions

Four system roles seeded at migration time:

| Role | Access |
|---|---|
| `customer` | Browse, buy without registration, chat |
| `seller` | List products, chat with customers |
| `admin` | Manage users and platform content |
| `super_admin` | Full access including role management |

Custom roles can be created by `super_admin` via the roles API. A user can hold multiple roles simultaneously.

---

## Nginx

`nginx/nginx.conf` rate-limit zones:

| Zone | Limit | Applied to |
|---|---|---|
| `auth` | 5 req/min | `/api/v1/auth/register`, `/api/v1/auth/login` |
| `uploads` | 10 req/min | `/api/v1/users/*/avatar` |
| `api` | 30 req/s | All other `/api/` routes |

WebSocket `Upgrade` headers are forwarded on all API routes for future real-time features (messenger, notifications, video calling).

Static uploads are served directly by Nginx with a 30-day cache header (`Cache-Control: public, immutable`). In production, replace the `/uploads/` block with a CDN or S3 pre-signed URL.
