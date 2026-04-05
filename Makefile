CMD_PATH=./cmd/api
BINARY_PATH=./bin
BINARY_NAME=uwt-api

.PHONY: dev
dev:
	air 
	# go run ${CMD_PATH}/main.go

.PHONY: test
test:
	@echo "==> Running all tests..."
	@# This command is a bit of shell magic:
	@# 1. 'grep -v '^#' .env.test': Reads .env.test, skipping comments.
	@# 2. 'xargs': Formats it for the 'export' command.
	@# 3. 'export ... && go test ./... -v': Exports the vars and runs the tests.
	APPLICATION_MODE=test go test -p 1 ./... -v

build:
	@echo "Building ${BINARY_NAME}"
	APPLICATION_MODE=prod go build -o ${BINARY_PATH}/${BINARY_NAME} ${CMD_PATH}
	@echo "Build complete."
