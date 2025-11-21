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

---

## Phase 1: Foundation & Core Building

### Exercise Enhancement (Foundation)

- [ ] **1. Add body_part, exercise_type, and equipment fields to Exercise entity**
  - Create enums for BodyPart, ExerciseType, Equipment in `internal/domain/enums.go`
  - Add to Exercise struct in `internal/domain/exercise.go`

- [ ] **2. Create migration to add new Exercise columns**
  - Create migration file in `db/migrations/`
  - Add columns: `body_part`, `exercise_type`, `equipment` (as enum types)
  - Run migration

- [ ] **3. Update Exercise domain entity with new fields**
  - Update Exercise struct with new enum fields
  - Add db tags

- [ ] **4. Update Exercise DTOs with new fields**
  - Update ExerciseCreate, ExerciseUpdate, ExerciseResponse
  - Add json tags and validation

- [ ] **5. Update Exercise repository SQL queries**
  - Add new fields to INSERT/UPDATE/SELECT queries
  - Update named args in Create/Update methods

- [ ] **6. Update Exercise service validation**
  - Add validation for new enum fields
  - Ensure required fields are present

- [ ] **7. Update Exercise repository tests**
  - Add test cases for new fields
  - Test enum handling

### Transaction Support (Foundation)

- [ ] **8. Add transaction support to Exercise repository**
  - Add `tx pgx.Tx` field to exerciseRepository struct
  - Add `querier()` helper method
  - Update all Query/QueryRow/Exec calls to use querier()
  - Add `WithTx(tx pgx.Tx) domain.ExerciseRepository` method

- [ ] **9. Update Exercise domain interface**
  - Add `WithTx(tx pgx.Tx) ExerciseRepository` to interface

- [ ] **10. Test Exercise repository transaction support**
  - Write test that uses WithTx()
  - Verify transaction rollback works
  - Verify transaction commit works

### Workout Entity (Basic CRUD)

- [ ] **11. Create Workout domain layer**
  - Copy `exercise.go` structure to `workout.go`
  - Define Workout entity (id, user_id, title, timestamps)
  - Define WorkoutPatch for updates
  - Define WorkoutRepository interface
  - Define WorkoutService interface
  - Define WorkoutUri, WorkoutCreate, WorkoutUpdate, WorkoutResponse DTOs

- [ ] **12. Implement Workout repository**
  - Copy `exercise.go` repository to `workout.go`
  - Update SQL queries for workouts table
  - Implement Create, GetById, List, Update, Delete
  - Add transaction support (tx field, querier(), WithTx())

- [ ] **13. Write Workout repository integration tests**
  - Copy `exercise_test.go` structure
  - Test all CRUD operations
  - Add workouts table to cleanTables()

- [ ] **14. Implement Workout service**
  - Copy `exercise.go` service structure
  - Implement Create, GetById, List, Update, Delete
  - Add validation (trim title, check emptiness)
  - Convert entities to DTOs

- [ ] **15. Implement Workout HTTP handler**
  - Copy `exercise.go` handler structure
  - Implement Create, GetById, List, Update, Delete handlers
  - Bind URI params and JSON body
  - Handle errors appropriately

- [ ] **16. Register Workout routes**
  - Add workout handler to router.go
  - Register GET, POST, PATCH, DELETE routes under /v1/workouts

### Set Entity (JSONB & Deduplication)

- [ ] **17. Create Set domain layer**
  - Define Set entity (id, type, set_information JSONB, hash, timestamps)
  - Define SetRepository interface
  - Define SetService interface
  - Define SetCreate, SetResponse DTOs
  - Define set_information structures for each SetType

- [ ] **18. Implement Set repository**
  - Implement Create with hash generation
  - Implement GetByHash for deduplication
  - Implement GetById, List, Delete
  - Add transaction support
  - Handle JSONB serialization/deserialization

- [ ] **19. Write Set repository integration tests**
  - Test Create and hash generation
  - Test GetByHash deduplication (same config = same hash)
  - Test JSONB roundtrip
  - Add workout_sets table to cleanTables()

- [ ] **20. Implement Set service**
  - Implement FindOrCreate logic (hash lookup, create if not exists)
  - Validate set_information structure based on SetType
  - Convert entities to DTOs

- [ ] **21. Implement Set HTTP handler**
  - Implement Create, GetById, List, Delete handlers
  - Handle JSONB in requests/responses

- [ ] **22. Register Set routes**
  - Add set handler to router.go
  - Register routes under /v1/sets

