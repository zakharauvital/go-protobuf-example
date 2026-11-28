TOOLS := go tool -modfile=tools/go.mod
BUF := $(TOOLS) buf
BREAKING_AGAINST ?= .git\#branch=master

.DEFAULT_GOAL := help

.PHONY: help tools generate lint format breaking fmt vet shadow test run check clean

help: ## show available targets
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F ':.*## ' '{printf "  \033[36m%-10s\033[0m %s\n", $$1, $$2}'

tools: ## download buf, protoc-gen-go and shadow
	cd tools && go mod download

generate: ## generate Go code from proto/ into gen/
	$(BUF) generate

lint: ## lint proto schema with buf
	$(BUF) lint

format: ## format proto files
	$(BUF) format -w

breaking: ## check schema backward compatibility (BREAKING_AGAINST=.git#branch=master)
	$(BUF) breaking --against '$(BREAKING_AGAINST)'

fmt: ## format Go code
	gofmt -w cmd internal

vet: ## run go vet
	go vet ./...

shadow: ## detect shadowed variables
	go vet -vettool="$$($(TOOLS) -n shadow)" -strict ./...

test: ## run tests
	go test ./...

run: ## run the demo
	go run ./cmd/example

check: lint generate vet shadow test ## lint + generate + vet + shadow + test, fail if gen/ is stale
	git diff --exit-code -- gen

clean: ## remove generated code
	rm -rf gen
