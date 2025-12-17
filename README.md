## User DOB API (Go + Fiber)

This project is a small REST API that manages users with `name` and `dob` (date of birth).  
The API stores the `dob` in PostgreSQL and calculates `age` dynamically using Go's `time` package.

### Tech Stack

- **Go** with **Fiber** for the HTTP server
- **PostgreSQL** database
- **sqlc** for type‑safe database access
- **Uber Zap** for structured logging
- **go-playground/validator** for input validation

### Endpoints

- **POST** `/users` – Create user
- **GET** `/users/:id` – Get user by ID (includes `age`)
- **PUT** `/users/:id` – Update user
- **DELETE** `/users/:id` – Delete user
- **GET** `/users` – List users (each with `age`), supports pagination:
  - Query params: `page` (default 1), `page_size` (default 20, max 1000)

### Requirements

#### 1. Run PostgreSQL

Create a database, for example:

```sql
CREATE DATABASE ainyx_users;
```

Set the `DATABASE_URL` environment variable if you don't use the default:

```bash
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/ainyx_users?sslmode=disable"
```

#### 2. Run migrations

Apply the migration in `db/migrations/001_create_users.sql`:

```bash
psql "$DATABASE_URL" -f db/migrations/001_create_users.sql
```

#### 3. Generate sqlc code

Install `sqlc` and run:

```bash
sqlc generate
```

This will generate the Go DB layer into `db/sqlc`.

#### 4. Run the server

```bash
go run ./cmd/server
```

The app listens on port `8080` by default (or `PORT` env var).

### Docker

Build and run with Docker Compose (includes Postgres):

```bash
docker-compose up --build
```

App will be on `http://localhost:8080`, Postgres on `localhost:5432` (user/pass `postgres/postgres`, db `ainyx_users`).

### Pagination example

```bash
curl "http://localhost:8080/users?page=1&page_size=2"
```

### Examples

**Create user**

```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name": "Alice", "dob": "1990-05-10"}'
```

**Get user**

```bash
curl http://localhost:8080/users/1
```

### Extras (Bonus)

- Middleware:
  - Adds `X-Request-Id` header to each response
  - Logs request duration and status with Zap
- Unit tests for age calculation in `internal/service/age_test.go`





