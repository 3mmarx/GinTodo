# GinTodo

A small, well-structured REST API for managing personal todos, built with Go and Gin. Users register, log in, and can only see and modify their own todos.

![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)
![Gin](https://img.shields.io/badge/Gin-1.12-00ADD8?logo=gin&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-19-4169E1?logo=postgresql&logoColor=white)

## Features

- JWT authentication with bcrypt-hashed passwords
- Per-user todo isolation — every query is scoped to the authenticated user
- PostgreSQL with `pgx` connection pooling
- Versioned SQL migrations with `golang-migrate`
- Local Postgres via Docker Compose
- Live reload during development with `air`

## Tech stack

`Go` · `Gin` · `PostgreSQL` · `pgx` · `golang-migrate` · `golang-jwt` · `bcrypt`

## Getting started

### Prerequisites

- [Go](https://go.dev/dl/) 1.27+
- [Docker](https://docs.docker.com/get-docker/)
- [just](https://github.com/casey/just)
- [golang-migrate](https://github.com/golang-migrate/migrate) (`migrate` on your `PATH`)

### Setup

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
```

The API is now available at `http://localhost:8000`. During development, `air` runs with live reload (it reads `.air.toml`).

## Environment variables

| Variable       | Required | Default | Description                                  |
| -------------- | :------: | :-----: | -------------------------------------------- |
| `DATABASE_URL` |    yes   |    —    | PostgreSQL connection string                 |
| `JWT_SECRET`   |    yes   |    —    | Secret used to sign and verify JWT access tokens |
| `PORT`         |    no    |  `8000` | Port the HTTP server listens on              |

## API

All routes are relative to `http://localhost:8000`. Routes marked **Auth** require an `Authorization: Bearer <token>` header.

| Method   | Endpoint         | Auth | Description              |
| -------- | ---------------- | :--: | ------------------------ |
| `GET`    | `/`              |  no  | Health check             |
| `POST`   | `/auth/register` |  no  | Create an account        |
| `POST`   | `/auth/login`    |  no  | Log in and receive a JWT |
| `POST`   | `/todos`         | yes  | Create a todo            |
| `GET`    | `/todos`         | yes  | List your todos          |
| `GET`    | `/todos/:id`     | yes  | Get one todo             |
| `PUT`    | `/todos/:id`     | yes  | Update a todo            |
| `DELETE` | `/todos/:id`     | yes  | Delete a todo            |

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

# Update (send either field)
curl -X PUT http://localhost:8000/todos/1 \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"completed":true}'
```

## Project structure

The code is organized by feature: everything for a feature lives in one package.

```text
cmd/api/               Application entrypoint and route wiring
internal/
  auth/                JWT middleware and auth context helpers
  user/                User model, repository and handlers (register/login)
  todo/                Todo model, repository and handlers (CRUD)
  config/              Environment configuration
  database/            PostgreSQL connection pool and query timeout
migrations/            Versioned up/down SQL migrations
```

## Just recipes

| Command                       | Description                              |
| ----------------------------- | ---------------------------------------- |
| `just migrate-up`             | Apply all pending migrations             |
| `just migrate-down [n]`       | Roll back `n` migrations (default `1`)   |
| `just migrate-force <n>`      | Force the migration version              |
| `just migrate-create <name>`  | Create a new up/down migration pair      |
