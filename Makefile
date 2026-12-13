.PHONY: build build-all test lint lint-fix format format-check

GOLANGCI_LINT ?= golangci-lint

build: build-all | bin
	go build -o bin/hexlet-path-size ./cmd/hexlet-path-size

build-all:
	go build ./...

bin:
	mkdir -p bin

test:
	go test ./...

lint:
	$(GOLANGCI_LINT) run ./...

lint-fix:
	$(GOLANGCI_LINT) run --fix ./...

format:
	$(GOLANGCI_LINT) fmt ./...

format-check:
	$(GOLANGCI_LINT) fmt --diff ./...
