# UWT API

The Go backend for UWT (Untitled Workout Tracker), an experimental workout app built around reusable workout templates and live session tracking.

The API models planned workouts separately from tracked sessions, supports flexible exercise and set configurations, and keeps the actual session history independent from the original template. The project is still in development.

## Stack

- Go and Gin
- PostgreSQL and pgx
- Tern migrations
- JWT authentication

See [PRODUCT.md](PRODUCT.md) for the product model and design decisions.

## Local development

1. Copy `.env.example` to `.env` and adjust the values for your local PostgreSQL instance.
2. Apply the migrations in `db/migrations`.
3. Run `make dev`, or run the API directly with `go run ./cmd/api`.

Run the test suite with `make test`. Integration tests require a configured test database.

Run only the database-backed HTTP smoke flow with `make test-smoke`. It covers register, login, exercise search/filtering, create exercise/set/workout/items, workout item reorder, public workout discovery, workout copy, tracked workout/item flows, list workouts, and delete workout.