### WorkoutItem Entity (Links Workout + Exercise + Sets)

- [ ] **23. Create WorkoutItem domain layer**
  - Define WorkoutItem entity (id, workout_id, exercise1_id, exercise2_id, exercise3_id, order_index, sets_id, timestamps)
  - Define WorkoutItemRepository interface
  - Define WorkoutItemService interface
  - Define WorkoutItemCreate, WorkoutItemUpdate, WorkoutItemResponse DTOs

- [ ] **24. Implement WorkoutItem repository**
  - Implement Create, GetById, List (by workout_id), Update, Delete
  - Add transaction support
  - Handle nullable exercise2_id and exercise3_id for supersets

- [ ] **25. Write WorkoutItem repository integration tests**
  - Test Create with single exercise
  - Test Create with supersets (2-3 exercises)
  - Test List by workout_id
  - Add workout_items table to cleanTables()

- [ ] **26. Implement WorkoutItem service**
  - Implement CRUD operations
  - Validate exercise IDs exist
  - Validate order_index
  - Convert entities to DTOs

- [ ] **27. Implement WorkoutItem HTTP handler**
  - Implement Create, GetById, List, Update, Delete handlers
  - Support nested creation: POST /workouts/:id/items

- [ ] **28. Register WorkoutItem routes**
  - Add workoutItem handler to router.go
  - Register nested routes under /v1/workouts/:workoutId/items
  - Register flat routes for updates: /v1/workout-items/:id

### Atomic Workout Creation (Bring It All Together)

- [ ] **29. Update Workout DTOs for atomic creation**
  - Update WorkoutCreate to include nested items array
  - Define WorkoutItemCreateNested DTO (embedded in WorkoutCreate)
  - Include set configuration in WorkoutItemCreateNested

- [ ] **30. Update Workout service constructor**
  - Add db *pgxpool.Pool parameter
  - Add itemRepo domain.WorkoutItemRepository parameter
  - Add setRepo domain.SetRepository parameter

- [ ] **31. Implement atomic Workout creation in service**
  - Begin transaction
  - Create Workout entity
  - For each item: find or create Set (by hash), create WorkoutItem
  - Commit transaction
  - Return complete response with nested items

- [ ] **32. Write integration tests for atomic creation**
  - Test creating workout with straight sets
  - Test creating workout with drop sets
  - Test creating workout with pyramid sets
  - Test creating workout with supersets
  - Test transaction rollback on failure

---

## Phase 2: Workout Tracking

### TrackedWorkout Entity

- [ ] **33. Create TrackedWorkout domain layer**
  - Define TrackedWorkout entity (id, workout_id, user_id, status, timestamps)
  - Define TrackedWorkoutRepository interface
  - Define TrackedWorkoutService interface
  - Define TrackedWorkoutCreate, TrackedWorkoutResponse DTOs

- [ ] **34. Implement TrackedWorkout repository**
  - Implement Create, GetById, List (by user_id and status), Update, Delete
  - Add transaction support

- [ ] **35. Write TrackedWorkout repository integration tests**
  - Test Create from template (workout_id set)
  - Test Create freestyle (workout_id null)
  - Test status transitions (PLANNED → CURRENT → DONE)
  - Add tracked_workouts table to cleanTables()

- [ ] **36. Update TrackedWorkout service constructor**
  - Add db *pgxpool.Pool parameter
  - Add workoutItemRepo domain.WorkoutItemRepository parameter
  - Add trackedItemRepo domain.TrackedWorkoutItemRepository parameter

- [ ] **37. Implement TrackedWorkout service with template copying**
  - For template start: create TrackedWorkout, fetch WorkoutItems, create TrackedWorkoutItems with planned data
  - For freestyle start: create empty TrackedWorkout
  - Use transaction for atomic creation
  - Set status to CURRENT on start

- [ ] **38. Implement TrackedWorkout HTTP handler**
  - POST /tracked-workouts (start from template or freestyle)
  - GET /tracked-workouts/:id
  - GET /tracked-workouts (list by user, filter by status)
  - PATCH /tracked-workouts/:id (update status to DONE)
  - DELETE /tracked-workouts/:id

- [ ] **39. Register TrackedWorkout routes**
  - Add trackedWorkout handler to router.go
  - Register routes under /v1/tracked-workouts

### TrackedWorkoutItem Entity

