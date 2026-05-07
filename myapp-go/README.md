# myapp-go

A Go HTTP REST API application for managing users, backed by MySQL.

## Overview

The application exposes an HTTP API with a `/api/users` endpoint supporting listing and creating users. It uses a layered architecture (handler → service → repository) with MySQL as the data store, automatic database migrations on startup, structured JSON logging, and graceful shutdown.

## Requirements

- Go 1.26+
- MySQL 8+

## Project Structure

```
cmd/server/          # Application entry point
lib/
  boot/              # Dependency injection and bootstrap/shutdown logic
  handler/           # HTTP handlers
  model/             # Domain models
  repository/        # Repository interfaces and MySQL implementations
  service/           # Business logic
migrations/          # SQL migration files
pkg/
  dto/               # Data transfer objects
  logging/           # Structured logging utilities
```

## Configuration

Copy `cmd/server/config.json.dist` to `cmd/server/config.json` and adjust the values:

```bash
cp cmd/server/config.json.dist cmd/server/config.json
```

Key configuration options:

| Key | Description | Default |
|-----|-------------|---------|
| `app.env` | Environment (`dev`, `prod`) | `dev` |
| `app.log_level` | Log level (`DEBUG`, `INFO`, `WARN`, `ERROR`) | `DEBUG` |
| `app.db_dsn.read` | MySQL DSN for read operations | — |
| `app.db_dsn.write` | MySQL DSN for write operations | — |
| `app.migrations.db_dsn` | MySQL DSN for migrations | — |
| `app.migrations.source_url` | Path to migration files | `file://../../migrations` |
| `app.http_server.address` | HTTP server listen address | `:8081` |
| `app.shutdown.graceful_wait` | Graceful shutdown timeout | `25s` |

## Running

```bash
cd cmd/server
go run main.go
```

The server will run database migrations on startup, then begin listening on the configured address.

## API

### `GET /api/users`

Returns a list of all users.

**Response** `200 OK`
```json
[
  {
    "id": 1,
    "first_name": "Jane",
    "last_name": "Doe",
    "email": "jane.doe@example.com",
    "telephone": "+1234567890"
  }
]
```

### `POST /api/users`

Creates a new user.

**Request body**
```json
{
  "first_name": "Jane",
  "last_name": "Doe",
  "email": "jane.doe@example.com",
  "telephone": "+1234567890"
}
```

**Response** `201 Created`

## Database Migrations

Migrations are applied automatically at startup using [golang-migrate](https://github.com/golang-migrate/migrate). Migration files are located in `migrations/` and follow the `{version}_{title}.{up|down}.sql` naming convention.

## Dependencies

| Package | Purpose |
|---------|---------|
| `github.com/actforgood/xconf` | Configuration loading (JSON, env, etcd) |
| `github.com/actforgood/xdi` | Dependency injection |
| `github.com/actforgood/xerr` | Error wrapping |
| `github.com/actforgood/xtransport` | HTTP transport with middleware |
| `github.com/actforgood/xver` | Build version information |
| `github.com/go-sql-driver/mysql` | MySQL driver |
| `github.com/golang-migrate/migrate/v4` | Database migrations |
