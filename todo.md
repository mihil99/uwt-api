# UWT API Implementation Roadmap

This file tracks all implementation tasks in order of completion. Check off items as you complete them.

---

## Completed (Historical)
- [x] Change db table names to lowercase
- [x] Add isRemoved column to most tables
- [x] Remove userSourced in exercises table, add is_public column
- [x] Database cleanup
- [x] Setup docs for functions
- [x] Go through project so far and write guidelines
- [x] Go through project and switch from uint to uint32 wherever possible
- [x] Setup error handling
- [x] Setup github actions
- [x] Add OpenTelemetry tracing bootstrap and HTTP/DB instrumentation

---

## Flow Validation Gaps (2026-04-05 E2E with `yaakcli`)

> **Context:** End-to-end run against local API surfaced runtime and contract issues not tracked elsewhere.

- [x] **F1. Make Yaak collection CLI-compatible (remove `response(...)` template dependency)**
  - **Issue seen:** `yaakcli` fails render with `Template function response(...) not found` for chained requests
  - Refactor request chaining to env-driven variables (token, ids) or add an explicit CLI flow script that captures outputs and exports vars
  - Goal: full collection runnable non-interactively in CI/local CLI

- [x] **F2. Harden startup migration guarantees for local/dev runs**
  - **Issue seen:** `/v1/sets` failed with `relation "workout_sets_information" does not exist`
  - Add fail-fast startup check for required schema or run migrations at boot in dev mode
  - Add explicit make target/docs for required migration step before `go run`

- [x] **F3. Fix ID decode/encode overflow handling to avoid 500s**
  - **Issue seen:** very large path IDs (e.g. `/v1/exercises/999999999999999`) triggered int64 overflow and returned 500
  - Return validation/not-found style error (400 or 404 by contract), never internal error for malformed/oversized IDs
  - Apply consistently across exercise/set/workout/workout-item/tracked-workout handlers

- [x] **F4. Map duplicate registration email to client error**
  - **Issue seen:** duplicate `/v1/register` returns 500 with unique violation
  - Map unique email conflict to 409 (or 400 by API convention) with stable error code/message
  - Add service + handler tests for duplicate registration path

- [x] **F5. Replace remaining `/v1/users` stub handlers with real behavior**
  - **Issue seen:** `/v1/users` routes return placeholder bodies (`[GET] /v1/users`, `[POST] /v1/users`)
  - Implement real list/create/get/update/delete behavior (or remove unsupported routes)
  - Enforce ownership/auth checks for profile mutations

- [x] **F6. Add automated E2E smoke flow in `make test` pipeline**
  - Add a deterministic smoke flow (register/login/create exercise/set/workout/item/list/delete)
  - Run against a migrated test DB and fail build on non-2xx regressions
  - Keep scenario independent from UI-only Yaak templating features

---

## Phase 0: Critical Fixes & Improvements

> **Note:** These issues were identified in the existing codebase and should be addressed before expanding functionality.

### Critical Fixes (Must Fix Before Continuing)

- [x] **C1. Add `db` tags to all domain entities**
  - **Files:** `internal/domain/workout.go`, `workout_item.go`, `sets.go`, `tracked_workout.go`, `tracked_workout_item.go`
  - **Issue:** Entities missing `db` tags will fail at runtime with pgx.RowToStructByName
  - **Example:** `Id uint64 `db:"id"``; `UserId uint64 `db:"user_id"``

- [x] **C2. Implement transaction support in Exercise repository**
  - **File:** `internal/repository/postgres/exercise.go`
  - Add `tx pgx.Tx` field to struct
  - Add `querier()` helper method
  - Add `WithTx(tx pgx.Tx) domain.ExerciseRepository` method
  - Update domain interface with `WithTx()` method
  - Refer to CODE_GUIDELINES.md lines 356-420 for pattern

- [x] **C3. Add Repository and Service interfaces to future entities**
  - **Files:** `internal/domain/workout.go`, `workout_item.go`, `sets.go`, `tracked_workout.go`, `tracked_workout_item.go`
  - Define `<Entity>Repository` interface with standard CRUD + WithTx()
  - Define `<Entity>Service` interface
  - Follow Exercise domain structure as reference

