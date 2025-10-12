CMD_PATH=./cmd/api
BINARY_PATH=./bin
BINARY_NAME=uwt-api

.PHONY: dev
dev:
	go run ${CMD_PATH}/main.go

build:
	@echo "Building ${BINARY_NAME}"
	go build -o ${BINARY_PATH}/${BINARY_NAME}
	@echo "Build complete."
