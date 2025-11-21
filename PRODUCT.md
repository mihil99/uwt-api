# UWT Product Vision

## What is UWT?

**Untitled Workout Tracker** (working name) is a workout tracking app for anyone who needs to track their gym sessions. The core idea is to create workouts in detailed format, making them easy to track during actual gym sessions. Emphasis on being both simple to use and feature-rich.

## Core User Flow

Three main paths (in order of importance):

1. **Creating/Finding Workouts**: Users can create their own detailed workouts OR discover workouts shared by other users
2. **Tracking Workouts**: An all-in-one workout tracker with:
   - Set timers between sets
   - Different set types (straight, drop, super, pyramid)
   - Weight/rep logging
   - Last-minute flexibility (swap exercises, adjust sets/reps/weight on the fly)
3. **Stats & Progress**: View exercise progression, weight evolution, one-rep max tracking, session frequency (week/month/year)

## Key Features

### Workout Planning
- Create custom workouts with detailed exercise configuration
- Browse and copy workouts shared by community
- Pre-plan sets, reps, and weights
- **Sharing model** (v1): Simple public/private flag on workouts
  - Public workouts: discoverable by anyone
  - Private workouts: shareable via QR codes with friends
  - Future: Profile-based sharing (public profile, friends-only, etc.)
  - **Schema gap**: Need to add `is_public` field to Workout table (implement later)

### Workout Tracking
- Simple interface to follow a planned workout
- Quick modifications during session (exercise substitution, set adjustments, weight changes)
- Rest timers between sets
- Support for multiple set types (straight, drop sets, supersets, pyramids)
- Real-time logging of weight and reps

### Exercise Library
- **System exercises**: Seeded from open-source dataset with metadata:
  - Body part (chest/back/legs/shoulders/arms/core/cardio, etc.)
  - Exercise type (weights/bodyweight/cardio/stretching)
  - Equipment (barbell/dumbbell/machine/cable/none)
- **User exercises**: Users can create custom exercises to fill gaps in the dataset
- **Search**: Primary search uses dataset exercises + manually curated exercises
- **Uniqueness**: Exercise titles should be unique to prevent duplicates
- Images support exercise demonstrations and form guides
- **Schema gap**: Need to add `body_part`, `exercise_type`, `equipment` fields to Exercise table

### Progress Tracking
- Weight progression over time per exercise
- One-rep max tracking and calculation
- Session frequency analytics (weekly/monthly/yearly)
- Progress photos (user images)
- **Priority**: Lower priority feature, can be added after core tracking functionality is solid

## User Types

Primary: Anyone who works out and wants to track their sessions (beginner to advanced)

## Design Decisions

### Workout Templates vs. Tracked Workouts
The system separates **Workout** (reusable templates) from **TrackedWorkout** (actual gym sessions). This allows:
- Users to pre-plan workouts once and reuse them
- Making last-minute changes during a session without affecting the template
- Historical tracking of what was actually performed vs. what was planned

### Flexible Set Configuration
Sets are stored with a `type` (straight/drop/super/pyramid) and flexible JSONB `set_information` containing an **array of set configurations** for a workout item. Each set type can have different data requirements:
- **Straight sets**: `[{set: 1, reps: 10, weight: 135}, {set: 2, reps: 10, weight: 135}, ...]`
- **Drop sets**: Different structure with drop amounts/percentages
- **Supersets**: Alternating exercise data
- **Pyramid sets**: Progressive rep/weight schemes
- **Extensibility**: New set types can be added without schema changes

A hash is used to deduplicate identical set configurations across different workouts, reducing storage and making set configuration reusable.

### Supporting Supersets/Trisets
WorkoutItems can contain up to 3 exercises (Exercise1Id required, Exercise2Id and Exercise3Id optional) to support:
- Single exercises (most common)
- Supersets (2 exercises)
- Trisets (3 exercises)

### Tracking Status Flow
- **PLANNED**: Workout/exercise scheduled but not started
- **CURRENT**: Actively being performed
- **DONE**: Completed
- **CHANGED**: Modified during the session (exercise swap, set adjustments, etc.)

**Alternative approach:** Add `as_planned` boolean flag to TrackedWorkout/TrackedWorkoutItem tables for quick filtering of workouts that had modifications, keeping CHANGED status for semantic clarity about the type of modification.

### Flexible Tracking Data
TrackedWorkoutItems store `tracking_information` as JSONB that preserves the original plan and captures actual performance:
- Original planned data from `set_information` is preserved
- Actual performance data (reps performed, weight used, rest time, notes) is added
- Allows comparison between planned vs. actual to see what changed during the workout
- **TBD**: Exact structure for representing planned vs. actual in the JSONB

### Starting Workouts
Users can either:
- Select a pre-planned Workout template and start tracking it (creates TrackedWorkout + TrackedWorkoutItems)
- Start a "freestyle" workout with an empty TrackedWorkout and add exercises on the fly

**Decision:** When starting from a template, the API copies all WorkoutItems to TrackedWorkoutItems immediately with status "PLANNED". The user then progresses through them during the workout, updating status to "CURRENT" → "DONE" for each.