- [x] C3.5. Rework image tables
  - Update migrations to use one table
  - Refactor image domain

- [x] **C4. Fix Exercise Update method deleted_at handling**
  - **File:** `internal/repository/postgres/exercise.go:134-143`
  - Check `RowsAffected()` to distinguish not-found vs. soft-deleted
  - Make consistent with Delete method pattern

### Important Improvements (Should Fix Soon)

- [x] **I1. Implement structured logging system**
  - **Files:** `internal/service/exercise.go:45`, `auth.go:142`
  - Replace `fmt.Printf("%v", err)` with structured logger (zerolog or zap)
  - Inject logger into services via constructor
  - Add request correlation IDs for debugging

- [x] **I2. Refactor error handling pattern in service layer**
  - **Files:** `internal/service/exercise.go`, `auth.go`
  - Fix redundant error checks (ErrDatabase check followed by same generic message)
  - Either: remove catch-all, use different messages, or wrap original errors
  - Make error handling strategy consistent across services

- [x] **I3. Add authentication middleware and authorization checks**
  - Add auth middleware to exercise routes
  - Validate `exercise.UserId == contextUserId` in Update/Delete handlers
  - **Security:** Prevents users from modifying other users' data
  - **File:** `internal/handler/exercise.go` (all methods)

- [x] **I4. Add Description validation and normalization**
  - **File:** `internal/service/exercise.go:31-36`
  - Trim whitespace from Description field (when provided)
  - Apply same normalization pattern as Title
  - Prevent storing whitespace-only descriptions

- [x] **I5. Fix unsafe pointer conversion for UserId**
  - **File:** `internal/service/exercise.go:52,78,104,146`
  - Replace `(*domain.Id)(exercise.UserId)` with safe conversion:
    ```go
    var userId *domain.Id
    if exercise.UserId != nil {
        id := domain.Id(*exercise.UserId)
        userId = &id
    }
    ```

- [x] **I6. Configure database connection pooling**
  - **File:** `internal/server/server.go:25-27`
  - Use `cfg.Database.PoolSize` when creating pgxpool
  - Configure MaxConns, MinConns, MaxConnLifetime
  - Add pooling configuration to server initialization

- [x] **I7. Fix Exercise Update COALESCE for nullable description**
  - **File:** `internal/repository/postgres/exercise.go:137-139`
  - Current: Cannot set description to NULL once set
  - Solution: Use conditional SQL or dynamic query building for nullable fields

- [x] **I8. Implement rate limiting on auth endpoints**
  - **File:** `internal/handler/auth.go:11` (TODO comment)
  - Add rate limiting middleware for /login and /register
  - **Security:** Prevent brute force attacks
  - **Priority:** High - needed before production

### Technical Debt (Address As Encountered)

- [x] **T1. Remove duplicate title trimming in Exercise Create**
  - **File:** `internal/service/exercise.go:32,39`
  - Title trimmed twice - once for validation, once for entity creation

- [x] **T2. Remove TODO comment or implement validation**
  - **File:** `internal/service/exercise.go:30`
  - Comment says "needs validation" but validation exists
  - Either implement additional validation or remove comment

- [x] **T3. Fix router passing pointers to interfaces**
  - **Files:** `internal/server/server.go:35`, `internal/handler/http/router.go:13`
  - Change `&exerciseService` to `exerciseService` (interfaces are references)

- [x] **T4. Implement User repository Update method**
  - **File:** `internal/repository/postgres/user.go:154`
  - Currently returns "not implemented"
  - Either implement or mark as deprecated in interface

- [x] **T5. Make test helper functions unexported**
  - **File:** `internal/repository/postgres/init_test.go`
  - Change `CleanTables()` to `cleanTables()` (only used internally)

- [x] **T6. Remove unnecessary ExerciseResponse type aliases**
  - **File:** `internal/domain/exercise.go:81-84`
  - `ExerciseCreateResponse` and `ExerciseUpdateResponse` are aliases without added fields
  - Use `ExerciseResponse` directly

- [x] **T7. Extract DTO conversion helper functions**
  - **File:** `internal/service/exercise.go` (all methods)
  - Manual field-by-field copying is error-prone
  - Create `toEntity()` and `toResponse()` helper functions

