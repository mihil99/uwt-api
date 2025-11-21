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

### File Naming
- Use `snake_case` for file names: `exercise.go`, `exercise_test.go`, `init_test.go`
- Test files: `<entity>_test.go` for entity tests, `<functionality>_test.go` for feature tests
- Package test files: Use `<package>_test` package name (e.g., `package postgres_test`)

### Go Naming Conventions

**Exported (Public) Names:**
- Types, functions, constants: `PascalCase`
  - `Exercise`, `ExerciseRepository`, `NewExerciseService`
  - `ErrNotFound`, `ErrDatabase`
  - `SetTypeStraight`, `TrackingStatusDone`

**Unexported (Private) Names:**
- Types, functions, variables: `camelCase`
  - `exerciseService`, `exerciseRepository`
  - `convertToResponse`, `validateTitle`
  - `userId`, `workoutItem`

**Acronyms:**
- In exported names: All caps if at start, otherwise treat as word
  - `ID` not `Id` (e.g., `UserID`, `ExerciseID`)
  - `HTTP`, `URL`, `JSON` when at start
  - `userID`, `parseURL` when in middle (treated as single word)

**Interface Naming:**
- No "I" prefix (Go convention)
  - `ExerciseRepository` not `IExerciseRepository`
  - `ExerciseService` not `IExerciseService`

**Current codebase follows these conventions correctly.**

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

### Layer Responsibilities

**Repository Layer**: Works with domain entities using `uint64` IDs. Mutates pointers to return database-generated values.

**Service Layer**: Accepts request DTOs, returns response DTOs. Converts between entities and DTOs. Uses `uint64` IDs internally.

**Handler Layer**: Binds HTTP requests to DTOs, returns JSON responses. Uses `domain.Id` (obfuscated) for external API.

### Validation Strategy

Validation occurs at two layers with distinct responsibilities:

**Handler Layer**: Performs structural validation using Gin binding tags. Validates data types, required fields, format constraints (email, min/max length), and basic HTTP-level validation.

**Service Layer**: Performs business logic validation. Includes data normalization (trimming whitespace), semantic checks (emptiness after normalization), and domain-specific rules.

```go
// Handler: structural validation via binding tags
type ExerciseCreate struct {
    Title string `json:"title" binding:"required,min=1,max=100"`
    Email string `json:"email" binding:"required,email"`
}

// Service: business logic validation
func (s *service) Create(ctx context.Context, req *ExerciseCreate) (*ExerciseResponse, error) {
    req.Title = strings.TrimSpace(req.Title)
    if req.Title == "" {
        return nil, &domain.ValidationError{Field: "title", Message: "Title is required"}
    }
    // ... continue with business logic
}
```

### Repository Pattern

Repositories implement standard CRUD operations using pgx with named arguments. Methods mutate pointers for Create/Update operations to return database-generated values.

**Standard methods**:
- `Create`: Inserts entity, mutates pointer to populate ID and timestamps
- `GetById`: Returns single entity or error
- `List`: Returns slice with optional limit/offset
- `Update`: Accepts patch entity for partial updates, returns updated entity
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

### Patch Entities for Partial Updates

Use patch entities (not DTOs) for partial updates in the repository layer. Patch entities use pointers to distinguish "not provided" from "set to empty/false".

```go
// Full entity (for Create, Read)
type Exercise struct {
    Id          uint64  `db:"id"`
    Title       string  `db:"title"`      // Required
    IsPublic    bool    `db:"is_public"`
}

// Patch entity (for Update)
type ExercisePatch struct {
    Title    *string `db:"title"`       // nil = don't update
    IsPublic *bool   `db:"is_public"`   // nil = don't update
}

// Repository uses patch entity
func (r *repo) Update(ctx context.Context, id uint64, patch *ExercisePatch) (*Exercise, error) {
    query := `UPDATE exercises SET title = COALESCE(@title, title) WHERE id = @id`
    // ...
}

// Service converts DTO to patch entity
func (s *service) Update(ctx context.Context, id uint64, dto *ExerciseUpdate) (*ExerciseResponse, error) {
    patch := &ExercisePatch{Title: dto.Title, IsPublic: dto.IsPublic}
    exercise, _ := s.repo.Update(ctx, id, patch)
    return toResponse(exercise), nil
}
```

