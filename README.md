# 🌐 Social Network REST API & Web Client

![Go](https://img.shields.io/badge/Go-1.26.2-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Chi](https://img.shields.io/badge/Router-Chi%20v5-00A86B?style=for-the-badge)
![PostgreSQL](https://img.shields.io/badge/Database-PostgreSQL%2018-316192?style=for-the-badge&logo=postgresql&logoColor=white)
![Redis](https://img.shields.io/badge/Cache-Redis%206.2-DC382D?style=for-the-badge&logo=redis&logoColor=white)
![React](https://img.shields.io/badge/Frontend-React%20%2B%20Vite-61DAFB?style=for-the-badge&logo=react&logoColor=black)
![Swagger](https://img.shields.io/badge/Docs-Swagger%202.0-85EA2D?style=for-the-badge&logo=swagger&logoColor=black)
![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?style=for-the-badge&logo=docker&logoColor=white)

A full-stack **RESTful Social Networking API** built with **Go** (`chi/v5`, PostgreSQL, Redis) and a **React + Vite** confirmation client. The service implements stateless JWT authentication, role-based access control (RBAC), transactional account activation emails, Redis look-aside caching, per-IP rate limiting, optimistic concurrency control, and Docker/AWS CodeBuild deployment pipelines[cite: 1].

---

## 📖 Table of Contents

- [Overview](#-overview)
- [Implemented Features](#-implemented-features)
- [Tech Stack](#-tech-stack)
- [Project Structure](#-project-structure)
- [Architecture](#-architecture)
- [API Endpoints](#-api-endpoints)
- [Running the Project](#️-running-the-project)
- [API Documentation & Observability](#-api-documentation--observability)
- [Testing & Concurrency Verification](#-testing--concurrency-verification)
- [CI/CD & Deployment](#-cicd--deployment)
- [Author](#-author)

---

## 📌 Overview

Modern social platforms require low-latency feed aggregation, safe concurrent updates, strict access control, and resilient background workflows.

This project provides an end-to-end backend and account-activation frontend for a social platform:
- **Layered Go Backend (`cmd/api`, `internal/`):** Separates HTTP routing, middleware, storage interfaces, Redis cache adapters, and email delivery providers[cite: 1].
- **Transactional Onboarding & Saga Rollback:** User registration atomically persists the user and a SHA-256 hashed activation token in PostgreSQL, sends an invitation email via Mailtrap or Resend, and rolls back the user record if email delivery fails[cite: 1].
- **React Confirmation Client (`web/`):** Vite-powered React application handling `/confirm/:token` account activation links with CORS support[cite: 1].

---

## ✨ Implemented Features

- **Authentication & Account Activation:**
  - User registration (`POST /v1/authentication/user`) with bcrypt password hashing and SHA-256 hashed invitation tokens[cite: 1].
  - Email verification (`PUT /v1/users/activate/{token}`) backed by HTML email templates (`user_invitation.tmpl`) via Mailtrap and Resend[cite: 1].
  - Stateless JWT token generation (`POST /v1/authentication/token`) and `Bearer` token authentication middleware[cite: 1].
  - HTTP Basic Auth protection for operational endpoints (`/v1/swagger/*` and `/v1/debug/vars`)[cite: 1].
- **Role-Based Access Control (RBAC) & Ownership:**
  - Hierarchical roles (`user`, `moderator`, `admin`) stored in PostgreSQL[cite: 1].
  - Resource ownership middleware allowing post authors to manage their own posts, moderators to update posts, and admins to update or delete posts[cite: 1].
- **Posts, Comments & Optimistic Concurrency:**
  - Full CRUD for posts with payload validation (`go-playground/validator/v10`).
  - Optimistic concurrency control using a `version` column on posts (`409 Conflict` on concurrent write collisions)[cite: 1].
  - Nested comments (`POST /v1/posts/{post_id}/comment`) returned alongside post details[cite: 1].
- **Social Graph & Filtered User Feed:**
  - Follow and unfollow relationships (`PUT /v1/users/{user_id}/follow`, `PUT /v1/users/{user_id}/unfollow`)[cite: 1].
  - Personalized feed (`GET /v1/users/feed`) aggregating posts from followed users and the user's own posts with `limit`, `offset`, chronological `sort` (`asc`/`desc`), full-text `search` (`pg_trgm` GIN indexes), `tags`, and `since`/`until` date filters[cite: 1].
- **Performance, Resilience & Operations:**
  - **Redis Caching:** Look-aside cache for user profile lookups during request authentication and profile fetches[cite: 1].
  - **Rate Limiting:** Thread-safe fixed-window per-IP rate limiter middleware (`429 Too Many Requests` with `Retry-After` headers)[cite: 1].
  - **Graceful Shutdown:** Signal handling (`SIGINT`, `SIGTERM`) draining active HTTP connections cleanly[cite: 1].
  - **Structured Logging & Metrics:** Production JSON logging via `uber-go/zap` and runtime metrics via `expvar`[cite: 1].

---

## 🚀 Tech Stack

| Layer | Technology | Purpose |
| --- | --- | --- |
| **Language** | Go `1.26.2` | Core backend API and CLI tooling |
| **HTTP Router** | `go-chi/chi/v5` & `go-chi/cors` | Routing, middleware chaining, and CORS |
| **Database** | PostgreSQL `18.3` (`lib/pq`) | Primary relational store with `citext` and `pg_trgm` |
| **Cache** | Redis `6.2` (`go-redis/v9`) | User lookup caching (+ Redis Commander UI) |
| **Auth & Security** | `golang-jwt/jwt/v5`, `x/crypto` | JWT signing/validation, bcrypt, SHA-256 |
| **Email** | `resend-go/v2`, `gopkg.in/mail.v2` | Transactional invitation emails (Resend & Mailtrap) |
| **Validation & Docs** | `validator/v10`, `swaggo/swag` | Struct validation and OpenAPI/Swagger 2.0 UI |
| **Logging & Testing** | `uber-go/zap`, `stretchr/testify` | Structured logging, unit tests, and mock stores |
| **Frontend** | React + Vite (`web/`) | Account confirmation UI (`/confirm/:token`) |
| **DevOps & Cloud** | Docker, Air, GitHub Actions, AWS ECR | Multi-stage builds, live reload, CodeBuild CI/CD[cite: 1] |

---

## 📂 Project Structure

```text
Social/
├── cmd/
│   ├── api/                        # HTTP server, routes, handlers, middleware, and tests
│   │   ├── api.go                  # Router mounting, CORS, rate limit, RBAC, graceful shutdown
│   │   ├── authentication.go       # Registration, activation email trigger, JWT token creation
│   │   ├── commenthandler.go       # Comment creation handler
│   │   ├── errors.go               # Standardized JSON error responses
│   │   ├── feedhandler.go          # Filtered & paginated user feed handler
│   │   ├── health.go               # Healthcheck endpoint (/v1/health)
│   │   ├── json.go                 # JSON read/write helpers & validator setup
│   │   ├── main.go                 # Config loading, DB/Redis/Mailer/Auth initialization
│   │   ├── middleware.go           # JWT auth, Basic auth, RBAC ownership, Redis cache, rate limit
│   │   ├── posthandler.go          # Posts CRUD & post context loader
│   │   ├── userhandler.go          # User profile, follow/unfollow, account activation handlers
│   │   └── *_test.go               # Integration & middleware tests with mock dependencies
│   └── migrate/
│       ├── migrations/             # Sequential PostgreSQL up/down SQL migrations (000001–000015)
│       └── seed/                   # Database seeding CLI
├── docs/                           # Auto-generated Swagger/OpenAPI specs (docs.go, json, yaml)
├── internal/
│   ├── auth/                       # JWT authenticator interface, implementation, and mock
│   ├── db/                         # PostgreSQL connection pool and seed data generator
│   ├── env/                        # Environment variable parsing helpers
│   ├── mailer/                     # Mailer interface, Mailtrap, Resend, and HTML email templates
│   ├── rateLimiter/                # Fixed-window IP rate limiter
│   └── store/                      # PostgreSQL repositories (posts, users, comments, followers, roles)
│       └── cache/                  # Redis client & user cache storage layer
├── scripts/
│   ├── db.init.sql                 # Initial DB setup script
│   └── test_concurrency.go         # Optimistic locking concurrency test script
├── web/                            # React + Vite frontend for email confirmation
├── .github/workflows/              # Automated security audit, release-please, and version bump
├── buildspec.yml                   # AWS CodeBuild pipeline for Docker & Amazon ECR
├── Dockerfile                      # Multi-stage Alpine production container (non-root user)
├── docker-compose.yml              # Local PostgreSQL, Redis, and Redis Commander stack
├── Makefile                        # Automation for migrations, seeding, Swagger docs, and Air
└── .air.toml                       # Live-reload configuration with automatic Swagger regeneration
```

---

## 🏗️ Architecture

```text
Client (Swagger UI / React Web App)
               │
               ▼
          Chi Router
               │
               ▼
   Global Middleware Stack
   (RequestID → Recoverer → Logger → CORS → IP Rate Limiter → Timeout)
               │
        ┌──────┴──────────────────────┐
        ▼                             ▼
 Public Routes                 Protected Routes
 • POST /authentication/user   • JWT Auth Middleware ──► Redis Cache (User Lookup)
 • POST /authentication/token  • RBAC Ownership Check
 • PUT  /users/activate/{tok}  • Posts, Comments, Feed, Follow/Unfollow
 • GET  /health
        │                             │
        └──────────────┬──────────────┘
                       ▼
              Storage Interfaces
           ┌─────────┴─────────┐
           ▼                   ▼
     PostgreSQL 18         Redis 6.2
```

---

## 🌐 API Endpoints

All endpoints are prefixed with `/v1` (current API version: `1.3.0`).

### Public & Operational Endpoints

| Method | Endpoint | Auth | Description |
| --- | --- | --- | --- |
| `GET` | `/v1/health` | None | Service health, environment, and version status |
| `POST` | `/v1/authentication/user` | None | Register a new user and send an activation email |
| `POST` | `/v1/authentication/token` | None | Authenticate with email/password and receive a JWT |
| `PUT` | `/v1/users/activate/{token}` | None | Activate a user account using the email invitation token |
| `GET` | `/v1/swagger/*` | Basic Auth | Interactive Swagger UI & OpenAPI specification |
| `GET` | `/v1/debug/vars` | Basic Auth | Runtime `expvar` metrics |

### Protected Endpoints (`Authorization: Bearer <token>`)

| Method | Endpoint | Access / Role | Description |
| --- | --- | --- | --- |
| `POST` | `/v1/posts` | Authenticated | Create a new post |
| `GET` | `/v1/posts/{post_id}` | Authenticated | Fetch a post and its comments |
| `PATCH` | `/v1/posts/{post_id}` | Owner or `moderator`+ | Update a post (optimistic version lock) |
| `DELETE` | `/v1/posts/{post_id}` | Owner or `admin` | Delete a post |
| `POST` | `/v1/posts/{post_id}/comment` | Authenticated | Add a comment to a post |
| `GET` | `/v1/users/{user_id}` | Authenticated | Fetch a user profile (Redis-cached) |
| `PUT` | `/v1/users/{user_id}/follow` | Authenticated | Follow a user |
| `PUT` | `/v1/users/{user_id}/unfollow` | Authenticated | Unfollow a user |
| `GET` | `/v1/users/feed` | Authenticated | Fetch paginated, filtered, and sorted feed |

### Feed Query Parameters (`GET /v1/users/feed`)

| Parameter | Type | Description |
| --- | --- | --- |
| `limit` | `int` | Number of posts to return (`1`–`20`, default `10`) |
| `offset` | `int` | Number of posts to skip for pagination |
| `sort` | `string` | Chronological sort order: `asc` or `desc` (default `desc`) |
| `search` | `string` | Full-text search across post titles and content |
| `tags` | `string` | Comma-separated tags to filter by |
| `since` | `string` | Filter posts created after (`YYYY-MM-DD HH:MM:SS`) |
| `until` | `string` | Filter posts created before (`YYYY-MM-DD HH:MM:SS`) |

---

## ⚙️ Running the Project

### Prerequisites

- **Go** `1.26+`
- **Node.js** `18+` (for the React confirmation frontend)
- **Docker & Docker Compose**
- **`golang-migrate`** CLI
- **`swag`** CLI (`go install github.com/swaggo/swag/cmd/swag@latest`)
- **`air`** CLI (`go install github.com/air-verse/air@latest`) for live reload[cite: 1]

### 1. Clone the Repository

```bash
git clone [https://github.com/adarshteli1/Social.git](https://github.com/adarshteli1/Social.git)
cd Social
```

### 2. Start PostgreSQL, Redis, and Redis Commander

```bash
docker compose up -d
```

This starts:
- **PostgreSQL 18.3** on `localhost:5433`
- **Redis 6.2** on `localhost:6379`
- **Redis Commander** web UI on `http://localhost:8082`

### 3. Configure Environment Variables

Create a `.env` file in the project root:

```env
ADDR=:4040
EXTERNAL_URL=localhost:4040
FRONT_END_URL=http://localhost:5173
CORS_ALLOWED_ORIGIN=http://localhost:5173
ENV=development

# Database
DB_ADDR=postgres://admin:adminpassword@localhost:5433/social?sslmode=disable
DB_MIGRATOR_ADDR=postgres://admin:adminpassword@localhost:5433/social?sslmode=disable
DB_MAX_OPEN_CONNECTIONS=30
DB_MAX_IDLE_CONNECTIONS=30
DB_IDLE_TIME=15m

# Redis
REDIS_ADDR=localhost:6379
REDIS_PW=
REDIS_DB=0
REDIS_ENABLED=true

# Authentication
AUTH_USERNAME=admin
AUTH_PASSWORD=admin
JWT_SECRET_KEY=replace-with-a-strong-secret

# Email (Mailtrap / Resend)
FROM_EMAIL=no-reply@example.com
MAILTRAP_API_KEY=your-mailtrap-credentials
RESEND_API_KEY=your-resend-api-key

# Rate Limiter
RATE_LIMITER_ENABLED=true
REQUESR_PER_TIME_FRAME=20
```

### 4. Apply Database Migrations & Seed Data

```bash
make migrate-up
make seed
```

### 5. Start the Backend API

Using **Air** (automatically loads `.env`, regenerates Swagger docs, and live-reloads)[cite: 1]:
```bash
make run
```

Or directly with Go:
```bash
go run ./cmd/api
```

### 6. Start the React Confirmation Frontend (Optional)

```bash
cd web
npm install
npm run dev
```

The frontend runs on `http://localhost:5173` and handles email verification links at `/confirm/:token`[cite: 1].

### Useful Makefile Commands

| Command | Description |
| --- | --- |
| `make run` | Run the API with Air live-reload and auto-generated Swagger docs |
| `make test` | Run the Go test suite (`go test -v ./...`) |
| `make migrations <name>` | Create a new sequential up/down SQL migration |
| `make migrate-up` | Apply all pending database migrations |
| `make migrate-down <n>` | Roll back `<n>` database migrations |
| `make seed` | Populate the database with sample users, posts, and comments |
| `make gen-docs` | Regenerate Swagger/OpenAPI files in `docs/` |

---

## 📖 API Documentation & Observability

- **Swagger UI:** `http://localhost:4040/v1/swagger/index.html` (protected with Basic Auth using `AUTH_USERNAME` / `AUTH_PASSWORD`)
- **Runtime Metrics (`expvar`):** `http://localhost:4040/v1/debug/vars` (protected with Basic Auth)
- **Redis Commander UI:** `http://localhost:8082`

---

## 🧪 Testing & Concurrency Verification

- **Unit & Integration Tests:**
  ```bash
  go test -race -v ./...
  ```
  Covers JWT middleware authorization, Redis cache integration, and fixed-window rate limiter enforcement using mock stores and authenticators (`internal/store/mocks.go`, `internal/auth/mock.go`, `internal/store/cache/mocks.go`)[cite: 1].

- **Optimistic Locking Concurrency Test:**
  ```bash
  go run scripts/test_concurrency.go
  ```
  Simulates concurrent `PATCH` updates against the same post to verify version-checked conflict resolution[cite: 1].

---

## 🚢 CI/CD & Deployment

- **Docker Production Image (`Dockerfile`):** Multi-stage Alpine build producing a minimal static binary running under a dedicated non-root user (`appuser`) on port `4040`[cite: 1].
- **AWS CodeBuild & ECR (`buildspec.yml`):** Automated Docker image build and push pipeline to Amazon ECR.
- **GitHub Actions (`.github/workflows/`):**
  - `audit.yaml` — Automated dependency and vulnerability scanning.
  - `release-please.yaml` — Automated semantic versioning and `CHANGELOG.md` generation.
  - `update-api-version.yaml` — Synchronizes API version constants on release.

---

## 👨‍💻 Author

**Adarsh Teli**  
Backend & Full-Stack Software Engineer — [GitHub](https://github.com/adarshteli1)