.PHONY: all lint tests format
all: lint tests

lint: .golangci-lint-version
	@want=$$(cat .golangci-lint-version) && test -n "$$want" && \
	got=$$(golangci-lint version --short) && test "$$got" = "$$want" || \
	{ echo "Install golangci-lint $$want to match CI." >&2; exit 1; }
	@files=$$(gofmt -l .) || exit 1; \
	if [ -n "$$files" ]; then echo "Run make format on:"; echo "$$files"; exit 1; fi
	go vet ./...
	golangci-lint run ./...

# Replace this guard with both test layers when the first executable lands.
tests:
	@files=$$(find . -name .git -prune -o -name '*.go' -print) && \
	test "$$files" = ./doc.go && \
	test "$$(sed '/^\/\//d; /^$$/d' doc.go)" = 'package main' || \
	{ echo "Go code requires package and executable acceptance tests." >&2; exit 1; }
	@echo "CI bootstrap only: compiling doc.go. No application tests yet."
	go test -race -cover ./...

format:
	gofmt -w .