### Service Layer Pattern

Services always accept request DTOs and return response DTOs. Never return raw entities.

```go
type ExerciseService interface {
    Create(ctx context.Context, req *ExerciseCreate) (*ExerciseResponse, error)
    GetById(ctx context.Context, id uint64) (*ExerciseResponse, error)
    Update(ctx context.Context, id uint64, req *ExerciseUpdate) (*ExerciseResponse, error)
    Delete(ctx context.Context, id uint64) error
}

func (s *exerciseService) Create(ctx context.Context, req *ExerciseCreate) (*ExerciseResponse, error) {
    exercise := domain.Exercise{Title: req.Title}
    if err := s.repo.Create(ctx, &exercise); err != nil {
        return nil, err
    }
    return &ExerciseResponse{
        ObfuscatedId: domain.Id(exercise.Id),  // uint64 → obfuscated
        Title:        exercise.Title,
    }, nil
}
```

### DTO Naming Conventions

```go
// URI binding (route params like /exercises/:exerciseId)
type ExerciseUri struct {
    Id Id `uri:"exerciseId" binding:"required"`
}

// Request DTOs (incoming from client)
type ExerciseCreate struct {
    Title string `json:"title" binding:"required"`
}

type ExerciseUpdate struct {
    Title *string `json:"title,omitempty"`  // Pointer = optional field
}

// Response DTOs (outgoing to client)
type ExerciseResponse struct {
    ObfuscatedId Id     `json:"id"`
    Title        string `json:"title"`
}
```

### ID Obfuscation

IDs are `uint64` internally (database, repository, service) and become obfuscated `domain.Id` only in response DTOs at the API boundary.

**For responses (outgoing)**: Convert `uint64` → `domain.Id` in service layer. The `MarshalJSON` method automatically obfuscates when serializing to JSON.

**For requests (incoming)**:
- **URI params** (`GET /exercises/:exerciseId`): Use `ExerciseUri` with `domain.Id`. Gin calls `UnmarshalParam` to deobfuscate automatically.
- **JSON body**: If accepting IDs in request body, use `domain.Id` field. `UnmarshalJSON` deobfuscates automatically.
- **Handler converts to uint64**: Cast `domain.Id` to `uint64` when calling service: `service.GetById(ctx, uint64(uri.Id))`

```go
// Handler example showing deobfuscation flow
func (h *exerciseHandler) GetById(c *gin.Context) {
    var uri ExerciseUri
    if err := c.ShouldBindUri(&uri); err != nil {  // Calls UnmarshalParam, deobfuscates
        c.JSON(400, gin.H{"error": err.Error()})
        return
    }

    response, err := h.service.GetById(c, uint64(uri.Id))  // Pass deobfuscated uint64
    if err != nil {
        c.JSON(500, gin.H{"error": err.Error()})
        return
    }
    c.JSON(200, response)  // MarshalJSON re-obfuscates for client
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

### Error Types by Layer

**Service Layer**: Return domain errors when handling business logic failures. Domain errors provide semantic meaning for error conditions (e.g., `domain.ErrNotFound`, `domain.ErrUnauthorized`).

**Repository Layer**: Return wrapped errors using repository-specific error constants. Wrap database errors to provide context about which operation failed.

```go
// Repository error constants
var (
    ErrCreate = errors.New("failed to create exercise")
    ErrGetById = errors.New("failed to get exercise by id")
)

// Repository implementation
func (r *repo) GetById(ctx context.Context, id uint64) (*domain.Exercise, error) {
    // ... query execution
    if err != nil {
        return nil, fmt.Errorf("%w: %v", ErrGetById, err)
    }
    return exercise, nil
}