### Image Support
- **Exercise images**: Demonstration photos, form guides
- **User images**: Progress photos
- **Workout images**: Thumbnails/covers for workouts

### Authentication
- **Initial implementation**: Basic email/password authentication
- **Future**: OAuth integration (Google, Facebook) when mobile app development begins
- Refresh token system already in place for token rotation

---

## API Design Patterns

### Atomic Creation vs. Granular Updates

**Complex entities (Workout, TrackedWorkout) use atomic creation:**
- User creates entire workout structure in one API call
- API handles creating related entities (WorkoutItems, Sets) in a transaction
- Better UX: no half-created workouts, no multiple round-trips

**After creation, granular updates are available:**
- Update individual pieces (change workout title, modify one item, add/remove exercises)
- Each entity becomes independently editable

### URI Structure: Nested vs. Flat

**Use nested URIs for context-dependent creation:**
```
POST /workouts/:workoutId/items          # "Add exercise to this workout"
POST /tracked-workouts/:id/items         # "Add exercise to this session"
```

**Use flat URIs for updates/deletes (globally unique IDs):**
```
GET    /workout-items/:id                # Item ID is globally unique
PATCH  /workout-items/:id
DELETE /workout-items/:id

GET    /tracked-workout-items/:id
PATCH  /tracked-workout-items/:id
```

No need for `/workouts/123/items/456` when ID 456 is already unique.

### Set Terminology Clarification

**Database vs. API terminology:**
- **Database**: `workout_sets` table with JSONB array = entire set configuration for an exercise
- **API**: Hide this complexity - users think of "sets" as the individual items in the array

**API uses "set configuration" or embeds directly in workout items:**
```json
{
  "exercise_id": "abc123",
  "set_type": "STRAIGHT",
  "sets": [
    {"set": 1, "reps": 10, "weight": 135},
    {"set": 2, "reps": 10, "weight": 135},
    {"set": 3, "reps": 8, "weight": 145}
  ]
}
```

The API handles finding existing `workout_sets` by hash or creating new ones - this is an implementation detail users don't need to know about.

### Workout Creation Flow

**1. Create complete workout (atomic):**
```http
POST /v1/workouts
Content-Type: application/json

{
  "title": "Push Day",
  "items": [
    {
      "exercise_id": "abc123",
      "order_index": 0,
      "set_type": "STRAIGHT",
      "sets": [
        {"set": 1, "reps": 10, "weight": 135},
        {"set": 2, "reps": 10, "weight": 135},
        {"set": 3, "reps": 8, "weight": 145}
      ]
    },
    {
      "exercise_id": "def456",
      "exercise2_id": "ghi789",  // For supersets
      "order_index": 1,
      "set_type": "SUPER",
      "sets": [
        {"set": 1, "reps": 12},
        {"set": 2, "reps": 10},
        {"set": 3, "reps": 8}
      ]
    }
  ]
}
```

**Response:**
```json
{
  "id": "xyz789",
  "user_id": "user123",
  "title": "Push Day",
  "items": [
    {
      "id": "item1",
      "workout_id": "xyz789",
      "exercise_id": "abc123",
      "order_index": 0,
      "set_type": "STRAIGHT",
      "sets": [...]
    },
    {
      "id": "item2",
      "workout_id": "xyz789",
      "exercise_id": "def456",
      "exercise2_id": "ghi789",
      "order_index": 1,
      "set_type": "SUPER",
      "sets": [...]
    }
  ],
  "created_at": "2025-11-21T10:00:00Z",
  "updated_at": "2025-11-21T10:00:00Z"
}
```

**Backend handling:**
1. Create `Workout` entity
2. For each item:
   - Hash the set configuration
   - Find existing `workout_sets` by hash OR create new one
   - Create `WorkoutItem` linking to workout and set
3. All in a database transaction

**2. Edit workout (granular):**
```http
# Change title
PATCH /v1/workouts/:id
{"title": "New Push Day"}

# Add another exercise
POST /v1/workouts/:id/items
{
  "exercise_id": "jkl012",
  "order_index": 2,
  "set_type": "STRAIGHT",
  "sets": [...]
}

# Update specific item
PATCH /v1/workout-items/:itemId
{
  "sets": [
    {"set": 1, "reps": 12, "weight": 145}
  ]
}

# Remove exercise
DELETE /v1/workout-items/:itemId

# Reorder exercises
PATCH /v1/workouts/:id/items/reorder
{
  "item_order": ["item2", "item1", "item3"]
}
```

### Tracked Workout Flow

**Similar pattern for tracking workouts:**

**1. Start workout from template:**
```http
POST /v1/tracked-workouts
{
  "workout_id": "xyz789"  // Template to use
}
```

