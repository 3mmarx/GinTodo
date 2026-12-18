# GinTodo

A per-user todo REST API built with **Go**, **Gin**, and **PostgreSQL** — JWT auth, bcrypt password hashing, and strict per-user data isolation enforced in SQL.

![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)
![Gin](https://img.shields.io/badge/Gin-1.12-00ADD8?logo=gin&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-19-4169E1?logo=postgresql&logoColor=white)
![JWT](https://img.shields.io/badge/JWT-HS256-black)

**Highlights**

- 🔐 **Auth done carefully** — bcrypt-hashed passwords, 24h HS256 JWTs pinned to one signing method, generic login errors (no user enumeration)
- 🔒 **Isolation in the database, not just the handlers** — every todo query is scoped with `WHERE user_id = $n`, so another user's todo is indistinguishable from one that doesn't exist (`404`)
- 🗄️ **Postgres with `pgx` pooling** — a 5-second timeout bounds every repository query
- 🧱 **Versioned migrations** — schema evolved from a bare `todos` table to users + ownership FK over four numbered migrations
- 📧 **Case-insensitive email, enforced twice** — normalized in the app *and* by a unique index on `lower(email)` in Postgres

## Architecture

The code is organized as **vertical slices**: each feature (`internal/user`, `internal/todo`) is a self-contained package holding its model, its SQL repository, and its HTTP handlers. `cmd/api/main.go` is the composition root — it loads config, opens the pool, and wires routes and middleware. Cross-cutting concerns (config, database, auth, HTTP errors) live in shared packages.

```mermaid
flowchart LR
    Client["Client<br/>curl / any HTTP client"] --> Router["Gin router<br/>cmd/api/main.go"]
    Router -->|"/auth/register<br/>/auth/login"| UserAPI["User API<br/>internal/user/api.go"]
    Router -->|"/todos/*"| MW["AuthMiddleware<br/>internal/auth/middleware.go"]
    MW --> TodoAPI["Todo API<br/>internal/todo/api.go"]
    UserAPI --> UserRepo["User repository<br/>internal/user/repository.go"]
    TodoAPI --> TodoRepo["Todo repository<br/>internal/todo/repository.go"]
    UserRepo --> Pool["pgxpool.Pool<br/>internal/database"]
    TodoRepo --> Pool
    Pool --> DB[("PostgreSQL<br/>users · todos")]
```

| Layer | Where | Responsibility |
| --- | --- | --- |
| Transport | `internal/user/api.go`, `internal/todo/api.go` | Binding/validation, status codes, error mapping |
| Auth guard | `internal/auth/` | JWT issue/parse, `AuthMiddleware`, user-ID context helper |
| Persistence | `internal/user/repository.go`, `internal/todo/repository.go` | Raw SQL, 5s query-timeout contexts, sentinel errors (`ErrUserNotFound`, `ErrTodoNotFound`) |
| Shared kernel | `internal/config`, `internal/database`, `internal/httpx` | Env loading/validation, pool setup, standardized JSON errors |

### Request lifecycle

Tracing a `POST /todos`:

1. `AuthMiddleware` extracts the `Bearer` token and parses it with `jwt.WithValidMethods(["HS256"])` — algorithm-confusion tokens are rejected before expiry is even checked.
2. The middleware stores `user_id` in the Gin context; handlers retrieve it via `auth.UserID(c)`.
3. The handler validates the JSON body (`title` required) and calls the repository with the request context.
4. The repository derives a **5-second timeout context** (`database.QueryTimeout`) and runs `INSERT INTO todos (title, completed, user_id) VALUES ($1, $2, $3)`.
5. The handler responds `201` with the created todo. Failures go through `internal/httpx`: known errors map to `400/401/404/409`, unexpected ones are logged with `slog` and returned as a generic `500 {"error":"Internal server error"}` — internals never leak to clients.

### Authentication flow

```mermaid
sequenceDiagram
    actor C as Client
    participant API as Gin API
    participant MW as AuthMiddleware
    participant DB as PostgreSQL
    C->>API: POST /auth/register {email, password}
    API->>API: validate, normalize email, bcrypt hash
    API->>DB: INSERT INTO users
    Note over API,DB: duplicate email -> 409 Conflict
    API-->>C: 201 user object - password never returned
    C->>API: POST /auth/login {email, password}
    API->>DB: SELECT user by normalized email
    API->>API: bcrypt compare, issue 24h HS256 JWT
    API-->>C: 200 {token} - generic 401 on any failure
    C->>API: request to /todos with Bearer token
    API->>MW: validate token + claims
    MW->>API: set user_id in context
    API->>DB: query scoped by user_id, 5s timeout
    DB-->>API: rows owned by this user only
    API-->>C: 2xx result
```

### Database schema

```mermaid
erDiagram
    USERS ||--o{ TODOS : owns
    USERS {
        uuid id PK "gen_random_uuid()"
        string email UK "unique on lower(email)"
        string password "bcrypt hash"
        timestamptz created_at
        timestamptz updated_at
    }
    TODOS {
        int id PK
        string title
        boolean completed
        uuid user_id FK "ON DELETE CASCADE"
        timestamp created_at
        timestamp updated_at
    }
```

The four migrations tell the evolution story: `todos` table → `users` table → `user_id` FK with cascade delete + index → case-insensitive email unique index (migration 000004, after the API started lowercasing addresses).

## Quickstart

### Prerequisites

- [Go](https://go.dev/dl/) 1.27+
- [Docker](https://docs.docker.com/get-docker/) (for local PostgreSQL)
- [just](https://github.com/casey/just)
- [golang-migrate](https://github.com/golang-migrate/migrate) (`migrate` on your `PATH`)

### Run it

```bash
# 1. Clone
git clone https://github.com/3mmarx/GinTodo.git
cd GinTodo

# 2. Configure
cp .env.example .env

# 3. Start PostgreSQL
docker compose up -d

# 4. Apply migrations
just migrate-up

# 5. Run the API
go run ./cmd/api

# 6. Verify
curl http://localhost:8000/
# {"status":"success"}
```

## API

All routes are relative to `http://localhost:8000`. Routes marked **Auth** require an `Authorization: Bearer <token>` header. Errors are always JSON: `{"error": "<message>"}`.

| Method   | Endpoint         | Auth | Description                                  |
| -------- | ---------------- | :--: | -------------------------------------------- |
| `GET`    | `/`              |  no  | Health check                                 |
| `POST`   | `/auth/register` |  no  | Create an account — `201`, or `409` if the email is taken |
| `POST`   | `/auth/login`    |  no  | Log in and receive a JWT (valid 24h)         |
| `POST`   | `/todos`         | yes  | Create a todo — `201`                        |
| `GET`    | `/todos`         | yes  | List your todos, newest first                |
| `GET`    | `/todos/:id`     | yes  | Get one todo — `404` if not yours or missing |
| `PUT`    | `/todos/:id`     | yes  | Partially update a todo (either field)       |
| `DELETE` | `/todos/:id`     | yes  | Delete a todo — `204`                        |

Validation rules worth knowing: passwords are `6–72` characters on register (72 is bcrypt's byte limit); login failures return the same `401 {"error":"Invalid email or password"}` for unknown email and wrong password alike.

### Authentication flow

```bash
# Register
curl -X POST http://localhost:8000/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"you@example.com","password":"secret123"}'

# Log in and capture the token
TOKEN=$(curl -s -X POST http://localhost:8000/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"you@example.com","password":"secret123"}' | jq -r .token)

# Call a protected route
curl http://localhost:8000/todos \
  -H "Authorization: Bearer $TOKEN"
```

### Working with todos

```bash
# Create
curl -X POST http://localhost:8000/todos \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"title":"Buy milk","completed":false}'

# Update (send either field; omitted fields keep their current value)
curl -X PUT http://localhost:8000/todos/1 \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"completed":true}'

# Delete
curl -X DELETE http://localhost:8000/todos/1 \
  -H "Authorization: Bearer $TOKEN"   # -> 204 No Content
```

## Design decisions

- **Isolation at the SQL layer.** Ownership isn't an afterthought in handlers — every todo query includes `user_id`, enforced by the FK and an index on `todos(user_id)`. Handlers never need to double-check ownership.
- **Partial updates via `COALESCE`.** `PUT` accepts `title` and/or `completed` as pointer fields; SQL `COALESCE($1, title)` leaves omitted fields untouched in a single atomic `UPDATE ... RETURNING`.
- **Email case-insensitivity is a database invariant.** The app normalizes addresses, and migration 000004 adds `CREATE UNIQUE INDEX ON users (lower(email))` — so no future code path (script, import, second service) can create `A@x.com` and `a@x.com` accounts.
- **One place issues and parses tokens.** `internal/auth/token.go` owns both sides: HS256 signing, a 24h TTL, and `WithValidMethods` pinning on parse.
- **No service layer — deliberately.** Handlers hold the business logic (hashing, normalization, error mapping) and call repository functions directly. At this size a service/interface layer would be ceremony; the per-feature package boundary is the seam that matters, and it's where one would slot in.
- **Errors are boring on purpose.** Clients get short, consistent messages; anything unexpected is logged server-side with `slog` (method, path, error) and masked behind a generic 500.

### Known limitations / next steps

| Limitation | Planned direction |
| --- | --- |
| No automated tests or CI yet | Handler tests against a test pool; GitHub Actions |
| Access tokens only (24h, no refresh/revocation) | Refresh-token rotation with server-side revocation |
| No pagination on `GET /todos` | `limit`/`offset` (or keyset) parameters |
| App itself is not containerized (only Postgres is) | Multi-stage `Dockerfile` + compose service |

## Project structure

```text
cmd/api/main.go              Entrypoint: config, pool, route + middleware wiring
internal/
  auth/
    token.go                 JWT claims, issue (HS256, 24h) and parse
    middleware.go            Bearer extraction + validation, sets user_id
    context.go               auth.UserID(c) accessor for handlers
  user/
    user.go                  User model (password excluded from JSON)
    repository.go            CreateUser / GetUserByID / GetUserByEmail
    api.go                   POST /auth/register, POST /auth/login
  todo/
    todo.go                  Todo model
    repository.go            CRUD, every query scoped by user_id
    api.go                   /todos handlers (CRUD)
  httpx/httpx.go             Standardized JSON errors; logs + masks 500s
  config/config.go           Env loading (.env optional) + validation
  database/postgres.go       pgxpool setup + QueryTimeout (5s)
migrations/                  000001 todos → 000002 users → 000003 ownership FK → 000004 email index
docker-compose.yml           Local PostgreSQL 19
Justfile                     Migration recipes
.air.toml                    Live reload for development (optional)
```

## Development

### Environment variables

| Variable       | Required | Default | Description                                  |
| -------------- | :------: | :-----: | -------------------------------------------- |
| `DATABASE_URL` |    yes   |    —    | PostgreSQL connection string                 |
| `JWT_SECRET`   |    yes   |    —    | Secret used to sign and verify JWT access tokens |
| `PORT`         |    no    |  `8000` | Port the HTTP server listens on              |

`.env` is loaded when present but optional — deployments can set real environment variables directly.

### Just recipes

| Command                       | Description                              |
| ----------------------------- | ---------------------------------------- |
| `just migrate-up`             | Apply all pending migrations             |
| `just migrate-down [n]`       | Roll back `n` migrations (default `1`)   |
| `just migrate-force <n>`      | Force the migration version              |
| `just migrate-create <name>`  | Create a new up/down migration pair      |

### Live reload (optional)

With [air](https://github.com/air-verse/air) installed, `air` watches the tree and rebuilds using `.air.toml` — handy instead of re-running `go run ./cmd/api` after each change.

## Tech stack

`Go` · `Gin` · `PostgreSQL` · `pgx` (pooling) · `golang-migrate` · `golang-jwt` · `bcrypt` (`golang.org/x/crypto`) · `godotenv`
