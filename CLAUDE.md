# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Interaction Guidelines

**IMPORTANT**: The primary use of Claude for this project is code review and answering questions, NOT implementation.

- **DO NOT** proactively make edits or implement changes unless explicitly requested
- **DO** provide code reviews, suggestions, and explanations
- **DO** answer questions about the codebase, architecture, and patterns
- **DO** point out issues and suggest improvements, but let the developer implement them
- **ONLY** use Write/Edit tools when the user explicitly asks you to make changes

When reviewing code or answering questions:
- Provide specific file and line references (e.g., `file.go:123`)
- Explain the reasoning behind suggestions
- Reference relevant patterns from this codebase
- Keep responses concise and actionable

### Code Guidelines Management

The project has a `CODE_GUIDELINES.md` file with a "Developer Notes" section at the bottom for temporary developer preferences.

**When the user asks to update the guidelines** (e.g., "update the guidelines with my notes" or "add this to the guidelines"):
1. **Read and interpret** the rough notes from the "Developer Notes" section
2. **Write a clean, polished version** into the appropriate section of `CODE_GUIDELINES.md`
3. **Keep it concise but clear** - use the minimum words needed to convey the pattern
4. **Add short examples only if needed** for clarity - keep examples minimal
5. **Clear the "Developer Notes" section** after incorporating the notes (delete everything after `<!-- Add your temporary notes below this line -->`)

The goal is to transform informal developer notes into professional, scannable guidelines that follow the existing style and structure of the document.

## Project Overview

UWT API is a Go-based REST API for workout tracking, built with Gin framework and PostgreSQL. The application follows a clean architecture pattern with clear separation between domain models, repositories, and HTTP handlers.

## Development Commands

### Running the Application
```bash
make dev                    # Run the application in development mode
```

### Testing
```bash
make test                   # Run all tests with .env.test environment variables
go test ./internal/repository/postgres -v  # Run specific package tests
```

### Building
```bash
make build                  # Build binary to ./bin/uwt-api
```

### Database Migrations
```bash
cd db/migrations
make migrate-up             # Apply all pending migrations
make migrate-down           # Roll back the most recent migration
make migrate-flush          # Roll back to the beginning
make migrate-reset          # Flush and reapply all migrations
make migrate-status         # Show migration status
```

The project uses [Tern](https://github.com/jackc/tern) for database migrations. Migrations are located in `db/migrations/` and use the `PSQL_CONNECTION_STRING` environment variable from `.env`.

## Architecture

### Project Structure
```
cmd/api/           # Application entry point
internal/
  domain/          # Domain entities, repository interfaces, and DTOs
  repository/      # Repository implementations (PostgreSQL)
    postgres/      # pgx/v5 based repositories
  handler/         # HTTP handlers and routing
    http/          # Gin HTTP handlers
  server/          # Server initialization
db/
  migrations/      # Tern database migration files
```

### Domain-Driven Design

**Domain Layer** (`internal/domain/`): Contains entity definitions, repository interfaces, request/response DTOs, and business enums. Each domain file defines:
- The core entity struct
- Repository interface for that entity
- Request/Response DTOs for HTTP API
- Related enums (e.g., `SetType`, `TrackingStatus`)

**Repository Layer** (`internal/repository/postgres/`): Implements domain repository interfaces using pgx/v5 connection pools. Each repository:
- Takes `*pgxpool.Pool` in constructor
- Returns domain repository interface
- Implements CRUD operations with `context.Context`
- Uses raw SQL queries (no ORM)

**Handler Layer** (`internal/handler/http/`): Currently contains route definitions using Gin. Routes are versioned under `/v1` and organized by resource (workouts, exercises, users, auth). Most handlers are currently stubs.

### Key Domain Entities

- **Exercise**: Workout exercises with optional user sourcing
- **Workout**: Collection of workout items for a user
- **WorkoutItem**: Individual exercise within a workout
- **Sets**: Exercise sets with type (straight, drop, super, pyramid)
- **TrackedWorkout**: Active workout sessions with tracking status (planned, current, done, changed)
- **User**: User accounts

All entities embed `TimeTracking` struct for `CreatedAt`/`UpdatedAt` timestamps.

### Database

PostgreSQL accessed via pgx/v5. Connection string configured via `PSQL_CONNECTION_STRING` environment variable. The project uses separate databases for development (`.env`) and testing (`.env.test`).

### Testing Strategy

Integration tests use a real PostgreSQL test database. Test files:
- Are suffixed with `_test.go`
- Use package name with `_test` suffix (e.g., `postgres_test`)
- Initialize a shared `testDbPool` in `TestMain`
- Include a `cleanTables()` helper that truncates tables with `RESTART IDENTITY CASCADE`
- Use `testify/assert` for assertions
- Follow naming convention: `[INTEGRATION]<entity action>description`

Tests require `PSQL_CONNECTION_STRING` to be set in environment (loaded from `.env.test` by Makefile).

### Custom Enum Handling

Custom Go enums (like `SetType`, `TrackingStatus`) implement `driver.Valuer` and `sql.Scanner` interfaces to map between Go constants and PostgreSQL enum types. String-to-enum mappings are auto-generated in `init()` functions.

## Development Patterns

### Adding a New Repository

1. Define domain entity, repository interface, and DTOs in `internal/domain/<entity>.go`
2. Create repository implementation in `internal/repository/postgres/<entity>.go`
3. Implement constructor: `func New<Entity>Repository(db *pgxpool.Pool) domain.<Entity>Repository`
4. Create integration tests in `internal/repository/postgres/<entity>_test.go`
5. Add table truncation to `cleanTables()` if needed

### Repository Method Signatures

- All methods take `context.Context` as first parameter
- Create: Mutate passed pointer to populate ID and timestamps
- GetById: Return pointer to entity and error
- List: Accept optional `*uint` for limit/offset with defaults (50/0)
- Update: Accept entity ID separately, return error
- Delete: Accept ID, return error

### Running a Single Test

```bash
go test ./internal/repository/postgres -run TestExerciseRepository_Create -v
```

### Environment Variables

- `.env`: Development database connection
- `.env.test`: Test database connection (used by `make test`)
- Both contain `PSQL_CONNECTION_STRING` for PostgreSQL access
