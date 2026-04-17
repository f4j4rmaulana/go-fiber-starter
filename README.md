# Go Fiber Starter

Backend starter project built with **Go Fiber** using **clean architecture (modular monolith)**.

---

## 🗂️ Project Structure

```
go-fiber-starter/
├── cmd/
│   ├── main.go                  # Entry point
│   ├── cli/main.go              # CLI tool for DB migrate & seed
│   └── router/router.go         # Centralized routing
├── config/
│   └── config.go                # Config loader (.env + env var override)
├── internal/
│   ├── middleware/
│   │   └── jwt.go               # JWT middleware (Keycloak JWKS)
│   ├── modules/
│   │   ├── auth/                # Auth handling (Login via Keycloak)
│   │   ├── content/
│   │   │   ├── entity/          # Domain entity + DTOs
│   │   │   ├── repository/      # Data access (PostgreSQL)
│   │   │   ├── usecase/         # Business logic
│   │   │   └── handler/         # HTTP handlers
│   │   └── spatial/
│   │       ├── entity/          # GeoJSON DTOs
│   │       ├── repository/      # PostGIS raw SQL
│   │       ├── usecase/
│   │       └── handler/
│   └── shared/
│       ├── database/database.go # PostgreSQL pool
│       ├── redis/redis.go       # Optional Redis client
│       ├── storage/minio.go     # MinIO client
│       └── logger/logger.go     # Zap logger
├── migrations/
│   └── 000001_init.up.sql       # DB schema (golang-migrate fmt)
├── pkg/helper/
│   └── pagination.go            # Shared utilities
├── .env.example
└── go.mod
```

---

## 🚀 Quick Start

### 1. Clone & Configure

```bash
cp .env.example .env
# Edit .env with your actual values
```

### 2. Install Dependencies

```bash
go mod tidy
```

### 3. Run Infrastructure Services

A separate Docker Compose file handles infrastructure (PostgreSQL, Redis, MinIO, Keycloak). Put the stack nearby, and run:

```bash
docker compose -f ../docker-infra/docker-compose.infra.yml up -d
```

### 4. Run Migrations & Seed Data

Instead of manually importing SQL, use the built-in Go CLI tool:

```bash
# Run database migrations
go run cmd/cli/main.go -migrate

# Seed dummy data
go run cmd/cli/main.go -seed
```

### 4. Run the Server

```bash
go run cmd/main.go
```

---

## 📡 API Endpoints

| Method | Endpoint                      | Auth     | Description           |
|--------|-------------------------------|----------|-----------------------|
| GET    | `/health`                     | None     | Health check          |
| POST   | `/api/v1/auth/login`          | None     | Login (Password flow) |
| GET    | `/api/v1/auth/me`             | JWT      | Profile attributes    |
| GET    | `/api/v1/contents`            | JWT      | List contents (paged) |
| GET    | `/api/v1/contents/:id`        | JWT      | Get content by ID     |
| POST   | `/api/v1/contents`            | JWT      | Create content        |
| GET    | `/api/v1/spatial/wilayah`     | None     | Get wilayah GeoJSON   |

---

## ⚙️ Environment Variables

| Variable           | Default         | Description                     |
|--------------------|-----------------|---------------------------------|
| `APP_PORT`         | `3000`          | Server port                     |
| `DB_HOST`          | `localhost`     | PostgreSQL host                 |
| `DB_PORT`          | `5432`          | PostgreSQL port                 |
| `DB_USER`          | `postgres`      | PostgreSQL user                 |
| `DB_PASS`          | `secret`        | PostgreSQL password             |
| `DB_NAME`          | `mydb`          | PostgreSQL database name        |
| `REDIS_HOST`       | `localhost`     | Redis host                      |
| `REDIS_PORT`       | `6379`          | Redis port                      |
| `ENABLE_REDIS`     | `false`         | Enable Redis connection         |
| `KEYCLOAK_URL`     | `http://...`    | Keycloak base URL               |
| `KEYCLOAK_REALM`   | `myrealm`       | Keycloak realm                  |
| `KEYCLOAK_CLIENT_ID` | `myclient`   | Keycloak client ID              |
| `STORAGE_PATH`     | `./storage`     | File storage path               |
| `ENABLE_SPATIAL`   | `false`         | Enable spatial features         |

---

## 🔐 Authentication

JWT tokens are validated against Keycloak JWKS endpoint:
```
{KEYCLOAK_URL}/realms/{KEYCLOAK_REALM}/protocol/openid-connect/certs
```

After validation, `user_id`, `email`, and `roles` are stored in Fiber context locals:
```go
claims := c.Locals("claims").(middleware.JWTClaims)
```

---

## 📦 Dependencies

- [gofiber/fiber v2](https://github.com/gofiber/fiber)
- [jmoiron/sqlx](https://github.com/jmoiron/sqlx)
- [lib/pq](https://github.com/lib/pq) — PostgreSQL driver
- [golang-migrate](https://github.com/golang-migrate/migrate) — Database migration toolkit
- [redis/go-redis v9](https://github.com/redis/go-redis)
- [minio-go/v7](https://github.com/minio/minio-go) — MinIO/AWS S3 Client
- [lestrrat-go/jwx v2](https://github.com/lestrrat-go/jwx) — JWKS/JWT validation
- [joho/godotenv](https://github.com/joho/godotenv) — .env loader
- [uber-go/zap](https://github.com/uber-go/zap) — structured logger