- [x] **T8. Create .env.example file**
  - Document all required environment variables
  - Add comments explaining each variable
  - **Location:** Root directory

- [x] **T9. Make obfuscation init failure more graceful**
  - **File:** `internal/server/server.go:22-24`
  - Replace `panic` with error return from `Create()`
  - Let `main()` handle error display

- [x] **T10. Add godoc comments consistently**
  - Some files have detailed comments (auth.go), others minimal (exercise.go service)
  - Follow detailed style from auth domain throughout codebase

---

## Phase 1: Foundation & Core Building

### Exercise Enhancement (Foundation)

- [x] **1. Add body_part, exercise_type, and equipment fields to Exercise entity**
  - Create enums for BodyPart, ExerciseType, Equipment in `internal/domain/enums.go`
  - Add to Exercise struct in `internal/domain/exercise.go`

- [x] **2. Create migration to add new Exercise columns**
  - Create migration file in `db/migrations/`
  - Add columns: `body_part`, `exercise_type`, `equipment` (as enum types)
  - Run migration

- [x] **3. Update Exercise domain entity with new fields**
  - Update Exercise struct with new enum fields
  - Add db tags

- [x] **4. Update Exercise DTOs with new fields**
  - Update ExerciseCreate, ExerciseUpdate, ExerciseResponse
  - Add json tags and validation

- [x] **5. Update Exercise repository SQL queries**
  - Add new fields to INSERT/UPDATE/SELECT queries
  - Update named args in Create/Update methods

- [x] **6. Update Exercise service validation**
  - Add validation for new enum fields
  - Ensure required fields are present

- [x] **7. Update Exercise repository tests**
  - Add test cases for new fields
  - Test enum handling

### Transaction Support (Foundation)

- [x] **8. Add transaction support to Exercise repository**
  - Add `tx pgx.Tx` field to exerciseRepository struct
  - Add `querier()` helper method
  - Update all Query/QueryRow/Exec calls to use querier()
  - Add `WithTx(tx pgx.Tx) domain.ExerciseRepository` method

- [x] **9. Update Exercise domain interface**
  - Add `WithTx(tx pgx.Tx) ExerciseRepository` to interface

- [x] **10. Test Exercise repository transaction support**
  - Write test that uses WithTx()
  - Verify transaction rollback works
  - Verify transaction commit works

### Workout Entity (Basic CRUD)

- [x] **11. Create Workout domain layer**
  - Copy `exercise.go` structure to `workout.go`
  - Define Workout entity (id, user_id, title, timestamps)
  - Define WorkoutPatch for updates
  - Define WorkoutRepository interface
  - Define WorkoutService interface
  - Define WorkoutUri, WorkoutCreate, WorkoutUpdate, WorkoutResponse DTOs

- [x] **12. Implement Workout repository**
  - Copy `exercise.go` repository to `workout.go`
  - Update SQL queries for workouts table
  - Implement Create, GetById, List, Update, Delete
  - Add transaction support (tx field, querier(), WithTx())

- [x] **13. Write Workout repository integration tests**
  - Copy `exercise_test.go` structure
  - Test all CRUD operations
  - Add workouts table to cleanTables()

- [x] **14. Implement Workout service**
  - Copy `exercise.go` service structure
  - Implement Create, GetById, List, Update, Delete
  - Add validation (trim title, check emptiness)
  - Convert entities to DTOs

- [x] **15. Implement Workout HTTP handler**
  - Copy `exercise.go` handler structure
  - Implement Create, GetById, List, Update, Delete handlers
  - Bind URI params and JSON body
  - Handle errors appropriately

- [x] **16. Register Workout routes**
  - Add workout handler to router.go
  - Register GET, POST, PATCH, DELETE routes under /v1/workouts

### Set Entity (JSONB & Deduplication)

- [x] **17. Create Set domain layer**
  - Define Set entity (id, type, set_information JSONB, hash, timestamps)
  - Define SetRepository interface
  - Define SetService interface
  - Define SetCreate, SetResponse DTOs
  - Define set_information structures for each SetType

