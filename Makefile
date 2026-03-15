SHELL := /bin/bash

APP_NAME := walletservice
CMD_DIR := ./cmd/app
BIN_DIR := ./builds
BIN := $(BIN_DIR)/$(APP_NAME)

.PHONY: help build run test test-race test-cover fmt vet lint clean

help:
	@echo "  build       - build binary to $(BIN)"
	@echo "  run         - run app from source (cmd/app)"
	@echo "  test        - run all unit tests"
	@echo "  test-race   - run tests with race detector"
	@echo "  test-cover  - run tests with coverage report"
	@echo "  clean       - remove builds directory"

$(BIN_DIR):
	@mkdir -p $(BIN_DIR)

swag:
	swag init -g internal/controllers/restapi/server.go -o internal/controllers/restapi/docs

build: $(BIN_DIR)
	go build -o $(BIN) $(CMD_DIR)

run:
	go run $(CMD_DIR)

test:
	go test ./...

test-race:
	go test -race ./...

test-cover:
	go test ./... -coverprofile=$(BIN_DIR)/coverage.out -covermode=atomic
	go tool cover -func=$(BIN_DIR)/coverage.out

clean:
	rm -rf $(BIN_DIR)

