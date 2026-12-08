CMD_PATH=./cmd/api
BINARY_PATH=./bin
BINARY_NAME=uwt-api
APPLICATION_MODE ?= development

.PHONY: dev
dev:
	air
	# go run ${CMD_PATH}/main.go

.PHONY: test
test:
	@echo "==> Running all tests..."
	APPLICATION_MODE=test go test -p 1 ./... -v

.PHONY: test-smoke
test-smoke:
	@echo "==> Running API smoke flow..."
	APPLICATION_MODE=test go test -p 1 ./internal/handler/http -run TestAPISmokeFlow -v

.PHONY: migrate-up migrate-down migrate-reset migrate-status
migrate-up:
	$(MAKE) -C db/migrations migrate-up APPLICATION_MODE=$(APPLICATION_MODE)

migrate-down:
	$(MAKE) -C db/migrations migrate-down APPLICATION_MODE=$(APPLICATION_MODE)

migrate-reset:
	$(MAKE) -C db/migrations migrate-reset APPLICATION_MODE=$(APPLICATION_MODE)

migrate-status:
	$(MAKE) -C db/migrations migrate-status APPLICATION_MODE=$(APPLICATION_MODE)

.PHONY: build
build:
	@echo "Building ${BINARY_NAME}"
	APPLICATION_MODE=production go build -o ${BINARY_PATH}/${BINARY_NAME} ${CMD_PATH}
	@echo "Build complete."