**Response:** Creates `TrackedWorkout` with status "PLANNED" and copies all `WorkoutItems` to `TrackedWorkoutItems` with planned data in `tracking_information`:
```json
{
  "id": "tracked123",
  "workout_id": "xyz789",
  "user_id": "user123",
  "status": "CURRENT",
  "items": [
    {
      "id": "trackedItem1",
      "tracked_workout_id": "tracked123",
      "workout_item_id": "item1",
      "status": "PLANNED",
      "tracking_information": {
        "planned": [
          {"set": 1, "reps": 10, "weight": 135},
          {"set": 2, "reps": 10, "weight": 135},
          {"set": 3, "reps": 8, "weight": 145}
        ],
        "actual": []  // Filled in as user tracks
      }
    }
  ],
  "created_at": "2025-11-21T14:30:00Z"
}
```

**2. Start freestyle workout:**
```http
POST /v1/tracked-workouts
{
  "workout_id": null  // No template
}
```

Creates empty tracked workout. User adds exercises on the fly via:
```http
POST /v1/tracked-workouts/:id/items
```

**3. Track performance:**
```http
# Update actual performance for a set
PATCH /v1/tracked-workout-items/:itemId
{
  "status": "CURRENT",
  "tracking_information": {
    "planned": [...],
    "actual": [
      {"set": 1, "reps": 8, "weight": 135, "rest_time": 90}  // Did 8 instead of 10
    ]
  }
}

# Substitute exercise mid-workout
PATCH /v1/tracked-workout-items/:itemId
{
  "status": "CHANGED",
  "exercise_id": "newExercise123",  // Changed bench to dumbbell press
  "tracking_information": {...}
}

# Complete workout
PATCH /v1/tracked-workouts/:id
{
  "status": "DONE"
}
```

### Set Types and Structure

Different set types have different data structures in the `sets` array:

**Straight sets:**
```json
{
  "set_type": "STRAIGHT",
  "sets": [
    {"set": 1, "reps": 10, "weight": 135},
    {"set": 2, "reps": 10, "weight": 135},
    {"set": 3, "reps": 8, "weight": 145}
  ]
}
```

**Drop sets:**
```json
{
  "set_type": "DROP",
  "sets": [
    {"set": 1, "reps": 10, "weight": 135, "drops": [
      {"reps": 8, "weight": 115},
      {"reps": 6, "weight": 95}
    ]},
    {"set": 2, "reps": 10, "weight": 135, "drops": [...]}
  ]
}
```

**Pyramid sets:**
```json
{
  "set_type": "PYRAMID",
  "sets": [
    {"set": 1, "reps": 12, "weight": 95},
    {"set": 2, "reps": 10, "weight": 115},
    {"set": 3, "reps": 8, "weight": 135},
    {"set": 4, "reps": 10, "weight": 115},
    {"set": 5, "reps": 12, "weight": 95}
  ]
}
```

**Supersets (uses multiple exercise IDs):**
```json
{
  "exercise_id": "abc123",      // Exercise 1
  "exercise2_id": "def456",     // Exercise 2 (alternating)
  "exercise3_id": null,
  "set_type": "SUPER",
  "sets": [
    {"set": 1, "reps": 12},     // Applies to both exercises
    {"set": 2, "reps": 10},
    {"set": 3, "reps": 8}
  ]
}
```

### Query Parameters for Lists

**Pagination:**
```http
GET /v1/exercises?limit=20&offset=40
GET /v1/workouts?limit=10&offset=0
```

**Filtering (future):**
```http
GET /v1/exercises?body_part=chest&type=weights
GET /v1/workouts?is_public=true
GET /v1/tracked-workouts?status=DONE&start_date=2025-11-01
```

---

## Implementation Roadmap

### Phase 1: Core Workout Building (In Progress)
**Goal:** Enable users to create and manage workout templates

1. **Exercise** - ✅ Complete (repository, service, handler, tests)
   - **Next:** Add missing fields (body_part, exercise_type, equipment)
2. **Workout** - Basic CRUD for workout templates
   - Start with simple create/read/update/delete
   - Add atomic creation with items later
3. **Set** - Set configurations with JSONB
   - Repository with hash-based deduplication
   - Service layer to handle set creation/lookup
4. **WorkoutItem** - Exercises within workouts
   - Links workout → exercise → sets
   - Handle supersets (multiple exercise IDs)
5. **Atomic Workout Creation** - Full workout in one API call
   - Update Workout service to handle nested items
   - Transaction handling for workout + items + sets

### Phase 2: Workout Tracking
**Goal:** Enable users to track actual workout sessions

1. **TrackedWorkout** - Active workout sessions
   - Create from template or start empty
   - Status management (PLANNED → CURRENT → DONE)
2. **TrackedWorkoutItem** - Individual exercise tracking
   - JSONB with planned vs. actual data
   - Handle mid-workout modifications

### Phase 3: Enhanced Features (Future)
**Goal:** Polish and additional functionality

- User profile management endpoints
- Image upload and management
- Workout sharing (is_public flag, discovery)
- Stats and analytics
- Exercise search/filtering by body part and type

**Current focus:** Complete Phase 1 to enable basic workout creation before moving to tracking.

---

*This document is meant to capture the product vision to guide API development decisions.*