// Service handles and converts to domain errors
func (s *service) GetById(ctx context.Context, id uint64) (*ExerciseResponse, error) {
    exercise, err := s.repo.GetById(ctx, id)
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return nil, domain.ErrNotFound
        }
        return nil, err
    }
    return toResponse(exercise), nil
}
```

---

## Transaction Handling

### The Repository Cloning Pattern

Use the `WithTx()` pattern to keep repository method signatures unchanged while supporting transactions.

**Design goals:**
- Existing repository methods stay the same (no extra parameters)
- Service controls transaction lifecycle explicitly
- Clear distinction between transactional and non-transactional operations

### Repository Implementation

**Add transaction support to repository:**

```go
// internal/repository/postgres/exercise.go
type exerciseRepository struct {
    db *pgxpool.Pool  // Always present
    tx pgx.Tx         // nil for normal ops, set for transactions
}

func NewExerciseRepository(db *pgxpool.Pool) domain.ExerciseRepository {
    return &exerciseRepository{db: db, tx: nil}
}

// Returns transaction-aware clone of repository
func (r *exerciseRepository) WithTx(tx pgx.Tx) domain.ExerciseRepository {
    return &exerciseRepository{db: r.db, tx: tx}
}

// Helper: returns tx if in transaction, otherwise pool
func (r *exerciseRepository) querier() interface {
    Query(context.Context, string, ...any) (pgx.Rows, error)
    QueryRow(context.Context, string, ...any) pgx.Row
    Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
} {
    if r.tx != nil {
        return r.tx
    }
    return r.db
}

// Repository methods use querier() helper
func (r *exerciseRepository) Create(ctx context.Context, ex *domain.Exercise) error {
    query := `INSERT INTO exercises (title, description) VALUES (@title, @description) RETURNING *`

    // Automatically uses tx or pool
    rows, err := r.querier().Query(ctx, query, pgx.NamedArgs{
        "title":       ex.Title,
        "description": ex.Description,
    })

    if err != nil {
        return fmt.Errorf("%w: %v", ErrCreate, err)
    }

    created, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.Exercise])
    if err != nil {
        return fmt.Errorf("%w: %v", ErrCreate, err)
    }

    *ex = created
    return nil
}
```

**Update domain interface:**

```go
// internal/domain/exercise.go
type ExerciseRepository interface {
    Create(ctx context.Context, exercise *Exercise) error
    GetById(ctx context.Context, id uint64) (*Exercise, error)
    List(ctx context.Context, limit *uint, offset *uint) ([]Exercise, error)
    Update(ctx context.Context, id uint64, patch *ExercisePatch) (*Exercise, error)
    Delete(ctx context.Context, id uint64) error

    // Add transaction support
    WithTx(tx pgx.Tx) ExerciseRepository
}
```

### Service Usage

**Simple operations (no transaction):**

```go
// Existing code works unchanged
func (s *exerciseService) Create(ctx context.Context, req *ExerciseCreate) (*ExerciseResponse, error) {
    exercise := &domain.Exercise{
        Title:       req.Title,
        Description: req.Description,
    }

    // No changes needed - uses pool automatically
    if err := s.repo.Create(ctx, exercise); err != nil {
        return nil, err
    }

    return toResponse(exercise), nil
}
```

**Complex operations (with transaction):**

```go
type workoutService struct {
    db          *pgxpool.Pool
    workoutRepo domain.WorkoutRepository
    itemRepo    domain.WorkoutItemRepository
    setRepo     domain.SetRepository
}