- [x] **18. Implement Set repository**
  - Implement Create with hash generation
  - Implement GetByHash for deduplication
  - Implement GetById, List, Delete
  - Add transaction support
  - Handle JSONB serialization/deserialization

- [x] **19. Write Set repository integration tests**
  - Test Create and hash generation
  - Test GetByHash deduplication (same config = same hash)
  - Test JSONB roundtrip
  - Add workout_sets table to cleanTables()

- [x] **20. Implement Set service**
  - Implement FindOrCreate logic (hash lookup, create if not exists)
  - Validate set_information structure based on SetType
  - Convert entities to DTOs

- [x] **21. Implement Set HTTP handler**
  - Implement Create, GetById, List, Delete handlers
  - Handle JSONB in requests/responses

- [x] **22. Register Set routes**
  - Add set handler to router.go
  - Register routes under /v1/sets

- [x] **22.1. Refactor Set storage into reference + information tables**
  - Keep table names as `workout_sets` and `workout_sets_information`
  - Keep hash as internal deduplication detail (not exposed in API response)
  - Implement set update as pointer repoint (`set_information_id`) instead of mutating information row

### WorkoutItem Entity (Links Workout + Exercise + Sets)

- [x] **23. Create WorkoutItem domain layer**
  - Define WorkoutItem entity (id, workout_id, exercise1_id, exercise2_id, exercise3_id, order_index, sets_id, timestamps)
  - Define WorkoutItemRepository interface
  - Define WorkoutItemService interface
  - Define WorkoutItemCreate, WorkoutItemUpdate, WorkoutItemResponse DTOs

- [x] **24. Implement WorkoutItem repository**
  - Implement Create, GetById, List (by workout_id), Update, Delete
  - Add transaction support
  - Handle nullable exercise2_id and exercise3_id for supersets

- [x] **25. Write WorkoutItem repository integration tests**
  - Test Create with single exercise
  - Test Create with supersets (2-3 exercises)
  - Test List by workout_id
  - Add workout_items table to cleanTables()

- [x] **26. Implement WorkoutItem service**
  - Implement CRUD operations
  - Validate exercise IDs exist
  - Validate order_index
  - Convert entities to DTOs

- [x] **27. Implement WorkoutItem HTTP handler**
  - Implement Create, GetById, List, Update, Delete handlers
  - Support nested creation: POST /workouts/:id/items

- [x] **28. Register WorkoutItem routes**
  - Add workoutItem handler to router.go
  - Register nested routes under /v1/workouts/:workoutId/items
  - Register flat routes for updates: /v1/workout-items/:id

### Atomic Workout Creation (Bring It All Together)

- [x] **29. Update Workout DTOs for atomic creation**
  - Update WorkoutCreate to include nested items array
  - Define WorkoutItemCreateNested DTO (embedded in WorkoutCreate)
  - Include set configuration in WorkoutItemCreateNested

- [x] **30. Update Workout service constructor**
  - Add db *pgxpool.Pool parameter
  - Add itemRepo domain.WorkoutItemRepository parameter
  - Add setRepo domain.SetRepository parameter

- [x] **31. Implement atomic Workout creation in service**
  - Begin transaction
  - Create Workout entity
  - For each item: find or create Set (by hash), create WorkoutItem
  - Commit transaction
  - Return complete response with nested items

- [x] **32. Write integration tests for atomic creation**
  - Test creating workout with straight sets
  - Test creating workout with drop sets
  - Test creating workout with pyramid sets
  - Test creating workout with supersets
  - Test transaction rollback on failure

---

## Phase 2: Workout Tracking

### TrackedWorkout Entity

- [x] **33. Create TrackedWorkout domain layer**
  - Define TrackedWorkout entity (id, workout_id, user_id, status, timestamps)
  - Define TrackedWorkoutRepository interface
  - Define TrackedWorkoutService interface
  - Define TrackedWorkoutCreate, TrackedWorkoutResponse DTOs

- [x] **34. Implement TrackedWorkout repository**
  - Implement Create, GetById, List (by user_id and status), Update, Delete
  - Add transaction support

