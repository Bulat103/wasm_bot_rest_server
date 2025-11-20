# Wasm Bot REST Server (Simplified Hexagonal Architecture)

This repository contains a minimal Go REST server demonstrating a simplified hexagonal architecture and PostgreSQL connectivity.

Key libraries used:

- `cleanenv` for configuration
- `chi` for HTTP routing
- `pgx` (`pgxpool`) for PostgreSQL connection

Project layout (simplified):

- `config` - environment configuration
- `internal/domain` - domain entities
- `internal/adapter/db` - Postgres adapter implementing repository port
- `internal/usecase` - application use-cases (service)
- `internal/ports/rest` - HTTP transport (handlers)
- `main.go` - application bootstrap

Quick start

1. Make sure you have Go installed (1.20+ recommended) and a running Postgres instance.
2. Copy `.env.example` to `.env` and edit `DATABASE_URL` if necessary.
3. Initialize modules and download dependencies:

```powershell
# from repository root (Windows PowerShell)
go mod tidy
```

4. Run the server:

```powershell
# using .env values in PowerShell
setx /F PORT 8080; setx /F DATABASE_URL "postgres://postgres:password@localhost:5432/postgres?sslmode=disable"
# restart shell or run in current session
go run .
```

Endpoints

- `GET /items` - list items
- `POST /items` - create item (JSON body: `{ "title": "...", "description": "..." }`)
- `GET /items/{id}` - get item
- `PUT /items/{id}` - update item
- `DELETE /items/{id}` - delete item

Notes

This is a small starting point; consider adding:

- input validation
- structured logging
- pagination for listing
- tests and CI