func (s *workoutService) Create(ctx context.Context, req *WorkoutCreate) (*WorkoutResponse, error) {
    // Begin transaction
    tx, err := s.db.Begin(ctx)
    if err != nil {
        return nil, err
    }
    defer tx.Rollback(ctx)  // Safe no-op if committed

    // Get transaction-aware repository clones
    txWorkoutRepo := s.workoutRepo.WithTx(tx)
    txItemRepo := s.itemRepo.WithTx(tx)
    txSetRepo := s.setRepo.WithTx(tx)

    // Create workout
    workout := &domain.Workout{
        UserId: req.UserId,
        Title:  req.Title,
    }
    if err := txWorkoutRepo.Create(ctx, workout); err != nil {
        return nil, err
    }

    // Create workout items
    for _, itemReq := range req.Items {
        // Find or create set configuration
        set, err := s.findOrCreateSet(ctx, txSetRepo, itemReq.Sets)
        if err != nil {
            return nil, err
        }

        // Create workout item
        item := &domain.WorkoutItem{
            WorkoutId:   workout.Id,
            Exercise1Id: itemReq.Exercise1Id,
            Exercise2Id: itemReq.Exercise2Id,
            Exercise3Id: itemReq.Exercise3Id,
            OrderIndex:  itemReq.OrderIndex,
            SetsId:      set.Id,
        }
        if err := txItemRepo.Create(ctx, item); err != nil {
            return nil, err
        }
    }

    // Commit transaction
    if err := tx.Commit(ctx); err != nil {
        return nil, err
    }

    return toResponse(workout), nil
}
```

### Benefits

- **No signature changes**: Existing repository methods unchanged
- **Explicit transactions**: Service clearly shows Begin/Commit/Rollback
- **Type-safe**: `WithTx()` returns same interface
- **Backward compatible**: Non-transactional code works as-is
- **Minimal service DB interaction**: Service only handles Begin/Commit, rest is repository methods

---

## Dependency Injection

### Wiring Pattern

Dependencies are created and injected in `cmd/api/main.go`. Each layer receives its dependencies through constructor functions.

**Pattern:**
```go
// main.go
func main() {
    // Database connection
    dbPool := initDatabase()

    // Repositories (depend on database)
    exerciseRepo := postgres.NewExerciseRepository(dbPool)
    workoutRepo := postgres.NewWorkoutRepository(dbPool)

    // Services (depend on repositories)
    exerciseService := service.NewExerciseService(exerciseRepo)
    workoutService := service.NewWorkoutService(dbPool, workoutRepo, itemRepo, setRepo)

    // Handlers (depend on services)
    exerciseHandler := handler.NewExerciseHandler(exerciseService)
    workoutHandler := handler.NewWorkoutHandler(workoutService)

    // Router (receives handlers)
    router := gin.Default()
    http.RegisterRoutes(router, exerciseHandler, workoutHandler)

    // Start server
    router.Run(":8080")
}
```

**Constructor pattern:**
```go
// Each layer has New* constructor that accepts dependencies
func NewExerciseRepository(db *pgxpool.Pool) domain.ExerciseRepository {
    return &exerciseRepository{db: db}
}

func NewExerciseService(repo domain.ExerciseRepository) domain.ExerciseService {
    return &exerciseService{repo: repo}
}

func NewExerciseHandler(service domain.ExerciseService) ExerciseHandler {
    return &exerciseHandler{service: service}
}
```

**Note:** Services that need transactions also receive the database pool:
```go
func NewWorkoutService(
    db *pgxpool.Pool,
    workoutRepo domain.WorkoutRepository,
    itemRepo domain.WorkoutItemRepository,
    setRepo domain.SetRepository,
) domain.WorkoutService {
    return &workoutService{
        db:          db,
        workoutRepo: workoutRepo,
        itemRepo:    itemRepo,
        setRepo:     setRepo,
    }
}
```

---

## Code Formatting and Tools

### Import Organization

Import organization is handled automatically by Go tooling (goimports, gopls LSP). Ensure your editor/IDE has Go language server installed and configured.

**Standard order (enforced by tooling):**
1. Standard library packages
2. Third-party packages
3. Local project packages

**Example:**
```go
import (
    "context"
    "fmt"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/jackc/pgx/v5"

    "github.com/mihil99/uwt-api/internal/domain"
    "github.com/mihil99/uwt-api/internal/repository"
)
```

### Required Tooling

- **gopls**: Go language server (handles formatting, imports, code navigation)
- **golangci-lint**: Linter (enforces code quality rules)

These should be configured in your editor to run on save.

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