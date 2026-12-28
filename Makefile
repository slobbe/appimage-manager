.PHONY: help build run fmt test race check clean

help:
	@awk -F ':.*## ' '/^[a-z]+:.*## / {printf "  make %-8s %s\n", $$1, $$2}' Makefile

build: ## Build bin/aim
	go build -o bin/aim ./cmd/aim

run: ## Run from source, e.g. make run ARGS="list --json"
	go run ./cmd/aim $(ARGS)

fmt: ## Format Go source files
	go fmt ./...

test: ## Run all tests
	go test ./...

race: ## Run tests with the race detector
	go test -race ./...

check: ## Run vet and tests
	go vet ./...
	go test ./...

clean: ## Remove the local build and release snapshots
	rm -rf bin/aim dist/goreleaser
