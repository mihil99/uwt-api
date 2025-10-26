# CODE_GUIDELINES.md

This document describes the established patterns, conventions, and guidelines for the UWT API codebase.

---

## Table of Contents
1. [Naming Conventions](#naming-conventions)
2. [Architecture Patterns](#architecture-patterns)
3. [Database Conventions](#database-conventions)
4. [Testing Guidelines](#testing-guidelines)
5. [Error Handling](#error-handling)

---

## Naming Conventions

---

## Architecture Patterns

### Code Organization

**Co-location**: Keep code close to where it's used. Only create general helpers/utils if they're used throughout the entire project. Domains may have small helper files for domain-specific utilities, but only if the main files would become too cluttered.

### Shared Functionality

**Embedded structs**: Use embedded structs for common functionality across domain models.

```go
// domain/base.go
type TimeStamps struct {
    CreatedAt time.Time  `db:"created_at"`
    UpdatedAt time.Time  `db:"updated_at"`
    DeletedAt *time.Time `db:"deleted_at"`
}

// domain/exercise.go
type Exercise struct {
    Id          uint    `db:"id"`
    Title       string  `db:"title"`
    TimeStamps          // Embedded
}
```

### Domain Entities

**Struct tags**: Structs should use either `db` tags (for database entities) or `json` tags (for API DTOs), never both. Keep concerns separated.

```go
// Database entity
type Exercise struct {
    Id    uint   `db:"id"`
    Title string `db:"title"`
}

// API response
type ExerciseResponse struct {
    Id    uint   `json:"id"`
    Title string `json:"title"`
}
```

### Repository Pattern

Repositories implement standard CRUD operations using pgx with named arguments. Methods mutate pointers for Create/Update operations to return database-generated values.

**Standard methods**:
- `Create`: Inserts entity, mutates pointer to populate ID and timestamps
- `GetById`: Returns single entity or error
- `List`: Returns slice with optional limit/offset
- `Update`: Updates entity, mutates pointer with returned values
- `Delete`: Soft deletes by setting `deleted_at`

```go
func (r *exerciseRepository) Create(ctx context.Context, ex *domain.Exercise) error {
    query := `INSERT INTO exercises (title) VALUES (@title) RETURNING *`
    rows, _ := r.db.Query(ctx, query, pgx.NamedArgs{"title": ex.Title})
    created, _ := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.Exercise])
    *ex = created  // Mutate to populate ID and timestamps
    return nil
}
```

---

## Database Conventions

### Standard Columns

**Timestamps**: Most tables use `created_at`, `updated_at`, and `deleted_at` columns for temporal tracking.

```sql
created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
deleted_at TIMESTAMPTZ NULL DEFAULT NULL
```

### Query Patterns

**Explicit column selection**: Always specify columns explicitly in SELECT queries rather than using `SELECT *`. This protects against schema changes and makes dependencies clear.

```go
// Good
query := `SELECT id, title, user_id, created_at, updated_at FROM exercises WHERE id = $1`

// Avoid
query := `SELECT * FROM exercises WHERE id = $1`
```

### Performance

**Indices**: Add indices to columns that need to be searchable, unless the performance impact is prohibitive.

---

## Testing Guidelines

### Test Package Naming

Each package that will be tested uses a test package named `<package>_test` (e.g., `postgres_test`).

### Assertion Methods

**`log.Fatal` / `log.Fatalf`**: Use in `TestMain` for setup failures that prevent any tests from running (e.g., database connection failure).

**`require`**: Use when a failure should immediately stop the current test. Typically for setup operations or prerequisites that must succeed for the test to continue.

```go
require.NoError(t, err, "Failed creating user for test")
```

**`assert`**: Use for actual test assertions. Test continues even if assertion fails, allowing multiple checks per test.

```go
assert.NoError(t, err, "Should not error")
assert.NotNil(t, ex.Id, "Id should be populated")
```

---

## Error Handling

---

## Summary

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