- [x] **35. Write TrackedWorkout repository integration tests**
  - Test Create from template (workout_id set)
  - Test Create freestyle (workout_id null)
  - Test status transitions (PLANNED → CURRENT → DONE)
  - Add tracked_workouts table to cleanTables()

- [x] **36. Update TrackedWorkout service constructor**
  - Add db *pgxpool.Pool parameter
  - Add workoutItemRepo domain.WorkoutItemRepository parameter
  - Add trackedItemRepo domain.TrackedWorkoutItemRepository parameter

- [x] **37. Implement TrackedWorkout service with template copying**
  - For template start: create TrackedWorkout, fetch WorkoutItems, create TrackedWorkoutItems with planned data
  - For freestyle start: create empty TrackedWorkout
  - Use transaction for atomic creation
  - Set status to CURRENT on start

- [x] **38. Implement TrackedWorkout HTTP handler**
  - POST /tracked-workouts (start from template or freestyle)
  - GET /tracked-workouts/:id
  - GET /tracked-workouts (list by user, filter by status)
  - PATCH /tracked-workouts/:id (update status to DONE)
  - DELETE /tracked-workouts/:id

- [x] **39. Register TrackedWorkout routes**
  - Add trackedWorkout handler to router.go
  - Register routes under /v1/tracked-workouts

### TrackedWorkoutItem Entity

- [x] **40. Create TrackedWorkoutItem domain layer**
  - Define TrackedWorkoutItem entity (id, tracked_workout_id, workout_item_id, status, tracking_information JSONB, timestamps)
  - Define tracking_information structure: {planned: [...], actual: [...]}
  - Define TrackedWorkoutItemRepository interface
  - Define TrackedWorkoutItemService interface
  - Define TrackedWorkoutItemUpdate, TrackedWorkoutItemResponse DTOs

- [x] **41. Implement TrackedWorkoutItem repository**
  - Implement Create, GetById, List (by tracked_workout_id), Update, Delete
  - Add transaction support
  - Handle JSONB tracking_information

- [x] **42. Write TrackedWorkoutItem repository integration tests**
  - Test Create with planned data
  - Test Update with actual data
  - Test JSONB structure (planned vs actual)
  - Add tracked_workout_items table to cleanTables()

- [x] **43. Implement TrackedWorkoutItem service**
  - Implement Update to add actual performance data
  - Handle exercise substitution (change exercise_id, set status to CHANGED)
  - Validate tracking_information structure
  - Compare planned vs actual to determine if modified

- [x] **44. Implement TrackedWorkoutItem HTTP handler**
  - GET /tracked-workout-items/:id
  - GET /tracked-workouts/:id/items (list items for workout)
  - PATCH /tracked-workout-items/:id (update actual performance)
  - POST /tracked-workouts/:id/items (add exercise to freestyle workout)
  - DELETE /tracked-workout-items/:id

- [x] **45. Register TrackedWorkoutItem routes**
  - Add trackedWorkoutItem handler to router.go
  - Register nested routes: /v1/tracked-workouts/:id/items
  - Register flat routes: /v1/tracked-workout-items/:id

### Phase 2 Polish

- [x] **46. Add as_planned flag to tracking tables**
  - Create migration to add as_planned boolean to tracked_workouts
  - Create migration to add as_planned boolean to tracked_workout_items
  - Default to true

- [x] **47. Update TrackedWorkout domain entity**
  - Add as_planned bool field
  - Update DTOs

- [x] **48. Update TrackedWorkoutItem domain entity**
  - Add as_planned bool field
  - Update DTOs

- [x] **49. Update tracking services for as_planned logic**
  - Set as_planned = false when workout modified
  - Set as_planned = false when item modified or substituted

- [x] **50. Add workout reorder endpoint**
  - PATCH /v1/workouts/:id/items/reorder
  - Accept array of item IDs in desired order
  - Update order_index for each item in transaction

---

## Phase 3: Enhanced Features

### Workout Sharing

- [x] **51. Add is_public field to Workout table**
  - Create migration to add is_public boolean column
  - Default to false

- [x] **52. Update Workout domain entity and DTOs**
  - Add is_public bool field
  - Update WorkoutCreate, WorkoutUpdate, WorkoutResponse

