BIN ?= unfinished

.PHONY: all lint tests format build coverage benchmarks
all: build lint tests

build:
	go build ./...
	go build -o "$(BIN)" .

lint: .golangci-lint-version
	@want=$$(cat .golangci-lint-version) && test -n "$$want" && \
	got=$$(golangci-lint version --short) && test "$$got" = "$$want" || \
	{ echo "Install golangci-lint $$want to match CI." >&2; exit 1; }
	@files=$$(gofmt -l .) || exit 1; \
	if [ -n "$$files" ]; then echo "Run make format on:"; echo "$$files"; exit 1; fi
	go env -json GOOS GOARCH CGO_ENABLED
	go test -count=1 ./tests/imports
	go vet ./...
	golangci-lint run ./...

tests:
	@for layer in ./pkg/... ./tests/acceptance; do \
		tests=$$(go test -list '^(Test|Fuzz)' "$$layer") || exit 1; \
		printf '%s\n' "$$tests" | grep -Eq '^(Test|Fuzz)' || { echo "Missing tests in $$layer" >&2; exit 1; }; \
	done
	go test -race -cover . ./pkg/...
	go test -count=1 ./tests/acceptance

coverage:
	go test -cover . ./pkg/...

benchmarks:
	go test -run '^$$' -bench . -benchmem ./...

format:
	gofmt -w .
