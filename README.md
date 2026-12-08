# 🌐 Social Network REST API

![Go](https://img.shields.io/badge/Go-1.26-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Chi](https://img.shields.io/badge/Router-Chi%20v5-00A86B?style=for-the-badge)
![PostgreSQL](https://img.shields.io/badge/Database-PostgreSQL-316192?style=for-the-badge&logo=postgresql&logoColor=white)
![Swagger](https://img.shields.io/badge/Docs-Swagger%202.0-85EA2D?style=for-the-badge&logo=swagger&logoColor=black)
![Status](https://img.shields.io/badge/Status-In%20Progress-yellow?style=for-the-badge)

A scalable **RESTful Social Networking API** built with **Go**, **Chi Router**, **PostgreSQL**, and **Swagger/OpenAPI**. The project implements a layered backend architecture featuring posts, comments, user profiles, followers, feed filtering, and pagination.

---

# 📖 Table of Contents

- [Overview](#-overview)
- [Features](#-features)
- [Tech Stack](#-tech-stack)
- [Project Structure](#-project-structure)
- [Architecture](#-architecture)
- [API Endpoints](#-api-endpoints)
- [Running the Project](#️-running-the-project)
- [API Documentation](#-api-documentation)
- [Future Improvements](#-future-improvements)
- [Learning Outcomes](#-learning-outcomes)
- [Author](#-author)

---

# 📌 Overview

Modern social platforms require fast feed aggregation, flexible filtering, concurrency-safe updates, and clear API contracts.

This service provides the core backend infrastructure for a social network. It separates HTTP routing and request validation from PostgreSQL persistence while supporting database migrations and interactive Swagger documentation.

The project is under active development. Authentication, authorization, account registration, email workflows, and Redis-based features are planned but not yet implemented.

---

# ✨ Features

- **Posts CRUD:** Create, retrieve, update, and delete posts.
- **Comments:** Add comments to posts and retrieve comments with post details.
- **Optimistic Concurrency:** Post updates use version checks to prevent conflicting updates.
- **User Profiles:** Retrieve user profile information.
- **Social Graph:** Follow and unfollow users.
- **Paginated User Feed:**
  - Aggregates posts from followed users and the authenticated user's own posts.
  - Supports pagination with `limit` and `offset`.
  - Supports chronological sorting with `asc` or `desc`.
  - Supports keyword search, tag filtering, and date range filtering.
- **Database Migrations:** Versioned SQL migrations for creating and evolving the database schema.
- **Swagger Documentation:** Interactive API documentation served through the HTTP server.
- **Structured Middleware:** Request IDs, real-IP detection, logging, panic recovery, and request timeouts.

---

# 🚀 Tech Stack

| Technology | Purpose |
| --- | --- |
| Go | Programming language |
| Chi (`go-chi/chi/v5`) | HTTP routing and middleware |
| PostgreSQL | Relational database |
| `lib/pq` | PostgreSQL database driver |
| Validator | Request and payload validation |
| Swaggo | Swagger/OpenAPI generation |
| Docker Compose | Local PostgreSQL environment |

---

# 📂 Project Structure

```text
Social/
├── cmd/
│   ├── api/
│   │   ├── api.go
│   │   ├── main.go
│   │   ├── posthandler.go
│   │   ├── commenthandler.go
│   │   ├── userhandler.go
│   │   ├── feedhandler.go
│   │   └── health.go
│   └── migrate/
│       ├── migrations/
│       └── seed/
├── docs/
│   ├── docs.go
│   ├── swagger.json
│   └── swagger.yaml
├── internal/
│   ├── db/
│   ├── env/
│   └── store/
├── scripts/
├── docker-compose.yml
├── Makefile
├── go.mod
└── go.sum
```

---

# 🏗️ Architecture

```text
HTTP Request
     │
     ▼
Chi Router
     │
     ▼
Middleware
     │
     ▼
HTTP Handlers
     │
     ▼
Storage Interfaces
     │
     ▼
PostgreSQL
```

### Responsibilities

### Router

- Registers API routes.
- Applies middleware.
- Organizes endpoints by resource and API version.

### Handlers

- Parse and validate request payloads.
- Extract route and query parameters.
- Call storage interfaces.
- Convert application errors into HTTP responses.

### Storage

- Contains database operations for users, posts, comments, and followers.
- Keeps SQL persistence details behind interfaces.

### Migrations

- Define repeatable PostgreSQL schema changes.
- Provide up and down migration workflows through the Makefile.

---

# 🌐 API Endpoints

All application endpoints are under `/v1`.

| Method | Endpoint | Description |
| --- | --- | --- |
| GET | `/v1/health` | Health check |
| POST | `/v1/posts` | Create a post |
| GET | `/v1/posts/{post_id}` | Fetch a post and its comments |
| PATCH | `/v1/posts/{post_id}` | Update a post |
| DELETE | `/v1/posts/{post_id}` | Delete a post |
| POST | `/v1/posts/{post_id}/comment` | Add a comment to a post |
| GET | `/v1/users/{user_id}` | Fetch a user profile |
| PUT | `/v1/users/{user_id}/follow` | Follow a user |
| PUT | `/v1/users/{user_id}/unfollow` | Unfollow a user |
| GET | `/v1/users/feed` | Fetch a filtered and paginated feed |

### Feed Query Parameters

| Parameter | Description |
| --- | --- |
| `limit` | Maximum number of records to return |
| `offset` | Number of records to skip |
| `sort` | Sort order: `asc` or `desc` |
| `search` | Search text for post titles or content |
| `tags` | Comma-separated tags to filter by |
| `since` | Earliest post timestamp |
| `until` | Latest post timestamp |

> Authentication and authorization are still planned. Several existing API definitions reference authorization concepts, but protected identity and permission enforcement have not yet been implemented.

---

# ⚙️ Running the Project

## Prerequisites

- Go
- Docker and Docker Compose
- `golang-migrate` CLI
- `swag` CLI for regenerating API documentation

## 1. Clone the Repository

```bash
git clone https://github.com/adarshteli1/Social.git
cd Social
```

## 2. Start PostgreSQL

```bash
docker compose up -d db
```

The current Docker Compose setup starts PostgreSQL on host port `5433` and stores the database data in a persistent Docker volume.

## 3. Configure Environment Variables

Create a `.env` file in the project root:

```env
ADDR=:8080
EXTERNAL_URL=localhost:8080
ENV=development
DB_ADDR=postgres://admin:adminpassword@localhost:5433/social?sslmode=disable
DB_MIGRATOR_ADDR=postgres://admin:adminpassword@localhost:5433/social?sslmode=disable
DB_MAX_OPEN_CONNECTIONS=30
DB_MAX_IDLE_CONNECTIONS=30
DB_IDLE_TIME=15m
```

Use these values only for local development. Replace the database credentials for deployments and keep real environment values out of version control.

## 4. Apply Migrations

```bash
make migrate-up
```

## 5. Start the API

```bash
go run ./cmd/api
```

The API will start at:

```text
http://localhost:8080
```

## Database Commands

```bash
make migrations <migration-name>
make migrate-up
make migrate-down <number>
make seed
make gen-docs
```

## Regenerate Swagger Documentation

```bash
make gen-docs
```

---

# 📖 API Documentation

After starting the server, open the Swagger UI:

```text
http://localhost:8080/v1/swagger/index.html
```

Generated Swagger files are also available in the `docs/` directory:

- `docs/swagger.json`
- `docs/swagger.yaml`
- `docs/docs.go`

---

# 📈 Future Improvements

- User registration and account creation
- Authentication and secure credential management
- Access and refresh tokens
- Role-based and resource-based authorization
- Email verification and password recovery
- Notification emails
- Redis integration for caching and session-related workflows
- Redis integration for rate limiting or activity tracking
- Unit and integration testing
- Docker support for the complete application stack
- Logging, metrics, tracing, and observability
- API versioning and deployment configuration
- Security hardening and rate limiting

The exact tools and libraries for authentication, email delivery, Redis, queues, and authorization are still undecided and may be selected after the core social features are stabilized.

---

# 🎯 Learning Outcomes

This project helps reinforce:

- Building REST APIs in Go
- Routing with Chi
- PostgreSQL schema design and migrations
- Layered storage and handler architecture
- Request validation and structured error handling
- Feed pagination, search, filters, and sorting
- Follow relationships and comment associations
- Optimistic locking for concurrent updates
- Swagger/OpenAPI API documentation
- Incremental backend system design

---

# 👨‍💻 Author

**Adarsh Teli**

Backend Engineering Portfolio Project
