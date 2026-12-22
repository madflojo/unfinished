.PHONY: all lint tests format
all: lint tests

lint:
	@files=$$(gofmt -l .) || exit 1; \
	if [ -n "$$files" ]; then echo "Run make format on:"; echo "$$files"; exit 1; fi
	go vet ./...
	go tool -modfile=tools/go.mod golangci-lint run ./...

tests:
	go test -race -cover ./...

format:
	gofmt -w .