- [ ] **40. Create TrackedWorkoutItem domain layer**
  - Define TrackedWorkoutItem entity (id, tracked_workout_id, workout_item_id, status, tracking_information JSONB, timestamps)
  - Define tracking_information structure: {planned: [...], actual: [...]}
  - Define TrackedWorkoutItemRepository interface
  - Define TrackedWorkoutItemService interface
  - Define TrackedWorkoutItemUpdate, TrackedWorkoutItemResponse DTOs

- [ ] **41. Implement TrackedWorkoutItem repository**
  - Implement Create, GetById, List (by tracked_workout_id), Update, Delete
  - Add transaction support
  - Handle JSONB tracking_information

- [ ] **42. Write TrackedWorkoutItem repository integration tests**
  - Test Create with planned data
  - Test Update with actual data
  - Test JSONB structure (planned vs actual)
  - Add tracked_workout_items table to cleanTables()

- [ ] **43. Implement TrackedWorkoutItem service**
  - Implement Update to add actual performance data
  - Handle exercise substitution (change exercise_id, set status to CHANGED)
  - Validate tracking_information structure
  - Compare planned vs actual to determine if modified

- [ ] **44. Implement TrackedWorkoutItem HTTP handler**
  - GET /tracked-workout-items/:id
  - GET /tracked-workouts/:id/items (list items for workout)
  - PATCH /tracked-workout-items/:id (update actual performance)
  - POST /tracked-workouts/:id/items (add exercise to freestyle workout)
  - DELETE /tracked-workout-items/:id

- [ ] **45. Register TrackedWorkoutItem routes**
  - Add trackedWorkoutItem handler to router.go
  - Register nested routes: /v1/tracked-workouts/:id/items
  - Register flat routes: /v1/tracked-workout-items/:id

### Phase 2 Polish

- [ ] **46. Add as_planned flag to tracking tables**
  - Create migration to add as_planned boolean to tracked_workouts
  - Create migration to add as_planned boolean to tracked_workout_items
  - Default to true

- [ ] **47. Update TrackedWorkout domain entity**
  - Add as_planned bool field
  - Update DTOs

- [ ] **48. Update TrackedWorkoutItem domain entity**
  - Add as_planned bool field
  - Update DTOs

- [ ] **49. Update tracking services for as_planned logic**
  - Set as_planned = false when workout modified
  - Set as_planned = false when item modified or substituted

- [ ] **50. Add workout reorder endpoint**
  - PATCH /v1/workouts/:id/items/reorder
  - Accept array of item IDs in desired order
  - Update order_index for each item in transaction

---

## Phase 3: Enhanced Features

### Workout Sharing

- [ ] **51. Add is_public field to Workout table**
  - Create migration to add is_public boolean column
  - Default to false

- [ ] **52. Update Workout domain entity and DTOs**
  - Add is_public bool field
  - Update WorkoutCreate, WorkoutUpdate, WorkoutResponse

- [ ] **53. Add filtering to Workout List endpoint**
  - Accept is_public query parameter
  - Filter query by is_public = true for public discovery

- [ ] **54. Implement public workout discovery endpoint**
  - GET /v1/workouts/public (list all public workouts)
  - Add pagination
  - Add sorting by created_at, popularity, etc.

- [ ] **55. Implement workout copy/fork functionality**
  - POST /v1/workouts/:id/copy
  - Copy workout structure to current user's account
  - Use transaction to copy workout, items, and sets

### Exercise Search & Filtering

- [ ] **56. Add exercise filtering to List endpoint**
  - Accept body_part, exercise_type, equipment query parameters
  - Update repository List method to support WHERE clauses
  - Filter results based on parameters

- [ ] **57. Add exercise search functionality**
  - Accept search query parameter
  - Use ILIKE for partial title matching
  - Combine with filters

### User Management

- [ ] **58. Implement User profile endpoints**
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

- [ ] Implement logging system
- [ ] Add more comprehensive error handling
- [ ] Performance optimization and caching
- [ ] API rate limiting
- [ ] WebSocket support for real-time tracking updates

---

## Progress Summary

**Total Tasks:** 68
**Completed:** 8 (historical)
**Remaining:** 68 (new implementation)

**Current Phase:** Phase 1 - Foundation & Core Building
**Next Task:** #1 - Add body_part, exercise_type, and equipment fields to Exercise entity

---

## Notes

- Work sequentially from top to bottom
- Each task builds on previous ones
- Update checkboxes as you complete tasks (change `[ ]` to `[x]`)
- Simple CRUD entities take ~90 minutes total (broken into 6-8 tasks)
- Refer to CODE_GUIDELINES.md for implementation patterns
- Refer to PRODUCT.md for API design patterns
- Use Exercise entity as reference for all new entities
