# LOAD ENVIRONMENT VARIABLES
APPLICATION_MODE ?= dev
APPLICATION_MODE_SUFFIX = .$(APPLICATION_MODE)
ifeq ($(APPLICATION_MODE), dev)
	APPLICATION_MODE_SUFFIX =
endif
$(info ----------------------------------)
$(info ==> Loading environment: $(ENV) ($(APPLICATION_MODE_SUFFIX)))
$(info ----------------------------------)
include ../../.env$(APPLICATION_MODE_SUFFIX)
export

# Prevent conflicts with files of the same name
.PHONY: help migrate-up migrate-down new-migration migrate-flush

# Default command
help:
	@echo "Usage: make [target]"
	@echo "----------------------"
	@echo "Targets:"
	@echo "  migrate-up       Applies all pending migrations."
	@echo "  migrate-down     Rolls back the most recent migration."
	@echo "  new-migration    Creates a new migration file. Requires NAME variable."
	@echo "                   Example: make new-migration NAME=create_users_table"

# Apply all pending migrations
migrate-up:
	@echo "==> Applying all pending database migrations..."
	DATABASE_CONNECTION_STRING=$(DATABASE_CONNECTION_STRING) tern migrate

# Roll back the most recent migration
migrate-down:
	@echo "==> Rolling back the last database migration..."
	DATABASE_CONNECTION_STRING=$(DATABASE_CONNECTION_STRING) tern migrate --destination -1

# Roll back to the beginning
migrate-flush:
	@echo "==> Rolling back the last database migration..."
	DATABASE_CONNECTION_STRING=$(DATABASE_CONNECTION_STRING) tern migrate --destination 0

# Roll back to the beginning and reapply everything
migrate-reset: migrate-flush
	@echo "==> Rolling back the last database migration..."
	DATABASE_CONNECTION_STRING=$(DATABASE_CONNECTION_STRING) tern migrate

# Migration status
migrate-status:
	@echo "==> Tern status"
	DATABASE_CONNECTION_STRING=$(DATABASE_CONNECTION_STRING) tern status
