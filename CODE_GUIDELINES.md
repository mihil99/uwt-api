# CODE_GUIDELINES.md

This document describes the established patterns, conventions, and guidelines for the UWT API codebase. Follow these patterns when adding new features to maintain consistency.

---

## Table of Contents
1. [Naming Conventions](#naming-conventions)
2. [Domain Layer Patterns](#domain-layer-patterns)
3. [Repository Layer Patterns](#repository-layer-patterns)
4. [Database Migration Conventions](#database-migration-conventions)
5. [Testing Guidelines](#testing-guidelines)
6. [Domain Testing Examples](#domain-testing-examples)

---

## Naming Conventions

### Database (SQL)

**Table Names:**
- UPPERCASE with underscores: `EXERCISES`, `WORKOUT_ITEMS`, `TRACKED_WORKOUTS`

**Column Names:**
- camelCase: `userId`, `exerciseId`, `createdAt`, `updatedAt`
- Standard timestamp columns: `createdAt TIMESTAMPTZ`, `updatedAt TIMESTAMPTZ`
- Primary keys: `id BIGSERIAL PRIMARY KEY`
- Foreign keys: `<entity>Id` (e.g., `userId`, `workoutId`)

**Index Names:**
```sql
idx_<table_name>_<column_name>
-- Examples:
idx_exercise_images_exerciseId
idx_workout_items_workoutId
idx_user_images_hash
```

**Trigger Names:**
```sql
set_updatedAt  -- Standard name for the updatedAt trigger
```

**Function Names:**
```sql
trigger_set_onUpdated()  -- Standard function for updatedAt automation
```

### Go Code

**Package Names:**
- All lowercase: `domain`, `postgres`, `http`

**Type Names:**
- PascalCase for exported types: `Exercise`, `WorkoutItem`, `TrackedWorkout`
- Exported fields: PascalCase with uppercase first letter: `Id`, `Title`, `UserId`
- Private fields: camelCase: `id` (avoid unless specifically needed for encapsulation)

**Interface Names:**
```go
<Entity>Repository  // e.g., ExerciseRepository, WorkoutRepository
```

**Constructor Functions:**
```go
New<Entity>Repository  // e.g., NewExerciseRepository
```

**Method Names:**
- Standard CRUD: `Create`, `GetById`, `List`, `Update`, `Delete`
- Business methods: PascalCase verbs: `Validate`, `CanBeStarted`, `Start`

**Request/Response Types:**
```go
Create<Entity>Request   // e.g., CreateExerciseRequest
Update<Entity>Request   // e.g., UpdateExerciseRequest
<Entity>Response        // e.g., ExerciseResponse
Created<Entity>Response // Optional: can alias to <Entity>Response
Updated<Entity>Response // Optional: can alias to <Entity>Response
```

---

## Domain Layer Patterns

### Entity Structure

All domain entities follow this structure:

```go
type Exercise struct {
    Id          uint      // Primary key (exported, uppercase)
    UserId      *uint     // Foreign key (pointer if nullable)
    Title       string    // Data fields
    Description *string   // Pointer for nullable/optional fields
    UserSourced bool      // Boolean fields
    TimeTracking          // Embedded struct for timestamps
}
```

**Field Ordering:**
1. Primary key (`Id`)
2. Foreign keys (`UserId`, `WorkoutId`, etc.)
3. Data fields (alphabetical or logical grouping)
4. Embedded structs (`TimeTracking` always last)

**Pointer Usage:**
- Use pointers for **nullable database columns**: `*uint`, `*string`
- Use pointers for **optional fields in update requests**
- Do NOT use pointers for required fields or primitives that have meaningful zero values

### Embedded Structs

**TimeTracking (base.go):**
```go
type TimeTracking struct {
    CreatedAt time.Time
    UpdatedAt time.Time
}
```

Embed this in all entities that have timestamps. This maps to database columns `createdAt` and `updatedAt`.

**Composition Pattern:**
Use struct embedding for shared behavior:

```go
type BaseImage struct {
    Id   uint
    Url  string
    Hash string
    TimeTracking
}

type ExerciseImage struct {
    BaseImage           // Embedded
    ExerciseId uint     // Specific fields
    OrderIndex uint8
}
```

### Repository Interface Pattern

Each entity should define its repository interface in the domain layer:

```go
type ExerciseRepository interface {
    Create(ctx context.Context, exercise *Exercise) error
    GetById(ctx context.Context, id uint) (*Exercise, error)
    List(ctx context.Context, limit *uint, offset *uint) ([]Exercise, error)
    Update(ctx context.Context, id uint, exercise *Exercise) error
    Delete(ctx context.Context, id uint) error
}
```

**Interface Method Conventions:**
- First parameter is always `context.Context`
- `Create`: Takes pointer to entity, mutates it to populate ID and timestamps, returns error
- `GetById`: Takes ID, returns pointer to entity and error
- `List`: Takes optional pagination params as pointers, returns slice and error
- `Update`: Takes ID separately from entity, returns error
- `Delete`: Takes ID, returns error only

### Request/Response DTOs

**Create Request:**
```go
type CreateExerciseRequest struct {
    Title       string  `json:"title" binding:"required"`
    Description *string `json:"description"`
}
```
- Use `binding:"required"` for required fields
- Use pointers for optional fields
- JSON tags always lowercase

**Update Request:**
```go
type UpdateExerciseRequest struct {
    Title       *string `json:"title,omitempty"`
    Description *string `json:"description,omitempty"`
}
```
- ALL fields should be pointers (to distinguish "not provided" from "set to zero/empty")
- Use `omitempty` tag
- Note: Current implementation doesn't use this pattern yet; consider for future refactoring

**Response:**
```go
type ExerciseResponse struct {
    ObfuscatedId     uint      `json:"id"`
    ObfuscatedUserId *uint     `json:"userId,omitempty"`
    Title            string    `json:"title"`
    Description      *string   `json:"description,omitempty"`
    CreatedAt        time.Time `json:"createdAt"`
    UpdatedAt        time.Time `json:"updatedAt"`
}
```
- Use `omitempty` for nullable/optional fields
- Use "Obfuscated" prefix if IDs will be hashed/encoded (or remove if not implementing)
- Include timestamps

### Custom Enums

Enums that need database persistence must implement `driver.Valuer` and `sql.Scanner`:

```go
type SetType int

const (
    SetTypeUnknown SetType = iota
    SetTypeStraight
    SetTypeDrop
    SetTypeSuper
    SetTypePyramid
)

// String mapping
var setTypeToString = map[SetType]string{
    SetTypeUnknown:  "UNKNOWN",
    SetTypeStraight: "STRAIGHT",
    SetTypeDrop:     "DROP",
    SetTypeSuper:    "SUPER",
    SetTypePyramid:  "PYRAMID",
}

var stringToSetType = map[string]SetType{}

// Initialize reverse mapping
func init() {
    for k, v := range setTypeToString {
        stringToSetType[v] = k
    }
}

// Value implements driver.Valuer for database writes
func (s SetType) Value() (driver.Value, error) {
    str, ok := setTypeToString[s]
    if !ok {
        return nil, fmt.Errorf("invalid SetType: %d", s)
    }
    return str, nil
}

// Scan implements sql.Scanner for database reads
func (s *SetType) Scan(value any) error {
    b, ok := value.([]byte)
    if !ok {
        return fmt.Errorf("type assertion to []byte failed for SetType")
    }

    val, ok := stringToSetType[string(b)]
    if !ok {
        *s = SetTypeUnknown
        return fmt.Errorf("unknown SetType: %s", string(b))
    }

    *s = val
    return nil
}
```

**Enum Conventions:**
- Always have an "Unknown" variant as the zero value
- Use uppercase strings for database storage (matches SQL enum convention)
- Implement both `Value()` and `Scan()`
- Use `init()` to auto-generate reverse mapping
- Handle unknown values gracefully (fallback to Unknown variant)

### JSON Storage for Flexible Data

For flexible/dynamic data structures, use `json.RawMessage`:

```go
type Set struct {
    Id             uint
    Type           SetType
    SetInformation json.RawMessage  // Flexible JSON storage
    Hash           string
    TimeTracking
}
```

This maps to PostgreSQL `JSONB` columns and allows storing different structures per SetType.

---

## Repository Layer Patterns

### File Organization

Repository implementations go in `internal/repository/postgres/`:
```
internal/repository/postgres/
  exercise.go       # Implementation
  exercise_test.go  # Integration tests
```

### Repository Implementation Structure

```go
package postgres

import (
    "context"
    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/mihil99/uwt-api/internal/domain"
)

// Struct with unexported fields
type exerciseRepository struct {
    db *pgxpool.Pool
}

// Constructor returns interface type
func NewExerciseRepository(db *pgxpool.Pool) domain.ExerciseRepository {
    return &exerciseRepository{
        db: db,
    }
}
```

**Conventions:**
- Struct name: lowercase `<entity>Repository`
- Constructor name: `New<Entity>Repository` (exported, PascalCase)
- Returns domain interface, not concrete type
- Takes `*pgxpool.Pool` (not individual connection)

### Create Method Pattern

```go
func (r *exerciseRepository) Create(ctx context.Context, exercise *domain.Exercise) error {
    queryStr := `
        INSERT INTO EXERCISES (userId, title, description, userSourced)
        VALUES ($1, $2, $3, $4)
        RETURNING id, createdAt, updatedAt
    `

    err := r.db.QueryRow(ctx, queryStr,
        exercise.UserId,
        exercise.Title,
        exercise.Description,
        exercise.UserSourced,
    ).Scan(
        &exercise.Id,
        &exercise.CreatedAt,
        &exercise.UpdatedAt,
    )

    return err
}
```

**Pattern:**
- Mutate the input pointer to populate ID and timestamps
- Use `RETURNING` clause to get generated values
- Return raw pgx error (error handling happens in service layer)

### GetById Method Pattern

```go
func (r *exerciseRepository) GetById(ctx context.Context, id uint) (*domain.Exercise, error) {
    queryStr := `
        SELECT id, userId, title, description, userSourced, createdAt, updatedAt
        FROM EXERCISES
        WHERE id=$1
    `

    var result domain.Exercise
    err := r.db.QueryRow(ctx, queryStr, id).Scan(
        &result.Id,
        &result.UserId,
        &result.Title,
        &result.Description,
        &result.UserSourced,
        &result.CreatedAt,
        &result.UpdatedAt,
    )

    return &result, err
}
```

**Pattern:**
- Return pointer to entity and error
- Declare result as value, return its address
- List ALL columns explicitly (no SELECT *)

### List Method Pattern

```go
func (r *exerciseRepository) List(ctx context.Context, limit *uint, offset *uint) ([]domain.Exercise, error) {
    // Default values for nil pointers
    var effectiveLimit, effectiveOffset uint
    if limit == nil {
        effectiveLimit = 50  // Default limit
    } else {
        effectiveLimit = *limit
    }
    if offset == nil {
        effectiveOffset = 0  // Default offset
    } else {
        effectiveOffset = *offset
    }

    queryStr := `
        SELECT id, userId, title, description, userSourced, createdAt, updatedAt
        FROM EXERCISES
        ORDER BY id ASC
        LIMIT $1
        OFFSET $2
    `

    results, err := r.db.Query(ctx, queryStr, effectiveLimit, effectiveOffset)
    if err != nil {
        return nil, err
    }

    exercises := make([]domain.Exercise, 0, effectiveLimit)  // Pre-allocate
    for results.Next() {
        var ex domain.Exercise
        err := results.Scan(
            &ex.Id,
            &ex.UserId,
            &ex.Title,
            &ex.Description,
            &ex.UserSourced,
            &ex.CreatedAt,
            &ex.UpdatedAt,
        )
        if err != nil {
            return nil, err
        }
        exercises = append(exercises, ex)
    }

    if err = results.Err(); err != nil {
        return nil, err
    }

    return exercises, nil
}
```

**Pattern:**
- Accept optional pagination params as pointers
- Use sensible defaults (50 for limit, 0 for offset)
- Pre-allocate slice with capacity: `make([]T, 0, capacity)`
- Always check `results.Err()` after iteration
- Always include `ORDER BY` for consistent pagination

### Update Method Pattern

**Current Implementation (COALESCE pattern):**
```go
func (r *exerciseRepository) Update(ctx context.Context, id uint, ex *domain.Exercise) error {
    queryStr := `
        UPDATE EXERCISES
        SET
            title = COALESCE(NULLIF($1, ''), title),
            description = COALESCE(NULLIF($2, ''), description)
        WHERE id=$3
        RETURNING id, userId, title, description, userSourced, createdAt, updatedAt
    `

    err := r.db.QueryRow(ctx, queryStr,
        ex.Title,
        ex.Description,
        id,
    ).Scan(
        &ex.Id,
        &ex.UserId,
        &ex.Title,
        &ex.Description,
        &ex.UserSourced,
        &ex.CreatedAt,
        &ex.UpdatedAt,
    )
    return err
}
```

**Notes:**
- `COALESCE(NULLIF($1, ''), title)` means: if input is empty string, keep current value
- Limitation: Cannot set field to empty string
- Use `RETURNING` to populate updated entity
- Consider pointer-based pattern for future refactoring (see recommendations below)

### Delete Method Pattern

```go
func (r *exerciseRepository) Delete(ctx context.Context, id uint) error {
    queryStr := `
        DELETE FROM EXERCISES
        WHERE id=$1
    `

    _, err := r.db.Exec(ctx, queryStr, id)  // Use Exec, not Query
    return err
}
```

**Pattern:**
- Use `Exec()` not `Query()` (Query returns rows that must be closed)
- Return error only
- No need for RETURNING clause

### Error Handling Philosophy

**Repository layer returns raw pgx errors:**
```go
return err  // Not: return fmt.Errorf("failed to create: %w", err)
```

**Rationale:**
- Repository is a thin data access layer
- Service layer will distinguish error types (not found, constraint violation, etc.)
- Service layer wraps errors with business context
- Keeps repository code simple and focused

---

## Database Migration Conventions

### File Naming

```
###_<description>.sql
```

Examples:
- `001_create_on_update_functionality.sql`
- `003_create_exercises_table.sql`
- `012_create_tracked_workouts_table.sql`

**Rules:**
- Three-digit prefix with leading zeros
- Snake_case description
- Descriptive but concise

### Migration Structure

All migrations follow this structure:

```sql
-- CREATE section: Define tables, indexes, triggers

CREATE TABLE IF NOT EXISTS TABLE_NAME (
  id BIGSERIAL PRIMARY KEY,
  userId BIGINT NOT NULL REFERENCES USERS(id),
  title TEXT NOT NULL,
  description TEXT NULL,
  createdAt TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updatedAt TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_table_name_userId ON TABLE_NAME(userId);

CREATE OR REPLACE TRIGGER set_updatedAt
BEFORE UPDATE ON TABLE_NAME
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_onUpdated();

---- create above / drop below ----

-- ROLLBACK section: Drop in reverse order

DROP TRIGGER IF EXISTS set_updatedAt ON TABLE_NAME;
DROP INDEX IF EXISTS idx_table_name_userId;
DROP TABLE IF EXISTS TABLE_NAME;
```

### Table Definition Conventions

**Primary Keys:**
```sql
id BIGSERIAL PRIMARY KEY
```
Always use `BIGSERIAL` (8-byte auto-incrementing integer).

**Foreign Keys:**
```sql
userId BIGINT NOT NULL REFERENCES USERS(id)
workoutId BIGINT NULL REFERENCES WORKOUTS(id)
```
- Use `BIGINT` to match `BIGSERIAL` primary keys
- Name: `<entity>Id` in camelCase
- Include `REFERENCES <TABLE>(id)` inline
- Use `NOT NULL` unless relationship is optional

**Timestamps:**
```sql
createdAt TIMESTAMPTZ NOT NULL DEFAULT NOW(),
updatedAt TIMESTAMPTZ NOT NULL DEFAULT NOW()
```
Always include both on every table, with timezone support.

**Text Fields:**
```sql
title TEXT NOT NULL
description TEXT NULL
```
Use `TEXT` type (not `VARCHAR`) unless there's a specific reason for length limits.

**Enums:**
```sql
-- In separate migration:
CREATE TYPE setType AS ENUM ('UNKNOWN', 'STRAIGHT', 'DROP', 'SUPER', 'PYRAMID');

-- Then in table:
type setType NOT NULL DEFAULT 'UNKNOWN'
```
Use uppercase strings for enum values.

**JSON Fields:**
```sql
setInformation JSONB NOT NULL
trackingInformation JSONB NOT NULL
```
Use `JSONB` (not `JSON`) for better performance and indexing support.

**Indexes:**
```sql
CREATE INDEX IF NOT EXISTS idx_<table>_<column> ON TABLE_NAME(column);
```
- Always include `IF NOT EXISTS`
- Index all foreign keys
- Index commonly queried columns (hash, timestamps if needed)

**Unique Constraints:**
```sql
url TEXT NOT NULL UNIQUE
hash TEXT NOT NULL UNIQUE
```
Inline UNIQUE constraints for single columns.

**Triggers for updatedAt:**
```sql
CREATE OR REPLACE TRIGGER set_updatedAt
BEFORE UPDATE ON TABLE_NAME
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_onUpdated();
```
Every table with `updatedAt` column should have this trigger.

### Migration Rollback Section

After the `---- create above / drop below ----` separator:

**Drop Order (reverse of creation):**
1. Triggers first
2. Indexes second
3. Tables last (CASCADE if needed)

```sql
DROP TRIGGER IF EXISTS set_updatedAt ON TABLE_NAME;
DROP INDEX IF EXISTS idx_table_name_column;
DROP TABLE IF EXISTS TABLE_NAME;
```

**Important:**
- Use `IF EXISTS` on all drops
- Verify trigger/index names match creation section exactly (common source of bugs)
- Use `DROP TABLE ... CASCADE` only if other tables reference this one

### Common Migration Patterns

**Many-to-Many Relationship:**
```sql
CREATE TABLE IF NOT EXISTS ENTITY1_ENTITY2 (
  entity1Id BIGINT NOT NULL REFERENCES ENTITY1(id),
  entity2Id BIGINT NOT NULL REFERENCES ENTITY2(id),
  PRIMARY KEY (entity1Id, entity2Id)
);
```

**Ordered Collections:**
```sql
orderIndex SMALLINT NOT NULL
```
Use `SMALLINT` (0-32,767) for order indexes within a collection.

**Composite Indexes:**
```sql
CREATE INDEX IF NOT EXISTS idx_table_composite ON TABLE_NAME(column1, column2);
```
Index multiple columns if frequently queried together.

---

## Testing Guidelines

### File Organization

Tests go in the same package as implementation, with `_test.go` suffix:
```
internal/repository/postgres/
  exercise.go
  exercise_test.go  # Tests for exercise.go
```

Use `package postgres_test` to test the public interface only.

### Integration Test Structure

```go
package postgres_test

import (
    "context"
    "log"
    "os"
    "testing"

    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/mihil99/uwt-api/internal/domain"
    "github.com/mihil99/uwt-api/internal/repository/postgres"
    "github.com/stretchr/testify/assert"
)

// Package-level test database connection
var testDbPool *pgxpool.Pool

// TestMain runs once before all tests
func TestMain(m *testing.M) {
    ctx := context.Background()

    testDbUrl := os.Getenv("PSQL_CONNECTION_STRING")
    if testDbUrl == "" {
        log.Fatal("PSQL_CONNECTION_STRING not set in environment.")
    }

    var err error
    testDbPool, err = pgxpool.New(ctx, testDbUrl)
    if err != nil {
        log.Fatalf("Unable to create test connection pool: %v\n", err)
    }
    defer testDbPool.Close()

    exitCode := m.Run()

    os.Exit(exitCode)
}

// Helper: Clean database between tests
func cleanTables(t *testing.T) {
    ctx := context.Background()

    _, err := testDbPool.Exec(ctx, `TRUNCATE EXERCISES, WORKOUTS, USERS RESTART IDENTITY CASCADE`)
    if err != nil {
        t.Fatalf("Failed to truncate tables %v\n", err)
    }
}
```

**Conventions:**
- Use `TestMain` to set up shared resources (DB connection)
- Read connection string from environment variable
- Create helper function `cleanTables()` that truncates all tables
- Use `TRUNCATE ... RESTART IDENTITY CASCADE` to reset auto-increment counters
- Use UPPERCASE table names in SQL (matches migration conventions)

### Test Naming

**Function Level:**
```go
func TestExerciseRepository_Create(t *testing.T) { ... }
func TestExerciseRepository_GetById(t *testing.T) { ... }
```

Pattern: `Test<Type>_<Method>`

**Subtest Level:**
```go
t.Run("[INTEGRATION]<exercise create> Not user sourced", func(t *testing.T) { ... })
t.Run("[INTEGRATION]<exercise getById> base", func(t *testing.T) { ... })
t.Run("[INTEGRATION]<exercise list>return full list", func(t *testing.T) { ... })
```

Pattern: `[INTEGRATION]<entity action>description`
- Always prefix with `[INTEGRATION]` for database tests
- Use angle brackets around entity and action
- Descriptive but concise

### When to Use Assertions vs Errors

**Use `assert` for test expectations:**
```go
assert.NoError(t, err)
assert.NotZero(t, exercise.Id)
assert.Equal(t, "Expected", actual)
assert.EqualValues(t, expected, actual)  // For structs
```

**Use `t.Fatalf()` for test setup failures:**
```go
err := repo.Create(ctx, &exercise)
if err != nil {
    t.Fatalf("Failed to create test data: %v", err)
}
```

**Guideline:**
- `t.Fatal*`: Use when the test cannot continue (setup failed)
- `assert.*`: Use for actual test expectations (allows test to continue reporting multiple failures)

### Test Structure Pattern

```go
func TestExerciseRepository_Create(t *testing.T) {
    cleanTables(t)  // Clean before test

    t.Run("[INTEGRATION]<exercise create> base case", func(t *testing.T) {
        // 1. Setup: Create repository and test data
        repo := postgres.NewExerciseRepository(testDbPool)
        ctx := context.Background()

        newExercise := &domain.Exercise{
            UserId:      nil,
            Title:       "Test Exercise",
            Description: nil,
            UserSourced: false,
        }

        // 2. Execute: Call method under test
        err := repo.Create(ctx, newExercise)

        // 3. Assert: Verify results
        assert.NoError(t, err)
        assert.NotZero(t, newExercise.Id, "ID should be populated by the database")
        assert.NotZero(t, newExercise.CreatedAt, "CreatedAt should be populated")
        assert.NotZero(t, newExercise.UpdatedAt, "UpdatedAt should be populated")

        // 4. Verify: Optional - check database state directly
        var found domain.Exercise
        err = testDbPool.QueryRow(ctx,
            `SELECT id, userId, title, description, userSourced, createdAt, updatedAt
            FROM EXERCISES WHERE id = $1`,
            newExercise.Id,
        ).Scan(
            &found.Id,
            &found.UserId,
            &found.Title,
            &found.Description,
            &found.UserSourced,
            &found.CreatedAt,
            &found.UpdatedAt,
        )
        assert.NoError(t, err)
        assert.EqualValues(t, newExercise, &found, "Exercises should match")
    })
}
```

**Test Phases:**
1. **Setup**: Create repository, prepare test data
2. **Execute**: Call the method under test
3. **Assert**: Verify the results and side effects
4. **Verify** (optional): Check database state directly for critical tests

### Multiple Test Cases

Use subtests for multiple scenarios:

```go
func TestExerciseRepository_GetById(t *testing.T) {
    cleanTables(t)

    t.Run("[INTEGRATION]<exercise getById> existing exercise", func(t *testing.T) {
        // Test finding existing record
    })

    t.Run("[INTEGRATION]<exercise getById> non-existent exercise", func(t *testing.T) {
        // Test error when record doesn't exist
    })
}
```

**Always include:**
- Happy path (successful operation)
- Error cases (not found, constraint violations)
- Edge cases (nil values, empty strings, boundary conditions)

### Test Data Management

**Create test data explicitly:**
```go
// Good: Clear what data is being tested
newExercise := &domain.Exercise{
    UserId:      nil,
    Title:       "Test Exercise",
    Description: nil,
    UserSourced: false,
}
```

**For list tests, use loops:**
```go
for i := range 50 {
    repo.Create(ctx, &domain.Exercise{
        Title:       fmt.Sprintf("Test exercise %d", i),
        Description: nil,
        UserSourced: false,
    })
}
```

**Clean between tests:**
- Call `cleanTables(t)` at the start of each test function
- Use `TRUNCATE ... RESTART IDENTITY CASCADE` to reset everything
- Ensures test isolation and repeatability

---

## Domain Testing Examples

Domain layer tests are **unit tests** - fast, no database, testing business logic only.

### Example 1: Testing Validation Logic

```go
// In internal/domain/exercise.go
func (e *Exercise) Validate() error {
    if e.Title == "" {
        return errors.New("title is required")
    }
    if len(e.Title) > 255 {
        return errors.New("title too long (max 255 characters)")
    }
    if e.Description != nil && len(*e.Description) > 5000 {
        return errors.New("description too long (max 5000 characters)")
    }
    return nil
}

// In internal/domain/exercise_test.go
package domain_test

import (
    "strings"
    "testing"

    "github.com/mihil99/uwt-api/internal/domain"
    "github.com/stretchr/testify/assert"
)

func TestExercise_Validate(t *testing.T) {
    tests := []struct {
        name     string
        exercise domain.Exercise
        wantErr  bool
        errMsg   string
    }{
        {
            name: "valid exercise",
            exercise: domain.Exercise{
                Title: "Push up",
            },
            wantErr: false,
        },
        {
            name: "empty title",
            exercise: domain.Exercise{
                Title: "",
            },
            wantErr: true,
            errMsg:  "title is required",
        },
        {
            name: "title too long",
            exercise: domain.Exercise{
                Title: strings.Repeat("a", 256),
            },
            wantErr: true,
            errMsg:  "title too long",
        },
        {
            name: "description too long",
            exercise: domain.Exercise{
                Title:       "Valid title",
                Description: stringPtr(strings.Repeat("a", 5001)),
            },
            wantErr: true,
            errMsg:  "description too long",
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := tt.exercise.Validate()

            if tt.wantErr {
                assert.Error(t, err)
                assert.Contains(t, err.Error(), tt.errMsg)
            } else {
                assert.NoError(t, err)
            }
        })
    }
}

// Helper function
func stringPtr(s string) *string {
    return &s
}
```

### Example 2: Testing Enum Serialization

```go
// In internal/domain/enums_test.go
package domain_test

import (
    "testing"

    "github.com/mihil99/uwt-api/internal/domain"
    "github.com/stretchr/testify/assert"
)

func TestSetType_Value(t *testing.T) {
    tests := []struct {
        name     string
        setType  domain.SetType
        expected string
        wantErr  bool
    }{
        {
            name:     "straight set",
            setType:  domain.SetTypeStraight,
            expected: "STRAIGHT",
            wantErr:  false,
        },
        {
            name:     "drop set",
            setType:  domain.SetTypeDrop,
            expected: "DROP",
            wantErr:  false,
        },
        {
            name:     "unknown set",
            setType:  domain.SetTypeUnknown,
            expected: "UNKNOWN",
            wantErr:  false,
        },
        {
            name:     "pyramid set",
            setType:  domain.SetTypePyramid,
            expected: "PYRAMID",
            wantErr:  false,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            val, err := tt.setType.Value()

            if tt.wantErr {
                assert.Error(t, err)
            } else {
                assert.NoError(t, err)
                assert.Equal(t, tt.expected, val)
            }
        })
    }
}

func TestSetType_Scan(t *testing.T) {
    tests := []struct {
        name     string
        input    []byte
        expected domain.SetType
        wantErr  bool
    }{
        {
            name:     "scan STRAIGHT",
            input:    []byte("STRAIGHT"),
            expected: domain.SetTypeStraight,
            wantErr:  false,
        },
        {
            name:     "scan DROP",
            input:    []byte("DROP"),
            expected: domain.SetTypeDrop,
            wantErr:  false,
        },
        {
            name:     "scan unknown value",
            input:    []byte("INVALID"),
            expected: domain.SetTypeUnknown,  // Falls back to Unknown
            wantErr:  true,                   // But returns error
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            var st domain.SetType
            err := st.Scan(tt.input)

            assert.Equal(t, tt.expected, st)

            if tt.wantErr {
                assert.Error(t, err)
            } else {
                assert.NoError(t, err)
            }
        })
    }
}

func TestSetType_Scan_TypeError(t *testing.T) {
    var st domain.SetType
    err := st.Scan("not a byte slice")  // Wrong type

    assert.Error(t, err)
    assert.Contains(t, err.Error(), "type assertion")
}
```

### Example 3: Testing Business Logic

```go
// In internal/domain/tracked_workout.go
func (tw *TrackedWorkout) CanBeStarted() bool {
    return tw.Status == TrackingStatusPlanned
}

func (tw *TrackedWorkout) Start() error {
    if !tw.CanBeStarted() {
        return errors.New("workout must be in planned state to start")
    }
    tw.Status = TrackingStatusCurrent
    return nil
}

func (tw *TrackedWorkout) Complete() error {
    if tw.Status != TrackingStatusCurrent {
        return errors.New("workout must be current to complete")
    }
    tw.Status = TrackingStatusDone
    return nil
}

// In internal/domain/tracked_workout_test.go
package domain_test

import (
    "testing"

    "github.com/mihil99/uwt-api/internal/domain"
    "github.com/stretchr/testify/assert"
)

func TestTrackedWorkout_Start(t *testing.T) {
    t.Run("can start planned workout", func(t *testing.T) {
        tw := &domain.TrackedWorkout{
            Status: domain.TrackingStatusPlanned,
        }

        err := tw.Start()

        assert.NoError(t, err)
        assert.Equal(t, domain.TrackingStatusCurrent, tw.Status)
    })

    t.Run("cannot start already current workout", func(t *testing.T) {
        tw := &domain.TrackedWorkout{
            Status: domain.TrackingStatusCurrent,
        }

        err := tw.Start()

        assert.Error(t, err)
        assert.Contains(t, err.Error(), "planned state")
        assert.Equal(t, domain.TrackingStatusCurrent, tw.Status)  // Unchanged
    })

    t.Run("cannot start completed workout", func(t *testing.T) {
        tw := &domain.TrackedWorkout{
            Status: domain.TrackingStatusDone,
        }

        err := tw.Start()

        assert.Error(t, err)
        assert.Equal(t, domain.TrackingStatusDone, tw.Status)  // Unchanged
    })
}

func TestTrackedWorkout_CanBeStarted(t *testing.T) {
    tests := []struct {
        name     string
        status   domain.TrackingStatus
        expected bool
    }{
        {"planned can start", domain.TrackingStatusPlanned, true},
        {"current cannot start", domain.TrackingStatusCurrent, false},
        {"done cannot start", domain.TrackingStatusDone, false},
        {"unknown cannot start", domain.TrackingStatusUnknown, false},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            tw := &domain.TrackedWorkout{Status: tt.status}
            assert.Equal(t, tt.expected, tw.CanBeStarted())
        })
    }
}

func TestTrackedWorkout_Complete(t *testing.T) {
    t.Run("can complete current workout", func(t *testing.T) {
        tw := &domain.TrackedWorkout{
            Status: domain.TrackingStatusCurrent,
        }

        err := tw.Complete()

        assert.NoError(t, err)
        assert.Equal(t, domain.TrackingStatusDone, tw.Status)
    })

    t.Run("cannot complete planned workout", func(t *testing.T) {
        tw := &domain.TrackedWorkout{
            Status: domain.TrackingStatusPlanned,
        }

        err := tw.Complete()

        assert.Error(t, err)
        assert.Equal(t, domain.TrackingStatusPlanned, tw.Status)  // Unchanged
    })
}
```

### Example 4: Testing Response Transformation

```go
// In internal/domain/exercise.go
func (e *Exercise) ToResponse() ExerciseResponse {
    return ExerciseResponse{
        ObfuscatedId:     e.Id,
        ObfuscatedUserId: e.UserId,
        Title:            e.Title,
        Description:      e.Description,
        CreatedAt:        e.CreatedAt,
        UpdatedAt:        e.UpdatedAt,
    }
}

// In internal/domain/exercise_test.go
func TestExercise_ToResponse(t *testing.T) {
    t.Run("converts exercise to response", func(t *testing.T) {
        now := time.Now()
        userId := uint(42)
        desc := "Test description"

        ex := &domain.Exercise{
            Id:          1,
            UserId:      &userId,
            Title:       "Push up",
            Description: &desc,
            TimeTracking: domain.TimeTracking{
                CreatedAt: now,
                UpdatedAt: now,
            },
        }

        resp := ex.ToResponse()

        assert.Equal(t, ex.Id, resp.ObfuscatedId)
        assert.Equal(t, ex.UserId, resp.ObfuscatedUserId)
        assert.Equal(t, ex.Title, resp.Title)
        assert.Equal(t, ex.Description, resp.Description)
        assert.Equal(t, ex.CreatedAt, resp.CreatedAt)
        assert.Equal(t, ex.UpdatedAt, resp.UpdatedAt)
    })

    t.Run("handles nil optional fields", func(t *testing.T) {
        ex := &domain.Exercise{
            Id:     1,
            UserId: nil,
            Title:  "Push up",
        }

        resp := ex.ToResponse()

        assert.Nil(t, resp.ObfuscatedUserId)
        assert.Nil(t, resp.Description)
    })
}
```

### Table-Driven Tests Pattern

For testing multiple scenarios, use table-driven tests:

```go
func TestWorkoutItem_Validate(t *testing.T) {
    tests := []struct {
        name        string
        workoutItem domain.WorkoutItem
        wantErr     bool
        errContains string
    }{
        {
            name: "valid with one exercise",
            workoutItem: domain.WorkoutItem{
                WorkoutId:   1,
                Exercise1Id: 10,
                SetsId:      5,
            },
            wantErr: false,
        },
        {
            name: "valid with three exercises",
            workoutItem: domain.WorkoutItem{
                WorkoutId:   1,
                Exercise1Id: 10,
                Exercise2Id: uintPtr(11),
                Exercise3Id: uintPtr(12),
                SetsId:      5,
            },
            wantErr: false,
        },
        {
            name: "invalid - missing exercise1",
            workoutItem: domain.WorkoutItem{
                WorkoutId: 1,
                SetsId:    5,
            },
            wantErr:     true,
            errContains: "exercise1Id is required",
        },
        {
            name: "invalid - missing setsId",
            workoutItem: domain.WorkoutItem{
                WorkoutId:   1,
                Exercise1Id: 10,
            },
            wantErr:     true,
            errContains: "setsId is required",
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := tt.workoutItem.Validate()

            if tt.wantErr {
                assert.Error(t, err)
                if tt.errContains != "" {
                    assert.Contains(t, err.Error(), tt.errContains)
                }
            } else {
                assert.NoError(t, err)
            }
        })
    }
}

func uintPtr(u uint) *uint {
    return &u
}
```

---

## Summary of Key Principles

1. **Consistency**: Follow established patterns throughout the codebase
2. **Explicitness**: Prefer explicit over implicit (list all columns, no SELECT *)
3. **Type Safety**: Use Go's type system (interfaces, custom types, pointers for optionals)
4. **Database Alignment**: Go struct fields match database column names (camelCase)
5. **Separation of Concerns**: Domain defines interfaces, repository implements them
6. **Test Isolation**: Clean database between tests, use dedicated test database
7. **Error Transparency**: Repository returns raw errors, service layer adds context
8. **Convention Over Configuration**: Follow patterns to reduce cognitive load

When in doubt, refer to existing implementations (especially `internal/repository/postgres/exercise.go`) as the reference pattern.
