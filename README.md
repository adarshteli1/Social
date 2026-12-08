# 🌐 Social Network REST API

![Go](https://img.shields.io/badge/Go-1.26-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Chi](https://img.shields.io/badge/Router-Chi%20v5-00A86B?style=for-the-badge)
![PostgreSQL](https://img.shields.io/badge/Database-PostgreSQL-316192?style=for-the-badge&logo=postgresql&logoColor=white)
![Swagger](https://img.shields.io/badge/Docs-Swagger%202.0-85EA2D?style=for-the-badge&logo=swagger&logoColor=black)
![Status](https://img.shields.io/badge/Status-In%20Progress-yellow?style=for-the-badge)

A scalable **RESTful Social Networking API** built with **Go**, **Chi Router**, **PostgreSQL**, and **Swagger/OpenAPI**. The project implements a layered backend architecture featuring post & comment management, follower graphs, a paginated and searchable user feed, database migrations, and interactive OpenAPI documentation.

---

# 📖 Table of Contents

- [Overview](#-overview)
- [Features](#-features)
- [Tech Stack](#-tech-stack)
- [Project Structure](#-project-structure)
- [Architecture](#-architecture)
- [API Endpoints](#-api-endpoints)
- [Running the Project](#-running-the-project)
- [Future Improvements](#-future-improvements)
- [Tools & Concepts to Deep-Dive Later](#-tools--concepts-to-deep-dive-later)
- [Author](#-author)

---

# 📌 Overview

Modern social platforms require fast feed aggregation, flexible filtering, concurrency-safe updates, and clear API contracts.

This service provides the core backend infrastructure for a social network, separating HTTP routing and request validation from PostgreSQL persistence while supporting live documentation and automated schema migrations.

---

# ✨ Features

- **Posts CRUD & Optimistic Locking:** Create, fetch, update (with version-checked concurrency control), and delete posts.
- **Comments System:** Add comments to posts and retrieve comment threads alongside post details.
- **User Profiles & Social Graph:** Fetch user profiles and manage follow/unfollow relationships.
- **Paginated & Searchable User Feed:**
  - Aggregates posts from followed users as well as the user's own posts.
  - Supports `limit` and `offset` pagination and chronological sorting (`asc` / `desc`).
  - Keyword search across titles and content (`ILIKE`).
  - Tag-based filtering using PostgreSQL array containment (`@>`) and timestamp range filtering (`since` / `until`).
- **Interactive Swagger UI:** Auto-generated OpenAPI documentation served at `/v1/swagger/index.html`.
- **Database Migrations & Seeding:** Versioned SQL schema migrations and automated database seeding via `Makefile`.

---

# 🚀 Tech Stack

| Technology | Purpose |
| :--- | :--- |
| Go | Programming Language |
| Chi (`go-chi/chi/v5`) | HTTP Router & Middleware |
| PostgreSQL (`lib/pq`) | Relational Database & Array Indexing |
| Validator (`go-playground/validator`) | Request & Query Parameter Validation |
| Swaggo (`swag` & `http-swagger/v2