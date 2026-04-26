# Variables
BINARY_NAME=gogrep
BUILD_DIR=bin
MAIN_PATH=cmd/gogrep/main.go

# Default target
.PHONY: all
all: build

## build: compile the binary into ./bin/
.PHONY: build
build:
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_PATH)
	@echo "✔ Built ./$(BUILD_DIR)/$(BINARY_NAME)"

## run: run directly with go run (pass ARGS="..." to set arguments)
.PHONY: run
run:
	go run $(MAIN_PATH) $(ARGS)

## test: run all tests
.PHONY: test
test:
	go test ./... -v

## coverage: run tests and show coverage report
.PHONY: coverage
coverage:
	go test ./... -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
	@echo "✔ Coverage report saved to coverage.html"

## lint: run go vet for static analysis
.PHONY: lint
lint:
	go vet ./...
	@echo "✔ Lint passed"

## clean: remove build artifacts
.PHONY: clean
clean:
	rm -rf $(BUILD_DIR) coverage.out coverage.html
	@echo "✔ Cleaned"

## install: install binary to $GOPATH/bin so you can run it anywheY: install
install:
	go install $(MAIN_PATH)
	@echo "✔ Installed $(BINARY_NAME) to GOPATH/bin"

## help: list all available targets
.PHONY: help
help:
	@echo "Available targets:"
	@sed -n 's/^##//p' $(MAKEFILE_LIST) | column -t -s ':' | sed -e 's/^/ /'
