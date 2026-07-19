# Tiaki — developer tasks
BINARY      := tiaki
PKG         := ./cmd/tiaki
BIN_DIR     := bin
VERSION     ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT      ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
LDFLAGS     := -s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT)

.PHONY: all build test lint vet fmt check deps clean run samples install-tools

all: check build

## build: compile the CLI to ./bin/tiaki
build:
	@mkdir -p $(BIN_DIR)
	go build -trimpath -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/$(BINARY) $(PKG)

## deps: download and verify modules
deps:
	go mod download
	go mod verify

## test: run unit tests with race detector and coverage
test:
	go test -race -coverprofile=coverage.out ./...

## vet: run go vet
vet:
	go vet ./...

## fmt: format all Go source
fmt:
	gofmt -s -w .

## lint: run golangci-lint (install-tools first if missing)
lint:
	golangci-lint run ./...

## check: fmt-check + vet + lint + test (what CI runs)
check: vet test
	@test -z "$$(gofmt -s -l . | tee /dev/stderr)" || (echo "run 'make fmt'"; exit 1)

## samples: regenerate the synthetic sample reports
samples:
	go run ./examples/gen

## run: build then scan (pass ARGS="--region ap-southeast-2 --format json")
run: build
	./$(BIN_DIR)/$(BINARY) scan $(ARGS)

## install-tools: install golangci-lint and govulncheck
install-tools:
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest
	go install golang.org/x/vuln/cmd/govulncheck@latest

## clean: remove build artifacts
clean:
	rm -rf $(BIN_DIR) dist coverage.out