- [x] **53. Add filtering to Workout List endpoint**
  - Accept is_public query parameter
  - Filter query by is_public = true for public discovery

- [x] **54. Implement public workout discovery endpoint**
  - GET /v1/workouts/public (list all public workouts)
  - Add pagination
  - Add sorting by created_at, popularity, etc.

- [x] **55. Implement workout copy/fork functionality**
  - POST /v1/workouts/:id/copy
  - Copy workout structure to current user's account
  - Use transaction to copy workout, items, and sets

### Exercise Search & Filtering

- [x] **56. Add exercise filtering to List endpoint**
  - Accept body_part, exercise_type, equipment query parameters
  - Update repository List method to support WHERE clauses
  - Filter results based on parameters

- [x] **57. Add exercise search functionality**
  - Accept search query parameter
  - Use ILIKE for partial title matching
  - Combine with filters

### User Management

- [x] **58. Implement User profile endpoints**
  - GET /v1/users/:id (get user profile)
  - PATCH /v1/users/:id (update profile)
  - Ensure user can only update own profile (auth check)

### Image Upload

- [ ] **59. Design and implement image upload system**
  - Decide: S3, local storage, or other
  - Create upload handler with file validation
  - Store references in image tables

- [ ] **60. Implement exercise image upload**
  - POST /v1/exercises/:id/images
  - Link to exercise_images table

- [ ] **61. Implement user progress photo upload**
  - POST /v1/users/:id/images
  - Link to user_images table

- [ ] **62. Implement workout thumbnail upload**
  - POST /v1/workouts/:id/images
  - Link to workout_images table

### Stats & Analytics

- [ ] **63. Design stats data structure**
  - Determine queries for weight progression
  - Design 1RM calculation algorithm
  - Design session frequency aggregation

- [ ] **64. Implement weight progression endpoint**
  - GET /v1/exercises/:id/progression
  - Query tracked_workout_items for exercise over time
  - Return time series of weight used

- [ ] **65. Implement one-rep max calculation and tracking**
  - Calculate 1RM from tracked sets
  - GET /v1/exercises/:id/one-rep-max
  - Track personal records

- [ ] **66. Implement session frequency analytics**
  - GET /v1/stats/sessions (aggregate by week/month/year)
  - Count completed tracked_workouts

### Data & Sharing

- [ ] **67. Seed database with exercise dataset**
  - Find open-source exercise dataset
  - Create seed script to import exercises
  - Include body_part, exercise_type, equipment metadata

- [ ] **68. Implement QR code generation for workouts**
  - GET /v1/workouts/:id/qr-code
  - Generate QR code containing workout ID or shareable link
  - Return image or data URL

---

## Future / Backlog

- [ ] Performance optimization and caching
- [ ] WebSocket support for real-time tracking updates
- [ ] Add monitoring and observability (metrics, tracing)
- [ ] Implement backup and disaster recovery procedures
- [ ] Add sharing to strava

---

## Progress Summary

**Completed**
- Historical, flow-validation, Phase 0, Phase 1, and Phase 2 items are complete.
- Phase 3 workout sharing, exercise search/filtering, and user profile endpoints are complete.

**Remaining**
- Image upload/storage endpoints.
- Stats and analytics endpoints.
- Exercise seed dataset import.
- Workout QR code generation.
- Future/backlog operational features.

**Current Phase:** Phase 3 - Remaining enhanced features
**Next Task:** 59 - Design and implement image upload system

---

## Notes

### Work Order
1. **Phase 0 first** - Fix critical issues before building new features
2. **Critical fixes (C1-C4)** - Must complete before Phase 1
3. **Important improvements (I1-I8)** - High priority, especially security items
4. **Technical debt (T1-T10)** - Address as encountered or during related work
5. **Phase 1+** - Continue with roadmap after Phase 0 complete

### General Guidelines
- Update checkboxes as you complete tasks (change `[ ]` to `[x]`)
- Refer to CODE_GUIDELINES.md for implementation patterns
- Refer to PRODUCT.md for API design patterns
- Use Exercise entity as reference implementation for new entities
- Write tests before or alongside implementation
- Run `make test` after each change to ensure nothing breaks
