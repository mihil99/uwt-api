# CODE_GUIDELINES.md

This document describes the established patterns, conventions, and guidelines for the UWT API codebase. Follow these patterns when adding new features to maintain consistency.

---

## Table of Contents
1. [Naming Conventions](#naming-conventions)
2. [Architecture Patterns](#architecture-patterns)
3. [Database Conventions](#database-conventions)
4. [Testing Guidelines](#testing-guidelines)
5. [Error Handling](#error-handling)

---

## Naming Conventions

### Database (SQL)

**Tables:**
- UPPERCASE with underscores: `EXERCISES`, `WORKOUT_ITEMS`

**Columns:**
- snake_case: `user_id`, `created_at`, `updated_at`

**Primary Keys:**
```sql
id BIGSERIAL PRIMARY KEY
```

**Foreign Keys:**
```sql
user_id BIGINT NOT NULL REFERENCES USERS(id)
```

### Go Code

**Packages:**
- All lowercase: `domain`, `postgres`, `http`

**Types:**
- PascalCase: `Exercise`, `WorkoutItem`

**Interfaces:**
```go
type ExerciseRepository interface { ... }
```

**Constructors:**
```go
func NewExerciseRepository(db *pgxpool.Pool) domain.ExerciseRepository { ... }
```

**Standard CRUD Methods:**
- `Create(ctx context.Context, entity *Entity) error`
- `GetById(ctx context.Context, id uint) (*Entity, error)`
- `List(ctx context.Context, limit *uint, offset *uint) ([]Entity, error)`
- `Update(ctx context.Context, id uint, entity *Entity) error`
- `Delete(ctx context.Context, id uint) error`

---

## Architecture Patterns

### Domain Layer (`internal/domain/`)

Contains:
- Entity definitions
- Repository interfaces
- Request/Response DTOs
- Business enums

### Repository Layer (`internal/repository/postgres/`)

- Implements domain repository interfaces
- Uses `*pgxpool.Pool` for database access
- Returns raw pgx errors (no wrapping)
- Keeps logic "dumb" - no business rule validation

### Handler Layer (`internal/handler/http/`)

- Gin HTTP handlers
- Input validation
- Routes organized under `/v1`

---

## Database Conventions

### Migrations

**Location:** `db/migrations/`

**Naming:** `###_description.sql` (e.g., `001_create_exercises_table.sql`)

**Structure:**
```sql
-- CREATE section

CREATE TABLE IF NOT EXISTS TABLE_NAME (
  id BIGSERIAL PRIMARY KEY,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

---- create above / drop below ----

-- ROLLBACK section

DROP TABLE IF EXISTS TABLE_NAME;
```

### Common Patterns

**Timestamps:**
```sql
created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
```

**Triggers for updatedAt:**
```sql
CREATE OR REPLACE TRIGGER set_updated_at
BEFORE UPDATE ON TABLE_NAME
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_on_updated();
```

---

## Testing Guidelines

### Integration Tests

**Location:** Same directory as implementation with `_test.go` suffix

**Package:** Use `package postgres_test` for external testing

**Setup:**
```go
var testDbPool *pgxpool.Pool

func TestMain(m *testing.M) {
    // Initialize test database connection
    // Run tests
    // Exit
}

func cleanTables(t *testing.T) {
    // TRUNCATE tables RESTART IDENTITY CASCADE
}
```

**Test Naming:**
- Function: `TestRepositoryName_MethodName`
- Subtest: `[INTEGRATION]<entity action>description`

**Structure:**
1. Setup (create test data)
2. Execute (call method under test)
3. Assert (verify results)
4. Verify (optional - check database state)

### What to Test in Repositories

**✅ Do Test:**
- CRUD operations work correctly
- Timestamps are populated
- Pagination works
- Foreign key relationships
- Critical DB constraints (smoke tests)

**❌ Don't Test:**
- Business rule validation (belongs in service/domain layer)
- Every possible DB constraint
- PostgreSQL itself

---

## Error Handling

### Repository Layer
- Return raw pgx errors without wrapping
- Let service layer interpret error types

### Service Layer
- Interpret pgx errors (not found, constraint violations, etc.)
- Add business context
- Return appropriate error types

### Handler Layer
- Convert service errors to HTTP status codes
- Return user-friendly error messages

---

## Summary

**Key Principles:**
1. **Consistency** - Follow established patterns
2. **Separation of Concerns** - Domain defines interfaces, repository implements
3. **Dumb Repositories** - No business logic, just data access
4. **Test Isolation** - Clean database between tests
5. **Explicit Over Implicit** - List all columns, no SELECT *

---

## Developer Notes

> **This section is for temporary notes about how you want things done.**
>
> When you ask Claude to update the guidelines based on your preferences or suggestions, Claude will:
> 1. Update the relevant sections above
> 2. Clear this section
>
> Use this space to write quick notes about patterns you want to establish, conventions you're trying out, or reminders for Claude about your preferences.

<!-- Add your temporary notes below this line -->


